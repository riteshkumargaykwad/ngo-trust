// Package testutil builds the real application against a real PostgreSQL database for tests.
// Tests that use it skip themselves when DATABASE_URL is not set, so `go test ./...` still
// works on a machine without a database.
package testutil

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/trust-ngo/backend/internal/app"
	"github.com/trust-ngo/backend/internal/config"
	"github.com/trust-ngo/backend/internal/database"
	"github.com/trust-ngo/backend/internal/models"
	"github.com/trust-ngo/backend/internal/services"
	"github.com/trust-ngo/backend/migrations"
	"gorm.io/gorm"
)

// Password is a valid password for every test user.
const Password = "Passw0rd!x"

// AdminEmail is the platform admin created by Admin().
const AdminEmail = "admin-tests@trust-ngo.test"

var (
	once   sync.Once
	shared *gorm.DB
	setErr error
)

// DB returns a shared connection to the test database after applying the migrations once.
func DB(t testing.TB) *gorm.DB {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set: skipping database tests")
	}
	once.Do(func() {
		if setErr = database.RunMigrations(url, migrations.FS); setErr != nil {
			return
		}
		shared, setErr = database.Connect(&config.Config{Env: "test", DatabaseURL: url, DBMaxOpenConns: 10, DBMaxIdleConns: 2})
	})
	if setErr != nil {
		t.Fatalf("test database setup failed: %v", setErr)
	}
	return shared
}

// Config returns a test configuration: fast bcrypt, local temp storage, rate limit off.
func Config(t testing.TB) *config.Config {
	t.Helper()
	return &config.Config{
		Env: "test", Port: "0", DatabaseURL: os.Getenv("DATABASE_URL"),
		AllowedOrigins: []string{"http://localhost:5173"}, Version: "test", FrontendURL: "http://localhost:5173",
		JWTSecret: strings.Repeat("s", 40), AccessTokenTTL: 15 * time.Minute, RefreshTokenTTL: 7 * 24 * time.Hour,
		BcryptCost: 4, AuthRateLimitPerMin: 0, StorageDriver: "local", UploadDir: t.TempDir(),
		MaxUploadBytes: 10 << 20, DBMaxOpenConns: 10, DBMaxIdleConns: 2,
		PaymentProvider: "mock", MockPaymentSecret: MockSecret, SMTPPort: 1025,
	}
}

// MockSecret signs the mock payments and webhooks of the test application.
const MockSecret = "test-mock-payment-secret"

// NewApp builds the full application. mutate can adjust the config first.
func NewApp(t testing.TB, mutate ...func(*config.Config)) *app.App {
	t.Helper()
	db := DB(t)
	cfg := Config(t)
	for _, m := range mutate {
		m(cfg)
	}
	a, err := app.New(cfg, db, discardLogger())
	if err != nil {
		t.Fatalf("build app: %v", err)
	}
	return a
}

// UniqueEmail returns an email nobody has used before.
func UniqueEmail(prefix string) string {
	return fmt.Sprintf("%s-%s@trust-ngo.test", prefix, strings.ReplaceAll(uuid.NewString(), "-", "")[:12])
}

// Token returns a short unique string for titles and names, so list tests can filter on it.
func Token() string { return strings.ReplaceAll(uuid.NewString(), "-", "")[:10] }

// Register creates a user of the given role and returns the session.
func Register(t testing.TB, a *app.App, role string) *services.AuthResult {
	t.Helper()
	res, err := a.Auth.Register(context.Background(), services.RegisterInput{
		Name: "Test " + role, Email: UniqueEmail(role), Password: Password, Role: role})
	if err != nil {
		t.Fatalf("register %s: %v", role, err)
	}
	return res
}

// Admin makes sure the shared platform admin exists and returns a fresh session for it.
func Admin(t testing.TB, a *app.App) *services.AuthResult {
	t.Helper()
	ctx := context.Background()
	if _, err := a.Auth.EnsureAdmin(ctx, "Test Admin", AdminEmail, Password); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	res, err := a.Auth.Login(ctx, AdminEmail, Password)
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	return res
}

// ActorOf converts a session into the Actor services expect.
func ActorOf(r *services.AuthResult) models.Actor {
	return models.Actor{ID: r.User.ID, Role: r.User.Role}
}

// NGOInput returns a valid NGO registration.
func NGOInput() services.NGOInput {
	return services.NGOInput{Name: "Helping Hands " + Token(), RegistrationNo: "REG-" + Token(), City: "Pune", State: "Maharashtra",
		Description: "We run eye camps."}
}

// VerifiedNGO registers an NGO for owner and has the platform admin approve it.
func VerifiedNGO(t testing.TB, a *app.App, owner *services.AuthResult) *models.NGO {
	t.Helper()
	ctx := context.Background()
	n, err := a.NGOs.Create(ctx, ActorOf(owner), NGOInput())
	if err != nil {
		t.Fatalf("create ngo: %v", err)
	}
	n, err = a.NGOs.Approve(ctx, ActorOf(Admin(t, a)), n.ID)
	if err != nil {
		t.Fatalf("approve ngo: %v", err)
	}
	return n
}

