package config

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLoad_defaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")

	c, err := Load()
	require.NoError(t, err)
	require.Equal(t, "development", c.AppEnv)
	require.Equal(t, ":8080", c.HTTPAddr)
	require.Equal(t, 24*time.Hour, c.JWTExpiration)
	require.Equal(t, 30*time.Second, c.RequestTimeout)
	require.Contains(t, c.CORSAllowedOrigins, "http://localhost:3000")
	require.Equal(t, 100.0, c.RateLimitRPS)
	require.Equal(t, 200, c.RateLimitBurst)
}

func TestLoad_requiredDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_requiredJWTSecret(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_jwtSecretTooShort(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "short")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_invalidJWTExpiration(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("JWT_EXPIRATION_HOURS", "0")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_invalidTimeout(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("REQUEST_TIMEOUT_SECONDS", "0")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_invalidRateLimitRPS(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("RATE_LIMIT_RPS", "nope")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_rateLimitRPSNonPositive(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("RATE_LIMIT_RPS", "0")

	_, err := Load()
	require.Error(t, err)
}

func TestLoad_invalidBurst(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("JWT_SECRET", "01234567890123456789012345678901")
	t.Setenv("RATE_LIMIT_BURST", "0")

	_, err := Load()
	require.Error(t, err)
}

func TestParseList_emptyUsesDefault(t *testing.T) {
	require.Equal(t, []string{"http://localhost:3000"}, parseList("   ,  "))
}

func TestGetEnv(t *testing.T) {
	t.Setenv("X_TEST_CONFIG", "from-env")
	require.Equal(t, "from-env", getEnv("X_TEST_CONFIG", "def"))
	require.NoError(t, os.Unsetenv("X_TEST_CONFIG"))
	require.Equal(t, "def", getEnv("X_TEST_CONFIG", "def"))
}
