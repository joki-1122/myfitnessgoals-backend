# Define the database URL and migration path directly
DB_MIGRATE_URL = postgres://_:_@localhost:5432/myfitnessgoals?sslmode=disable
MIGRATION_PATH = internal/infrastructure/db/migrations

.PHONY: migrate

migrate:
	@echo "Running up migration..."
	migrate -path $(MIGRATION_PATH) -database $(DB_MIGRATE_URL) up 1