// Category creates a category with a unique name and returns it.
func Category(t testing.TB, a *app.App) *models.Category {
	t.Helper()
	c, err := a.Category.Create(context.Background(), ActorOf(Admin(t, a)), "Cat "+Token())
	if err != nil {
		t.Fatalf("create category: %v", err)
	}
	return c
}

// CampaignInput returns a valid campaign payload ending in 30 days.
func CampaignInput(categoryID uuid.UUID, title string) services.CampaignInput {
	return services.CampaignInput{
		Title: title, Description: "Free eye screening for 500 people.", CategoryID: categoryID.String(),
		Target: "100000.00", MinDonation: "100.00", EndDate: time.Now().UTC().AddDate(0, 0, 30).Format("2006-01-02"),
		Tiers: []services.TierInput{{Label: "Screening", Amount: "500.00", ImpactText: "Screens one person"}, {Label: "Surgery", Amount: "5000"}},
	}
}

// PublishedCampaign creates and publishes a campaign for a verified NGO owner.
func PublishedCampaign(t testing.TB, a *app.App, owner *services.AuthResult, categoryID uuid.UUID, title string) *models.Campaign {
	t.Helper()
	ctx := context.Background()
	c, err := a.Campaign.Create(ctx, ActorOf(owner), CampaignInput(categoryID, title))
	if err != nil {
		t.Fatalf("create campaign: %v", err)
	}
	c, err = a.Campaign.Publish(ctx, ActorOf(owner), c.ID)
	if err != nil {
		t.Fatalf("publish campaign: %v", err)
	}
	return c
}

// SetRaised sets the raised amount directly (donations arrive in Phase 4).
func SetRaised(t testing.TB, id uuid.UUID, amount string) {
	t.Helper()
	d, _ := decimal.NewFromString(amount)
	if err := DB(t).Model(&models.Campaign{}).Where("id = ?", id).Update("raised_amount", d).Error; err != nil {
		t.Fatalf("set raised: %v", err)
	}
}

// Donor registers a donor account.
func Donor(t testing.TB, a *app.App) *services.AuthResult { return Register(t, a, models.RoleDonor) }

// Milestones inserts milestones with the given budgets straight into the database (the
// milestone API arrives in Phase 5) and returns them in order.
func Milestones(t testing.TB, campaignID uuid.UUID, budgets ...string) []models.Milestone {
	t.Helper()
	out := make([]models.Milestone, len(budgets))
	for i, b := range budgets {
		m := models.Milestone{CampaignID: campaignID, Seq: i + 1, Title: fmt.Sprintf("Stage %d", i+1),
			Budget: decimal.RequireFromString(b), Status: models.MilestonePlanned}
		if err := DB(t).Create(&m).Error; err != nil {
			t.Fatalf("create milestone: %v", err)
		}
		out[i] = m
	}
	return out
}

// Pay completes a donation the way the browser does: mock checkout, then verify.
func Pay(t testing.TB, a *app.App, donor *services.AuthResult, donationID uuid.UUID) *services.DonationResult {
	t.Helper()
	ctx := context.Background()
	pay, err := a.Donations.MockPay(ctx, ActorOf(donor), donationID, "success")
	if err != nil {
		t.Fatalf("mock pay: %v", err)
	}
	cur, err := a.Donations.Get(ctx, ActorOf(donor), donationID)
	if err != nil {
		t.Fatalf("get donation: %v", err)
	}
	res, err := a.Donations.Verify(ctx, ActorOf(donor), services.VerifyInput{DonationID: donationID.String(),
		OrderID: cur.Checkout.OrderID, PaymentID: pay.PaymentID, Signature: pay.Signature})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	return res
}

// PDF returns the smallest content that is detected as a PDF.
func PDF() []byte {
	return []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
}

// PNG returns a valid 1x1 PNG image.
func PNG() []byte {
	return []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 0, 0, 0, 0x0D, 'I', 'H', 'D', 'R', 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 0x1F, 0x15, 0xC4, 0x89,
		0, 0, 0, 0x0D, 'I', 'D', 'A', 'T', 0x78, 0x9C, 0x63, 0xF8, 0xFF, 0xFF, 0x3F, 0, 5, 0xFE, 2, 0xFE, 0xDC, 0xCC, 0x59, 0xE7, 0, 0, 0, 0, 'I', 'E', 'N', 'D', 0xAE, 0x42, 0x60, 0x82}
}

// EXE returns bytes that look like a Windows executable (starts with "MZ").
func EXE() []byte { return append([]byte("MZ\x90\x00\x03\x00\x00\x00"), make([]byte, 256)...) }
