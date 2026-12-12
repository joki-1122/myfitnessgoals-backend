# Database Migration Cheat Sheet (SSH)

This cheat sheet covers database migration operations on a development server via SSH connection, including creating, applying, and rolling back migrations using golang-migrate.

## Prerequisites

- Access to the development server (91.107.215.135)
- `migrate` CLI tool installed locally
- PostgreSQL database running on the dev server

## 1. Establish SSH Tunnel

Open a terminal on your **local machine** and create a secure SSH tunnel:

```bash
# Forward local port 5433 to server's PostgreSQL port 5432
ssh -L 5433:localhost:5432 root@91.107.215.135
```

**Important:** Keep this terminal session open during migration operations.

## 2. Common Migration Operations

### Create New Migration Files

```bash
# Creates both up and down migration files with sequential numbering
migrate create -ext sql -dir internal/infrastructure/db/migrations -seq migration_name
```

**Output:** Creates files like `000001_migration_name.up.sql` and `000001_migration_name.down.sql`

### Apply All Pending Migrations

```bash
# Applies all unapplied migrations in sequence
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    up
```

### Apply Single Migration

```bash
# Applies only the next pending migration
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    up 1
```

### Rollback Migrations

```bash
# Rollback the last applied migration
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    down 1

# Rollback multiple migrations
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    down 3
```

### Check Migration Status

```bash
# Display current migration version and status
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    version
```

### Force Migration Version

```bash
# Force set migration version (use with caution)
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    force VERSION_NUMBER
```

## 3. Environment Variables (Optional)

Set these environment variables to avoid repeating connection details:

```bash
export MIGRATION_PATH="internal/infrastructure/db/migrations"
export DATABASE_URL="postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable"

# Then use shorter commands:
migrate -path $MIGRATION_PATH -database $DATABASE_URL up
```

## 4. Best Practices

### Before Migration
- **Always backup your database** before applying migrations
- Test migrations on a copy of production data when possible
- Review both up and down migration files
- Ensure the SSH tunnel is active and stable

### During Migration
- Monitor the SSH connection for stability
- Keep terminal sessions open until migration completes
- Watch for error messages and handle them promptly

### After Migration
- Verify migration success with `version` command
- Test application functionality
- Document any manual steps required

## 5. Automation Script

Create a shell script to combine SSH tunnel setup with migration:

```bash
#!/bin/bash
# migration.sh - Automated SSH tunnel + migration

# Start SSH tunnel in background
ssh -f -N -L 5433:localhost:5432 root@91.107.215.135

# Wait for tunnel to establish
sleep 2

# Run migration
migrate -path internal/infrastructure/db/migrations \
    -database "postgres://admin:pw@localhost:5433/myfitnessgoals?sslmode=disable" \
    $@

# Kill SSH tunnel
pkill -f "ssh -f -N -L 5433:localhost:5432"
```

**Usage:**
```bash
chmod +x migration.sh
./migration.sh up 1      # Apply one migration
./migration.sh down 1    # Rollback one migration
./migration.sh version   # Check status
```

## 6. Troubleshooting

### Common Issues

**SSH Connection Refused**
- Verify server IP and SSH access
- Check if port 22 is accessible

**Database Connection Failed**
- Ensure PostgreSQL is running on the server
- Verify database credentials and name
- Check if SSH tunnel is active: `netstat -an | grep 5433`

**Migration Lock**
- If migrations are stuck, check for lock: `SELECT * FROM schema_migrations;`
- Force unlock if necessary (use with extreme caution)

**Permission Denied**
- Verify database user permissions
- Ensure migration directory is readable

## 7. Quick Reference

| Command | Purpose |
|---------|---------|
| `migrate create -ext sql -dir PATH -seq NAME` | Create new migration |
| `migrate -path PATH -database URL up` | Apply all pending |
| `migrate -path PATH -database URL up N` | Apply N migrations |
| `migrate -path PATH -database URL down N` | Rollback N migrations |
| `migrate -path PATH -database URL version` | Check current version |
| `migrate -path PATH -database URL force N` | Force version (danger) |

---

**Remember:** Always maintain backups and test migrations in a safe environment first!