package mailet

import (
	"io"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestBodyBytes(t *testing.T) {
	m := makeTestMail()

	got, err := m.BodyBytes()
	assertNoError(t, err)

	if diff := cmp.Diff(string(wantBody), string(got)); diff != "" {
		t.Fatalf("body:\n%s", diff)
	}
}

func TestBodyBytesCanBeCalledRepeatedly(t *testing.T) {
	m := makeTestMail()
	_, err := m.BodyBytes()
	assertNoError(t, err)

	got, err := m.BodyBytes()
	assertNoError(t, err)

	if diff := cmp.Diff(string(wantBody), string(got)); diff != "" {
		t.Fatalf("second read of body:\n%s", diff)
	}
}

func TestBodyBytesLeavesBodyReadable(t *testing.T) {
	m := makeTestMail()
	_, err := m.BodyBytes()
	assertNoError(t, err)

	b, err := io.ReadAll(m.Message.Body)
	assertNoError(t, err)

	if diff := cmp.Diff(string(wantBody), string(b)); diff != "" {
		t.Fatalf("reading Body after BodyBytes:\n%s", diff)
	}
}

var wantBody = []byte("From: test@example.com\nTo: test1@example.com\nSubject: testing\n\nTesting")
