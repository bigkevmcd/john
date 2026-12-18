package mailet

import (
	"bytes"
	"io"
	"net"
	"net/mail"
)

// Mail represents incoming emails received by the SMTP server.
type Mail struct {
	RemoteAddr net.Addr
	From       string
	To         []string
	Message    mail.Message
}

// BodyBytes returns the whole body of the message.
//
// The Message.Body is a stream, so reading it directly would leave nothing for
// the next Mailet in the chain. BodyBytes reads the stream once and replaces
// it with an in-memory reader, so it can be called any number of times, and
// Message.Body can still be read afterwards.
func (m *Mail) BodyBytes() ([]byte, error) {
	if m.Message.Body == nil {
		return nil, nil
	}
	b, err := io.ReadAll(m.Message.Body)
	if err != nil {
		return nil, err
	}
	m.Message.Body = bytes.NewReader(b)
	return b, nil
}
