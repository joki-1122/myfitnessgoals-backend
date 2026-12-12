# AGENTS.md

Single source of truth for AI assistant behavior in this repository.

## Steering Is Authoritative

- The `.steering/` folder defines all project rules, architecture, standards, workflows, and communication style.
- Always read and follow relevant files in `.steering/` before planning or implementing changes.
- If any instruction conflicts, treat `.steering/` as the source of truth.

**Start here:** [`.steering/README.md`](.steering/README.md)

## Mandatory Rules

### Tests Required for Business Logic

**Before committing any changes to business logic, you MUST write tests.**

**Service-layer changes must also preserve the CI coverage gate for `internal/application/services` (minimum 80.0%).**

Business logic includes:
- Domain entities and value objects
- Application services and use cases
- Business rules and validation logic
- State transitions and workflows
- Any logic enforcing invariants or constraints

**No exceptions.** If you modify business logic, you add or update tests. Period.

See [workflows/testing.md](.steering/workflows/testing.md) for patterns and guidelines.

### Sync Notifications Required for Data Mutations

**Every service method that creates, updates, or deletes persistent data MUST send a sync notification.**

The mobile app relies on Firebase silent pushes to know when to re-fetch data. If you write data without syncing, users see stale content.

See [workflows/sync-notifications.md](.steering/workflows/sync-notifications.md) for the full guide.

### Sync Indexes Required for Synced Tables

**Every table that participates in the `UpdatedSince + IsDeleted` sync pattern MUST have an index covering its sync query.**

The sync query in `internal/infrastructure/db/query_utils.go` is always:

```sql
WHERE updated_at > ? AND deleted_at [IS NULL | IS NOT NULL] AND <ownership filter>
ORDER BY updated_at ASC LIMIT chunk
```

Without an index that leads with the ownership column(s) and includes `updated_at`, the planner does a sequential scan + sort on every mobile-sync page — fine at 500 rows, fatal at 500k.

Rules when adding or modifying a synced table:

1. **Add a `(ownership_id, updated_at) WHERE deleted_at IS NULL` partial index** (or `(updated_at) WHERE deleted_at IS NULL` if the table has no per-user ownership filter).
2. **One index per ownership column used in the sync `WHERE` clause** — e.g. `chats` filters by `trainer_id OR client_id`, so it needs both `idx_chats_trainer_updated` and `idx_chats_client_updated`.
3. **Add the index in the same migration that introduces the sync pattern** — never in a follow-up.
4. **Reference pattern:** `idx_(client|trainer)_updated_deleted` on `training_contracts` (`000001_initial.up.sql:114-115`) is the canonical example.

See [workflows/migrations.md](.steering/workflows/migrations.md#sync-indexes) for the full guide and the audit table of currently-synced tables.

## Communication Style

- Be direct and technical
- Skip greetings, pleasantries, and filler
- Lead with the answer or action
- Prefer concise bullets and concrete code/file references
- Include performance implications when relevant
- If uncertain, present 2-3 concrete options with trade-offs instead of guessing

## Scope

- This file defines agent-facing behavior for the repository
- `CLAUDE.md` delegates to this file and must not add separate rules

## Codex Environment Notes

- When running Go tooling in the Codex sandbox, set `GOCACHE=/tmp/go-build-cache`.
- When running `golangci-lint` in the Codex sandbox, set `GOLANGCI_LINT_CACHE=/tmp/golangci-lint-cache`.
- Reason: the sandbox may block writes to the default cache location under `~/Library/Caches`, which causes false `typecheck` and cache-loading failures.
- Example:
  `env GOCACHE=/tmp/go-build-cache GOLANGCI_LINT_CACHE=/tmp/golangci-lint-cache golangci-lint run ./...`

## Quick Reference

| Task | Read |
|------|------|
| New feature | [core/architecture.md](.steering/core/architecture.md) |
| Writing Go code | [core/conventions.md](.steering/core/conventions.md) |
| Testing | [workflows/testing.md](.steering/workflows/testing.md) |
| Database changes | [workflows/migrations.md](.steering/workflows/migrations.md) |
| Adding comments | [workflows/code-comments.md](.steering/workflows/code-comments.md) |
| Mutating data | [workflows/sync-notifications.md](.steering/workflows/sync-notifications.md) |
| Stripe, plans, billing, trainer access | [workflows/payments.md](.steering/workflows/payments.md) |
