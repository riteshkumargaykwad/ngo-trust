package services_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/providers/mailer"
	"github.com/trust-ngo/backend/internal/repositories"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/internal/testutil"
)

// memOutbox is an in-memory outbox for testing the retry logic without a database.
type memOutbox struct {
	mu   sync.Mutex
	rows map[uuid.UUID]*models.EmailOutbox
}

func newMemOutbox(rows ...models.EmailOutbox) *memOutbox {
	m := &memOutbox{rows: map[uuid.UUID]*models.EmailOutbox{}}
	for i := range rows {
		r := rows[i]
		if r.ID == uuid.Nil {
			r.ID = uuid.New()
		}
		m.rows[r.ID] = &r
	}
	return m
}

func (m *memOutbox) Create(_ context.Context, e *models.EmailOutbox) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	c := *e
	m.rows[e.ID] = &c
	return nil
}

func (m *memOutbox) ClaimDue(_ context.Context, now time.Time, limit int) ([]models.EmailOutbox, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []models.EmailOutbox
	for _, r := range m.rows {
		if r.Status == "pending" && !r.NextAttemptAt.After(now) && len(out) < limit {
			out = append(out, *r)
			r.NextAttemptAt = now.Add(repositories.ClaimLease)
		}
	}
	return out, nil
}

func (m *memOutbox) MarkSent(_ context.Context, id uuid.UUID, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.rows[id]
	r.Status, r.SentAt = "sent", &at
	return nil
}

func (m *memOutbox) MarkRetry(_ context.Context, id uuid.UUID, attempts int, next time.Time, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.rows[id]
	r.Attempts, r.NextAttemptAt, r.LastError = attempts, next, &reason
	return nil
}

func (m *memOutbox) MarkFailed(_ context.Context, id uuid.UUID, attempts int, reason string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := m.rows[id]
	r.Status, r.Attempts, r.LastError = "failed", attempts, &reason
	return nil
}

func (m *memOutbox) only() *models.EmailOutbox {
	for _, r := range m.rows {
		return r
	}
	return nil
}

type fakeMailer struct {
	mu   sync.Mutex
	sent []mailer.Message
	err  error
}

func (f *fakeMailer) Send(_ context.Context, m mailer.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}

func receiptRow(now time.Time) models.EmailOutbox {
	return models.EmailOutbox{ToEmail: "donor@example.org", Template: "receipt", Status: "pending", NextAttemptAt: now,
		Payload: `{"name":"Asha","receipt_no":"TN-2026-000001","amount":"₹500.00","campaign":"Eye camp","ngo":"Helping Hands","date":"10 Dec 2026"}`}
}

func TestEmailWorker_SendsRenderedMessage(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	box, m := newMemOutbox(receiptRow(now)), &fakeMailer{}
	svc := services.NewEmailService(box, m, "https://trust.example/", nil)
	svc.SetClock(func() time.Time { return now })

	n, err := svc.ProcessDue(ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	require.Len(t, m.sent, 1)
	msg := m.sent[0]
	assert.Equal(t, "donor@example.org", msg.To)
	assert.Equal(t, "Your donation receipt TN-2026-000001", msg.Subject)
	assert.Contains(t, msg.HTML, "https://trust.example/donations", "links are built from FRONTEND_URL")
	assert.Contains(t, msg.Text, "₹500.00")
	assert.Equal(t, "sent", box.only().Status)
	assert.NotNil(t, box.only().SentAt)

	n, _ = svc.ProcessDue(ctx, 10)
	assert.Equal(t, 0, n, "a sent email is never sent again")
	assert.Len(t, m.sent, 1)
}

func TestEmailWorker_RetriesWithBackoffThenGivesUp(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	box, m := newMemOutbox(receiptRow(now)), &fakeMailer{err: errors.New("smtp down")}
	svc := services.NewEmailService(box, m, "http://x", nil)
	at := func(d time.Duration) { svc.SetClock(func() time.Time { return now.Add(d) }) }

	wantDelay := []time.Duration{time.Minute, 2 * time.Minute, 4 * time.Minute, 8 * time.Minute}
	clock := time.Duration(0)
	for attempt := 1; attempt <= 4; attempt++ {
		at(clock)
		n, err := svc.ProcessDue(ctx, 10)
		require.NoError(t, err)
		assert.Equal(t, 0, n)
		r := box.only()
		assert.Equal(t, "pending", r.Status, "attempt %d", attempt)
		assert.Equal(t, attempt, r.Attempts)
		assert.Equal(t, now.Add(clock).Add(wantDelay[attempt-1]), r.NextAttemptAt, "exponential backoff after attempt %d", attempt)
		require.NotNil(t, r.LastError)
		assert.Contains(t, *r.LastError, "smtp down")

		// before the retry time nothing is claimed
		at(clock + wantDelay[attempt-1] - time.Second)
		_, _ = svc.ProcessDue(ctx, 10)
		assert.Equal(t, attempt, box.only().Attempts, "not retried early")
		clock += wantDelay[attempt-1]
	}

	// the 5th failure marks it failed (AC6 outbox rule: attempts <= 5)
	at(clock)
	_, err := svc.ProcessDue(ctx, 10)
	require.NoError(t, err)
	r := box.only()
	assert.Equal(t, "failed", r.Status)
	assert.Equal(t, 5, r.Attempts)

	at(clock + time.Hour)
	_, _ = svc.ProcessDue(ctx, 10)
	assert.Equal(t, 5, box.only().Attempts, "failed rows are left alone")
	assert.Empty(t, m.sent)
}

func TestEmailWorker_RecoversWhenSMTPComesBack(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	box, m := newMemOutbox(receiptRow(now)), &fakeMailer{err: errors.New("smtp down")}
	svc := services.NewEmailService(box, m, "http://x", nil)
	svc.SetClock(func() time.Time { return now })
	_, _ = svc.ProcessDue(ctx, 10)
	require.Equal(t, 1, box.only().Attempts)

	m.err = nil
	svc.SetClock(func() time.Time { return now.Add(2 * time.Minute) })
	n, _ := svc.ProcessDue(ctx, 10)
	assert.Equal(t, 1, n)
	assert.Equal(t, "sent", box.only().Status)
}

func TestEmailWorker_PermanentErrorsFailImmediately(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	cases := map[string]struct {
		row models.EmailOutbox
		err error
	}{
		"unknown template": {row: models.EmailOutbox{ToEmail: "a@b.co", Template: "nope", Payload: `{}`, Status: "pending", NextAttemptAt: now}},
		"bad payload":      {row: models.EmailOutbox{ToEmail: "a@b.co", Template: "receipt", Payload: `[1,2]`, Status: "pending", NextAttemptAt: now}},
		"bad recipient":    {row: receiptRow(now), err: mailer.ErrInvalidRecipient},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			box, m := newMemOutbox(c.row), &fakeMailer{err: c.err}
			svc := services.NewEmailService(box, m, "http://x", nil)
			svc.SetClock(func() time.Time { return now })
			_, _ = svc.ProcessDue(ctx, 10)
			r := box.only()
			assert.Equal(t, "failed", r.Status)
			assert.Equal(t, 1, r.Attempts)
			assert.Empty(t, m.sent)
		})
	}
}

