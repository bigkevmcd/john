package maildir

import (
	"bytes"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"sort"

	"github.com/emersion/go-maildir"

	"github.com/bigkevmcd/john/pkg/mailet"
)

// TODO: support for identifying a path from the to email.

// Mailet is a handler that stores the received mails in a Maildir directory.
type Mailet struct {
	path string
}

// New creates and returns a new Mailet that writes mails to the provided
// directory.
func New(dir string) *Mailet {
	return &Mailet{path: dir}
}

// Handle writes the mail to a new file in the Maildir.
//
// The message is assembled before the delivery is started, so a failure to
// read the body doesn't leave a partial file behind.
func (mm *Mailet) Handle(m *mailet.Mail) error {
	body, err := m.BodyBytes()
	if err != nil {
		return fmt.Errorf("failed to read the message body: %w", err)
	}

	var b bytes.Buffer
	for _, k := range headerKeys(m.Message.Header) {
		for _, mv := range m.Message.Header[k] {
			fmt.Fprintf(&b, "%s: %s\n", k, mv)
		}
	}
	fmt.Fprintln(&b) // Headers are separated from the body by a '\n'.
	b.Write(body)

	d, err := maildir.NewDelivery(mm.path)
	if err != nil {
		return fmt.Errorf("failed to create a new delivery in %q: %w", mm.path, err)
	}

	if _, err := d.Write(b.Bytes()); err != nil {
		err = fmt.Errorf("failed to write the message to the delivery: %w", err)
		if abortErr := d.Abort(); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to abort the delivery: %w", abortErr))
		}
		return err
	}
	return d.Close()
}

// traceHeaders are written first, in the order they were received, because
// their position in the message is significant.
var traceHeaders = []string{"Return-Path", "Received"}

func headerKeys(h mail.Header) []string {
	keys := []string{}
	for k := range h {
		if !slices.Contains(traceHeaders, k) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)

	var trace []string
	for _, k := range traceHeaders {
		if _, ok := h[k]; ok {
			trace = append(trace, k)
		}
	}
	return append(trace, keys...)
}
