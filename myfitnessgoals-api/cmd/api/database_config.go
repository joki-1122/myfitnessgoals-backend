package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultDirectDBMaxIdleConns  = 2
	defaultDirectDBMaxOpenConns  = 4
	defaultPooledDBMaxIdleConns  = 5
	defaultPooledDBMaxOpenConns  = 20
	defaultDBConnMaxLifetime     = 30 * time.Minute
	defaultDBConnMaxIdleTime     = 5 * time.Minute
	defaultDBStartupMaxWait      = 90 * time.Second
	defaultDBRetryInitialBackoff = 500 * time.Millisecond
	defaultDBRetryMaxBackoff     = 5 * time.Second
)

type databaseConfig struct {
	QueryDSN            string
	NotificationDSN     string
	UsesPooledQuery     bool
	MaxIdleConns        int
	MaxOpenConns        int
	ConnMaxLifetime     time.Duration
	ConnMaxIdleTime     time.Duration
	StartupMaxWait      time.Duration
	RetryInitialBackoff time.Duration
	RetryMaxBackoff     time.Duration
}

func loadDatabaseConfig() (*databaseConfig, error) {
	directDSN := firstNonEmptyEnv("DB_DIRECT_URL", "DATABASE_URL")
	if directDSN == "" {
		directDSN = buildLegacyDatabaseDSN()
	}
	directDSN = ensureDatabaseTimezoneUTC(directDSN)
	if strings.TrimSpace(directDSN) == "" {
		return nil, fmt.Errorf("database configuration is missing: set DB_DIRECT_URL or DATABASE_URL, or provide legacy DB_* variables")
	}

	queryDSN := firstNonEmptyEnv("DB_POOL_URL", "DATABASE_POOL_URL")
	usesPooledQuery := strings.TrimSpace(queryDSN) != ""
	if queryDSN == "" {
		queryDSN = directDSN
	} else {
		queryDSN = ensureDatabaseTimezoneUTC(queryDSN)
	}

	defaultMaxIdle := defaultDirectDBMaxIdleConns
	defaultMaxOpen := defaultDirectDBMaxOpenConns
	if usesPooledQuery {
		defaultMaxIdle = defaultPooledDBMaxIdleConns
		defaultMaxOpen = defaultPooledDBMaxOpenConns
	}

	maxIdleConns, err := getEnvInt("DB_MAX_IDLE_CONNS", defaultMaxIdle)
	if err != nil {
		return nil, err
	}
	maxOpenConns, err := getEnvInt("DB_MAX_OPEN_CONNS", defaultMaxOpen)
	if err != nil {
		return nil, err
	}
	if maxIdleConns < 0 {
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS must be >= 0")
	}
	if maxOpenConns <= 0 {
		return nil, fmt.Errorf("DB_MAX_OPEN_CONNS must be > 0")
	}
	if maxIdleConns > maxOpenConns {
		return nil, fmt.Errorf("DB_MAX_IDLE_CONNS must be <= DB_MAX_OPEN_CONNS")
	}

	connMaxLifetime, err := getEnvDuration("DB_CONN_MAX_LIFETIME", defaultDBConnMaxLifetime)
	if err != nil {
		return nil, err
	}
	connMaxIdleTime, err := getEnvDuration("DB_CONN_MAX_IDLE_TIME", defaultDBConnMaxIdleTime)
	if err != nil {
		return nil, err
	}
	startupMaxWait, err := getEnvDuration("DB_STARTUP_MAX_WAIT", defaultDBStartupMaxWait)
	if err != nil {
		return nil, err
	}
	retryInitialBackoff, err := getEnvDuration("DB_RETRY_INITIAL_BACKOFF", defaultDBRetryInitialBackoff)
	if err != nil {
		return nil, err
	}
	retryMaxBackoff, err := getEnvDuration("DB_RETRY_MAX_BACKOFF", defaultDBRetryMaxBackoff)
	if err != nil {
		return nil, err
	}
	if startupMaxWait <= 0 {
		return nil, fmt.Errorf("DB_STARTUP_MAX_WAIT must be > 0")
	}
	if retryInitialBackoff <= 0 {
		return nil, fmt.Errorf("DB_RETRY_INITIAL_BACKOFF must be > 0")
	}
	if retryMaxBackoff <= 0 {
		return nil, fmt.Errorf("DB_RETRY_MAX_BACKOFF must be > 0")
	}
	if retryInitialBackoff > retryMaxBackoff {
		return nil, fmt.Errorf("DB_RETRY_INITIAL_BACKOFF must be <= DB_RETRY_MAX_BACKOFF")
	}

	return &databaseConfig{
		QueryDSN:            queryDSN,
		NotificationDSN:     directDSN,
		UsesPooledQuery:     usesPooledQuery,
		MaxIdleConns:        maxIdleConns,
		MaxOpenConns:        maxOpenConns,
		ConnMaxLifetime:     connMaxLifetime,
		ConnMaxIdleTime:     connMaxIdleTime,
		StartupMaxWait:      startupMaxWait,
		RetryInitialBackoff: retryInitialBackoff,
		RetryMaxBackoff:     retryMaxBackoff,
	}, nil
}

func buildLegacyDatabaseDSN() string {
	host := strings.TrimSpace(os.Getenv("DB_HOST"))
	user := strings.TrimSpace(os.Getenv("DB_USER"))
	password := os.Getenv("DB_PASSWORD")
	name := strings.TrimSpace(os.Getenv("DB_NAME"))
	port := strings.TrimSpace(os.Getenv("DB_PORT"))
	sslMode := strings.TrimSpace(os.Getenv("DB_SSLMODE"))

	if host == "" || user == "" || name == "" || port == "" || sslMode == "" {
		return ""
	}

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=UTC",
		host,
		user,
		password,
		name,
		port,
		sslMode,
	)
}

func ensureDatabaseTimezoneUTC(dsn string) string {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return ""
	}

	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://") {
		return ensureURLDatabaseTimezoneUTC(trimmed)
	}

	if hasTimezoneSetting(trimmed) {
		return trimmed
	}

	return trimmed + " TimeZone=UTC"
}

func ensureURLDatabaseTimezoneUTC(dsn string) string {
	parsed, err := url.Parse(dsn)
	if err != nil {
		return dsn
	}

	query := parsed.Query()
	if query.Has("timezone") || query.Has("TimeZone") || query.Has("time_zone") {
		return dsn
	}

	query.Set("timezone", "UTC")
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

func hasTimezoneSetting(dsn string) bool {
	lower := strings.ToLower(dsn)
	return strings.Contains(lower, "timezone=") || strings.Contains(lower, "time_zone=")
}

func firstNonEmptyEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return value
		}
	}
	return ""
}

func getEnvInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return value, nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return value, nil
}
