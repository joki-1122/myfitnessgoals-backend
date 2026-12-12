# Payments & Subscriptions

> **Status**: Mandatory — applies to every endpoint, DTO, and notification that could carry payment data
>
> **Audience**: All developers and AI assistants

## Rule

**Payment flows are web-only.** Mobile clients must never receive payment, subscription, or billing data. They receive a single signal — "Action Required" — and the user completes payment on web.

Concretely:

1. No mobile-facing endpoint may return Stripe identifiers (`stripe_customer_id`, `stripe_subscription_id`, `stripe_price_id`, `stripe_payment_id`), **app subscription** amounts, currency, invoice URLs, plan internals, billing history, period boundaries with monetary meaning, or any field whose presence reveals the user's payment state. *This is about the viewer's own Stripe billing for the app — not money in general. Trainer portfolio pricing (a coach's advertised session/month rates) is explicitly out of scope; see [Scope](#scope--what-counts-as-payment-data).*
2. Subscription management endpoints (`/api/v1/subscriptions/{create,plans,status,client-limit}`) must return `404` to mobile callers — they do not exist from the mobile client's perspective.
3. When the subscription middleware blocks a mobile request, the response must be masked to a generic `403 Forbidden` with the `X-Account-Review: required` header. The mobile app reads that header to render the "Action Required" prompt. The body must not contain `subscription_required_or_expired` or any payment-specific code.
4. Trainers with admin-granted free access (`Account.HasFreeAccess = true`) bypass the middleware entirely and never see the action-required signal. They also never see payment data — their subscription status is reported as plain `{plan: "pro", subscription_status: "active"}` with no Stripe fields populated.
5. Push notifications about payments may only carry **localization keys**, never amounts or Stripe IDs.

## Scope — what counts as "payment data"

This rule governs **Stripe-derived billing and subscription state**: the user's plan, subscription status, billing amounts, invoices, period boundaries with monetary meaning, Stripe identifiers, and any "you must pay" signal. That data is web-only because it triggers Apple's IAP requirement (see *Why* below).

**Not in scope — these are NOT payment data and may appear on mobile-reachable DTOs:**

- **Trainer portfolio pricing** — `price_per_session`, `price_per_month`, `price_currency` on a trainer's profile. These are the coach's *advertised rates*, set freely by the trainer as marketing copy. They are not a checkout, not a digital-goods purchase, and not tied to the viewer's Stripe state. They are already served **unauthenticated** on the public portfolio endpoints (`GET /api/v1/trainers/:id/portfolio`, `GET /api/v1/trainers/by-slug/:slug/portfolio`) and the embedded `portfolio_preview` on the trainers list. Do not gate them on `IsMobile`.

Litmus test: *does this field reveal the viewer's own subscription/billing state, or come from Stripe?* If yes → web-only. If it's public, trainer-authored advertising (or any other non-Stripe content that happens to mention money), it is out of scope.

> **Reviewer note — known false positive.** A trainer's portfolio price (`price_per_session`, `price_per_month`, `price_currency`) on a portfolio DTO is **not** a payments violation. It is the coach's advertised rate for their own services, not the app's subscription price, carries no Stripe identifier, and is already public/unauthenticated. Seeing a `price`/`currency` field on a mobile-reachable DTO is necessary-but-not-sufficient to flag — confirm it actually derives from the viewer's Stripe subscription before raising it. Portfolio pricing does not.

## Why

Apple's App Store guidelines require that any in-app purchase of digital goods or subscriptions use Apple's In-App Purchase system (with the 30% / 15% commission). The moment our mobile app surfaces a price, a plan name with cost, a checkout link, or even a payment-required error code, we are exposing ourselves to that requirement — and to rejection at review.

By keeping the mobile binary completely ignorant of payment internals:
- Apple has no purchase flow to gate.
- We use Stripe directly on web and keep 100% of the revenue.
- A leaked Stripe ID or amount in an API response is treated as a security incident, not a UX bug — fix it immediately.

## How

### Mobile detection

`contextutils.IsMobile(ctx)` (in `internal/infrastructure/utils/context_utils.go`) returns true only when the request `User-Agent` is exactly `mobile-app (iOS)` or `mobile-app (Android)`. The header is captured by middleware and stashed on the request context. **This is the single source of truth for "is this caller mobile?"** — do not invent parallel checks.

### Blocking subscription endpoints

Every subscription controller handler must early-return a not-found error for mobile callers:

```go
if contextutils.IsMobile(ctx) {
    return apperrors.NewNotFoundError(
        apperrors.ErrAccountNotFound,
        "resource_not_found",
    )
}
```

See `api/controllers/subscription_controller.go` for the canonical pattern (applied to `getStatus`, `createSubscription`, `getPlans`, `getClientLimit`). The `webhook` handler is server-to-server (Stripe signature) and does not need the mobile gate.

### Masking the payment-required error on mobile

`api/middleware/global_error_middleware.go` rewrites any `PaymentRequiredError` to a generic `403` for mobile callers:

```go
if shouldMaskMobileError(ctx, appError) {
    statusCode = http.StatusForbidden
    c.Response().Header().Set("X-Error-Code", "FORBIDDEN")
    c.Response().Header().Set("X-Account-Review", "required")
    return c.JSON(statusCode, &apperrors.ProblemDetails{
        Type:   "https://api.myfitnessgoals.app/errors/FORBIDDEN",
        Title:  "Forbidden",
        Status: statusCode,
        Detail: "Forbidden",
        Code:   "FORBIDDEN",
        // ...
    })
}
```

The mobile app keys off `X-Account-Review: required` to render the prompt. If you introduce a new payment-related error type, route it through the same mask — never let `subscription_required_or_expired`, `PAYMENT_REQUIRED`, or any payment-specific code reach a mobile client.

### Free-access trainers

`SubscriptionService.CheckIsSubscriptionActive` returns `true` immediately when `Account.HasFreeAccess` is set, so the middleware passes through and the trainer behaves like any active user. In `GetSubscriptionStatus` (web-only), the response for a free-access trainer is shaped to look like a plain active Pro subscription — no Stripe IDs, no `current_period_end`, no upgrade hint:

```go
case me.HasFreeAccess:
    dto.Plan = "pro"
    dto.SubscriptionStatus = "active"
    dto.IsActive = true
// ...
if me.HasFreeAccess {
    dto.RequiresUpgrade = false
}
```

When adding new fields to subscription/billing DTOs, branch on `HasFreeAccess` first and either omit the field or return a neutral value. Never expose Stripe metadata to comp accounts.

### Client-limit enforcement on downgrade (grace policy)

Each plan has an active-client ceiling (`valueobjects.MaxClients`: free 3, starter 10, pro 25, business 50, elite 75). When a trainer downgrades to a lower tier — or cancels back to Free — their active client count can exceed the new ceiling. **Enforcement is forward-only: existing contracts are grandfathered indefinitely; only *new* accepts are gated.** There is no expiring timer and no automatic suspension — the "grace period" is the permanent guarantee that a trainer never loses access to clients they already have.

Concretely, for an over-limit trainer:

1. **Existing clients stay fully accessible — forever.** Nothing is suspended, downgraded, or removed. `CheckIsSubscriptionActive` never counts contracts (`TestSubscriptionService_CheckIsSubscriptionActive_DoesNotCountContracts`), so the trainer keeps full app access (`IsActive = true`).
2. **New training contracts are blocked.** `TrainingContractService.enforceTrainerClientLimit` returns `ErrClientLimitReached` (a `409`) when `activeCount >= MaxClients(plan)` at accept time. This is the only hard gate.
3. **The over-limit state is surfaced as an advisory signal**, not a block: `GetSubscriptionStatus` sets `RequiresUpgrade = activeCount > MaxAllowedClients` so the frontend can show an upgrade prompt. `GetTrainerClientLimit` returns the same `{plan, current_client_count, max_allowed}` for finer-grained UI.
4. **`HasFreeAccess` (admin-granted) trainers bypass all of the above** — never gated, never shown `RequiresUpgrade` (they cannot upgrade anyway). Branch on `HasFreeAccess` first.

The trainer leaves the over-limit state by upgrading again or by their active count dropping below the new ceiling through normal churn (contracts ending/cancelled). We deliberately do **not** auto-suspend excess clients: forcibly severing a trainer↔client relationship destroys data the client depends on and is a trust/support hazard. If a time-boxed, suspension-based grace period is ever required, it is a net-new feature (downgrade timestamp + cron + suspension/reactivation semantics) and must be specced separately — it is not the current behaviour.

### Mobile-safe DTOs

DTOs the mobile app can legitimately receive (`TrainerDto`, `ClientDto`, sync payloads) must not contain any payment field — not even `has_free_access`, `plan`, or `subscription_status`. Billing fields live exclusively in DTOs gated to web/admin:

| DTO | Audience | Payment fields allowed |
|-----|----------|------------------------|
| `TrainerDto`, `ClientDto` | mobile + web | none |
| `SubscriptionStatusDTO` | web only (mobile gets 404) | plan name, status, booleans, period end |
| `PlanDTO`, `TrainerClientLimitDTO` | web only (mobile gets 404) | amount, currency, limits |
| `AdminTrainerDto` | admin only (`RequireAdmin`) | full subscription + last payment |

"Payment fields" here means **Stripe-derived billing/subscription** data (see *Scope*). Trainer portfolio pricing (`price_per_session`/`price_per_month`/`price_currency`) is public advertising data, not payment data — `TrainerDto.portfolio_preview` may carry it on mobile, and `PublicTrainerProfileDto` already does so unauthenticated.

If you need to add a payment-adjacent field, ask: *which of these DTOs does it belong on, and is that DTO reachable from mobile?* If it could leak to mobile, the answer is no — create or extend an admin/web-only DTO.

### Push notifications about payments

`PushSync` payloads carry **localization keys**, not data. See `SubscriptionService.notifyPayment` (`subscription_service.go:~640`) — it sends `KeyPaymentSuccessfulTitle` / `KeyPaymentFailedTitle`, not the amount or transaction ID. Follow that pattern for any new payment-triggered notification.

## Checklist

When touching code that handles money, plans, Stripe, or trainer access:

1. Does the response leave the server through a mobile-reachable path?
   - If yes, it must contain zero **Stripe-derived billing/subscription** fields (see *Scope*). Trainer portfolio pricing is not one of these — do not flag it.
   - If unsure, grep for the DTO type and trace every controller that emits it.
2. Are you adding a new error code that means "user must pay"?
   - Route it through `shouldMaskMobileError` so mobile sees `403 + X-Account-Review: required`.
3. Are you adding a new subscription-management endpoint?
   - First line of the handler: `if contextutils.IsMobile(ctx) { return NewNotFoundError(...) }`.
   - Add it to `subscriptionSkipExactRoutes` in `RequireSubscription` if the endpoint itself must be reachable to free trainers.
4. Are you branching on subscription state?
   - Check `HasFreeAccess` first and short-circuit. Comp trainers must never see "upgrade" prompts, Stripe IDs, or period-end dates.
5. Are you sending a push or sync notification about a payment event?
   - Pass localization keys (e.g. `localization.KeyPaymentSuccessfulTitle`). Never interpolate amounts or IDs into the title/body.
6. Are you serializing a `Subscription` or `Payment` domain entity directly?
   - Stop. Map it to a DTO first. The entities carry `stripe_*` json tags for repository round-tripping; they are not safe to emit on any controller response.

## Related

- [sync-notifications.md](sync-notifications.md) — sync payloads must remain payment-free
- [core/architecture.md](../core/architecture.md) — Payment / Subscription gateway interfaces
