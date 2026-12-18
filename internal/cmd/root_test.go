package cmd

import (
	"bytes"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestSMTPCommandDefaults(t *testing.T) {
	smtp, _, run := runCommand(t, "smtp")

	assertNoError(t, run())

	want := &options{port: 2525, maildir: "./tmp"}
	if diff := cmp.Diff(want, smtp.got, cmp.AllowUnexported(options{})); diff != "" {
		t.Fatalf("options:\n%s", diff)
	}
}

func TestHTTPCommandDefaults(t *testing.T) {
	_, http, run := runCommand(t, "http")

	assertNoError(t, run())

	want := &options{port: 8080, maildir: "./tmp"}
	if diff := cmp.Diff(want, http.got, cmp.AllowUnexported(options{})); diff != "" {
		t.Fatalf("options:\n%s", diff)
	}
}

func TestSMTPCommandFlags(t *testing.T) {
	smtp, http, run := runCommand(t, "smtp", "--port", "3000", "--maildir", "/var/mail", "--init-maildir")

	assertNoError(t, run())

	want := &options{port: 3000, maildir: "/var/mail", initMaildir: true}
	if diff := cmp.Diff(want, smtp.got, cmp.AllowUnexported(options{})); diff != "" {
		t.Fatalf("options:\n%s", diff)
	}
	if http.got != nil {
		t.Fatal("http server should not have been started")
	}
}

func TestHTTPCommandFlags(t *testing.T) {
	smtp, http, run := runCommand(t, "http", "--port", "9000", "--maildir", "/var/mail", "--init-maildir")

	assertNoError(t, run())

	want := &options{port: 9000, maildir: "/var/mail", initMaildir: true}
	if diff := cmp.Diff(want, http.got, cmp.AllowUnexported(options{})); diff != "" {
		t.Fatalf("options:\n%s", diff)
	}
	if smtp.got != nil {
		t.Fatal("smtp server should not have been started")
	}
}

func TestListenAddr(t *testing.T) {
	if got := (&options{port: 2525}).listenAddr(); got != ":2525" {
		t.Fatalf("got %q, want %q", got, ":2525")
	}
}

func runCommand(t *testing.T, args ...string) (*fakeServer, *fakeServer, func() error) {
	t.Helper()
	smtp, http := &fakeServer{}, &fakeServer{}
	root := makeRootCmd(smtp.serve, http.serve)
	root.SetArgs(args)
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	return smtp, http, root.Execute
}

type fakeServer struct {
	got *options
}

func (f *fakeServer) serve(o *options) error {
	f.got = o
	return nil
}

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
