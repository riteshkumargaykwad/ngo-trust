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
