# Database Migrations

## Creating Migrations

Always use the `migrate create` command to ensure unique timestamps:

```bash
migrate create -ext sql -dir internal/infrastructure/db/migrations -seq <migration_name>
```

This creates both `.up.sql` and `.down.sql` files.

## SSH Tunnel Setup

For dev server operations, establish SSH tunnel first:

```bash
ssh -L 5433:localhost:5432 root@91.107.215.135
```

Keep this terminal session open during migration operations.

## Common Commands

### Apply Migrations

```bash
# Apply all pending
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    up

# Apply single migration
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    up 1
```

### Rollback

```bash
# Rollback last migration
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    down 1
```

### Check Status

```bash
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    version
```

## Migration Rules

- Always create both `.up.sql` and `.down.sql`
- Use transactions where possible
- Test migrations on dev before production
- **Never modify applied migrations** - create new ones instead
- Always backup database before applying migrations
- **Every synced table needs a sync-covering index** — see [Sync Indexes](#sync-indexes) below

## Sync Indexes

Any table queried via the `UpdatedSince + IsDeleted` pattern in `internal/infrastructure/db/query_utils.go` MUST have an index that supports its sync query. The mobile app paginates these tables with:

```sql
WHERE updated_at > ? AND deleted_at [IS NULL | IS NOT NULL] AND <ownership filter>
ORDER BY updated_at ASC LIMIT chunk
```

### Index design

- **Lead with the ownership column(s)**, then `updated_at`. Example: `(user_id, updated_at)`.
- **Partial on `deleted_at IS NULL`** — the default sync path excludes deleted rows. Soft-deleted sync paths may sequential-scan; that's acceptable.
- **One index per ownership column used in OR filters.** Example: `chats` is filtered by `trainer_id = ? OR client_id = ?` — needs two indexes, one per column.
- **Use `CREATE INDEX IF NOT EXISTS`** so the migration is idempotent.

### Canonical example

`training_contracts` from `000001_initial.up.sql:114-115`:

```sql
CREATE INDEX idx_client_updated_deleted  ON public.training_contracts (client_id,  updated_at, deleted_at);
CREATE INDEX idx_trainer_updated_deleted ON public.training_contracts (trainer_id, updated_at, deleted_at);
```

### Adding a new synced table — checklist

1. Repository calls `UpdatedSince(updatedAt, "<table>")` and `IsDeleted(isDeleted, "<table>")` in `internal/infrastructure/db/`.
2. The repository's `ORDER BY` is `updated_at ASC`.
3. The migration that creates the table includes a `CREATE INDEX ... (ownership, updated_at) WHERE deleted_at IS NULL` — one per ownership column in the sync `WHERE`.
4. If the table has no ownership filter (global table), the index is `(updated_at) WHERE deleted_at IS NULL`.

### Currently synced tables and their indexes

| Table | Ownership filter | Index migration |
|-------|------------------|-----------------|
| `trainers` | (none, global) | `000001_initial.up.sql:34` — `idx_updated_deleted` |
| `training_contracts` | `client_id`, `trainer_id` | `000001_initial.up.sql:114-115` |
| `exercise_templates` | `created_by` (nullable) | `20260519000000_add_sync_indexes.up.sql` |
| `workouts` | `user_id` | `20260519000000_add_sync_indexes.up.sql` |
| `exercises` | `workout_id`, `routine_id` | `20260519000000_add_sync_indexes.up.sql` |
| `sets` | `exercise_id` | `20260519000000_add_sync_indexes.up.sql` |
| `routines` | `user_id`, `created_by` | `20260519000000_add_sync_indexes.up.sql` |
| `clients` | (JOIN-based) | `20260519000000_add_sync_indexes.up.sql` |
| `trainer_profiles` | (none, global) | `20260519000000_add_sync_indexes.up.sql` |
| `chats` | `trainer_id`, `client_id` | `20260519000000_add_sync_indexes.up.sql` |
| `messages` | `chat_id` | `20260519000000_add_sync_indexes.up.sql` |
| `program_assignments` | `client_id`, `trainer_id` (keyset `(owner, updated_at, id)`) | `20261211000002_create_program_assignments.up.sql` |
| `scheduled_sessions` | `client_id`, `trainer_id` (keyset `(owner, updated_at, id)`) | `20261211000003_create_scheduled_sessions.up.sql` |
| `personal_records` | `user_id` (keyset `(owner, updated_at, id)`) | `20261211000005_create_personal_records.up.sql` |

When you add a new synced table to this codebase, add a row to this table in the same PR.

## Full Reference

See [docs/dbmigration-cheatsheet.md](../../docs/dbmigration-cheatsheet.md) for complete workflow documentation including troubleshooting and automation scripts.
