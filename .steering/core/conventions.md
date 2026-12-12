# MyFitnessGoals Backend - Go Conventions & Best Practices

> **Status**: Authoritative reference for all Go coding conventions
> 
> **Audience**: All developers and AI assistants working on this codebase
>
> **Toolchain Policy**:
> - **Go Version**: 1.25.6
> - **Toolchain**: Use `go` + `toolchain` in `go.mod` to ensure consistent builds
> - **Linting**: `golangci-lint` (run locally and in CI)
> - **Vulnerability Scanning**: `govulncheck` (run in CI)

## Table of Contents

1. [Code Style & Formatting](#code-style--formatting)
2. [Naming Conventions](#naming-conventions)
3. [Error Handling](#error-handling)
4. [Context Usage](#context-usage)
5. [Concurrency Patterns](#concurrency-patterns)
6. [Memory Management](#memory-management)
7. [Interfaces](#interfaces)
8. [Testing](#testing)
9. [Package Design](#package-design)
10. [Performance](#performance)
11. [Documentation](#documentation)
12. [Pointers vs Values](#pointers-vs-values)
13. [Common Patterns](#common-patterns)
14. [Dependencies](#dependencies)
15. [Security](#security)
16. [File & Package Organization](#file--package-organization)
17. [Import Organization](#import-organization)

---

## Code Style & Formatting

### Automatic Formatting

**Always use Go's standard formatting tools:**

```bash
# Format all code
go fmt ./...

# Alternative: goimports (also organizes imports)
goimports -w .

# Run before every commit
make fmt
```

**Editor Setup:**
- Configure editor to run `gofmt` or `goimports` on save
- Use `golangci-lint` for additional checks
- Follow the project's `.editorconfig` if present

### Formatting Rules

- **Indentation**: Tabs (not spaces) - `gofmt` handles this
- **Line length**: No hard limit, but aim for ~80-120 characters for readability
- **Braces**: Opening brace on same line (K&R style)
  ```go
  // Good
  if condition {
      doSomething()
  }
  
  // Bad
  if condition
  {
      doSomething()
  }
  ```

---

## Naming Conventions

### Variables

```go
// Unexported: camelCase
var userCount int
var messageBuffer []string

// Exported: PascalCase
var DefaultTimeout time.Duration
var MaxRetries int
```

### Functions & Methods

```go
// Unexported: camelCase
func calculateTotal(items []Item) int { }

// Exported: PascalCase
func CreateUser(name string) *User { }

// Method receivers: short, 1-2 letter abbreviation
func (u *User) Validate() error { }
func (us *UserService) GetByID(id uuid.UUID) (*User, error) { }
```

### Types

```go
// Exported: PascalCase
type User struct { }
type PaymentGateway interface { }

// Unexported: camelCase
type userRepository struct { }
```

### Constants

```go
// Single constant: PascalCase
const DefaultPageSize = 20

// Grouped constants: PascalCase or SCREAMING_SNAKE_CASE
const (
    StatusPending  = "pending"
    StatusActive   = "active"
    StatusCanceled = "canceled"
)

const (
    MAX_RETRY_COUNT = 3
    DEFAULT_TIMEOUT = 30 * time.Second
)
```

### Interfaces

```go
// Prefer -er suffix for single-method interfaces
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Multi-method interfaces: descriptive name
type MessageRepository interface {
    Create(ctx context.Context, msg *Message) error
    GetByID(ctx context.Context, id uuid.UUID) (*Message, error)
}
```

### Acronyms

Keep acronyms uppercase in names:

```go
// Good
var userID string
var apiURL string
func ServeHTTP() { }

// Bad
var userId string
var apiUrl string
func ServeHttp() { }
```

### Package Names

```go
// Good: lowercase, no underscores
package messages
package stripe
package httputil

// Bad
package messageService
package stripe_client
package http_util
```

---

## Error Handling

### Always Handle Errors

```go
// Bad: Ignoring errors
result, _ := someFunction()
file, _ := os.Open("file.txt")

// Good: Always check errors
result, err := someFunction()
if err != nil {
    return fmt.Errorf("operation failed: %w", err)
}

file, err := os.Open("file.txt")
if err != nil {
    return fmt.Errorf("failed to open file: %w", err)
}
```

### Error Wrapping

Use `%w` verb to wrap errors for stack traces:

```go
// Good: Wraps error (preserves original error)
if err != nil {
    return fmt.Errorf("failed to fetch user: %w", err)
}

// Bad: Loses original error
if err != nil {
    return fmt.Errorf("failed to fetch user: %v", err)
}
```

### Error Inspection

```go
// Check error type
if errors.Is(err, sql.ErrNoRows) {
    // Handle "not found" case
}

// Extract error value
var validationErr *ValidationError
if errors.As(err, &validationErr) {
    // Access validation error details
}
```

### Custom Error Types

```go
// Define custom error types for domain-specific errors
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for %s: %s", e.Field, e.Message)
}

// Usage
func ValidateEmail(email string) error {
    if !isValidEmail(email) {
        return &ValidationError{
            Field:   "email",
            Message: "invalid email format",
        }
    }
    return nil
}
```

### Error Handling Guidelines

- **Always check errors**: Never use `_` to ignore errors
- **Wrap errors with context**: Use `fmt.Errorf` with `%w`
- **Don't panic**: Use errors for control flow, not panics (except in truly unrecoverable situations)
- **Sentinel errors**: Use `errors.New` for package-level error constants
- **Return early**: Handle errors immediately, don't nest deeply

---

## Context Usage

### Always Pass Context

Context should be the **first parameter** in any function dealing with I/O, cancellation, or timeouts:

```go
// Good
func (s *UserService) GetUser(ctx context.Context, id uuid.UUID) (*User, error) {
    return s.repo.FindByID(ctx, id)
}

// Bad
func (s *UserService) GetUser(id uuid.UUID) (*User, error) {
    return s.repo.FindByID(context.Background(), id)
}
```

### Context Rules

**DO:**
- Pass context as first parameter
- Use `context.Context`, not custom types
- Pass through call chains (don't create new unless necessary)
- Check `ctx.Done()` in long-running operations
- Use `context.WithTimeout` for operations with time limits
- Use `context.WithValue` sparingly for request-scoped values

**DON'T:**
- Store contexts in structs (pass as parameters)
- Create context without parent (except in `main` or tests)
- Pass `nil` context (use `context.Background()` or `context.TODO()`)
- Use context for optional parameters (use function options instead)

### Context Patterns

```go
// Timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := service.DoWork(ctx)
if errors.Is(err, context.DeadlineExceeded) {
    // Handle timeout
}

// Cancellation
ctx, cancel := context.WithCancel(context.Background())
go func() {
    // Long-running operation
    for {
        select {
        case <-ctx.Done():
            return // Context canceled
        default:
            // Do work
        }
    }
}()

// Cancel after some condition
cancel()

// Request-scoped values (use sparingly)
ctx = context.WithValue(ctx, "request_id", requestID)
ctx = context.WithValue(ctx, "user_id", userID)
```

---

## Concurrency Patterns

### Safe Concurrency

#### Channels

```go
// Use channels for communication between goroutines
func worker(jobs <-chan Job, results chan<- Result) {
    for job := range jobs {
        result := processJob(job)
        results <- result
    }
}

// Buffered channels for fixed-size queues
queue := make(chan Task, 100)

// Always close channels when done sending
close(jobs)
```

#### Mutexes

```go
// Protect shared data with mutexes
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

// Read-write mutex for read-heavy workloads
type Cache struct {
    mu   sync.RWMutex
    data map[string]string
}

func (c *Cache) Get(key string) string {
    c.mu.RLock()
    defer c.mu.RUnlock()
    return c.data[key]
}

func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}
```

#### WaitGroups

```go
// Wait for multiple goroutines to complete
var wg sync.WaitGroup

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        doWork(id)
    }(i)
}

wg.Wait() // Wait for all goroutines to finish
```

### Worker Pools

```go
// Bounded concurrency with worker pool
func processJobs(jobs []Job, numWorkers int) []Result {
    jobCh := make(chan Job, len(jobs))
    resultCh := make(chan Result, len(jobs))
    
    // Start workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobCh {
                resultCh <- processJob(job)
            }
        }()
    }
    
    // Send jobs
    for _, job := range jobs {
        jobCh <- job
    }
    close(jobCh)
    
    // Wait and collect results
    go func() {
        wg.Wait()
        close(resultCh)
    }()
    
    var results []Result
    for result := range resultCh {
        results = append(results, result)
    }
    
    return results
}
```

### Concurrency Guidelines

- **Prefer channels over shared memory** ("Share memory by communicating")
- **Always close channels** when done sending
- **Use `defer` to unlock mutexes** (prevents deadlocks)
- **Avoid goroutine leaks**: ensure all goroutines exit
- **Use `context` for cancellation** in goroutines
- **Limit goroutine creation**: use worker pools for bounded concurrency

---

## Memory Management

### Reduce Allocations

#### Pre-allocate Slices

```go
// Bad: Grows dynamically (multiple allocations)
var items []Item
for i := 0; i < 1000; i++ {
    items = append(items, newItem(i))
}

// Good: Pre-allocate with capacity
items := make([]Item, 0, 1000)
for i := 0; i < 1000; i++ {
    items = append(items, newItem(i))
}

// Better: Pre-allocate with length if size is known
items := make([]Item, 1000)
for i := 0; i < 1000; i++ {
    items[i] = newItem(i)
}
```

#### Pre-allocate Maps

```go
// Good: Pre-allocate with expected size
lookup := make(map[string]string, 100)
```

#### Reuse Buffers

```go
// Use sync.Pool for frequently allocated objects
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processData(data []byte) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()
    
    buf.Write(data)
    // Process buffer
}
```

### Memory Guidelines

- **Pre-allocate slices** with known capacity
- **Use pointers for large structs** in function parameters
- **Avoid unnecessary copying** of large structs
- **Reuse buffers** with `sync.Pool` for hot paths
- **Profile before optimizing**: use `go test -benchmem`

---

## Interfaces

### Design Small Interfaces

```go
// Good: Small, focused interfaces
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Compose interfaces
type ReadWriter interface {
    Reader
    Writer
}

// Bad: Large, monolithic interface
type Repository interface {
    Create(ctx context.Context, entity interface{}) error
    Read(ctx context.Context, id string) (interface{}, error)
    Update(ctx context.Context, entity interface{}) error
    Delete(ctx context.Context, id string) error
    List(ctx context.Context, filters map[string]interface{}) ([]interface{}, error)
    Count(ctx context.Context) (int, error)
}
```

### Interface Placement

**Use architecture-aligned placement for interfaces:**

```go
// Cross-layer contracts: define in stable boundary packages
// (for this project: internal/domain/repositories and internal/application/interfaces)
package repositories

type UserRepository interface {
    GetByID(ctx context.Context, id uuid.UUID) (*User, error)
}

// Consumer depends on boundary interface
package service

type UserService struct {
    repo UserRepository // Depends on interface
}

// Implementation in another package
package postgres

type PostgresUserRepository struct { }

func (r *PostgresUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
    // Implementation
}
```

### Interface Guidelines

- **Accept interfaces, return concrete types** (consumers own the interface)
- **Prefer many small interfaces** (1-3 methods) over large ones
- **Do not define interfaces in implementation packages**; define them where they are used.
- **Concrete by default**: Return concrete types from constructors; allow callers to decide if they need an interface.
- **Avoid empty interfaces** (`interface{}`) - use type parameters (generics) in Go 1.18+

---

## Testing

### Table-Driven Tests

```go
func TestValidateEmail(t *testing.T) {
    tests := []struct {
        name    string
        email   string
        want    bool
        wantErr bool
    }{
        {
            name:    "valid email",
            email:   "user@example.com",
            want:    true,
            wantErr: false,
        },
        {
            name:    "invalid email - missing @",
            email:   "userexample.com",
            want:    false,
            wantErr: true,
        },
        {
            name:    "empty email",
            email:   "",
            want:    false,
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ValidateEmail(tt.email)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("ValidateEmail() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            
            if got != tt.want {
                t.Errorf("ValidateEmail() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Test Organization

```go
// Test file structure
package service

import (
    "testing"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

// Test setup
func setupTest(t *testing.T) (*UserService, *mocks.UserRepository) {
    repo := new(mocks.UserRepository)
    service := NewUserService(repo)
    return service, repo
}

func TestUserService_GetUser(t *testing.T) {
    service, repo := setupTest(t)
    
    // Setup mocks
    repo.On("GetByID", mock.Anything, testUserID).Return(testUser, nil)
    
    // Execute
    user, err := service.GetUser(context.Background(), testUserID)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, testUser.ID, user.ID)
    repo.AssertExpectations(t)
}
```

### Benchmarks

```go
func BenchmarkValidateEmail(b *testing.B) {
    email := "user@example.com"
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        ValidateEmail(email)
    }
}

// Run with: go test -bench=. -benchmem
```

### Testing Guidelines

- **Standard Library First**: Testify is available but prefer standard `testing` package where practical for simpler logic.
- **Race Detection**: Always run tests with `-race` in CI and local verification.
- **Fuzzing**: Use `testing.F` for parsers, validators, and date/time handling logic.
- **Table-Driven Tests**: Required for logic with multiple input/output permutations.
- **Name tests descriptively**: `TestService_Method_Scenario`
- **Mocking**: Use `testify/mock` only when manual mocks or interfaces are too verbose.

---

## Package Design

### Package Organization

```go
// Good: Focused, cohesive packages
package messages    // Message domain logic
package payments    // Payment domain logic
package postgres    // PostgreSQL implementations

// Bad: Generic packages
package util        // What kind of utilities?
package common      // Too generic
package helpers     // Unclear purpose
```

### Package Guidelines

- **Group related functionality** in packages
- **Avoid circular dependencies** (restructure if needed)
- **Keep packages focused and cohesive** (single responsibility)
- **Use `internal/`** for non-exported packages (not public API)
- **Expose minimal public API** surface (prefer unexported)
- **Package name should be clear and concise** (describes contents)

---

## Performance

### Benchmarking

```bash
# Run benchmarks
go test -bench=. -benchmem

# Profile CPU
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof

# Profile memory
go test -memprofile=mem.prof -bench=.
go tool pprof mem.prof
```

### Optimization Guidelines

1. **Measure before optimizing**: Don't guess bottlenecks
2. **Optimize for readability first**, performance second
3. **Use profiling tools**: pprof, trace, benchstat
4. **Consider algorithmic improvements** before micro-optimizations
5. **Avoid premature optimization**: "Premature optimization is the root of all evil"

### Common Optimizations

```go
// Use strings.Builder for string concatenation
var sb strings.Builder
for _, s := range strings {
    sb.WriteString(s)
}
result := sb.String()

// Avoid unnecessary allocations in loops
// Bad
for _, item := range items {
    processItem(&item) // Copies item
}

// Good
for i := range items {
    processItem(&items[i]) // No copy
}

// Use buffered I/O for large writes
writer := bufio.NewWriter(file)
defer writer.Flush()
```

---

## Documentation

### Package Documentation

```go
// Package messages provides functionality for managing chat messages
// in the fitness coaching platform.
//
// It handles message creation, retrieval, and real-time delivery via SSE.
package messages
```

### Function Documentation

```go
// NewMessageService creates a new instance of MessagesService.
// It initializes the service with required dependencies for
// message operations including chat validation and notifications.
//
// Parameters:
//   - repo: Repository for message persistence
//   - chatRepo: Repository for chat validation
//   - logger: Structured logger for operation tracking
//
// Returns a MessagesService implementation.
func NewMessageService(
    repo repositories.MessageRepository,
    chatRepo repositories.ChatRepository,
    logger logging.UnifiedLogger,
) interfaces.MessagesService {
    return &MessagesService{
        repo:     repo,
        chatRepo: chatRepo,
        logger:   logger,
    }
}
```

### Documentation Guidelines

- **Document all exported types, functions, and constants**
- **Start with the name** of what you're documenting
- **Explain "why"**, not "what" (code shows what)
- **Include usage examples** for complex APIs
- **Document parameters and return values** for non-obvious functions
- **Keep documentation up to date** with code changes

---

## Pointers vs Values

### When to Use Pointers

```go
// Large structs (avoid copying)
type LargeStruct struct {
    Data [1000]int
}

func ProcessLarge(ls *LargeStruct) { } // Use pointer

// Methods that modify the receiver
func (u *User) Activate() {
    u.IsActive = true // Modifies receiver
}

// To represent "nil" or "absent" values
func FindUser(id string) (*User, error) {
    // Return nil if not found
    return nil, ErrNotFound
}
```

### When to Use Values

```go
// Small structs (primitives, small composites)
type Point struct {
    X, Y int
}

func Distance(p1, p2 Point) float64 { } // Use value

// Immutable data
type Config struct {
    Timeout time.Duration
    MaxRetries int
}

// When nil is not a valid state
func GetConfig() Config { // Return value, not pointer
    return Config{Timeout: 30 * time.Second}
}
```

### Pointer Guidelines

- **Use pointers for large structs** (> 100 bytes)
- **Use pointers when methods modify receiver**
- **Use pointers to represent absence** (nil)
- **Use values for small, immutable data**
- **Be consistent**: if some methods use pointer receiver, all should

---

## Common Patterns

### Factory Functions

```go
// Use factory functions for entity creation
func NewUser(email, name string) *User {
    return &User{
        ID:        uuid.New(),
        Email:     email,
        Name:      name,
        CreatedAt: time.Now().UTC(),
        UpdatedAt: time.Now().UTC(),
    }
}
```

### Options Pattern

```go
// For optional configuration
type ServerConfig struct {
    Host    string
    Port    int
    Timeout time.Duration
}

type Option func(*ServerConfig)

func WithPort(port int) Option {
    return func(c *ServerConfig) {
        c.Port = port
    }
}

func WithTimeout(d time.Duration) Option {
    return func(c *ServerConfig) {
        c.Timeout = d
    }
}

func NewServer(host string, opts ...Option) *Server {
    cfg := &ServerConfig{
        Host:    host,
        Port:    8080,        // default
        Timeout: 30 * time.Second, // default
    }
    
    for _, opt := range opts {
        opt(cfg)
    }
    
    return &Server{config: cfg}
}

// Usage
server := NewServer("localhost",
    WithPort(9090),
    WithTimeout(60*time.Second))
```

### Fluent Interface

```go
// For builder-like APIs
type QueryBuilder struct {
    table   string
    where   []string
    orderBy string
}

func NewQuery(table string) *QueryBuilder {
    return &QueryBuilder{table: table}
}

func (q *QueryBuilder) Where(condition string) *QueryBuilder {
    q.where = append(q.where, condition)
    return q // Return self for chaining
}

func (q *QueryBuilder) OrderBy(field string) *QueryBuilder {
    q.orderBy = field
    return q
}

func (q *QueryBuilder) Build() string {
    // Build SQL query
}

// Usage
query := NewQuery("users").
    Where("age > 18").
    Where("active = true").
    OrderBy("created_at DESC").
    Build()
```

---

## Dependencies

### Module Management

```bash
# Initialize module
go mod init github.com/username/project

# Add dependency (automatically)
go get github.com/package/name

# Update dependencies
go get -u ./...

# Tidy dependencies (remove unused)
go mod tidy

# Vendor dependencies
go mod vendor
```

### Dependency Guidelines

- **Use `go mod tidy`** regularly to clean up unused dependencies
- **Pin versions** in `go.mod` for reproducibility
- **Keep dependencies up to date**, but test before updating
- **Minimize external dependencies** (each dependency is a liability)
- **Review licenses** before adding dependencies
- **Use go.work** for multi-module projects (monorepos)

---

## Security

### Security Best Practices

#### Never Log Sensitive Data

```go
// Bad
logger.Info("User logged in", zap.String("password", password))
logger.Info("API call", zap.String("api_key", apiKey))

// Good
logger.Info("User logged in", zap.String("email", email))
logger.Info("API call", zap.String("api_key", "***"))
```

#### Validate Input

```go
// Validate all external input at boundaries
func CreateUser(req CreateUserRequest) error {
    if !isValidEmail(req.Email) {
        return errors.New("invalid email")
    }
    
    if len(req.Password) < 8 {
        return errors.New("password too short")
    }
    
    // Sanitize input
    name := strings.TrimSpace(req.Name)
    
    // ...
}
```

#### Use Parameterized Queries

```go
// Good: GORM handles parameterization
db.Where("email = ?", email).First(&user)

// Bad: SQL injection risk
db.Raw("SELECT * FROM users WHERE email = '" + email + "'").Scan(&user)
```

#### Set Timeouts

```go
// HTTP clients
client := &http.Client{
    Timeout: 30 * time.Second,
}

// Database connections (configure pool on *sql.DB returned by GORM)
db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
if err != nil {
    return err
}
sqlDB, err := db.DB()
if err != nil {
    return err
}
sqlDB.SetConnMaxLifetime(time.Hour)
sqlDB.SetMaxIdleConns(10)
sqlDB.SetMaxOpenConns(100)

// Context timeouts
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

### Security Guidelines

- **Never log passwords, tokens, API keys, full credit cards**
- **CORS Policy**: 
  - No wildcard `*` in production or staging.
  - Use `CORS_ALLOWED_ORIGINS` environment variable (comma-separated).
  - Wildcard `*` only permitted when `APP_ENV=local`.
- **Server Timeouts (Mandatory)**: 
  - `ReadHeaderTimeout = 5s`
  - `ReadTimeout = 15s`
  - `WriteTimeout = 30s`
  - `IdleTimeout = 60s`
- **Database Pool Tuning**:
  - `SetConnMaxLifetime`, `SetMaxIdleConns`, `SetMaxOpenConns` must be explicitly set.
- **Rate Limiting**:
  - Anonymous auth endpoints (login, register, forgot-password) limited to 5 req/min/IP.
  - Refresh token endpoints limited to 30 req/min/IP.
- **OpenTelemetry**: 
  - Keep OTEL behind logging/tracing wrappers.
  - Do not leak OTEL types (e.g. `log.Record`) into internal/domain code.
- **Vulnerability Checks**: Always ensure `govulncheck ./...` passes.

---

## File & Package Organization

### File Naming

```
// Good: snake_case
message_service.go
payment_repository.go
user_controller.go
stripe_gateway.go

// Test files: *_test.go
message_service_test.go
payment_repository_test.go

// Interfaces: interfaces.go or match implementation
interfaces.go
message_service.go (contains interface and implementation)
```

### Package Naming

```go
// Good: lowercase, no underscores
package messages
package payments
package httputil

// Bad
package messageService    // camelCase
package payment_service   // underscore
package HTTPUtil          // uppercase
```

### Package Structure

```
internal/
├── domain/
│   ├── entities/
│   │   ├── message.go
│   │   ├── user.go
│   │   └── payment.go
│   └── repositories/
│       ├── message_repository.go
│       └── user_repository.go
├── application/
│   ├── services/
│   │   ├── message_service.go
│   │   └── user_service.go
│   ├── commands/
│   │   └── send_message_command.go
│   └── dtos/
│       └── message_dto.go
└── infrastructure/
    ├── db/
    │   ├── message_repository.go
    │   └── user_repository.go
    └── stripe/
        └── payment_gateway.go
```

---

## Import Organization

### Import Groups

Organize imports in three groups with blank lines between:

```go
package service

import (
    // 1. Standard library
    "context"
    "fmt"
    "time"
    
    // 2. External dependencies
    "github.com/google/uuid"
    "go.uber.org/zap"
    "gorm.io/gorm"
    
    // 3. Internal imports
    "myfitnessgoals-api/internal/domain/entities"
    "myfitnessgoals-api/internal/domain/repositories"
    "commons/logging"
)
```

### Import Guidelines

- **Use `goimports`** to automatically organize imports
- **Group imports** (standard, external, internal)
- **Blank lines** between groups
- **Alphabetical** within each group (goimports handles this)
- **Avoid dot imports**: `import . "package"` (except in tests)
- **Avoid aliasing** unless necessary to avoid conflicts

---

## Commands & Tools

### Common Development Commands

```bash
# Format code
go fmt ./...

# Organize imports
goimports -w .

# Run tests
go test ./...

# Run tests with coverage
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run specific test
go test -run TestFunctionName

# Build all services
go build ./...

# Tidy dependencies
go mod tidy

# Update dependencies
go get -u ./...

# Linting
golangci-lint run

# Benchmarks
go test -bench=. -benchmem

# Profile
go test -cpuprofile=cpu.prof -bench=.
go tool pprof cpu.prof
```

---

## Summary Checklist

When writing Go code, ensure:

- [ ] Code is formatted with `gofmt` or `goimports`
- [ ] All errors are handled (no ignored errors with `_`)
- [ ] Context is passed as first parameter for I/O operations
- [ ] Interfaces are small and focused
- [ ] Tests are table-driven for multiple scenarios
- [ ] Exported functions have godoc comments
- [ ] No sensitive data in logs
- [ ] Imports are organized (standard, external, internal)
- [ ] Package and file names follow conventions (lowercase, snake_case)
- [ ] Concurrency is safe (mutexes, channels, no data races)
- [ ] Memory is managed efficiently (pre-allocated slices)
- [ ] Dependencies are minimal and up to date
- [ ] Code is idiomatic Go (follows community standards)
