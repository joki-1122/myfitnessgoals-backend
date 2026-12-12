# Last Active — Frontend Integration Reference

Backend reference for issue **#235 / web #122**. This documents the **actual API
contract** the backend exposes for `last_active_at`. The backend is the source of
truth — build the web client against what is described here, not against assumptions.

> TL;DR of corrections to earlier FE assumptions:
> - The field is **`last_active_at`**, not `last_active`.
> - It is **never null** — always an ISO-8601 timestamp. There is no "Never" state to handle.
> - Server-side sort is **`?sort=last_active`** (a single value, ascending only). There is no `sort_by` / `order` pair.

---

## 1. Field name & shape

| | |
|---|---|
| JSON key | `last_active_at` |
| Type | string, ISO-8601 / RFC3339, UTC (e.g. `"2026-06-03T08:14:22Z"`) |
| Nullable | **No.** Always present with a real timestamp. |

**Why it is never null:** every account is seeded with `last_active_at = created_at`
at registration, and existing accounts were backfilled in the migration. So you never
get `null` and never need a "Never active" branch.

**Rendering "never returned since signup":** if you want to show that a user signed up
but never came back, compare the two timestamps the API already gives you:

```ts
const neverReturned = row.last_active_at === row.created_at;
// render "Joined, not yet active" vs relative time like "3 days ago"
```

Do relative formatting (`"2 hours ago"`) on the client. The backend only sends the
absolute UTC timestamp.

---

## 2. Where the field lives, per endpoint

### Admin — clients table
`GET /api/v1/admin/clients` (admin auth)

Each row in the paginated `items[]` now includes `last_active_at`:

```jsonc
{
  "id": "…",
  "first_name": "Alex",
  "last_name": "Lifter",
  "email": "alex@example.com",
  "assigned_trainer_id": "…",
  "assigned_trainer_name": "Jane Coach",
  "additional_trainers_count": 1,
  "last_active_at": "2026-06-03T08:14:22Z"   // ← new, always present
}
```

### Admin — trainers table
`GET /api/v1/admin/trainers` (admin auth)

Each row in `items[]` includes `last_active_at` (alongside the existing admin-only
fields like `email`, `plan`, `last_payment_at`):

```jsonc
{
  "id": "…",
  "first_name": "Jane",
  "email": "jane@example.com",
  "plan": "pro",
  "last_payment_at": "2026-05-20T10:00:00Z",
  "last_active_at": "2026-06-02T19:40:00Z"   // ← new, always present
}
```

### Trainer — their assigned clients
`GET /api/v1/trainingcontract` (trainer auth)

**Answer to "where is it nested": it is on the embedded `client` object**, only.

```jsonc
{
  "id": "…",
  "client_id": "…",
  "trainer_id": "…",
  "contract_status": "active",
  "client": {
    "id": "…",
    "first_name": "Alex",
    "last_active_at": "2026-06-03T08:14:22Z"   // ← only present in trainer context
  }
}
```

**Important visibility rule:** `client.last_active_at` is included **only when a trainer
calls this endpoint**. It is deliberately omitted (the key is absent, not null) when:
- a **client** calls `/trainingcontract` (they receive the `trainer` object, not a `client` object), and
- the **mobile sync** payload serializes clients/contracts.

So a client can never see their own `last_active_at`, and it never reaches the mobile
sync feed. This is by design (engagement data is trainer/admin-only). Don't rely on it
being present outside the trainer view.

---

## 3. Sorting (server-side)

Admin lists are server-paginated, so to "surface inactive users" across **all** pages
you must sort on the server.

| Endpoint | Server-side sort | Param |
|---|---|---|
| `GET /api/v1/admin/clients` | ✅ | `?sort=last_active` / `?sort=last_active_desc` |
| `GET /api/v1/admin/trainers` | ✅ | `?sort=last_active` / `?sort=last_active_desc` |
| `GET /api/v1/trainingcontract` (trainer list) | ❌ not server-side | sort the current page client-side |

**Contract:**
- Param is a single value (not `sort_by`, and there is no separate `order` param):
  - **`sort=last_active`** — ascending = most dormant first, i.e. the users you most
    want to re-engage are at the top of page 1. This is the retention use case the
    feature exists for.
  - **`sort=last_active_desc`** — descending = most recently active first.
- Omit the param (or send any other value) to keep the existing default order
  (clients: newest first; trainers: newest first).
- Ordering is stable across pages: equal timestamps are tie-broken by row id on the
  server, so paginating while sorted never shows duplicates or skips rows.

```
GET /api/v1/admin/clients?page=1&page_size=25&sort=last_active
GET /api/v1/admin/trainers?page=1&page_size=25&sort=last_active_desc
```

**Trainer client list:** the trainer's contract list is small (their own clients), so it
is not server-sorted. Sort the current page client-side on `client.last_active_at`.

---

## 4. How the value updates (so the data makes sense)

- **Login** bumps `last_active_at` immediately.
- Any authenticated request from a client/trainer bumps it, but **throttled to at most
  once per ~15 minutes per user**. So the value can lag real activity by up to ~15 min —
  this is intentional (avoids write amplification) and is irrelevant at dashboard
  granularity ("2 hours ago", "3 days ago").
- Admin requests do **not** bump anyone's `last_active_at`.
- The write is fire-and-forget and never affects `updated_at`, so it does not trigger
  mobile re-sync.

---

## 5. Quick checklist for the web client

- [ ] Read `last_active_at` (not `last_active`); treat it as a required string.
- [ ] Remove any "Never" / null-handling; use `last_active_at === created_at` if you want a "never returned" label.
- [ ] Admin clients & trainers: add a "Last Active" column; for the inactive-first sort use `?sort=last_active`.
- [ ] Trainer client list: read `contract.client.last_active_at`; sort current page client-side.
- [ ] Format relative time client-side from the UTC timestamp.
