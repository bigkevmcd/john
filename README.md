# John - mailets for Go

This is a simple SMTP Server that can have a chain of mail processors inserted, this is not a production tool, and was written for teaching purposes.

## Running John

```shell
$ go build ./cmd/john
$ ./john smtp --init-maildir
```

Mail will be delivered to `./tmp` in [Maildir](https://en.wikipedia.org/wiki/Maildir) format.

## Options

Both the `smtp` and `http` commands accept the same flags:

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `2525` for `smtp`, `8080` for `http` | Port to listen on |
| `--maildir` | `./tmp` | Directory to deliver mail to |
| `--init-maildir` | `false` | Create the `cur`, `new` and `tmp` directories in `--maildir` |

## Can't use SMTP?

It might be simpler to use HTTP to send emails.

```shell
$ ./john http --init-maildir
```

This defaults to serving on :8080

You can send emails by POSTing to it with `curl`. Other methods are rejected,
as are request bodies larger than 10MiB. Any `John-Mail-` header becomes a
header of the mail, with the prefix removed.

```shell
#!/bin/sh
curl -d "Testing" \
  -H "John-Envelope-From: testing@example.com" \
  -H "John-Envelope-To: test@example.com" \
  -H "John-Mail-From: testing@example.com" \
  -H "John-Mail-To: test@example.com" \
  -H "John-Mail-Test-Header: this is a test" \
  http://localhost:8080/
```

Again mail will be delivered to `./tmp` in [Maildir](https://en.wikipedia.org/wiki/Maildir) format.

## Testing mail delivery

```shell
$ echo "This is the message body and contains the message" | mailx -v -r \
  "someone@example.com" -s "This is the subject" -S smtp="localhost:2525" \
  testing@example.com
```

## Running the tests

```shell
$ go test ./...
```

## Writing a Mailet

Mail is processed by a chain of `mailet.Mailet`s, each one is given every mail
in turn.

```go
type Mailet interface {
	Handle(*Mail) error
}
```

* Return `mailet.ErrTerminateProcessing` to stop the chain without an error.
* Any other error stops the chain, and is reported to the sender.
* The body is a stream, use `Mail.BodyBytes()` to read it without hiding it from
  the following Mailets.
* `mailet.MailetFunc` adapts an ordinary function to a Mailet.

The only Mailet currently wired into the commands delivers to a Maildir, see
`pkg/mailet/maildir` for an example.
