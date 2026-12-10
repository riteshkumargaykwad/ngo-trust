// Package mailer sends email. The application queues mail in the email_outbox table and a
// worker hands each row to a Mailer (ADR-6), so a mail outage never fails a donation.
package mailer

import "context"

// Message is one outgoing email with an HTML body and a plain-text alternative.
type Message struct {
	To      string
	Subject string
	HTML    string
	Text    string
}

// Mailer delivers a message.
type Mailer interface {
	Send(ctx context.Context, m Message) error
}
