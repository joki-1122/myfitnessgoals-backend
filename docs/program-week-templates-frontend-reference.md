# Program Week Templates — Frontend Integration Reference

Backend reference for the program/scheduling overhaul on `epic/scheduled-programs`. This documents the **actual API contract** the backend now exposes for programs, assignments, and scheduled sessions. Build against what's described here, not against the old shape.

> TL;DR of breaking changes:
> - `Program.routine_ids` (flat, ordered) is **gone**. Programs are now `week_templates[]`, each a weekday → routine/rest map.
> - **Weekday numbering is `0=Sunday .. 6=Saturday`** (Go's `time.Weekday`), not ISO (`1=Monday..7=Sunday`). Get this wrong and every day will render off-by-one-ish.
> - Rest days are **implicit** — you only send a day row for a weekday that trains, or one you want to leave a note on. No row = rest, no note.
> - `ScheduleProgramRequest.weekdays` is **gone**. The client no longer picks training days — the program's `week_templates` supply them. Only `start_date` + `client_timezone` remain.
> - `ProgramAssignment.selected_weekdays` is **gone**, replaced by `weekday_overrides[]` (the client's day-shift, e.g. "Fri → Sat").
> - Two new endpoints: `POST /api/v1/programs/:id/duplicate` and `PATCH /api/v1/program-assignments/:id/move-day`.

---

## 1. Weekday numbering — read this first

Every `weekday` field in this API (program days, weekday overrides) uses Go's `time.Weekday`:

| 0 | 1 | 2 | 3 | 4 | 5 | 6 |
|---|---|---|---|---|---|---|
| Sun | Mon | Tue | Wed | Thu | Fri | Sat |

This is **not** ISO-8601 (where Monday=1, Sunday=7). If you're using `date-fns`/`Date.getDay()` on the web, you're already in luck — JS's native `Date.getDay()` uses this exact same `0=Sunday` convention, so you can pass it straight through without conversion. Just double-check any ISO-weekday library (`luxon`, `dayjs` with the ISO plugin) before wiring it up.

---

## 2. Program shape

### `GET /api/v1/programs/:id`, `GET /api/v1/programs` (paginated), and the body of create/update/assign/duplicate responses

```jsonc
{
  "id": "…",
  "title": "Push Pull Legs",
  "description": "12-week strength block, deload every 4th week",   // new, optional, omitted when not set
  "user_id": null,          // null = trainer's reusable master template; set = a client's private copy
  "created_by": "…",
  "duration_weeks": 8,
  "assignment_id": "…",     // only present on the assign-to-client response
  "week_templates": [       // ← replaces the old flat "routines" array
    {
      "id": "…",
      "week_index": 0,          // 0-based position in the repeating pattern — NOT a calendar week number
      "label": "Accumulation",  // optional, omitted when not set
      "days": [
        { "id": "…", "weekday": 1, "slot_type": "routine", "routine_id": "…", "notes": null },
        { "id": "…", "weekday": 3, "slot_type": "routine", "routine_id": "…" },
        { "id": "…", "weekday": 5, "slot_type": "routine", "routine_id": "…" },
        { "id": "…", "weekday": 2, "slot_type": "rest", "notes": "Optional 20 min walk" }
      ]
      // Tuesday (2) has an explicit rest row only because it carries a note.
      // Sunday (0), Thursday (4), Saturday (6) have NO row at all — implicit rest.
    }
  ],
  "created_at": "…",
  "updated_at": "…",
  "deleted_at": null
}
```

**Key points:**
- `week_templates` is ordered by `week_index`, not necessarily by array position from the server, but in practice the server always returns it pre-sorted — don't re-sort defensively, but don't rely on position === index either; use `week_index` if you need it.
- **`duration_weeks` no longer has to equal `week_templates.length`.** If there are fewer templates than weeks, they **cycle**: week `n` (0-based calendar week within the block) uses `week_templates[n % week_templates.length]`. One template = the same week repeats for the whole block (the common case). Two templates = alternating A/B/A/B. `duration_weeks === week_templates.length` = a fully bespoke week-by-week program.
- A day row's absence means rest. Don't render "7 rows, some marked rest" from the API — render training days from the array, and treat every weekday not present as rest in your UI model.
- `slot_type` is `"routine"` or `"rest"`. A `"routine"` row always has a non-null `routine_id`. A `"rest"` row's `routine_id` is always `null`/absent — it only exists in the array to carry `notes`.

### Create / Update request body

`POST /api/v1/programs/create`, `PATCH /api/v1/programs/:id`

```jsonc
{
  "title": "Push Pull Legs",
  "description": "12-week strength block, deload every 4th week",  // optional
  "client_id": null,           // create only; optional, for authoring directly for a client
  "duration_weeks": 8,
  "week_templates": [
    {
      "label": "Accumulation",  // optional
      "days": [
        { "weekday": 1, "slot_type": "routine", "routine_id": "…" },
        { "weekday": 3, "slot_type": "routine", "routine_id": "…" },
        { "weekday": 5, "slot_type": "routine", "routine_id": "…" },
        { "weekday": 2, "slot_type": "rest", "notes": "Optional 20 min walk" }
      ]
    }
  ]
}
```

**Validation the backend enforces (client-side, mirror these for fast feedback):**
- At least 1 week template.
- Within a week template: no two rows with the same `weekday`.
- `slot_type: "routine"` rows must include `routine_id`. `slot_type: "rest"` rows must **not** include `routine_id`.
- Across the **whole program** (all week templates combined), at least one `routine` row must exist — a program can't be 100% rest. A single week template *can* be all-rest (a deload week) as long as some other week in the pattern trains.
- `duration_weeks >= 1`.

A validation failure returns the existing error envelope (`code`, `message`, `details`) — new error codes/keys are all under the existing `VAL_*`/`BIZ_*` prefixes, no new HTTP status shapes to handle.

---

## 3. Assigning and scheduling — what changed in the flow

The assign step (`POST /api/v1/programs/:id/assign`) is **unchanged** — same request, same response shape (a `ProgramDto` with `assignment_id` set), just carrying `week_templates` instead of `routines` now.

**The schedule step lost a field.** `POST /api/v1/program-assignments/:id/schedule`:

```diff
 {
   "start_date": "2026-08-03",
-  "weekdays": [1, 3, 5],
   "client_timezone": "Europe/Zagreb"
 }
```

The client no longer picks which days they train — the program's `week_templates` already say that. The UI step that used to say "pick your training days" should be removed from the schedule flow entirely; all that's left to collect is a start date (+ timezone, usually inferred from the device).

Response shape (`ProgramAssignmentDto`) also changed:

```diff
 {
   "id": "…",
   "program_id": "…",
   "client_id": "…",
   "trainer_id": "…",
   "status": "active",
   "start_date": "2026-08-03",
-  "selected_weekdays": [1, 3, 5],
+  "weekday_overrides": [],
   "client_timezone": "Europe/Zagreb",
   "sessions_generated": 24,
   "updated_at": "…",
   "deleted_at": null
 }
```

`weekday_overrides` is empty until the client uses the new move-day feature below. `sessions_generated` is reused for two different meanings depending on which endpoint returned it — on `/schedule` it's the count of sessions created; on `/move-day` (below) it's the count of future sessions that got shifted. Don't treat it as "current total session count" on either call.

---

## 4. New: move a training day (`PATCH /api/v1/program-assignments/:id/move-day`)

Lets a client (or their trainer) shift one standing training weekday to a different weekday for the rest of the block — e.g. the trainer set Mon/Thu/Fri, but the client's Friday doesn't work, so they move it to Saturday. This is a **standing** change (applies every remaining week), not a one-off — one-off single-session moves still go through the existing reschedule endpoint (`PATCH /api/v1/scheduled-sessions/:id/reschedule`), which is unaffected by any of this.

**Request:**
```json
{ "from_weekday": 5, "to_weekday": 6 }
```
(5 = Friday, 6 = Saturday)

**Response:** a `ProgramAssignmentDto`, same shape as `/schedule`'s response, with `weekday_overrides` now populated:

```jsonc
{
  "id": "…",
  // …
  "weekday_overrides": [
    { "from_weekday": 5, "to_weekday": 6 }
  ],
  "sessions_generated": 8   // number of future sessions that were shifted by this call
}
```

**Rules to build UI around (server-enforced, worth mirroring for immediate feedback):**
- Only works on an **active** (already-scheduled) assignment.
- `from_weekday` must currently be a training day (in the program's pattern, accounting for any prior overrides).
- `to_weekday` must **not** currently be a training day in *any* week template of the program — this is checked conservatively across the whole pattern, not just the calendar week that happens to be active right now, so a move can never later collide when a different week template becomes active.
- Moving a day back onto its own original weekday clears the override (so `weekday_overrides` can shrink back to `[]`).
- Only future, still-`planned` sessions are shifted — anything already `done`, or in the past (missed), is left alone as history.
- Moving to an **earlier** weekday never puts a session on a day that has already passed. Example: on a Thursday, moving Friday to Monday leaves this week's Friday session where it is; the move applies from next week.

If you're building a "which days does this client train" UI element anywhere (trainer dashboard, client home screen), it needs to resolve `week_templates` **through** `weekday_overrides` to show the true effective schedule — don't render the raw template weekdays if overrides exist.

---

## 5. New: duplicate a program (`POST /api/v1/programs/:id/duplicate`)

"Save as new template." Only works on the trainer's own reusable master templates (`user_id: null`), not a client's assigned copy — calling it on an assigned copy returns a 403.

**Request** (body optional):
```json
{ "title": "PPL v2" }
```
Omit `title` (or send `{}`) and the server defaults it to `"<original title> (Copy)"`.

**Response:** a full `ProgramDto` for the new, independent template (new `id`, new `week_templates`/day ids, same routine references, same structure as the source).

---

## 6. Scheduled session — new field

`ScheduledSessionDto` (used in the calendar/session list views, and in the reschedule response) gained `notes`:

```jsonc
{
  "id": "…",
  "assignment_id": "…",
  "routine_id": "…",
  "scheduled_date": "2026-08-10",
  "status": "planned",
  "notes": "Deload — go light",   // new, optional, omitted when the day had no note
  "completed_workout_id": null,
  "original_date": null,
  "updated_at": "…",
  "deleted_at": null
}
```

This is a **snapshot** of the program day's note at the moment the session was generated — if a trainer edits the master template's notes later, already-generated sessions keep their original note (same reasoning as why editing a template never disturbs an already-assigned client's routines). If you're showing "coach's note for today" on a workout screen, read it from the session, not by looking the day back up in the program.

---

## 7. Session reminders — no FE work required

There's now a daily push notification ("Workout tomorrow" / localized) sent to clients with a session scheduled for the next day, in their own timezone. This is entirely server-driven (a cron job) — no new endpoint, no new sync target beyond the existing program sync. If you want the push to deep-link somewhere, it currently rides the existing `sync_programs` action, same as other program-related pushes — talk to backend if you need a dedicated action/target for a specific deep link.

---

## 8. Migration checklist

- [ ] Remove any "pick training weekdays" step from the schedule-a-program flow — it's gone from the request.
- [ ] Rebuild the program editor around `week_templates[].days[]` instead of an ordered routine list — add a day-of-week grid (`0=Sun..6=Sat`), let the trainer assign a routine per day, leave the rest implicit.
- [ ] Support multiple week templates in the editor if you want to expose periodization (optional for v1 — a single template is a fully valid, simpler program).
- [ ] Add a `description` field (program-level) and `notes` field (per-day) to the editor if you want to surface the new free-text fields.
- [ ] Replace any UI reading `program_assignment.selected_weekdays` with logic that resolves `program.week_templates` through `program_assignment.weekday_overrides`.
- [ ] Add the "move this day" affordance somewhere reachable from the client's schedule/calendar view, calling the new move-day endpoint.
- [ ] Add a "Duplicate" action to the trainer's program library, calling the new duplicate endpoint.
- [ ] Read `scheduled_session.notes` wherever you render a specific day's workout, if you want to surface coach notes.
- [ ] Convert any weekday constants/enums in your codebase to the `0=Sunday..6=Saturday` convention if they aren't already — check this carefully if you have an existing ISO-weekday utility in play.

---

## 9. Listing and cancelling assignments

### `GET /api/v1/clients/:clientId/program-assignments?page=1&page_size=10`

A client's program assignments, newest first, in the usual paginated shape (`items`, `page`, `page_size`, `total_items`, `total_pages`). Each item is a `ProgramAssignmentDto` (same shape as `/schedule`'s response, `training_maxes` included). `page_size` is capped at 100.

Each item also carries `program_title` and `program_duration_weeks`, so the list can be shown without a `GET /programs/:id` per row. Only this endpoint fills them; they're omitted elsewhere. They still come through when the program was deleted later.

- A **trainer** gets only the assignments *they* made for that client, including past (`completed` / `cancelled`) ones, so no active contract is needed to see history.
- A **client** may call it with their own id and gets assignments from every trainer. Any other id returns 403.

### `PATCH /api/v1/program-assignments/:id/cancel`

No body. Ends a `pending_selection` or `active` assignment and returns the updated `ProgramAssignmentDto` with `status: "cancelled"`.

- Allowed for the assignment's trainer (even after the contract ended, so they can clean up) or the owning client.
- Every still-`planned` session of the assignment is removed (soft-deleted), past or future. They arrive in the **deleted** pass of `/sync/scheduled-sessions`, so drop them from the calendar. `done` sessions stay as history.
- Cancelling an assignment that is already `completed` or `cancelled` returns 409 `BIZ_PROGRAM_ASSIGNMENT_NOT_CANCELLABLE`.
- Sends `sync_programs` to both client and trainer.

## 10. Behaviour changes worth knowing

- **Training maxes now sync.** `PATCH /program-assignments/:id/training-maxes` bumps the assignment's `updated_at`, so the next `/sync/program-assignments` run returns the assignment with the new `training_maxes`. Before this, changed maxes never reached a device that had already synced the assignment. The endpoint now also requires an **active contract** (403 for a former trainer).
- **Deleting a workout reopens its session.** If the deleted workout completed a scheduled session, that session goes back to `status: "planned"` with `completed_workout_id: null` (so it shows as missed if its date has passed, and can be done again). A `sync_programs` push follows the usual `sync_workouts` one.

## 11. Programs finish on their own

An `active` assignment becomes `completed` once it has no session left dated today or later in the client's timezone. A server job checks every hour and sends `sync_programs` to the client and trainer. Missed sessions don't keep a program open, and they stay completable as catch-up after it's completed. QA can run the job on demand with `POST /api/v1/admin/jobs/program-completion` (admin only), which returns `{ "completed": n }`.

## 12. Program notifications

- **Missed-session alert (trainers).** Each morning (08:00 UTC) a trainer gets one push per missed session in the last 2 days, for clients they still have an active contract with. One client means "*Name* missed a scheduled session" with action `open_client`; several clients collapse into one push with action `open_clients`. The type is `client_missed_session` and trainers can turn it off in notification settings. Admin trigger: `POST /api/v1/admin/jobs/missed-session-alerts`.
- **"Your coach updated your plan" (clients) now covers programs.** It fires when the coach assigns a program, edits the client's copy, schedules it, moves a training day, reschedules a session or sets training maxes. Changes the client makes themselves don't notify them. The push uses the new action `open_program`, with `id` = the client's program copy id, and also asks for `sync_programs`. A routine that belongs to a program opens the program, not the routine.

## 13. One assignment's calendar, and locked structure

### `GET /api/v1/program-assignments/:id/sessions`

Returns that assignment's sessions as a plain array of `ScheduledSessionDto` (same shape as `/sync/scheduled-sessions`), ordered by `scheduled_date`. Deleted sessions are left out, and an empty calendar is `[]`.

- Use it to show **one client's calendar** to a trainer. A trainer's sync returns the sessions of every client, which is too much for one screen.
- Allowed for the assignment's trainer (no active contract needed, so past programs stay viewable) or the owning client. Anyone else gets 403.

### Editing a client's program after it is scheduled

`PATCH /api/v1/programs/:id` on a **client's copy** that backs an `active` assignment returns **409 `BIZ_PROGRAM_STRUCTURE_LOCKED`** if the update would change anything the calendar was generated from:
- `duration_weeks`
- the number or order of week templates
- a week's `load_modifier_percent` or `is_deload`
- any day's `weekday`, `slot_type`, `routine_id` or `notes`

Saving those would not move the generated sessions, so the calendar would silently stop matching the program.

- Still allowed: `title`, `description` and week `label`s.
- Copies in `pending_selection` (no sessions yet) and trainer templates are never locked.
- The localized message tells the trainer to edit the routine's targets, move a training day or replace the program instead. Exercise and weight changes go through the routine (`PATCH /api/v1/routines/:id`), which every upcoming session of that routine picks up.

