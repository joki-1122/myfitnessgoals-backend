# Testing Requirements

## Mandatory Testing

All code related to business logic MUST include tests:

- Domain entities and value objects
- Application services and use cases
- Business rules and validation logic
- State transitions and workflows
- Any logic that enforces invariants or constraints

## Test Patterns

### Table-Driven Tests

Required for logic with multiple input/output permutations:

```go
func TestMessageService_SendMessage(t *testing.T) {
    tests := []struct {
        name    string
        cmd     commands.SendMessageCommand
        mockFn  func(*mocks.MessageRepository)
        want    *dtos.MessageDTO
        wantErr bool
    }{
        {
            name: "success",
            cmd:  commands.SendMessageCommand{ChatID: chatID, Content: "Hello"},
            mockFn: func(m *mocks.MessageRepository) {
                m.On("Create", mock.Anything, mock.Anything).Return(nil)
            },
            wantErr: false,
        },
        // ... more cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Execute and assert
        })
    }
}
```

### Test Organization

Place tests next to implementation:

```
services/
├── message_service.go
└── message_service_test.go
```

## Testing Guidelines

- **Standard Library First**: Testify available, but prefer `testing` package for simpler logic
- **Race Detection**: Always run tests with `-race` in CI and local verification
- **Fuzzing**: Use `testing.F` for parsers, validators, date/time handling
- **Name tests descriptively**: `TestService_Method_Scenario`
- **Mock external dependencies**: Use `testify/mock` when interfaces are verbose
- **Keep tests fast**: No real DB, no network calls

## Coverage Requirements

- CI enforces **minimum 80.0% statement coverage for `internal/application/services`**.
- When changing service-layer business logic, add or update tests until the services package remains at or above the CI threshold.
- Do not treat "all tests pass" as sufficient verification if coverage drops below the gate.
- Match the CI command locally when verifying service-layer changes:

```bash
go test -race -coverprofile=coverage.out ./...
awk '
  /^mode:/ { next }
  /internal\/application\/services/ {
    total += $(NF-1)
    if ($NF > 0) covered += $(NF-1)
  }
  END {
    if (total > 0) printf "%.1f\n", covered/total*100
    else print "0"
  }
' coverage.out
```

## Pre-Commit Checks

Always run before committing:

```bash
go test -race -coverprofile=coverage.out ./...
golangci-lint run
go vet ./...
go build -o /dev/null ./...
```
