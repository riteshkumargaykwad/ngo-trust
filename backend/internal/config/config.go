package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the API needs. Values come from environment variables
// (see backend/.env.example). Nothing secret has a usable default.
type Config struct {
	Env             string // development | test | production
	Port            string
	DatabaseURL     string
	AutoMigrate     bool
	AllowedOrigins  []string
	Version         string
	FrontendURL     string // used in emailed links (password reset)
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	DBMaxOpenConns  int
	DBMaxIdleConns  int

	// Security (Phase 3)
	JWTSecret           string
	AccessTokenTTL      time.Duration // 15 minutes (FR-1.2)
	RefreshTokenTTL     time.Duration // 7 days (FR-1.3)
	BcryptCost          int           // 12 (FR-1.4)
	AuthRateLimitPerMin int           // per IP on /auth/* (NFR-S3)
	TrustedProxies      []string

	// Files (Phase 3)
	StorageDriver    string // local | cloudinary
	UploadDir        string
	MaxUploadBytes   int64
	CloudinaryName   string
	CloudinaryKey    string
	CloudinarySecret string

	// Optional: create this platform admin at startup if it does not exist.
	SeedAdminEmail    string
	SeedAdminPassword string
	SeedAdminName     string

	// Payments (Phase 4). PAYMENT_PROVIDER=mock needs no account; razorpay uses test-mode keys.
	PaymentProvider    string // mock | razorpay
	RazorpayKeyID      string
	RazorpayKeySecret  string
	RazorpayWebhookKey string
	MockPaymentSecret  string // signs mock payments; random per process when empty
	AllowMockPayments  bool   // lets production run the mock provider (demos only)

	// Email delivery (Phase 4). An empty SMTPHost disables the outbox worker (rows stay queued).
	SMTPHost      string
	SMTPPort      int
	SMTPUser      string
	SMTPPass      string
	SMTPFrom      string
	EmailInterval time.Duration // how often the outbox worker polls

	// Recurring gifts (Phase 4).
	RecurringInterval time.Duration // how often due subscriptions are processed
}