func TestEmailWorker_FillsDefaultLinks(t *testing.T) {
	now := time.Now()
	box := newMemOutbox(models.EmailOutbox{ToEmail: "ngo@example.org", Template: "ngo_approved", Payload: `{"name":"Helping Hands"}`, Status: "pending", NextAttemptAt: now})
	m := &fakeMailer{}
	svc := services.NewEmailService(box, m, "https://trust.example", nil)
	n, err := svc.ProcessDue(ctx, 10)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	assert.Contains(t, m.sent[0].HTML, "https://trust.example/ngo")
}

func TestBackoff(t *testing.T) {
	assert.Equal(t, time.Minute, services.Backoff(1))
	assert.Equal(t, 2*time.Minute, services.Backoff(2))
	assert.Equal(t, 8*time.Minute, services.Backoff(4))
	assert.Equal(t, time.Minute, services.Backoff(0))
}

// ---------------------------------------------------------------- the real repository

func TestOutboxRepository_ClaimLeaseAndMarks(t *testing.T) {
	db := testutil.DB(t)
	repo := repositories.NewOutboxRepository(db)
	prefix := testutil.Token()
	now := time.Now().UTC().Truncate(time.Millisecond)

	var ids []uuid.UUID
	for i := 0; i < 6; i++ {
		row := &models.EmailOutbox{ToEmail: prefix + "-" + string(rune('a'+i)) + "@trust-ngo.test", Template: "receipt",
			Payload: `{}`, Status: "pending", NextAttemptAt: now.Add(-time.Minute)}
		require.NoError(t, repo.Create(ctx, row))
		ids = append(ids, row.ID)
	}
	future := &models.EmailOutbox{ToEmail: prefix + "-future@trust-ngo.test", Template: "receipt", Payload: `{}`, Status: "pending", NextAttemptAt: now.Add(time.Hour)}
	require.NoError(t, repo.Create(ctx, future))

	mine := func(rows []models.EmailOutbox) map[uuid.UUID]bool {
		out := map[uuid.UUID]bool{}
		for _, r := range rows {
			for _, id := range ids {
				if r.ID == id {
					out[id] = true
				}
			}
			assert.NotEqual(t, future.ID, r.ID, "not due yet")
		}
		return out
	}

	// two workers claim at the same time: every row goes to exactly one of them
	var wg sync.WaitGroup
	results := make([][]models.EmailOutbox, 2)
	for w := 0; w < 2; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			rows, err := repo.ClaimDue(ctx, now, 1000)
			assert.NoError(t, err)
			results[w] = rows
		}(w)
	}
	wg.Wait()
	a, b := mine(results[0]), mine(results[1])
	assert.Equal(t, 6, len(a)+len(b), "all six claimed")
	for id := range a {
		assert.False(t, b[id], "no row is claimed twice")
	}

	// while leased, a claim returns nothing of mine
	again, err := repo.ClaimDue(ctx, now.Add(time.Minute), 1000)
	require.NoError(t, err)
	assert.Empty(t, mine(again))
	// after the lease expires the row is due again (the worker crashed)
	later, err := repo.ClaimDue(ctx, now.Add(repositories.ClaimLease+time.Second), 1000)
	require.NoError(t, err)
	assert.Len(t, mine(later), 6)

	get := func(id uuid.UUID) models.EmailOutbox {
		var r models.EmailOutbox
		require.NoError(t, db.First(&r, "id = ?", id).Error)
		return r
	}
	require.NoError(t, repo.MarkRetry(ctx, ids[0], 2, now.Add(time.Minute), "temporary"))
	r := get(ids[0])
	assert.Equal(t, "pending", r.Status)
	assert.Equal(t, 2, r.Attempts)
	require.NotNil(t, r.LastError)
	require.NoError(t, repo.MarkSent(ctx, ids[1], now))
	r = get(ids[1])
	assert.Equal(t, "sent", r.Status)
	assert.NotNil(t, r.SentAt)
	require.NoError(t, repo.MarkFailed(ctx, ids[2], 5, "gave up"))
	r = get(ids[2])
	assert.Equal(t, "failed", r.Status)
	assert.Equal(t, 5, r.Attempts)
}
