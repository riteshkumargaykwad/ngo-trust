package mailer

import (
	"bufio"
	"context"
	"encoding/base64"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSMTP is a tiny SMTP server that records what it receives.
type fakeSMTP struct {
	ln         net.Listener
	mu         sync.Mutex
	from       string
	rcpts      []string
	data       string
	authLine   string
	offerAuth  bool
	rejectRcpt bool
}

func newFakeSMTP(t *testing.T, offerAuth bool) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot listen on loopback in this environment: %v", err)
	}
	f := &fakeSMTP{ln: ln, offerAuth: offerAuth}
	go f.serve()
	t.Cleanup(func() { _ = ln.Close() })
	return f
}

func (f *fakeSMTP) hostPort() (string, int) {
	h, p, _ := net.SplitHostPort(f.ln.Addr().String())
	n, _ := strconv.Atoi(p)
	return h, n
}

func (f *fakeSMTP) serve() {
	for {
		c, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handle(c)
	}
}

func (f *fakeSMTP) handle(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	say := func(s string) { fmt.Fprintf(c, "%s\r\n", s) }
	say("220 fake ESMTP")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		up := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(up, "EHLO"), strings.HasPrefix(up, "HELO"):
			if f.offerAuth {
				say("250-fake")
				say("250 AUTH PLAIN")
			} else {
				say("250 fake")
			}
		case strings.HasPrefix(up, "AUTH PLAIN"):
			f.mu.Lock()
			f.authLine = line
			f.mu.Unlock()
			say("235 ok")
		case strings.HasPrefix(up, "MAIL FROM:"):
			f.mu.Lock()
			f.from = line
			f.mu.Unlock()
			say("250 ok")
		case strings.HasPrefix(up, "RCPT TO:"):
			if f.rejectRcpt {
				say("550 no such user")
				continue
			}
			f.mu.Lock()
			f.rcpts = append(f.rcpts, line)
			f.mu.Unlock()
			say("250 ok")
		case up == "DATA":
			say("354 go")
			var sb strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				sb.WriteString(l)
			}
			f.mu.Lock()
			f.data = sb.String()
			f.mu.Unlock()
			say("250 queued")
		case up == "QUIT":
			say("221 bye")
			return
		default:
			say("502 not implemented")
		}
	}
}

func TestSMTP_SendsMultipartMessage(t *testing.T) {
	f := newFakeSMTP(t, false)
	h, p := f.hostPort()
	s, err := NewSMTP(h, p, "", "", "Trust-NGO <no-reply@trust-ngo.test>")
	require.NoError(t, err)

	err = s.Send(context.Background(), Message{To: "donor@example.org", Subject: "Your receipt — ₹500",
		Text: "Thank you.\n.A line that starts with a dot", HTML: "<p>Thank you.</p>"})
	require.NoError(t, err)

	f.mu.Lock()
	defer f.mu.Unlock()
	assert.Contains(t, f.from, "<no-reply@trust-ngo.test>")
	require.Len(t, f.rcpts, 1)
	assert.Contains(t, f.rcpts[0], "<donor@example.org>")
	assert.Contains(t, f.data, "From: \"Trust-NGO\" <no-reply@trust-ngo.test>")
	assert.Contains(t, f.data, "To: <donor@example.org>")
	assert.Contains(t, f.data, "Subject: =?utf-8?q?")
	assert.Contains(t, f.data, "multipart/alternative")
	assert.Contains(t, f.data, "text/plain")
	assert.Contains(t, f.data, "text/html")
	assert.Contains(t, f.data, "<p>Thank you.</p>")
	assert.Contains(t, f.data, ".A line that starts with a dot")
}

func TestSMTP_AuthWhenConfigured(t *testing.T) {
	f := newFakeSMTP(t, true)
	h, p := f.hostPort()
	s, _ := NewSMTP(h, p, "user", "pw", "no-reply@trust-ngo.test")
	require.NoError(t, s.Send(context.Background(), Message{To: "a@b.co", Subject: "s", Text: "t", HTML: "h"}))
	f.mu.Lock()
	defer f.mu.Unlock()
	want := base64.StdEncoding.EncodeToString([]byte("\x00user\x00pw"))
	assert.Equal(t, "AUTH PLAIN "+want, f.authLine)
}

func TestSMTP_AuthRequestedButNotOffered(t *testing.T) {
	f := newFakeSMTP(t, false)
	h, p := f.hostPort()
	s, _ := NewSMTP(h, p, "user", "pw", "no-reply@trust-ngo.test")
	err := s.Send(context.Background(), Message{To: "a@b.co", Subject: "s", Text: "t", HTML: "h"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH")
}

func TestSMTP_RecipientRejectedByServer(t *testing.T) {
	f := newFakeSMTP(t, false)
	f.rejectRcpt = true
	h, p := f.hostPort()
	s, _ := NewSMTP(h, p, "", "", "no-reply@trust-ngo.test")
	err := s.Send(context.Background(), Message{To: "a@b.co", Subject: "s", Text: "t", HTML: "h"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "RCPT TO")
}

func TestSMTP_RefusesHeaderInjection(t *testing.T) {
	f := newFakeSMTP(t, false)
	h, p := f.hostPort()
	s, _ := NewSMTP(h, p, "", "", "no-reply@trust-ngo.test")

	err := s.Send(context.Background(), Message{To: "a@b.co\r\nBcc: evil@x.co", Subject: "s", Text: "t", HTML: "h"})
	assert.ErrorIs(t, err, ErrInvalidRecipient)
	err = s.Send(context.Background(), Message{To: "Name <a@b.co>", Subject: "s", Text: "t", HTML: "h"})
	assert.ErrorIs(t, err, ErrInvalidRecipient, "display names are not accepted")

	require.NoError(t, s.Send(context.Background(), Message{To: "a@b.co", Subject: "Hi\r\nBcc: evil@x.co", Text: "t", HTML: "h"}))
	f.mu.Lock()
	defer f.mu.Unlock()
	assert.NotContains(t, f.data, "\r\nBcc:")
	assert.Len(t, f.rcpts, 1)
}

func TestSMTP_ServerDown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skip("no loopback")
	}
	_, p, _ := net.SplitHostPort(ln.Addr().String())
	_ = ln.Close()
	n, _ := strconv.Atoi(p)
	s, _ := NewSMTP("127.0.0.1", n, "", "", "no-reply@trust-ngo.test")
	assert.Error(t, s.Send(context.Background(), Message{To: "a@b.co", Subject: "s", Text: "t", HTML: "h"}))
}

func TestNewSMTP_InvalidFrom(t *testing.T) {
	_, err := NewSMTP("h", 25, "", "", "not an address")
	assert.Error(t, err)
}
