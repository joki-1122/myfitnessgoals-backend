# Code Comments

Comments should explain **why**, not **what**. Self-documenting code is the priority.

## When to Comment

- **Business rules** and domain knowledge that code cannot express
- **Non-obvious constraints** or gotchas (e.g., external API requirements, eventual consistency)
- **Historical context** or links to decisions (e.g., ADRs, issue references)
- **Warnings** about edge cases or dangerous operations

## When NOT to Comment

- Code that is already clear from naming and structure
- Restating what the code does (the code itself is the truth)
- TODOs that will never be addressed (create an issue instead)

## Examples

### Good: Explains Business Rule

```go
// Stripe requires at least 48 hours notice for subscription cancellation.
// We enforce 72 hours to provide buffer for timezone issues.
if time.Until(nextBillingDate) < 72*time.Hour {
    return errors.New("cancellation requires 72 hours notice")
}
```

### Good: Documents Non-Obvious Constraint

```go
// GORM soft delete doesn't work with JOINs - must use Unscoped()
// See: https://github.com/go-gorm/gorm/issues/3121
db.Unscoped().Where("chat_id = ?", chatID).Find(&messages)
```

### Bad: States the Obvious

```go
// Get user by ID
func (s *UserService) GetByID(id uuid.UUID) (*User, error) {
```

### Bad: Redundant

```go
// Set created at to current time
user.CreatedAt = time.Now().UTC()
```

## Maintenance Rule

**Outdated comments mislead both humans and AI agents.**

If you change code, update or remove related comments. A misleading comment is worse than no comment.
