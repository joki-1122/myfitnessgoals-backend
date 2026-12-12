# Sync Notifications

> **Status**: Mandatory — applies to every data-mutating operation
>
> **Audience**: All developers and AI assistants

## Rule

**Every service method that creates, updates, or deletes persistent data must send a sync notification so the mobile app re-fetches the changed data.**

There are no exceptions. If a write happens, a sync notification must follow.

## Why

The mobile app uses pull-based sync. It does not poll on a timer — it waits for a Firebase silent push that tells it *which* data types to re-fetch. If you write data without sending a sync notification, the mobile app will show stale content until the user manually refreshes or restarts the app.

## How

### 1. Inject `NotificationService`

```go
type MyService struct {
    repo           repositories.MyRepository
    notificationSvc interfaces.NotificationService
    // ...
}
```

### 2. After a successful write, send a silent sync

```go
_ = s.notificationSvc.SilentSync(ctx, accountIDs, SyncClients)
```

- Ignore the error (fire-and-forget). Sync failures must not break the primary operation.
- `accountIDs` is a `uuid.UUIDs` (alias for `[]uuid.UUID`) — the user accounts whose devices should sync.

### 3. For visible notifications, use `PushSync` or `PushSyncWithIdTemplate`

```go
_ = s.notificationSvc.PushSyncWithIdTemplate(
    ctx,
    []uuid.UUID{trainerID},
    localization.KeyContractRequestedTitle,
    localization.KeyContractRequestedBody,
    contractID,
    SyncTrainingContracts,
)
```

## Available Sync Targets

Defined as constants in `services/notification_service.go`:

| Constant | Target |
|----------|--------|
| `SyncClients` | Client profiles |
| `SyncTrainers` | Trainer profiles |
| `SyncTrainingContracts` | Training contracts |
| `SyncMessages` | Chat messages |
| `SyncEmailTemplates` | Email templates |
| `SyncRoutines` | Training routines |
| `SyncWorkouts` | Workouts |
| `SyncExercises` | Exercises |
| `SyncSets` | Sets |

Pass multiple targets when a single operation affects more than one data type:

```go
_ = s.notificationSvc.SilentSync(ctx, accountIDs, SyncClients, SyncWorkouts)
```

## Checklist

When adding or modifying a service method that writes data:

1. Does the service have a `notificationSvc` field? If not, add it.
2. Is it wired in `cmd/api/main.go`? If not, pass `notificationSvc`.
3. After the successful write, call `SilentSync` (or `PushSync*` if the user should see a notification).
4. Use the correct sync target constant(s) for the data you changed.
5. If the change could affect a different user (e.g., trainer changes client data), include **their** account ID in `accountIDs`.
