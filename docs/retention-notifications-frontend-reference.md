# Retention notifications: frontend reference

Backend for #357 (trainer updates), #358 (plan changed) and #359 (contract ending + renewal).
Lands on `dev`. This is the contract web and mobile build against.

> Not on `dev` yet (they need calendar/programs and ship with `epic/scheduled-programs`): the
> **missed-session alert** to trainers (`client_missed_session`) and plan pushes for **programs**
> (`open_program`). Build the app so these can be added later without changes (unknown types/actions
> are ignored).

## 1. Visible push payload

All new pushes are visible FCM notifications (title + body already translated to the
device language, en/hr) with this `data` map:

| key           | always | meaning |
|---------------|--------|---------|
| `action`      | yes    | Which screen to open on tap (table below). |
| `id`          | no     | The item to open. Missing for list screens. |
| `type`        | no     | Notification type (section 2). Missing for pushes that can't be turned off. |
| `syncTargets` | yes    | Comma-separated sync targets to re-fetch, same as today. |

**Unknown `action` values must fall back to today's `sync` behaviour** (re-sync only, open the app normally). Never crash on an unknown action.

| `action`                  | `id`                          | Open |
|---------------------------|-------------------------------|------|
| `open_client`             | client account id             | Trainer: that client's detail screen |
| `open_clients`            | (none)                        | Trainer: client list |
| `open_routine`            | routine id                    | Client: that routine |
| `open_training_contract`  | training contract id          | Contract detail (with Renew when allowed, section 4) |

### Pushes and who gets them

| Push | Recipient | `type` | `action` | When |
|---|---|---|---|---|
| "{client} finished a workout" | every trainer with an active contract with the client | `client_workout_completed` | `open_client` | Client creates a workout (`POST /workouts`, not CSV import; skipped if the workout started > 48 h ago) |
| "Clients gone quiet" | trainer, **opt-in** | `inactive_clients_summary` | `open_client` (one) / `open_clients` (several) | Daily 08:00 UTC, once per day, only if ≥1 active client hasn't trained in 5+ days |
| "New plan from your coach" / "Your coach updated your plan" | client | `plan_updated` | `open_routine` | Coach assigns or edits the client's routine (see 3) |
| "Contract ending soon" | trainer **and** client | `contract_ending` | `open_training_contract` | Daily 09:30 UTC, 7 days and 1 day before `end_date` (no reminder once a renewal is pending or accepted) |
| "Contract renewal requested" | the other party | (none) | `open_training_contract` (id = the **renewal**) | Someone calls renew |

`syncTargets` per push: workout → `sync_workouts`; quiet → `sync_clients`;
plan → `sync_routines,sync_exercises,sync_sets`; contract ending → `sync_training_contracts`;
renewal request → `sync_training_contracts,sync_clients`.

## 2. Notification preferences

```
GET   /api/v1/notification-preferences
PATCH /api/v1/notification-preferences   {"preferences":[{"type":"inactive_clients_summary","enabled":true}]}
```

Both return the full list for the caller's role, in display order:

```json
[{"type":"client_workout_completed","enabled":true},
 {"type":"inactive_clients_summary","enabled":false},
 {"type":"contract_ending","enabled":true}]
```

| type | role | default |
|---|---|---|
| `client_workout_completed` | trainer | on |
| `inactive_clients_summary` | trainer | **off** (opt-in) |
| `plan_updated` | client | on |
| `contract_ending` | trainer + client | on |

- PATCH only changes the listed types. A type that doesn't belong to the caller's role → **400** (`invalid_notification_type`); empty list → **400**.
- After a change the user's devices get a silent `sync_notification_preferences` → re-fetch GET.
- Preferences only affect the pushes above. Chat, contract request/accept/etc. are unchanged.

## 3. Plan changes (#358): debounce

