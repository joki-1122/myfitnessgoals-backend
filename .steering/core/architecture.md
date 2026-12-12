# MyFitnessGoals Backend - Architecture Guide

> **Status**: Authoritative reference for all architectural decisions and patterns
> 
> **Audience**: All developers and AI assistants working on this codebase

## Table of Contents

1. [Project Structure](#project-structure)
2. [Clean Architecture Layers](#clean-architecture-layers)
3. [Error Handling](#error-handling)
4. [Logging Standards](#logging-standards)
5. [Dependency Injection](#dependency-injection)
6. [Database Patterns](#database-patterns)
7. [API Design](#api-design)
8. [Testing Architecture](#testing-architecture)
9. [Configuration Management](#configuration-management)

---

## Project Structure

### Project Organization

```
myfitnessgoals-backend/
└── myfitnessgoals-api/          # Main REST API service (Echo framework)
    ├── api/                     # HTTP handlers, middleware, controllers
    ├── cmd/api/                 # Application entrypoint
    └── internal/
        ├── application/         # Services, use cases, DTOs
        ├── common/              # Shared utilities (errors)
        ├── domain/              # Entities, repositories, gateways
        └── infrastructure/      # DB, external services, logging
```

**Key Principles:**
- Single deployable service (monolith-first)
- Clean Architecture with pragmatic layer separation
- **Idiomatic Go**: Consumers own small interfaces; implementors return concrete types
- **Secure by Default**: Explicit CORS allowlists, server timeouts, and rate limiting
- Logging utilities in `internal/infrastructure/logging/`

---

## Clean Architecture Layers

The project follows Clean Architecture principles with strict separation of concerns and dependency flow **inward** (outer layers depend on inner layers, never the reverse).

```
┌─────────────────────────────────────────────────┐
│            API / Controllers Layer              │  ← HTTP/gRPC Entry Points
├─────────────────────────────────────────────────┤
│          Application Layer (Services)           │  ← Use Cases & Business Logic
├─────────────────────────────────────────────────┤
│           Domain Layer (Entities)               │  ← Core Business Rules
├─────────────────────────────────────────────────┤
│      Infrastructure Layer (Repositories)        │  ← External Dependencies
└─────────────────────────────────────────────────┘
```

### Domain Layer (`internal/domain/`)

**Purpose**: Core business logic, framework-agnostic

#### Entities (`entities/`)
Core business objects with behavior:

```go
// Good: Rich entity with factory function
func NewMessage(chatID, senderID uuid.UUID, content string) *Message {
    return &Message{
        ID:        uuid.New(),
        ChatID:    chatID,
        SenderID:  senderID,
        Content:   content,
        CreatedAt: time.Now().UTC(),
        UpdatedAt: time.Now().UTC(),
    }
}
```

**Rules:**
- Pure business logic, no external dependencies
- Use factory functions (e.g., `NewMessage()`, `NewPayment()`)
- Include timestamps: `CreatedAt`, `UpdatedAt`, `DeletedAt` (soft delete)
- Use `uuid.UUID` for IDs
- Keep entities rich with behavior, not anemic
- Validate business rules in constructors or methods

#### Repositories (`repositories/`)
Interfaces only (implementations in infrastructure):

```go
type MessageRepository interface {
    Create(ctx context.Context, message *entities.Message) error
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Message, error)
    FindByChatID(ctx context.Context, chatID uuid.UUID) ([]*entities.Message, error)
    Update(ctx context.Context, message *entities.Message) error
    Delete(ctx context.Context, id uuid.UUID) error
}
```

**Rules:**
- Define data access contracts
- Return domain entities, not database models
- Use `context.Context` as first parameter
- Return errors, handle them at service layer
- No implementation details (GORM, SQL, etc.)

#### Gateways (`gateway/`)
External service interfaces:

```go
type PaymentGateway interface {
    CreatePaymentIntent(ctx context.Context, amount int, currency string) (*PaymentIntent, error)
    ConfirmPayment(ctx context.Context, intentID string) error
}
```

**Rules:**
- Define contracts for third-party integrations (Stripe, SendGrid, etc.)
- Keep domain independent from external services
- Use domain types, not vendor types

---

### Application Layer (`internal/application/`)

**Purpose**: Orchestrate business workflows and use cases

#### Services (`services/`)
Business logic orchestration:

```go
type MessagesService struct {
    repo   repositories.MessageRepository
    logger logging.UnifiedLogger
}

func (s *MessagesService) SendMessage(ctx context.Context, cmd commands.SendMessageCommand) (*dtos.MessageDTO, error) {
    s.logger.InfoContext(ctx, "Sending message", zap.String("chat_id", cmd.ChatID.String()))
    
    // Business logic here
    message := entities.NewMessage(cmd.ChatID, cmd.SenderID, cmd.Content)
    
	if err := s.repo.Create(ctx, message); err != nil {
	    return nil, errors.NewInternalError("MESSAGE_CREATE_FAILED", "Failed to create message", err)
	}
    
    return dtos.ToMessageDTO(message), nil
}
```

**Rules:**
- Implement use cases and business workflows
- Coordinate between repositories and external services
- Use dependency injection via constructor functions
- **Constructor guidance**: Return concrete types (e.g., `*MessagesService`) rather than interfaces unless a boundary contract strongly requires an interface.
- Return DTOs or domain entities
- Handle transactions at this layer
- Use structured logging with context: `logger.InfoContext(ctx, ...)`
- Never expose infrastructure details to callers

#### Commands (`commands/`)
Input objects for service methods:

```go
type SendMessageCommand struct {
    ChatID    uuid.UUID
    SenderID  uuid.UUID
    Content   string
    MediaURLs []string
}
```

**Rules:**
- Represent user intentions/actions
- Contain validated input data
- Immutable after creation
- Use value objects where appropriate

#### DTOs (`dtos/`)
Data Transfer Objects for API responses:

```go
type MessageDTO struct {
    ID        string    `json:"id"`
    ChatID    string    `json:"chat_id"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

func ToMessageDTO(msg *entities.Message) *MessageDTO {
    return &MessageDTO{
        ID:        msg.ID.String(),
        ChatID:    msg.ChatID.String(),
        Content:   msg.Content,
        CreatedAt: msg.CreatedAt,
    }
}
```

**Rules:**
- Transform domain entities for API responses
- Use mapper functions (e.g., `ToMessageDTOs()`)
- Keep DTOs flat and serializable
- Never expose domain entities directly via API

#### Interfaces (`interfaces/`)
Service contracts:

```go
- **Interface ownership**: Define interfaces in the package that *consumes* them (e.g., in the service layer for repository dependencies).
- Enable mocking and testing
- Keep interfaces small and focused (1-3 methods)
- **Concrete by default**: Return concrete types from constructors; callers can define their own interfaces if abstraction is needed for testing or decoupling.

---

### Infrastructure Layer (`internal/infrastructure/`)

**Purpose**: Implement technical details and external integrations

#### Database (`db/`)
Repository implementations:

```go
type GormMessageRepository struct {
    db *gorm.DB
}

func (r *GormMessageRepository) Create(ctx context.Context, message *entities.Message) error {
    dbModel := toDBModel(message)
    return r.db.WithContext(ctx).Create(dbModel).Error
}

func toDBModel(msg *entities.Message) *MessageDBModel {
    // Transform domain entity to DB model
}

func toEntity(model *MessageDBModel) *entities.Message {
    // Transform DB model to domain entity
}
```

**Rules:**
- Use GORM for ORM operations
- Separate DB models from domain entities
- Use mapper functions: `toDBModel()` and `toEntity()`
- Handle DB-specific concerns (connections, transactions)
- Never leak GORM types to other layers

#### External Services (`stripe/`, `sendgrid/`, etc.)
Gateway implementations:

```go
type StripePaymentGateway struct {
    client *stripe.Client
}

func (g *StripePaymentGateway) CreatePaymentIntent(ctx context.Context, amount int, currency string) (*PaymentIntent, error) {
    // Stripe-specific implementation
    // Return domain types, not Stripe types
}
```

**Rules:**
- Implement gateway interfaces from domain layer
- Handle third-party API integrations
- Transform vendor types to domain types
- Handle vendor-specific errors

#### gRPC Server (`grpcserver/`)
> [!NOTE]
> **Status: Non-Current / Legacy Implementation**
> This project currently operates as a single Echo-based REST API. gRPC sections are preserved for future reference but are not active architectural requirements.

```go
type SubscriptionServer struct {
    pb.UnimplementedSubscriptionServiceServer
    service *services.SubscriptionService // Concrete type
}
```

**Rules:**
- Implement proto-generated interfaces if microservices are reintroduced
- Handle protocol-specific concerns (serialization, metadata)
- Delegate business logic to application services
- Use interceptors for cross-cutting concerns (auth, logging)

---

### API Layer (`api/`)

**Purpose**: HTTP request handling (REST API)

#### Controllers (`controllers/`)
HTTP request handlers:

```go
type MessagesController struct {
    service interfaces.MessagesService
}

func (c *MessagesController) SendMessage(ctx echo.Context) error {
    var req requests.SendMessageRequest
    if err := ctx.Bind(&req); err != nil {
        return ctx.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
    }
    
    cmd := req.ToCommand()
    dto, err := c.service.SendMessage(ctx.Request().Context(), cmd)
    if err != nil {
        return handleError(ctx, err)
    }
    
    return ctx.JSON(http.StatusCreated, dto)
}
```

**Rules:**
- Thin layer, delegate to services
- Handle request binding and validation
- Extract context from Echo framework: `ctx.Request().Context()`
- Return appropriate HTTP status codes
- Use constructors to register routes: `NewMessagesController(e *echo.Echo, service interfaces.MessagesService)`

#### Models/Requests (`models/requests/`)
API request models:

```go
type SendMessageRequest struct {
    ChatID   string   `json:"chat_id" validate:"required,uuid"`
    Content  string   `json:"content" validate:"required,min=1,max=5000"`
    MediaURLs []string `json:"media_urls"`
}

func (r *SendMessageRequest) ToCommand() (commands.SendMessageCommand, error) {
    chatID, err := uuid.Parse(r.ChatID)
    if err != nil {
        return commands.SendMessageCommand{}, err
    }

    return commands.SendMessageCommand{
        ChatID:    chatID,
        Content:   r.Content,
        MediaURLs: r.MediaURLs,
    }, nil
}
```

**Rules:**
- Define JSON binding structures
- Include validation tags
- Provide `ToCommand()` methods to convert to application commands
- Keep request models separate from domain

#### Middleware
Cross-cutting concerns:

```go
func JWTMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Extract and validate JWT
        // Add user info to context
        return next(c)
    }
}
```

**Rules:**
- Authentication, authorization, logging, rate limiting
- Enrich context with request metadata
- Keep middleware focused and composable

---

## Error Handling

### Custom AppError Type

Use structured error handling with rich context:

```go
type AppError struct {
    Code       string                 // Machine-readable: "PAYMENT_INVALID"
    Message    string                 // Human-readable
    Type       ErrorType              // ValidationError, NotFoundError, etc.
    HTTPStatus int                    // HTTP status
    Cause      error                  // Wrapped error
    context    map[string]interface{} // Additional context for logging
}
```

### Error Creation Pattern

```go
return errors.NewNotFoundError("USER_NOT_FOUND", "User not found").
    WithUserID(userID)

return errors.NewValidationError("INVALID_EMAIL", "Email format is invalid", nil).
    WithContext("email", email)

return errors.NewInternalError("DB_CONNECTION_FAILED", "Database connection failed", err)
```

### Error Handling Guidelines

**At Service Layer:**
```go
user, err := s.repo.GetByID(ctx, userID)
if err != nil {
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, errors.NewNotFoundError("USER_NOT_FOUND", "User not found").
            WithUserID(userID)
    }
    return nil, errors.NewInternalError("USER_FETCH_FAILED", "Failed to fetch user", err).
        WithUserID(userID)
}
```

**At API Layer:**
```go
// GlobalErrorHandler middleware is registered once in main.go.
// Controllers/services return errors; middleware converts AppError to
// RFC 9457 Problem Details (application/problem+json).
func RegisterMiddleware(e *echo.Echo, logger logging.UnifiedLogger) {
    e.Use(middleware.GlobalErrorHandler(logger))
}
```

**Rules:**
- Wrap low-level errors using the `cause` parameter on factory functions (e.g. `NewInternalError(..., err)`)
- Add context for debugging: `WithContext("resource_id", id)` or `.WithUserID(id)`
- Log errors at appropriate levels (error, warn, info)
- Return errors to callers; let GlobalErrorHandler render Problem Details responses
- Use sentinel errors for expected failures
- Map errors to HTTP/gRPC status codes

---

## Logging Standards

### UnifiedLogger

Use context-aware structured logging:

```go
import "myfitnessgoals-api/internal/infrastructure/logging"

// Initialize (in main.go)
logger, cleanup, err := logging.NewUnifiedLogger(logging.Config{
    ServiceName: "api-service",
    Environment: os.Getenv("APP_ENV"),
    LogLevel:    os.Getenv("LOG_LEVEL"),
})
defer cleanup()

// Context-aware logging (ALWAYS use this)
logger.InfoContext(ctx, "User authenticated",
    zap.String("user_id", "123"),
    zap.String("email", "user@example.com"))

logger.ErrorContext(ctx, "Database operation failed",
    zap.Error(err),
    zap.String("operation", "user_lookup"))
```

### Log Levels

- **Debug**: Detailed debugging information (verbose, disabled in production)
- **Info**: General informational messages (request start/end, state changes)
- **Warn**: Warning messages (validation errors, not found, deprecated usage)
- **Error**: Error messages (internal errors, external service failures)

### Logging Best Practices

**DO:**
- Log at service layer boundaries (start/end of operations)
- Include relevant context (IDs, user info, trace IDs)
- Use structured fields: `zap.String("key", value)`
- Pass context: `logger.InfoContext(ctx, ...)`
- Log business events (user registered, payment processed)

**DON'T:**
- Log sensitive data (passwords, tokens, API keys, full credit cards)
- Use string formatting: `logger.Info(fmt.Sprintf("User %s", id))` ❌
- Log in tight loops (batch operations)
- Log at inappropriate levels (debug in production for common paths)

**Context Automatically Includes:**
- `trace_id`: OpenTelemetry trace ID
- `span_id`: OpenTelemetry span ID
- `request_id`: Unique request identifier
- `user_id`: Authenticated user ID (if available)

---

## Dependency Injection

### Constructor-Based DI

Always use factory functions. Prefer returning concrete types to allow callers to define interfaces they need:

```go
func NewMessageService(
    repo repositories.MessageRepository,
    chatRepo repositories.ChatRepository,
    logger logging.UnifiedLogger,
) *MessageService { // Return concrete pointer
    return &MessageService{
        repo:     repo,
        chatRepo: chatRepo,
        logger:   logger,
    }
}
```

### Wiring in main.go

```go
func main() {
    // Initialize infrastructure
    db := initDB()
    logger := initLogger()
    
    // Create repositories
    messageRepo := db.NewMessageRepository(db.conn)
    chatRepo := db.NewChatRepository(db.conn)
    
    // Create services
    messageService := services.NewMessageService(messageRepo, chatRepo, logger)
    
    // Create controllers
    controllers.NewMessagesController(e, messageService)
}
```

### DI Rules

- **Inject dependencies via constructors, not globals**
- **Return concrete types, accept interfaces**
- **Wire dependencies in `main.go` or bootstrap files**
- **Only create interfaces at consumption points** (where they enable mocking or multiple implementations)
- **Keep constructors simple (no business logic)**

---

## Database Patterns

### Repository Pattern

**Interface in Domain:**
```go
// internal/domain/repositories/message_repository.go
type MessageRepository interface {
    Create(ctx context.Context, message *entities.Message) error
    GetByID(ctx context.Context, id uuid.UUID) (*entities.Message, error)
    Transaction(fn func(MessageRepository) error) error
}
```

**Implementation in Infrastructure:**
```go
// internal/infrastructure/db/message_repository.go
type GormMessageRepository struct {
    db *gorm.DB
}

func (r *GormMessageRepository) Create(ctx context.Context, message *entities.Message) error {
    dbModel := toDBModel(message)
    return r.db.WithContext(ctx).Create(dbModel).Error
}
```

### Transactions

Use transaction methods for multi-step operations:

```go
err := s.repo.Transaction(func(txRepo repositories.MessageRepository) error {
    // Operation 1
    if err := txRepo.Create(ctx, message); err != nil {
        return err
    }
    
    // Operation 2
    if err := txRepo.UpdateChat(ctx, chat); err != nil {
        return err
    }
    
    return nil
})
```

### Migrations

**Location:** `internal/infrastructure/db/migrations/`

**Naming:** `YYYYMMDDHHMMSS_description.{up|down}.sql`

**Example:**
```sql
-- 20231209120000_create_messages_table.up.sql
CREATE TABLE messages (
    id UUID PRIMARY KEY,
    chat_id UUID NOT NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP
);
```

**Rules:**
- Always create both `.up.sql` and `.down.sql`
- Use transactions where possible
- Test migrations on dev before production
- Never modify applied migrations (create new ones)

---

## API Design

### REST API Guidelines

**Echo Framework:**
```go
e := echo.New()
e.Use(middleware.Logger())
e.Use(middleware.Recover())

v1 := e.Group("/api/v1")
v1.POST("/messages", controller.SendMessage, JWTMiddleware)
v1.GET("/messages/:id", controller.GetMessage, JWTMiddleware)
```

**Rules:**
- Use versioned endpoints: `/api/v1/resource`
- Follow RESTful conventions (GET, POST, PUT, DELETE)
- Return JSON responses with appropriate status codes:
  - 200 OK (success with body)
  - 201 Created (resource created)
  - 204 No Content (success without body)
  - 400 Bad Request (validation error)
  - 401 Unauthorized (authentication required)
  - 403 Forbidden (insufficient permissions)
  - 404 Not Found (resource not found)
  - 500 Internal Server Error (unexpected error)
- Use request models with validation tags
- Extract context from Echo: `ctx.Request().Context()`

### gRPC Guidelines

**Proto Definition:**
```protobuf
service SubscriptionService {
  rpc IsActiveSubscription(IsActiveRequest) returns (IsActiveResponse);
}
```

**Implementation:**
```go
type SubscriptionServer struct {
    pb.UnimplementedSubscriptionServiceServer
    service interfaces.SubscriptionService
}
```

**Rules:**
- Define services in `.proto` files
- Generate code with protoc and Makefile
- Store protos in `internal/infrastructure/proto/`
- Implement server interfaces with proper error handling
- Use interceptors for cross-cutting concerns (auth, logging)
- Return gRPC status codes with details

---

## Testing Architecture

### Test Organization

Place tests next to implementation:
```
services/
├── message_service.go
└── message_service_test.go
```

### Table-Driven Tests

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
        {
            name: "repository error",
            cmd:  commands.SendMessageCommand{ChatID: chatID, Content: "Hello"},
            mockFn: func(m *mocks.MessageRepository) {
                m.On("Create", mock.Anything, mock.Anything).Return(errors.New("db error"))
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            repo := new(mocks.MessageRepository)
            tt.mockFn(repo)
            
            service := NewMessageService(repo, logger)
            got, err := service.SendMessage(context.Background(), tt.cmd)
            
            if (err != nil) != tt.wantErr {
                t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
            }
            // Additional assertions
        })
    }
}
```

### Testing Rules

- **Write tests for business logic**
- **Use table-driven tests for multiple scenarios**
- **Mock external dependencies (repositories, gateways)**
- **Test error paths, not just happy paths**
- **Use interfaces for dependency injection to enable mocking**
- **Keep tests fast (no real DB, no network calls)**
- **Use `testify/mock` or similar for mocking**

---

## Configuration Management

### Environment-Based Config

```go
type Config struct {
    AppEnv      string
    DBHost      string
    DBPort      int
    DBUser      string
    DBPassword  string
    DBName      string
    LogLevel    string
}

func LoadConfig() (*Config, error) {
    return &Config{
        AppEnv:     os.Getenv("APP_ENV"),
        DBHost:     os.Getenv("DB_HOST"),
        DBPort:     getEnvAsInt("DB_PORT", 5432),
        // ...
    }, nil
}
```

### Configuration Rules

- **Use environment variables for all configuration**
- **Validate configuration at startup**
- **Provide sensible defaults where appropriate**
- **Never commit secrets to version control**
- **Separate configs per environment (local, staging, production)**
- **Use `.env` files for local development only**

---

## Summary

When working on this codebase:

1. **Follow Clean Architecture**: Keep layers separated, dependencies pointing inward
2. **Use dependency injection**: Constructor-based, return interfaces
3. **Handle errors properly**: Use AppError with context, wrap underlying errors
4. **Log with context**: Use UnifiedLogger with structured fields
5. **Test thoroughly**: Unit tests with mocks, table-driven tests
6. **Keep domain pure**: No external dependencies in domain layer
7. **Document exported APIs**: Clear godoc comments on public functions
8. **Repository pattern**: Interfaces in domain, implementations in infrastructure
9. **Wire in main.go**: All dependency injection happens at application startup
