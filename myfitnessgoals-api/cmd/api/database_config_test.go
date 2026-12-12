package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDatabaseConfig_PrefersURLsAndPooledDefaults(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct-user:secret@direct-host:25060/defaultdb?sslmode=require")
	t.Setenv("DB_POOL_URL", "postgres://pool-user:secret@pool-host:25061/defaultdb?sslmode=require")

	cfg, err := loadDatabaseConfig()

	require.NoError(t, err)
	assert.Equal(t, "postgres://pool-user:secret@pool-host:25061/defaultdb?sslmode=require&timezone=UTC", cfg.QueryDSN)
	assert.Equal(t, "postgres://direct-user:secret@direct-host:25060/defaultdb?sslmode=require&timezone=UTC", cfg.NotificationDSN)
	assert.True(t, cfg.UsesPooledQuery)
	assert.Equal(t, defaultPooledDBMaxIdleConns, cfg.MaxIdleConns)
	assert.Equal(t, defaultPooledDBMaxOpenConns, cfg.MaxOpenConns)
	assert.Equal(t, defaultDBConnMaxLifetime, cfg.ConnMaxLifetime)
	assert.Equal(t, defaultDBConnMaxIdleTime, cfg.ConnMaxIdleTime)
	assert.Equal(t, defaultDBStartupMaxWait, cfg.StartupMaxWait)
	assert.Equal(t, defaultDBRetryInitialBackoff, cfg.RetryInitialBackoff)
	assert.Equal(t, defaultDBRetryMaxBackoff, cfg.RetryMaxBackoff)
}

func TestLoadDatabaseConfig_FallsBackToLegacyDirectDSN(t *testing.T) {
	t.Setenv("DB_HOST", "legacy-host")
	t.Setenv("DB_USER", "legacy-user")
	t.Setenv("DB_PASSWORD", "legacy-secret")
	t.Setenv("DB_NAME", "legacy-db")
	t.Setenv("DB_PORT", "25060")
	t.Setenv("DB_SSLMODE", "require")

	cfg, err := loadDatabaseConfig()

	require.NoError(t, err)
	assert.Equal(t, "host=legacy-host user=legacy-user password=legacy-secret dbname=legacy-db port=25060 sslmode=require TimeZone=UTC", cfg.QueryDSN)
	assert.Equal(t, cfg.QueryDSN, cfg.NotificationDSN)
	assert.False(t, cfg.UsesPooledQuery)
	assert.Equal(t, defaultDirectDBMaxIdleConns, cfg.MaxIdleConns)
	assert.Equal(t, defaultDirectDBMaxOpenConns, cfg.MaxOpenConns)
}

func TestLoadDatabaseConfig_AllowsExplicitPoolSettings(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct")
	t.Setenv("DB_MAX_IDLE_CONNS", "3")
	t.Setenv("DB_MAX_OPEN_CONNS", "7")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	t.Setenv("DB_CONN_MAX_IDLE_TIME", "2m")

	cfg, err := loadDatabaseConfig()

	require.NoError(t, err)
	assert.Equal(t, 3, cfg.MaxIdleConns)
	assert.Equal(t, 7, cfg.MaxOpenConns)
	assert.Equal(t, 45*time.Minute, cfg.ConnMaxLifetime)
	assert.Equal(t, 2*time.Minute, cfg.ConnMaxIdleTime)
}

func TestLoadDatabaseConfig_AllowsExplicitStartupRetrySettings(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct")
	t.Setenv("DB_STARTUP_MAX_WAIT", "2m")
	t.Setenv("DB_RETRY_INITIAL_BACKOFF", "750ms")
	t.Setenv("DB_RETRY_MAX_BACKOFF", "3s")

	cfg, err := loadDatabaseConfig()

	require.NoError(t, err)
	assert.Equal(t, 2*time.Minute, cfg.StartupMaxWait)
	assert.Equal(t, 750*time.Millisecond, cfg.RetryInitialBackoff)
	assert.Equal(t, 3*time.Second, cfg.RetryMaxBackoff)
}

func TestLoadDatabaseConfig_PreservesExplicitTimezone(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct-user:secret@direct-host:25060/defaultdb?sslmode=require&timezone=Europe%2FZagreb")

	cfg, err := loadDatabaseConfig()

	require.NoError(t, err)
	assert.Equal(t, "postgres://direct-user:secret@direct-host:25060/defaultdb?sslmode=require&timezone=Europe%2FZagreb", cfg.QueryDSN)
	assert.Equal(t, cfg.QueryDSN, cfg.NotificationDSN)
}

func TestLoadDatabaseConfig_RejectsInvalidPoolLimits(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct")
	t.Setenv("DB_MAX_IDLE_CONNS", "9")
	t.Setenv("DB_MAX_OPEN_CONNS", "4")

	_, err := loadDatabaseConfig()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "DB_MAX_IDLE_CONNS must be <= DB_MAX_OPEN_CONNS")
}

func TestLoadDatabaseConfig_RejectsInvalidStartupRetrySettings(t *testing.T) {
	t.Setenv("DB_DIRECT_URL", "postgres://direct")
	t.Setenv("DB_RETRY_INITIAL_BACKOFF", "10s")
	t.Setenv("DB_RETRY_MAX_BACKOFF", "5s")

	_, err := loadDatabaseConfig()

	require.Error(t, err)
	assert.Contains(t, err.Error(), "DB_RETRY_INITIAL_BACKOFF must be <= DB_RETRY_MAX_BACKOFF")
}
