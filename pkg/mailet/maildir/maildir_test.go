package maildir

import (
	"errors"
	"io"
	"net"
	"net/mail"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bigkevmcd/john/pkg/mailet"
	"github.com/emersion/go-maildir"
)

var _ mailet.Mailet = (*Mailet)(nil)

func TestHandle(t *testing.T) {
	base := tempMaildir(t)
	mm := New(base)
	data := "From: test@example.com\nSubject: Testing\nTo: user@example.com\n\nTesting email\n"
	m, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}

	mail := &mailet.Mail{
		RemoteAddr: &net.TCPAddr{
			IP:   net.ParseIP("192.168.0.252"),
			Port: 32001,
		},
		From:    "test@example.com",
		To:      []string{"user@example.com"},
		Message: *m,
	}

	assertNoError(t, mm.Handle(mail))

	dir := maildir.Dir(base)
	unseen, err := dir.Unseen()
	assertNoError(t, err)
	if c := len(unseen); c != 1 {
		t.Fatalf("expected %d mails to be received, got %d", 1, c)
	}

	b, err := os.ReadFile(unseen[0].Filename())
	assertNoError(t, err)
	if c := string(b); c != data {
		t.Fatalf("failed to write body, got %q, want %q", c, data)
	}
}

func TestHandleWritesReceivedHeadersFirst(t *testing.T) {
	base := tempMaildir(t)
	mm := New(base)
	m := &mailet.Mail{
		Message: mail.Message{
			Header: mail.Header{
				"Subject":  {"Testing"},
				"Received": {"from b", "from a"},
				"Date":     {"today"},
			},
			Body: strings.NewReader("body"),
		},
	}

	assertNoError(t, mm.Handle(m))

	want := "Received: from b\nReceived: from a\nDate: today\nSubject: Testing\n\nbody"
	if got := readOnlyDelivery(t, base); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestHandleCanBeRepeatedForTheSameMail(t *testing.T) {
	base := tempMaildir(t)
	mm := New(base)
	m := &mailet.Mail{
		Message: mail.Message{Header: mail.Header{}, Body: strings.NewReader("body")},
	}

	assertNoError(t, mm.Handle(m))
	assertNoError(t, mm.Handle(m))

	unseen, err := maildir.Dir(base).Unseen()
	assertNoError(t, err)
	for _, u := range unseen {
		b, err := os.ReadFile(u.Filename())
		assertNoError(t, err)
		if got := string(b); got != "\nbody" {
			t.Fatalf("got %q, want %q", got, "\nbody")
		}
	}
}

func TestHandleBodyReadFailureLeavesNoPartialDelivery(t *testing.T) {
	base := tempMaildir(t)
	mm := New(base)
	m := &mailet.Mail{
		Message: mail.Message{Header: mail.Header{}, Body: io.MultiReader(strings.NewReader("part"), errReader{})},
	}

	if err := mm.Handle(m); err == nil {
		t.Fatal("expected an error")
	}

	entries, err := os.ReadDir(filepath.Join(base, "tmp"))
	assertNoError(t, err)
	if len(entries) != 0 {
		t.Fatalf("expected tmp to be empty, got %d entries", len(entries))
	}
	unseen, err := maildir.Dir(base).Unseen()
	assertNoError(t, err)
	if len(unseen) != 0 {
		t.Fatalf("expected no deliveries, got %d", len(unseen))
	}
}

func tempMaildir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	assertNoError(t, maildir.Dir(dir).Init())
	return dir
}

func readOnlyDelivery(t *testing.T, base string) string {
	t.Helper()
	unseen, err := maildir.Dir(base).Unseen()
	assertNoError(t, err)
	if len(unseen) != 1 {
		t.Fatalf("expected 1 delivery, got %d", len(unseen))
	}
	b, err := os.ReadFile(unseen[0].Filename())
	assertNoError(t, err)
	return string(b)
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
