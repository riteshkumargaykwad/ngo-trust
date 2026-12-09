package config

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const validSecret = "0123456789abcdef0123456789abcdef"

func clearEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"APP_ENV", "PORT", "DATABASE_URL", "AUTO_MIGRATE", "CORS_ALLOWED_ORIGINS", "APP_VERSION",
		"FRONTEND_URL", "READ_TIMEOUT", "WRITE_TIMEOUT", "SHUTDOWN_TIMEOUT", "DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS",
		"JWT_SECRET", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL", "BCRYPT_COST", "AUTH_RATE_LIMIT_PER_MIN", "TRUSTED_PROXIES",
		"STORAGE_DRIVER", "UPLOAD_DIR", "MAX_UPLOAD_BYTES", "CLOUDINARY_CLOUD_NAME", "CLOUDINARY_API_KEY", "CLOUDINARY_API_SECRET",
		"SEED_ADMIN_EMAIL", "SEED_ADMIN_PASSWORD", "SEED_ADMIN_NAME"} {
		t.Setenv(k, "")
	}
}

func baseEnv(t *testing.T) {
	t.Helper()
	clearEnv(t)
	t.Setenv("DATABASE_URL", "postgres://u@localhost/db")
	t.Setenv("JWT_SECRET", validSecret)
}

func TestLoad_Defaults(t *testing.T) {
	baseEnv(t)
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "development", cfg.Env)
	assert.Equal(t, "8080", cfg.Port)
	assert.False(t, cfg.AutoMigrate)
	assert.Equal(t, []string{"http://localhost:5173"}, cfg.AllowedOrigins)
	assert.Equal(t, 15*time.Second, cfg.ReadTimeout)
	assert.Equal(t, 25, cfg.DBMaxOpenConns)
	// security defaults from the requirements
	assert.Equal(t, 15*time.Minute, cfg.AccessTokenTTL, "FR-1.2")
	assert.Equal(t, 7*24*time.Hour, cfg.RefreshTokenTTL, "FR-1.3")
	assert.Equal(t, 12, cfg.BcryptCost, "FR-1.4")
	assert.Equal(t, 10, cfg.AuthRateLimitPerMin, "NFR-S3")
	assert.Equal(t, int64(10*1024*1024), cfg.MaxUploadBytes, "NFR-S4")
	assert.Equal(t, "local", cfg.StorageDriver)
}

func TestLoad_ReadsEnvironment(t *testing.T) {
	baseEnv(t)
	t.Setenv("PORT", "9090")
	t.Setenv("AUTO_MIGRATE", "true")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://a.test, http://b.test ,")
	t.Setenv("READ_TIMEOUT", "3s")
	t.Setenv("ACCESS_TOKEN_TTL", "5m")
	t.Setenv("FRONTEND_URL", "https://app.example.org/")
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "9090", cfg.Port)
	assert.True(t, cfg.AutoMigrate)
	assert.Equal(t, []string{"http://a.test", "http://b.test"}, cfg.AllowedOrigins)
	assert.Equal(t, 3*time.Second, cfg.ReadTimeout)
	assert.Equal(t, 5*time.Minute, cfg.AccessTokenTTL)
	assert.Equal(t, "https://app.example.org", cfg.FrontendURL, "trailing slash removed")
}

func TestLoad_RequiresDatabaseURLAndJWTSecret(t *testing.T) {
	clearEnv(t)
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "DATABASE_URL is required")
	assert.Contains(t, err.Error(), "JWT_SECRET")
}

func TestValidate_JWTSecretMustBeLongEnough(t *testing.T) {
	baseEnv(t)
	t.Setenv("JWT_SECRET", "too-short")
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "at least 32 characters")
}

func TestValidate_ReportsAllProblems(t *testing.T) {
	cfg := &Config{Env: "staging", Port: "abc", BcryptCost: 2, StorageDriver: "ftp"}
	err := cfg.Validate()
	require.Error(t, err)
	for _, want := range []string{"APP_ENV", "PORT", "DATABASE_URL", "JWT_SECRET", "BCRYPT_COST", "STORAGE_DRIVER"} {
		assert.Contains(t, err.Error(), want)
	}
}

func TestValidate_ProductionRules(t *testing.T) {
	cfg := &Config{Env: "production", Port: "8080", DatabaseURL: "x", JWTSecret: validSecret, BcryptCost: 10,
		StorageDriver: "local", AllowedOrigins: []string{"*"}}
	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CORS_ALLOWED_ORIGINS")
	assert.Contains(t, err.Error(), "BCRYPT_COST must be at least 12")
	assert.True(t, cfg.IsProduction())
}

func TestValidate_CloudinaryNeedsCredentials(t *testing.T) {
	baseEnv(t)
	t.Setenv("STORAGE_DRIVER", "cloudinary")
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "CLOUDINARY_CLOUD_NAME")

	t.Setenv("CLOUDINARY_CLOUD_NAME", "c")
	t.Setenv("CLOUDINARY_API_KEY", "k")
	t.Setenv("CLOUDINARY_API_SECRET", "s")
	_, err = Load()
	assert.NoError(t, err)
}

func TestValidate_SeedAdminNeedsBothValues(t *testing.T) {
	baseEnv(t)
	t.Setenv("SEED_ADMIN_EMAIL", "admin@example.org")
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD")

	t.Setenv("SEED_ADMIN_PASSWORD", "Str0ngPassw0rd")
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "Platform Admin", cfg.SeedAdminName)
}

func TestInvalidNumbersFallBackToDefaults(t *testing.T) {
	baseEnv(t)
	t.Setenv("DB_MAX_OPEN_CONNS", "-4")
	t.Setenv("READ_TIMEOUT", "soon")
	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 25, cfg.DBMaxOpenConns)
	assert.Equal(t, 15*time.Second, cfg.ReadTimeout)
}

func TestNoSecretsHaveUsableDefaults(t *testing.T) {
	baseEnv(t)
	t.Setenv("JWT_SECRET", "")
	_, err := Load()
	require.Error(t, err, "the app must refuse to start without a JWT secret")
	assert.False(t, strings.Contains(err.Error(), validSecret))
}
