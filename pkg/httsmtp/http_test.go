package httsmtp

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"testing"

	"github.com/bigkevmcd/john/pkg/mailet"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

func TestServeHTTPMissingHeaders(t *testing.T) {
	fake := &fakeMailet{}

	srv := httptest.NewServer(MakeHandler(fake))
	t.Cleanup(srv.Close)

	testMail := &mailet.Mail{
		RemoteAddr: &net.TCPAddr{
			IP:   net.ParseIP("192.168.0.252"),
			Port: 32001,
		},
		Message: mail.Message{
			Body: strings.NewReader("Testing\n\n"),
		},
	}

	req := newHTTPRequestFromMail(t, srv, testMail)

	resp, err := srv.Client().Do(req)
	assertNoError(t, err)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("got StatusCode %v, want %v", resp.StatusCode, http.StatusBadRequest)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	if diff := cmp.Diff("header John-Envelope-From must be provided\n", string(b)); diff != "" {
		t.Errorf("invalid error response: diff -want +got\n%s", diff)
	}
}

func TestServeHTTP(t *testing.T) {
	fake := &fakeMailet{}

	srv := httptest.NewServer(MakeHandler(fake))
	t.Cleanup(srv.Close)

	req := newHTTPRequestFromMail(t, srv, newTestMail())

	_, err := srv.Client().Do(req)
	assertNoError(t, err)

	want := []*mailet.Mail{
		{
			RemoteAddr: &net.TCPAddr{
				IP:   net.ParseIP("192.168.0.252"),
				Port: 32001,
			},
			From: "test@example.com",
			To:   []string{"test1@example.com"},
			Message: mail.Message{
				Header: mail.Header{
					"From":    []string{"test@example.com"},
					"To":      []string{"test1@example.com"},
					"Subject": []string{"testing"},
				},
				Body: strings.NewReader("Testing\n"),
			},
		},
	}
	// Ignore the RemoteAddr because it's from the request client and the Body
	// because it's an io.Reader.
	if diff := cmp.Diff(want, fake.captured, cmpopts.IgnoreFields(mailet.Mail{}, "RemoteAddr"), cmpopts.IgnoreFields(mail.Message{}, "Body")); diff != "" {
		t.Errorf("sending mail failed: diff -want +got\n%s", diff)
	}

	b, err := io.ReadAll(fake.captured[0].Message.Body)
	if err != nil {
		t.Fatal(err)
	}

	if diff := cmp.Diff("Testing\n\n", string(b)); diff != "" {
		t.Errorf("sending mail .Body failed: diff -want +got\n%s", diff)
	}
}

func TestServeHTTPDoesNotAlterHeaderValues(t *testing.T) {
	fake := &fakeMailet{}
	srv := httptest.NewServer(MakeHandler(fake))
	t.Cleanup(srv.Close)
	testMail := newTestMail()
	testMail.Message.Header["X-Test"] = []string{BodyMailHeaderPrefix + "value"}

	resp, err := srv.Client().Do(newHTTPRequestFromMail(t, srv, testMail))
	assertNoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	want := []string{BodyMailHeaderPrefix + "value"}
	if diff := cmp.Diff(want, fake.captured[0].Message.Header["X-Test"]); diff != "" {
		t.Errorf("header value altered: diff -want +got\n%s", diff)
	}
}

func TestServeHTTPRejectsNonPOST(t *testing.T) {
	fake := &fakeMailet{}
	srv := httptest.NewServer(MakeHandler(fake))
	t.Cleanup(srv.Close)
	req := newHTTPRequestFromMail(t, srv, newTestMail())
	req.Method = http.MethodGet

	resp, err := srv.Client().Do(req)
	assertNoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("got StatusCode %v, want %v", resp.StatusCode, http.StatusMethodNotAllowed)
	}
	if got := resp.Header.Get("Allow"); got != http.MethodPost {
		t.Errorf("got Allow %q, want %q", got, http.MethodPost)
	}
	if len(fake.captured) != 0 {
		t.Errorf("mailet should not have been called")
	}
}

func TestServeHTTPMailetFailureIsServerError(t *testing.T) {
	fake := &fakeMailet{err: errors.New("disk full")}
	srv := httptest.NewServer(MakeHandler(fake))
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Do(newHTTPRequestFromMail(t, srv, newTestMail()))
	assertNoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("got StatusCode %v, want %v", resp.StatusCode, http.StatusInternalServerError)
	}
}

func TestServeHTTPBodyTooLarge(t *testing.T) {
	fake := &fakeMailet{}
	h := MakeHandler(fake)
	h.MaxBodyBytes = 4
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	resp, err := srv.Client().Do(newHTTPRequestFromMail(t, srv, newTestMail()))
	assertNoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Errorf("got StatusCode %v, want %v", resp.StatusCode, http.StatusRequestEntityTooLarge)
	}
	if len(fake.captured) != 0 {
		t.Errorf("mailet should not have been called")
	}
}

func TestServeHTTPUnparseableRemoteAddrIsServerError(t *testing.T) {
	fake := &fakeMailet{}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader("body"))
	req.RemoteAddr = "@"
	req.Header.Set(EnvelopeFromHeader, "test@example.com")
	req.Header.Set(EnvelopeToHeader, "test1@example.com")
	w := httptest.NewRecorder()

	MakeHandler(fake).ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("got StatusCode %v, want %v", w.Code, http.StatusInternalServerError)
	}
}

func newHTTPRequestFromMail(t *testing.T, ts *httptest.Server, mail *mailet.Mail) *http.Request {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, ts.URL, mail.Message.Body)
	if err != nil {
		t.Fatal(err)
	}

	if mail.From != "" {
		req.Header.Set(EnvelopeFromHeader, mail.From)
	}

	for _, to := range mail.To {
		req.Header.Add(EnvelopeToHeader, to)
	}

	for header, values := range mail.Message.Header {
		for _, value := range values {
			req.Header.Add(BodyMailHeaderPrefix+header, value)
		}
	}

	return req
}

type fakeMailet struct {
	captured []*mailet.Mail
	err      error
}

func (s *fakeMailet) Handle(m *mailet.Mail) error {
	s.captured = append(s.captured, m)
	return s.err
}

func newTestMail() *mailet.Mail {
	return &mailet.Mail{
		RemoteAddr: &net.TCPAddr{
			IP:   net.ParseIP("192.168.0.252"),
			Port: 32001,
		},
		From: "test@example.com",
		To:   []string{"test1@example.com"},
		Message: mail.Message{
			Header: mail.Header{
				"From":    []string{"test@example.com"},
				"To":      []string{"test1@example.com"},
				"Subject": []string{"testing"},
			},
			Body: strings.NewReader("Testing\n\n"),
		},
	}
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
