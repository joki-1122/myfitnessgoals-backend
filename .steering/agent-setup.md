# Agent Setup Documentation

This document explains how AI agents (Cursor, Claude, etc.) are configured for this project.

## File Structure & Purpose

```
.
├── .steering/
│   ├── README.md               # Quick index of all steering docs
│   ├── core/
│   │   ├── architecture.md     # [SOURCE OF TRUTH] Architecture patterns
│   │   └── conventions.md      # [SOURCE OF TRUTH] Go conventions
│   ├── workflows/
│   │   ├── testing.md          # Test requirements and patterns
│   │   ├── migrations.md       # Database migration workflow
│   │   └── code-comments.md    # Comment guidelines
│   └── agent-setup.md          # This file (setup documentation)
│
├── docs/
│   ├── dbmigration-cheatsheet.md  # Full migration reference
│   └── go-style-guide.md          # Extended Go style guide
│
├── AGENTS.md                   # Steering reference + repo-level guardrails
├── CLAUDE.md                   # Claude-specific: tone + steering reference
│
├── .cursor/rules/
│   └── best-practices.mdc      # Cursor-specific: tone + steering reference
│
└── .claude/
    ├── settings.local.json     # Permissions config
    └── commands/
        └── dev-review.md       # Critical review mode
```

## Hierarchy

1. **Steering Documents** (`.steering/`) = **Source of Truth**
   - `core/architecture.md`: Clean architecture, layers, patterns
   - `core/conventions.md`: Go style, naming, testing, security
   - `workflows/`: Process-specific guides (testing, migrations, comments)

2. **Agent Configuration Files** = **Tone + Navigation**
   - Point to steering docs
   - Define communication style (direct, no fluff)
   - Trigger appropriate workflows (coding tasks, reviews)

3. **Reference Documentation** (`docs/`) = **Extended References**
   - Detailed guides and cheat sheets
   - Non-normative reference material
   - External documentation links

## Communication Rules (All Agents)

**Style:**
- Direct and technical
- Do not be fluffy: avoid motivational language, excessive reassurance, or unnecessary verbosity
- No pleasantries, greetings, filler
- Lead with answer or action
- Use bullet points and code blocks
- Reference specific files: `file.go:42`
- Include performance implications

**When Uncertain:**
- Present 2-3 concrete options
- Include pros/cons/trade-offs
- Never guess or assume

**Examples:**

❌ BAD:
> Great question! I'd be happy to help you with that. Let me take a look...

✅ GOOD:
> N+1 query at `message_service.go:45`. Add `.Preload("User")`.

## Workflow Triggers

| Trigger | File Loaded | Purpose |
|---------|-------------|---------|
| New feature request | `core/architecture.md` + `core/conventions.md` | Ensure compliance |
| Code review | `.claude/commands/dev-review.md` | Critical analysis |
| Database change | `workflows/migrations.md` | Migration workflow |
| Writing tests | `workflows/testing.md` | Test requirements |
| Any coding task | Steering docs + tone rules | Default behavior |

## Maintenance

**When to Update:**

1. **Steering Docs** (`.steering/`): Update for architecture or convention changes
2. **Agent Files**: Update for tone or navigation changes
3. **Reference Docs** (`docs/`): Update for extended documentation

**Keep in Sync:**
- Tone rules should be consistent across `AGENTS.md`, `CLAUDE.md`, `.cursor/rules/best-practices.mdc`
- All agent files should reference steering docs
- Don't duplicate steering doc content in agent files (reference only)

## Common Pitfalls

1. **Duplication**: Don't copy steering doc content into agent files
2. **Redundancy**: Each agent file has a specific purpose (see table above)
3. **Outdated**: Update agent files when you change steering docs
4. **Tone drift**: Agents may revert to chatty style; tone rules combat this
5. **Assumptions**: Agents should present options when uncertain, not guess

## Philosophy

> Steering docs define WHAT and HOW (architecture, conventions).
> Agent files define WHO and WHEN (which agent, which workflow).
> Reference docs provide extended context and examples.
> Tone rules define COMMUNICATION STYLE (direct, technical, no fluff).

Separation of concerns applied to agent configuration.
