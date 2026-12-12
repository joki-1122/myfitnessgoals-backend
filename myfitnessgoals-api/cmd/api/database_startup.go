package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myfitnessgoals-api/internal/infrastructure/logging"
)

type openDatabaseFunc func(dsn string, config *gorm.Config) (*gorm.DB, error)

func openDatabaseWithRetry(
	ctx context.Context,
	dbConfig *databaseConfig,
	gormConfig *gorm.Config,
	logger logging.UnifiedLogger,
) (gormDB *gorm.DB, sqlDB *sql.DB, err error) {
	return openDatabaseWithRetryFunc(ctx, dbConfig, gormConfig, logger, func(dsn string, config *gorm.Config) (*gorm.DB, error) {
		return gorm.Open(postgres.Open(dsn), config)
	})
}

func openDatabaseWithRetryFunc(
	ctx context.Context,
	dbConfig *databaseConfig,
	gormConfig *gorm.Config,
	logger logging.UnifiedLogger,
	openFn openDatabaseFunc,
) (gormDB *gorm.DB, sqlDB *sql.DB, err error) {
	startCtx, cancel := context.WithTimeout(ctx, dbConfig.StartupMaxWait)
	defer cancel()

	backoff := dbConfig.RetryInitialBackoff
	attempts := 0
	var lastErr error

	for {
		attempts++

		gormDB, sqlDB, err := openAndPingDatabase(startCtx, dbConfig.QueryDSN, gormConfig, openFn)
		if err == nil {
			if attempts > 1 {
				logger.InfoContext(ctx, "Database became available after startup retries",
					zap.Int("attempts", attempts),
					zap.Duration("startup_max_wait", dbConfig.StartupMaxWait),
				)
			}
			return gormDB, sqlDB, nil
		}

		lastErr = err
		if startCtx.Err() != nil {
			break
		}

		waitDuration := minDuration(backoff, time.Until(contextDeadline(startCtx)))
		logger.WarnContext(ctx, "Database unavailable during startup, retrying",
			zap.Int("attempt", attempts),
			zap.Duration("retry_in", waitDuration),
			zap.Duration("startup_max_wait", dbConfig.StartupMaxWait),
			zap.Error(err),
		)

		timer := time.NewTimer(waitDuration)
		select {
		case <-timer.C:
		case <-startCtx.Done():
			timer.Stop()
		}

		if startCtx.Err() != nil {
			break
		}

		backoff = minDuration(backoff*2, dbConfig.RetryMaxBackoff)
	}

	if lastErr == nil {
		lastErr = startCtx.Err()
	}

	return nil, nil, fmt.Errorf("database did not become available within %s after %d attempt(s): %w", dbConfig.StartupMaxWait, attempts, lastErr)
}

func openAndPingDatabase(
	ctx context.Context,
	dsn string,
	gormConfig *gorm.Config,
	openFn openDatabaseFunc,
) (gormDB *gorm.DB, sqlDB *sql.DB, err error) {
	gormDB, err = openFn(dsn, gormConfig)
	if err != nil {
		return nil, nil, err
	}

	sqlDB, err = gormDB.DB()
	if err != nil {
		return nil, nil, err
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, nil, err
	}

	return gormDB, sqlDB, nil
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func contextDeadline(ctx context.Context) time.Time {
	deadline, ok := ctx.Deadline()
	if !ok {
		return time.Now()
	}
	return deadline
}