// Load reads configuration from the environment, applies defaults and validates it.
func Load() (*Config, error) {
	cfg := &Config{
		Env:             getEnv("APP_ENV", "development"),
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AutoMigrate:     getBool("AUTO_MIGRATE", false),
		AllowedOrigins:  splitList(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:5173")),
		Version:         getEnv("APP_VERSION", "dev"),
		FrontendURL:     strings.TrimRight(getEnv("FRONTEND_URL", "http://localhost:5173"), "/"),
		ReadTimeout:     getDuration("READ_TIMEOUT", 15*time.Second),
		WriteTimeout:    getDuration("WRITE_TIMEOUT", 30*time.Second),
		ShutdownTimeout: getDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		DBMaxOpenConns:  getInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:  getInt("DB_MAX_IDLE_CONNS", 5),

		JWTSecret:           os.Getenv("JWT_SECRET"),
		AccessTokenTTL:      getDuration("ACCESS_TOKEN_TTL", 15*time.Minute),
		RefreshTokenTTL:     getDuration("REFRESH_TOKEN_TTL", 7*24*time.Hour),
		BcryptCost:          getInt("BCRYPT_COST", 12),
		AuthRateLimitPerMin: getInt("AUTH_RATE_LIMIT_PER_MIN", 10),
		TrustedProxies:      splitList(os.Getenv("TRUSTED_PROXIES")),

		StorageDriver:    getEnv("STORAGE_DRIVER", "local"),
		UploadDir:        getEnv("UPLOAD_DIR", "uploads"),
		MaxUploadBytes:   int64(getInt("MAX_UPLOAD_BYTES", 10*1024*1024)),
		CloudinaryName:   os.Getenv("CLOUDINARY_CLOUD_NAME"),
		CloudinaryKey:    os.Getenv("CLOUDINARY_API_KEY"),
		CloudinarySecret: os.Getenv("CLOUDINARY_API_SECRET"),

		SeedAdminEmail:    strings.TrimSpace(os.Getenv("SEED_ADMIN_EMAIL")),
		SeedAdminPassword: os.Getenv("SEED_ADMIN_PASSWORD"),
		SeedAdminName:     getEnv("SEED_ADMIN_NAME", "Platform Admin"),

		PaymentProvider:    strings.ToLower(getEnv("PAYMENT_PROVIDER", "mock")),
		RazorpayKeyID:      os.Getenv("RAZORPAY_KEY_ID"),
		RazorpayKeySecret:  os.Getenv("RAZORPAY_KEY_SECRET"),
		RazorpayWebhookKey: os.Getenv("RAZORPAY_WEBHOOK_SECRET"),
		MockPaymentSecret:  os.Getenv("MOCK_PAYMENT_SECRET"),
		AllowMockPayments:  getBool("ALLOW_MOCK_PAYMENTS", false),

		SMTPHost:      strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:      getInt("SMTP_PORT", 587),
		SMTPUser:      os.Getenv("SMTP_USER"),
		SMTPPass:      os.Getenv("SMTP_PASS"),
		SMTPFrom:      getEnv("SMTP_FROM", "Trust-NGO <no-reply@trust-ngo.local>"),
		EmailInterval: getDuration("EMAIL_WORKER_INTERVAL", 10*time.Second),

		RecurringInterval: getDuration("RECURRING_JOB_INTERVAL", time.Hour),
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate returns an error describing every invalid setting.
func (c *Config) Validate() error {
	var problems []string
	switch c.Env {
	case "development", "test", "production":
	default:
		problems = append(problems, fmt.Sprintf("APP_ENV must be development, test or production (got %q)", c.Env))
	}
	if c.DatabaseURL == "" {
		problems = append(problems, "DATABASE_URL is required")
	}
	if p, err := strconv.Atoi(c.Port); err != nil || p < 1 || p > 65535 {
		problems = append(problems, fmt.Sprintf("PORT must be a number between 1 and 65535 (got %q)", c.Port))
	}
	if len(c.JWTSecret) < 32 {
		problems = append(problems, "JWT_SECRET is required and must be at least 32 characters")
	}
	if c.BcryptCost < 4 || c.BcryptCost > 15 {
		problems = append(problems, "BCRYPT_COST must be between 4 and 15")
	}
	switch c.StorageDriver {
	case "local":
	case "cloudinary":
		if c.CloudinaryName == "" || c.CloudinaryKey == "" || c.CloudinarySecret == "" {
			problems = append(problems, "CLOUDINARY_CLOUD_NAME, CLOUDINARY_API_KEY and CLOUDINARY_API_SECRET are required when STORAGE_DRIVER=cloudinary")
		}
	default:
		problems = append(problems, fmt.Sprintf("STORAGE_DRIVER must be local or cloudinary (got %q)", c.StorageDriver))
	}
	if (c.SeedAdminEmail == "") != (c.SeedAdminPassword == "") {
		problems = append(problems, "SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD must be set together")
	}
	switch c.PaymentProvider {
	case "mock":
		if c.Env == "production" && !c.AllowMockPayments {
			problems = append(problems, "PAYMENT_PROVIDER=mock is not allowed in production (set ALLOW_MOCK_PAYMENTS=true for a demo)")
		}
	case "razorpay":
		if c.RazorpayKeyID == "" || c.RazorpayKeySecret == "" || c.RazorpayWebhookKey == "" {
			problems = append(problems, "RAZORPAY_KEY_ID, RAZORPAY_KEY_SECRET and RAZORPAY_WEBHOOK_SECRET are required when PAYMENT_PROVIDER=razorpay")
		}
	default:
		problems = append(problems, fmt.Sprintf("PAYMENT_PROVIDER must be mock or razorpay (got %q)", c.PaymentProvider))
	}
	if c.SMTPPort < 1 || c.SMTPPort > 65535 {
		problems = append(problems, "SMTP_PORT must be between 1 and 65535")
	}
	if c.Env == "production" {
		for _, o := range c.AllowedOrigins {
			if o == "*" {
				problems = append(problems, "CORS_ALLOWED_ORIGINS must not be * in production")
			}
		}
		if c.BcryptCost < 12 {
			problems = append(problems, "BCRYPT_COST must be at least 12 in production")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("invalid configuration: %s", strings.Join(problems, "; "))
	}
	return nil
}

// IsProduction reports whether the app runs in production mode.
func (c *Config) IsProduction() bool { return c.Env == "production" }

func getEnv(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getBool(key string, def bool) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return b
}

func getInt(key string, def int) int {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func getDuration(key string, def time.Duration) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	d, err := time.ParseDuration(strings.TrimSpace(v))
	if err != nil || d <= 0 {
		return def
	}
	return d
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
