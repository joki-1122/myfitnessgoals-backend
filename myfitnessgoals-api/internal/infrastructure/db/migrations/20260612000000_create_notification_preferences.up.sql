-- Retention notifications (#357, #358, #359).
--
-- notification_preferences: per-account override of a notification type's
-- default (missing row = default). Not a synced table: clients read it with
-- GET /api/v1/notification-preferences, so no sync index is needed.
--
-- notification_deliveries: one row per one-off push already sent by a
-- scheduled job (contract ending, daily summary), so a re-run
-- never notifies twice. The primary key is the claim.
--
-- pending_plan_notifications: at most one debounced "your coach updated your
-- plan" push per client, flushed once due_at passes.

CREATE TABLE IF NOT EXISTS public.notification_preferences (
    account_id        uuid        NOT NULL REFERENCES public.accounts(id) ON DELETE CASCADE,
    notification_type varchar(64) NOT NULL,
    enabled           boolean     NOT NULL,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, notification_type)
);

-- Opt-in lookup for the daily summary job.
CREATE INDEX IF NOT EXISTS idx_notification_preferences_type_enabled
    ON public.notification_preferences (notification_type)
    WHERE enabled;

CREATE TABLE IF NOT EXISTS public.notification_deliveries (
    account_id        uuid         NOT NULL REFERENCES public.accounts(id) ON DELETE CASCADE,
    notification_type varchar(64)  NOT NULL,
    dedupe_key        varchar(128) NOT NULL,
    sent_at           timestamptz  NOT NULL,
    PRIMARY KEY (account_id, notification_type, dedupe_key)
);

CREATE TABLE IF NOT EXISTS public.pending_plan_notifications (
    client_id       uuid        PRIMARY KEY REFERENCES public.accounts(id) ON DELETE CASCADE,
    trainer_id      uuid        NOT NULL,
    variant         varchar(16) NOT NULL,
    subject_type    varchar(16) NOT NULL,
    subject_id      uuid        NOT NULL,
    first_queued_at timestamptz NOT NULL,
    due_at          timestamptz NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pending_plan_notifications_due_at
    ON public.pending_plan_notifications (due_at);
