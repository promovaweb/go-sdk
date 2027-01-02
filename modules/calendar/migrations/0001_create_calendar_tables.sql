-- 0001_create_calendar_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS calendars (
    id                   TEXT    PRIMARY KEY,
    tenant_id            TEXT    NOT NULL,
    name                 TEXT    NOT NULL,
    timezone             TEXT    NOT NULL DEFAULT '',
    owner_id             TEXT    NOT NULL DEFAULT '',
    color                TEXT    NOT NULL DEFAULT '',
    default_slot_minutes INTEGER NOT NULL DEFAULT 0,
    buffer_before_ns     BIGINT  NOT NULL DEFAULT 0,
    buffer_after_ns      BIGINT  NOT NULL DEFAULT 0,
    working_hours_json   TEXT    NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_calendars_tenant_owner
    ON calendars (tenant_id, owner_id);

CREATE TABLE IF NOT EXISTS events (
    id                TEXT      PRIMARY KEY,
    tenant_id         TEXT      NOT NULL,
    calendar_id       TEXT      NOT NULL,
    title             TEXT      NOT NULL,
    description       TEXT      NOT NULL DEFAULT '',
    location          TEXT      NOT NULL DEFAULT '',
    meeting_url       TEXT      NOT NULL DEFAULT '',
    starts_at         TIMESTAMP NOT NULL,
    ends_at           TIMESTAMP NOT NULL,
    all_day           BOOLEAN   NOT NULL DEFAULT FALSE,
    recurrence_json   TEXT      NOT NULL DEFAULT 'null',
    attendees_json    TEXT      NOT NULL DEFAULT '[]',
    participants_json TEXT      NOT NULL DEFAULT '[]',
    price_cents       BIGINT    NOT NULL DEFAULT 0,
    currency          TEXT      NOT NULL DEFAULT '',
    external_id       TEXT      NOT NULL DEFAULT '',
    external_source   TEXT      NOT NULL DEFAULT '',
    busy              BOOLEAN   NOT NULL DEFAULT TRUE,
    status            TEXT      NOT NULL DEFAULT 'confirmed',
    event_type_id     TEXT      NOT NULL DEFAULT '',
    attendance_status TEXT      NOT NULL DEFAULT '',
    rescheduled_from  TIMESTAMP NULL,
    cancel_reason     TEXT      NOT NULL DEFAULT '',
    answers_json      TEXT      NOT NULL DEFAULT '{}',
    created_by        TEXT      NOT NULL DEFAULT '',
    metadata_json     TEXT      NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_events_tenant_calendar
    ON events (tenant_id, calendar_id, starts_at);

CREATE INDEX IF NOT EXISTS idx_events_tenant_external
    ON events (tenant_id, external_source, external_id);

CREATE TABLE IF NOT EXISTS availability_blocks (
    id          TEXT      PRIMARY KEY,
    tenant_id   TEXT      NOT NULL,
    calendar_id TEXT      NOT NULL,
    kind        TEXT      NOT NULL,
    starts_at   TIMESTAMP NOT NULL,
    ends_at     TIMESTAMP NOT NULL,
    reason      TEXT      NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_availability_blocks_tenant_calendar
    ON availability_blocks (tenant_id, calendar_id, starts_at);

CREATE TABLE IF NOT EXISTS event_types (
    id                       TEXT    PRIMARY KEY,
    tenant_id                TEXT    NOT NULL,
    calendar_id              TEXT    NOT NULL,
    slug                     TEXT    NOT NULL,
    name                     TEXT    NOT NULL,
    description              TEXT    NOT NULL DEFAULT '',
    duration_ns              BIGINT  NOT NULL,
    slot_interval_ns         BIGINT  NOT NULL DEFAULT 0,
    buffer_before_ns         BIGINT  NOT NULL DEFAULT 0,
    buffer_after_ns          BIGINT  NOT NULL DEFAULT 0,
    min_notice_ns            BIGINT  NOT NULL DEFAULT 0,
    max_advance_days         INTEGER NOT NULL DEFAULT 0,
    max_bookings_per_day     INTEGER NOT NULL DEFAULT 0,
    max_bookings_per_week    INTEGER NOT NULL DEFAULT 0,
    max_seats                INTEGER NOT NULL DEFAULT 1,
    requires_confirmation    BOOLEAN NOT NULL DEFAULT FALSE,
    price_cents              BIGINT  NOT NULL DEFAULT 0,
    currency                 TEXT    NOT NULL DEFAULT '',
    questions_json           TEXT    NOT NULL DEFAULT '[]',
    default_reminders_json   TEXT    NOT NULL DEFAULT '[]',
    cancellation_min_notice_ns BIGINT NOT NULL DEFAULT 0,
    active                   BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_event_types_tenant_slug
    ON event_types (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_event_types_tenant_calendar
    ON event_types (tenant_id, calendar_id);

CREATE TABLE IF NOT EXISTS slot_holds (
    id                 TEXT      PRIMARY KEY,
    tenant_id          TEXT      NOT NULL,
    calendar_id        TEXT      NOT NULL,
    event_type_id      TEXT      NOT NULL DEFAULT '',
    held_by            TEXT      NOT NULL DEFAULT '',
    starts_at          TIMESTAMP NOT NULL,
    ends_at            TIMESTAMP NOT NULL,
    expires_at         TIMESTAMP NOT NULL,
    confirmed_event_id TEXT      NOT NULL DEFAULT '',
    created_at         TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_slot_holds_tenant_calendar
    ON slot_holds (tenant_id, calendar_id, starts_at);

CREATE TABLE IF NOT EXISTS date_overrides (
    id           TEXT    PRIMARY KEY,
    tenant_id    TEXT    NOT NULL,
    calendar_id  TEXT    NOT NULL,
    override_date TEXT   NOT NULL,
    closed       BOOLEAN NOT NULL DEFAULT FALSE,
    windows_json TEXT    NOT NULL DEFAULT '[]',
    reason       TEXT    NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_date_overrides_tenant_calendar_date
    ON date_overrides (tenant_id, calendar_id, override_date);

CREATE TABLE IF NOT EXISTS reminders (
    id        TEXT      PRIMARY KEY,
    tenant_id TEXT      NOT NULL,
    event_id  TEXT      NOT NULL,
    channel   TEXT      NOT NULL,
    fire_at   TIMESTAMP NOT NULL,
    sent_at   TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_reminders_tenant_fire
    ON reminders (tenant_id, fire_at, id);
