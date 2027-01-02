CREATE TABLE IF NOT EXISTS webinar_series (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    slug TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    cover_url TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_webinar_series_tenant ON webinar_series (tenant_id);

CREATE TABLE IF NOT EXISTS webinars (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    slug TEXT NOT NULL,
    series_id TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    subtitle TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    cover_url TEXT NOT NULL DEFAULT '',
    thumbnail_url TEXT NOT NULL DEFAULT '',
    timezone TEXT NOT NULL DEFAULT 'UTC',
    starts_at TIMESTAMP NOT NULL,
    ends_at TIMESTAMP NOT NULL,
    status TEXT NOT NULL,
    capacity INTEGER NOT NULL DEFAULT 0,
    price_cents BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'BRL',
    hosts_json TEXT NOT NULL DEFAULT '[]',
    materials_json TEXT NOT NULL DEFAULT '[]',
    registration_url TEXT NOT NULL DEFAULT '',
    live_url TEXT NOT NULL DEFAULT '',
    replay_url TEXT NOT NULL DEFAULT '',
    expired_url TEXT NOT NULL DEFAULT '',
    live_redirect_at TIMESTAMP NULL,
    replay_redirect_at TIMESTAMP NULL,
    replay_expires_at TIMESTAMP NULL,
    reminders_json TEXT NOT NULL DEFAULT '[]',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_webinars_tenant_series ON webinars (tenant_id, series_id);
CREATE INDEX IF NOT EXISTS idx_webinars_tenant_status ON webinars (tenant_id, status);

CREATE TABLE IF NOT EXISTS webinar_registrations (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    webinar_id TEXT NOT NULL,
    series_id TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    email TEXT NOT NULL,
    name TEXT NOT NULL,
    phone TEXT NOT NULL DEFAULT '',
    contact_id TEXT NOT NULL DEFAULT '',
    utm_source TEXT NOT NULL DEFAULT '',
    utm_medium TEXT NOT NULL DEFAULT '',
    utm_campaign TEXT NOT NULL DEFAULT '',
    answers_json TEXT NOT NULL DEFAULT '{}',
    paid_cents BIGINT NOT NULL DEFAULT 0,
    checked_in_at TIMESTAMP NULL,
    replay_viewed_at TIMESTAMP NULL,
    watch_seconds INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, webinar_id, email)
);

CREATE INDEX IF NOT EXISTS idx_webinar_registrations_webinar ON webinar_registrations (tenant_id, webinar_id, status);

CREATE TABLE IF NOT EXISTS webinar_feedbacks (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    webinar_id TEXT NOT NULL,
    registration_id TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    rating INTEGER NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_webinar_feedbacks_webinar ON webinar_feedbacks (tenant_id, webinar_id);

CREATE TABLE IF NOT EXISTS webinar_reminder_dispatches (
    tenant_id TEXT NOT NULL,
    webinar_id TEXT NOT NULL,
    reminder_key TEXT NOT NULL,
    channel TEXT NOT NULL DEFAULT '',
    template TEXT NOT NULL DEFAULT '',
    scheduled_at TIMESTAMP NOT NULL,
    dispatched_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, webinar_id, reminder_key)
);