The client is not pinged per edit. Every coach change (assign/edit a routine, add/edit/delete an exercise
or set in the client's routine) is queued per client; one push goes out **2 minutes after the last
change**, at most **10 minutes after the first**. "Assigned" wins over "updated" in the same burst.
If the routine was deleted meanwhile, nothing is sent.
The copy names the trainer when known ("„Leg day” from Marta Kos is ready"). If FCM fails, the push is retried
every 5 minutes for up to an hour.

The visible push is only the notification: the client's devices also get the usual **silent sync immediately**
on every coach change (also when the client turned `plan_updated` off), so data is never stale.

> Behaviour change: assigning a single routine used to send "New routine assigned!" with `action=sync`
> immediately. It now goes through the same debounce and arrives as `plan_updated` / `open_routine`.
> The silent `sync_routines` still arrives right away.

## 4. Contract renewal (#359)

```
POST /api/v1/trainingcontract/{training_contract_id}/renew   {"end_date":"DD-MM-YYYY"}
→ 201 TrainingContractDto (the new pending renewal)
```

- Either party of an **active** contract with an end date can ask. The renewal starts on the current
  `end_date` and must end after it.
- It is a normal **pending** contract with `renewed_from_id` = the contract it continues, and
  `initiated_by` = whoever asked. The other party accepts / rejects it with the existing
  `PATCH .../accept` / `.../reject`; the sender can `.../withdraw` it.
- On accept (#392), the old contract **stays `active`** until its end date and the renewal becomes
  **`scheduled`** (show it as "Upcoming"). On the end date the daily expiration job completes the old
  contract and activates the renewal in one transaction, with a silent sync and no "contract expired"
  push. A pair never has two active contracts. If the old contract's end date has already arrived when
  the renewal is accepted, the renewal is `active` right away and the old one `completed`.
- A scheduled renewal never counts against the trainer's client limit, and accepting a renewal of a
  still-active contract never hits it. If the old contract already **expired**, accepting the renewal
  counts as a new client (limit applies). If the old contract was **cancelled**, accepting the renewal is
  refused (400 `contract_renewal_previous_cancelled`): reject or withdraw it instead.
- `PATCH .../cancel` on a **scheduled** renewal (either party) cancels only the renewal; the old contract
  keeps running and the other party gets "Contract renewal cancelled". On an **active** contract with a
  scheduled renewal it ends both.
- At most one open (pending or scheduled) renewal per contract (enforced by a unique index).
- Errors: not active / no end date → 400 `contract_renewal_not_allowed`; not a party → 403;
  end date not after the current one → 400 `contract_renewal_end_date_invalid`;
  a renewal already pending → 409 `contract_renewal_already_pending`; already renewed → 409
  `contract_renewal_already_scheduled`. Changing the end date is refused the same way
  (`contract_end_date_change_renewal_pending` / `..._scheduled`). `detail` is localized.
- `TrainingContractDto` (REST and sync) has a nullable field **`renewed_from_id`**. The contract list
  (`GET /trainingcontract`) also sets **`renewal`** on an active contract that has a pending or scheduled
  renewal: `{id, contract_status, end_date, is_ongoing}` (omitted otherwise). Sync clients derive it from
  `renewed_from_id`. `?status=scheduled` lists upcoming renewals; `?status=active` stays running contracts only.

**Show "Renew"** on a contract when `contract_status == "active"`, it has an `end_date`, and there is no
contract with `renewed_from_id == this.id` and `contract_status` `"pending"` or `"scheduled"`. When one is
pending, show "Renewal requested" (sender) or Accept/Reject (recipient). When one is scheduled, show
"Renewed until {its end_date}" and no Renew or change-end-date action.

## 5. Admin manual triggers (QA)

`POST /api/v1/admin/jobs/inactive-clients-summaries`, `/contract-ending-reminders`
→ `{"scanned":n,"notified":n}` (`notified` = reached at least one device). Also on the web admin "Jobs / QA" tab.
The plan-change queue is flushed every minute by cron.

Scheduled pushes are sent once: if FCM fails, the "sent" mark is released and the next run retries.
"Sent" marks older than 30 days are deleted daily.
