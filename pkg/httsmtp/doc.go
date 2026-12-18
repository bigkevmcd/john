// Package httsmtp (HTTP to SMTP) provides a pseudo-SMTP server over HTTP.
//
// The mail body is read from the body of an HTTP POST request, other methods
// are rejected, as are bodies larger than SMTPHandler.MaxBodyBytes.
//
// Any HTTP header that starts with John-Mail- has the prefix stripped from its
// name and becomes a header of the mail; header values are passed through
// unchanged.
//
// The envelope comes from John-Envelope-From and John-Envelope-To.
//
// For example:
//
//	curl -d "Testing" \
//	  -H "John-Envelope-From: testing@example.com" \
//	  -H "John-Envelope-To: test@example.com" \
//	  -H "John-Mail-From: testing@example.com" \
//	  -H "John-Mail-To: test@example.com" \
//	  -H "John-Mail-Test-Header: this is a test" \
//	  http://localhost:8080/
package httsmtp
