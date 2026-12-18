package mailet

import (
	"errors"
	"fmt"
)

// ErrTerminateProcessing indicates that this mailet wants to terminate the
// processing of the chain.
var ErrTerminateProcessing = errors.New("terminate processing")

// MailetFunc is an adapter that allows an ordinary function to be used as a
// Mailet.
type MailetFunc func(m *Mail) error

// Handle calls f(m).
func (f MailetFunc) Handle(m *Mail) error {
	return f(m)
}

// Processor applies a mail to each of the set of configured Mailets.
type Processor struct {
	mailets []Mailet
}

// Handle iterates through all the configured Mailets and asks them to handle an
// incoming Mail.
//
// A Mailet can indicate that the processing should terminate by returning the
// ErrTerminateProcessing error.
func (p Processor) Handle(m *Mail) error {
	for _, v := range p.mailets {
		if err := v.Handle(m); err != nil {
			if errors.Is(err, ErrTerminateProcessing) {
				return nil
			}
			return fmt.Errorf("failed to process mail: %w", err)
		}
	}
	return nil
}

// NewProcessor creates and returns a new Processor.
func NewProcessor(m []Mailet) *Processor {
	return &Processor{mailets: m}
}
