package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/mailer"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/views/emails"
)

// MaxEmailAttempts is how many times a message is tried before it is marked failed.
const MaxEmailAttempts = 5

// EmailService delivers the emails queued in email_outbox (ADR-6): it claims due rows, renders
// the template and sends. A failure schedules a retry with exponential backoff (1, 2, 4, 8 minutes);
// after MaxEmailAttempts the row is marked failed and kept for inspection.
type EmailService struct {
	outbox      repositories.OutboxRepository
	mailer      mailer.Mailer
	frontendURL string
	log         *slog.Logger
	now         func() time.Time
}

func NewEmailService(outbox repositories.OutboxRepository, m mailer.Mailer, frontendURL string, log *slog.Logger) *EmailService {
	if log == nil {
		log = slog.Default()
	}
	return &EmailService{outbox: outbox, mailer: m, frontendURL: strings.TrimRight(frontendURL, "/"), log: log, now: time.Now}
}

// SetClock replaces the clock (tests).
func (s *EmailService) SetClock(now func() time.Time) { s.now = now }

// Backoff is the delay before attempt number n+1 after n failures.
func Backoff(failures int) time.Duration {
	if failures < 1 {
		failures = 1
	}
	return time.Minute << (failures - 1)
}

// ProcessDue sends up to limit due emails and returns how many were sent.
func (s *EmailService) ProcessDue(ctx context.Context, limit int) (int, error) {
	rows, err := s.outbox.ClaimDue(ctx, s.now(), limit)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, row := range rows {
		if ctx.Err() != nil {
			break
		}
		if s.deliver(ctx, row) {
			sent++
		}
	}
	return sent, nil
}

func (s *EmailService) deliver(ctx context.Context, row models.EmailOutbox) bool {
	msg, err := s.render(row)
	if err == nil {
		err = s.mailer.Send(ctx, msg)
	}
	if err == nil {
		if e := s.outbox.MarkSent(ctx, row.ID, s.now()); e != nil {
			s.log.Error("email sent but not marked", "id", row.ID.String(), "error", e)
		}
		return true
	}
	attempts := row.Attempts + 1
	reason := truncate(err.Error(), 500)
	permanent := errors.Is(err, errPermanent) || errors.Is(err, mailer.ErrInvalidRecipient)
	if permanent || attempts >= MaxEmailAttempts {
		if e := s.outbox.MarkFailed(ctx, row.ID, min(attempts, MaxEmailAttempts), reason); e != nil {
			s.log.Error("could not mark email failed", "id", row.ID.String(), "error", e)
		}
		s.log.Error("email permanently failed", "id", row.ID.String(), "template", row.Template, "error", reason)
		return false
	}
	if e := s.outbox.MarkRetry(ctx, row.ID, attempts, s.now().Add(Backoff(attempts)), reason); e != nil {
		s.log.Error("could not schedule email retry", "id", row.ID.String(), "error", e)
	}
	s.log.Warn("email failed, will retry", "id", row.ID.String(), "attempt", attempts, "error", reason)
	return false
}

var errPermanent = errors.New("permanent email error")

func (s *EmailService) render(row models.EmailOutbox) (mailer.Message, error) {
	if !emails.Has(row.Template) {
		return mailer.Message{}, errors.Join(errPermanent, errors.New("unknown template "+row.Template))
	}
	data := map[string]string{}
	if err := json.Unmarshal([]byte(row.Payload), &data); err != nil {
		return mailer.Message{}, errors.Join(errPermanent, errors.New("unreadable payload"))
	}
	for k, v := range map[string]string{"dashboard_url": s.frontendURL + "/ngo", "donations_url": s.frontendURL + "/donations"} {
		if data[k] == "" {
			data[k] = v
		}
	}
	r, err := emails.Render(row.Template, data)
	if err != nil {
		return mailer.Message{}, errors.Join(errPermanent, err)
	}
	return mailer.Message{To: row.ToEmail, Subject: r.Subject, HTML: r.HTML, Text: r.Text}, nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
