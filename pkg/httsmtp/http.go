package httsmtp

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/bigkevmcd/john/pkg/mailet"
)

const (
	// EnvelopeFromHeader is the HTTP header that provides the envelope sender.
	EnvelopeFromHeader = "John-Envelope-From"
	// EnvelopeToHeader is the HTTP header that provides the envelope
	// recipients, it can be repeated.
	EnvelopeToHeader = "John-Envelope-To"
	// BodyMailHeaderPrefix marks HTTP headers that become headers of the mail,
	// the prefix is removed from the name.
	BodyMailHeaderPrefix = "John-Mail-"

	// DefaultMaxBodyBytes is the largest request body accepted by handlers
	// created with MakeHandler.
	DefaultMaxBodyBytes = 10 << 20
)

// SMTPHandler is an http.Handler that converts HTTP requests to SMTP mail
// bodies and passes them off to a Mailet.
type SMTPHandler struct {
	mailet mailet.Mailet

	// MaxBodyBytes is the largest request body that will be accepted, larger
	// requests are rejected with http.StatusRequestEntityTooLarge.
	MaxBodyBytes int64
}

// MakeHandler creates and returns an HTTP handler that parses HTTP requests and
// converts them to mails before processing them with the Mailet.
func MakeHandler(h mailet.Mailet) *SMTPHandler {
	return &SMTPHandler{
		mailet:       h,
		MaxBodyBytes: DefaultMaxBodyBytes,
	}
}

// ServeHTTP implements the http.Handler interface.
func (s *SMTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, s.MaxBodyBytes)
	mail, err := mailFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), statusFor(err))
		return
	}

	if err := s.mailet.Handle(mail); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// requestError is an error that knows which HTTP status it should result in.
type requestError struct {
	status int
	err    error
}

func (e *requestError) Error() string { return e.err.Error() }
func (e *requestError) Unwrap() error { return e.err }

func statusFor(err error) int {
	if re, ok := errors.AsType[*requestError](err); ok {
		return re.status
	}
	return http.StatusInternalServerError
}

func badRequest(format string, args ...any) error {
	return &requestError{status: http.StatusBadRequest, err: fmt.Errorf(format, args...)}
}

func mailFromRequest(r *http.Request) (*mailet.Mail, error) {
	from := r.Header.Get(EnvelopeFromHeader)
	if from == "" {
		return nil, badRequest("header %s must be provided", EnvelopeFromHeader)
	}

	to := r.Header.Values(EnvelopeToHeader)
	if len(to) == 0 {
		return nil, badRequest("header %s must be provided", EnvelopeToHeader)
	}

	rawHost, rawPort, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return nil, fmt.Errorf("parsing RemoteAddr: %w", err)
	}

	port, err := strconv.Atoi(rawPort)
	if err != nil {
		return nil, fmt.Errorf("parsing RemoteAddr port: %w", err)
	}

	headers := mail.Header{}
	for header, values := range r.Header {
		if name, ok := strings.CutPrefix(header, BodyMailHeaderPrefix); ok {
			headers[name] = append([]string(nil), values...)
		}
	}

	buf, err := io.ReadAll(r.Body)
	if err != nil {
		if tooLarge, ok := errors.AsType[*http.MaxBytesError](err); ok {
			return nil, &requestError{
				status: http.StatusRequestEntityTooLarge,
				err:    fmt.Errorf("request body larger than %d bytes", tooLarge.Limit),
			}
		}
		return nil, badRequest("reading request body: %w", err)
	}

	m := &mailet.Mail{
		From: from,
		To:   to,
		RemoteAddr: &net.TCPAddr{
			IP:   net.ParseIP(rawHost),
			Port: port,
		},
		Message: mail.Message{
			Header: headers,
			Body:   bytes.NewReader(buf),
		},
	}

	return m, nil
}
