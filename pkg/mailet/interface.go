// Package mailet defines the Mailet interface, and the Processor that applies a
// chain of Mailets to incoming mail.
package mailet

// Mailet is a handler for incoming SMTP mails.
type Mailet interface {
	// Handle processes the mail. Returning ErrTerminateProcessing stops the
	// rest of the chain from seeing the mail, without it being an error.
	Handle(*Mail) error
}
