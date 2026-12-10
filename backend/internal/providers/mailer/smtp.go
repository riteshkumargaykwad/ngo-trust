package mailer

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"
)

// SMTP sends mail through an SMTP server (Mailpit in development, any provider in production).
type SMTP struct {
	host, user, pass string
	port             int
	from             mail.Address
	timeout          time.Duration
}

// NewSMTP builds the sender. from may be "Name <addr>" or a bare address.
func NewSMTP(host string, port int, user, pass, from string) (*SMTP, error) {
	addr, err := mail.ParseAddress(from)
	if err != nil {
		return nil, fmt.Errorf("mailer: invalid from address %q: %w", from, err)
	}
	return &SMTP{host: host, port: port, user: user, pass: pass, from: *addr, timeout: 15 * time.Second}, nil
}

// ErrInvalidRecipient is returned for a malformed address; retrying will never help.
var ErrInvalidRecipient = errors.New("mailer: invalid recipient address")

func (s *SMTP) Send(ctx context.Context, m Message) error {
	to, err := mail.ParseAddress(m.To)
	if err != nil || to.Address != m.To {
		return ErrInvalidRecipient
	}
	msg, err := s.build(*to, m)
	if err != nil {
		return err
	}

	d := net.Dialer{Timeout: s.timeout}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(s.host, strconv.Itoa(s.port)))
	if err != nil {
		return fmt.Errorf("mailer: connect: %w", err)
	}
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(2 * s.timeout))
	}
	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("mailer: handshake: %w", err)
	}
	defer c.Close()

	if ok, _ := c.Extension("STARTTLS"); ok {
		if err := c.StartTLS(&tls.Config{ServerName: s.host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("mailer: starttls: %w", err)
		}
	}
	if s.user != "" {
		if ok, _ := c.Extension("AUTH"); !ok {
			return errors.New("mailer: server does not offer AUTH")
		}
		if err := c.Auth(plainAuth{user: s.user, pass: s.pass}); err != nil {
			return fmt.Errorf("mailer: auth: %w", err)
		}
	}
	if err := c.Mail(s.from.Address); err != nil {
		return fmt.Errorf("mailer: MAIL FROM: %w", err)
	}
	if err := c.Rcpt(to.Address); err != nil {
		return fmt.Errorf("mailer: RCPT TO: %w", err)
	}
	w, err := c.Data()
	if err != nil {
		return fmt.Errorf("mailer: DATA: %w", err)
	}
	if _, err := w.Write(msg); err != nil {
		return fmt.Errorf("mailer: write: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: finish: %w", err)
	}
	return c.Quit()
}

// plainAuth is PLAIN auth without net/smtp's "no plaintext over insecure connection" check
// (a local Mailpit has no TLS; real servers offer STARTTLS, which is used above).
type plainAuth struct{ user, pass string }

func (a plainAuth) Start(*smtp.ServerInfo) (string, []byte, error) {
	return "PLAIN", []byte("\x00" + a.user + "\x00" + a.pass), nil
}
func (a plainAuth) Next(_ []byte, more bool) ([]byte, error) {
	if more {
		return nil, errors.New("unexpected server challenge")
	}
	return nil, nil
}

// build renders a multipart/alternative message. Header values never contain CR or LF.
func (s *SMTP) build(to mail.Address, m Message) ([]byte, error) {
	boundary := make([]byte, 12)
	if _, err := rand.Read(boundary); err != nil {
		return nil, err
	}
	b := "tn-" + hex.EncodeToString(boundary)
	var buf bytes.Buffer
	w := func(format string, a ...any) { fmt.Fprintf(&buf, format, a...) }
	w("From: %s\r\n", s.from.String())
	w("To: %s\r\n", to.String())
	w("Subject: %s\r\n", mime.QEncoding.Encode("utf-8", stripCRLF(m.Subject)))
	w("Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	w("MIME-Version: 1.0\r\n")
	w("Content-Type: multipart/alternative; boundary=%s\r\n\r\n", b)
	part := func(ctype, body string) {
		w("--%s\r\nContent-Type: %s; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n", b, ctype, normaliseNewlines(body))
	}
	part("text/plain", m.Text)
	part("text/html", m.HTML)
	w("--%s--\r\n", b)
	return buf.Bytes(), nil
}

func stripCRLF(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
}

func normaliseNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}
