# Steering Documents

Source of truth for AI assistants and developers working on this codebase.

## Quick Index

| Document | Purpose | When to Read |
|----------|---------|--------------|
| [core/architecture.md](core/architecture.md) | Clean architecture layers, patterns, DI | Before implementing new features |
| [core/conventions.md](core/conventions.md) | Go style, naming, error handling, testing | When writing/editing Go code |
| [workflows/testing.md](workflows/testing.md) | Test requirements and patterns | Before committing code |
| [workflows/migrations.md](workflows/migrations.md) | Database migration workflow | When changing DB schema |
| [workflows/code-comments.md](workflows/code-comments.md) | When and how to comment | When adding/modifying comments |
| [workflows/sync-notifications.md](workflows/sync-notifications.md) | Sync notification rules | When creating, updating, or deleting data |
| [workflows/translations.md](workflows/translations.md) | Translation requirements (EN + HR) | When adding user-facing strings |
| [workflows/payments.md](workflows/payments.md) | Payment/subscription data must never reach mobile | When touching Stripe, plans, billing, or trainer access |
| [agent-setup.md](agent-setup.md) | Agent configuration hierarchy | When setting up new AI tools |

## Hierarchy

```
.steering/
├── core/                    # Fundamental patterns and conventions
│   ├── architecture.md      # Architecture layers, DI, error handling
│   └── conventions.md       # Go idioms, naming, security
├── workflows/               # Process-specific guides
│   ├── testing.md           # Test requirements
│   ├── migrations.md        # DB migration commands
│   ├── code-comments.md     # Comment guidelines
│   ├── sync-notifications.md # Sync notification rules
│   ├── translations.md      # Translation requirements (EN + HR)
│   └── payments.md          # Payment data is web-only; mobile gets "Action Required"
└── agent-setup.md           # Agent tool configuration
```

## Philosophy

> Steering docs define **WHAT** and **HOW** (architecture, conventions).
> Agent files define **WHO** and **WHEN** (which agent, which workflow).

Separation of concerns applied to documentation.
