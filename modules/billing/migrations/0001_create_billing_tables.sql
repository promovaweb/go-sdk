-- 0001_create_billing_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.
-- All monetary values are stored strictly as BIGINT (int64 cents).

CREATE TABLE IF NOT EXISTS products (
    id            TEXT    PRIMARY KEY,
    tenant_id     TEXT    NOT NULL,
    code          TEXT    NOT NULL,
    name          TEXT    NOT NULL,
    description   TEXT    NOT NULL DEFAULT '',
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    metadata_json TEXT    NOT NULL DEFAULT '{}'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_tenant_code
    ON products (tenant_id, code);

CREATE TABLE IF NOT EXISTS plans (
    id                     TEXT    PRIMARY KEY,
    tenant_id              TEXT    NOT NULL,
    product_id             TEXT    NOT NULL DEFAULT '',
    code                   TEXT    NOT NULL,
    name                   TEXT    NOT NULL,
    description            TEXT    NOT NULL DEFAULT '',
    price_cents            BIGINT  NOT NULL DEFAULT 0,
    currency               TEXT    NOT NULL DEFAULT 'BRL',
    billing_interval       TEXT    NOT NULL,
    billing_interval_count INTEGER NOT NULL DEFAULT 1,
    quota_reset_interval   TEXT    NOT NULL DEFAULT '',
    trial_days             INTEGER NOT NULL DEFAULT 0,
    trial_quotas_json      TEXT    NOT NULL DEFAULT '{}',
    trial_end_behavior     TEXT    NOT NULL DEFAULT '',
    monthly_credits        BIGINT  NOT NULL DEFAULT 0,
    features_json          TEXT    NOT NULL DEFAULT '{}',
    quotas_json            TEXT    NOT NULL DEFAULT '{}',
    per_seat               BOOLEAN NOT NULL DEFAULT FALSE,
    active                 BOOLEAN NOT NULL DEFAULT TRUE,
    metadata_json          TEXT    NOT NULL DEFAULT '{}'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_plans_tenant_code
    ON plans (tenant_id, code);

CREATE TABLE IF NOT EXISTS addons (
    id               TEXT    PRIMARY KEY,
    tenant_id        TEXT    NOT NULL,
    code             TEXT    NOT NULL,
    name             TEXT    NOT NULL,
    price_cents      BIGINT  NOT NULL DEFAULT 0,
    currency         TEXT    NOT NULL DEFAULT 'BRL',
    billing_interval TEXT    NOT NULL,
    features_json    TEXT    NOT NULL DEFAULT '{}',
    quota_deltas_json TEXT   NOT NULL DEFAULT '{}',
    monthly_credits  BIGINT  NOT NULL DEFAULT 0,
    active           BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_addons_tenant_code
    ON addons (tenant_id, code);

CREATE TABLE IF NOT EXISTS billing_profiles (
    id                        TEXT PRIMARY KEY,
    tenant_id                 TEXT NOT NULL,
    subject_kind              TEXT NOT NULL,
    subject_id                TEXT NOT NULL,
    name                      TEXT NOT NULL DEFAULT '',
    legal_name                TEXT NOT NULL DEFAULT '',
    tax_id                    TEXT NOT NULL DEFAULT '',
    email                     TEXT NOT NULL DEFAULT '',
    phone                     TEXT NOT NULL DEFAULT '',
    address                   TEXT NOT NULL DEFAULT '',
    state_reg                 TEXT NOT NULL DEFAULT '',
    municipal_reg             TEXT NOT NULL DEFAULT '',
    gateway_customer_ids_json TEXT NOT NULL DEFAULT '{}'
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_billing_profiles_tenant_subject
    ON billing_profiles (tenant_id, subject_kind, subject_id);

CREATE TABLE IF NOT EXISTS payment_methods (
    id           TEXT    PRIMARY KEY,
    tenant_id    TEXT    NOT NULL,
    subject_kind TEXT    NOT NULL,
    subject_id   TEXT    NOT NULL,
    gateway      TEXT    NOT NULL,
    external_id  TEXT    NOT NULL,
    kind         TEXT    NOT NULL,
    brand        TEXT    NOT NULL DEFAULT '',
    last4        TEXT    NOT NULL DEFAULT '',
    exp_month    INTEGER NOT NULL DEFAULT 0,
    exp_year     INTEGER NOT NULL DEFAULT 0,
    is_default   BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_payment_methods_tenant_subject
    ON payment_methods (tenant_id, subject_kind, subject_id);

CREATE TABLE IF NOT EXISTS subscriptions (
    id                   TEXT      PRIMARY KEY,
    tenant_id            TEXT      NOT NULL,
    subject_kind         TEXT      NOT NULL,
    subject_id           TEXT      NOT NULL,
    plan_id              TEXT      NOT NULL,
    status               TEXT      NOT NULL,
    gateway              TEXT      NOT NULL DEFAULT '',
    external_id          TEXT      NOT NULL DEFAULT '',
    quantity             BIGINT    NOT NULL DEFAULT 1,
    items_json           TEXT      NOT NULL DEFAULT '[]',
    coupon_code          TEXT      NOT NULL DEFAULT '',
    current_period_start TIMESTAMP NOT NULL,
    current_period_end   TIMESTAMP NOT NULL,
    quota_period_start   TIMESTAMP NOT NULL,
    quota_period_end     TIMESTAMP NOT NULL,
    trial_start          TIMESTAMP NULL,
    trial_end            TIMESTAMP NULL,
    grace_period_end     TIMESTAMP NULL,
    cancel_at_period_end BOOLEAN   NOT NULL DEFAULT FALSE,
    canceled_at          TIMESTAMP NULL,
    metadata_json        TEXT      NOT NULL DEFAULT '{}',
    created_at           TIMESTAMP NOT NULL,
    updated_at           TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_tenant_subject_status
    ON subscriptions (tenant_id, subject_kind, subject_id, status);

CREATE TABLE IF NOT EXISTS trial_redemptions (
    tenant_id    TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_id   TEXT NOT NULL,
    plan_id      TEXT NOT NULL,
    PRIMARY KEY (tenant_id, subject_kind, subject_id, plan_id)
);

CREATE TABLE IF NOT EXISTS allowance_grants (
    id           TEXT      PRIMARY KEY,
    tenant_id    TEXT      NOT NULL,
    subject_kind TEXT      NOT NULL,
    subject_id   TEXT      NOT NULL,
    metric       TEXT      NOT NULL,
    amount       BIGINT    NOT NULL,
    remaining    BIGINT    NOT NULL,
    reason       TEXT      NOT NULL DEFAULT '',
    expires_at   TIMESTAMP NULL,
    created_at   TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_allowance_grants_tenant_subject_metric
    ON allowance_grants (tenant_id, subject_kind, subject_id, metric, expires_at);

CREATE TABLE IF NOT EXISTS entitlements (
    tenant_id    TEXT      NOT NULL,
    subject_kind TEXT      NOT NULL,
    subject_id   TEXT      NOT NULL,
    feature      TEXT      NOT NULL DEFAULT '',
    enabled      BOOLEAN   NULL,
    metric       TEXT      NOT NULL DEFAULT '',
    limit_delta  BIGINT    NOT NULL DEFAULT 0,
    expires_at   TIMESTAMP NULL,
    reason       TEXT      NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_entitlements_tenant_subject
    ON entitlements (tenant_id, subject_kind, subject_id);

CREATE TABLE IF NOT EXISTS usage_logs (
    id              TEXT      PRIMARY KEY,
    tenant_id       TEXT      NOT NULL,
    subject_kind    TEXT      NOT NULL,
    subject_id      TEXT      NOT NULL,
    actor_id        TEXT      NOT NULL DEFAULT '',
    subscription_id TEXT      NOT NULL DEFAULT '',
    metric          TEXT      NOT NULL,
    quantity        BIGINT    NOT NULL,
    credits_charged BIGINT    NOT NULL DEFAULT 0,
    unit_cost_cents BIGINT    NOT NULL DEFAULT 0,
    resource_type   TEXT      NOT NULL DEFAULT '',
    resource_id     TEXT      NOT NULL DEFAULT '',
    idempotency_key TEXT      NOT NULL DEFAULT '',
    metadata_json   TEXT      NOT NULL DEFAULT '{}',
    occurred_at     TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_usage_logs_tenant_subject_metric
    ON usage_logs (tenant_id, subject_kind, subject_id, metric, occurred_at);

CREATE INDEX IF NOT EXISTS idx_usage_logs_tenant_idemp
    ON usage_logs (tenant_id, idempotency_key);

CREATE TABLE IF NOT EXISTS invoices (
    id              TEXT      PRIMARY KEY,
    tenant_id       TEXT      NOT NULL,
    number          TEXT      NOT NULL,
    subject_kind    TEXT      NOT NULL,
    subject_id      TEXT      NOT NULL,
    subscription_id TEXT      NOT NULL DEFAULT '',
    gateway         TEXT      NOT NULL DEFAULT '',
    external_id     TEXT      NOT NULL DEFAULT '',
    status          TEXT      NOT NULL,
    currency        TEXT      NOT NULL DEFAULT 'BRL',
    subtotal_cents  BIGINT    NOT NULL DEFAULT 0,
    discount_cents  BIGINT    NOT NULL DEFAULT 0,
    tax_cents       BIGINT    NOT NULL DEFAULT 0,
    total_cents     BIGINT    NOT NULL DEFAULT 0,
    paid_cents      BIGINT    NOT NULL DEFAULT 0,
    refunded_cents  BIGINT    NOT NULL DEFAULT 0,
    lines_json      TEXT      NOT NULL DEFAULT '[]',
    payment_url     TEXT      NOT NULL DEFAULT '',
    pix_payload     TEXT      NOT NULL DEFAULT '',
    pix_qr_code     TEXT      NOT NULL DEFAULT '',
    boleto_line     TEXT      NOT NULL DEFAULT '',
    due_at          TIMESTAMP NOT NULL,
    paid_at         TIMESTAMP NULL,
    created_at      TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_invoices_tenant_subject
    ON invoices (tenant_id, subject_kind, subject_id, created_at);

CREATE INDEX IF NOT EXISTS idx_invoices_tenant_external
    ON invoices (tenant_id, external_id);

CREATE TABLE IF NOT EXISTS refunds (
    id           TEXT      PRIMARY KEY,
    tenant_id    TEXT      NOT NULL,
    invoice_id   TEXT      NOT NULL,
    external_id  TEXT      NOT NULL DEFAULT '',
    amount_cents BIGINT    NOT NULL,
    reason       TEXT      NOT NULL DEFAULT '',
    created_at   TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_refunds_tenant_invoice
    ON refunds (tenant_id, invoice_id);

CREATE TABLE IF NOT EXISTS credit_notes (
    id           TEXT      PRIMARY KEY,
    tenant_id    TEXT      NOT NULL,
    invoice_id   TEXT      NOT NULL,
    number       TEXT      NOT NULL,
    amount_cents BIGINT    NOT NULL,
    reason       TEXT      NOT NULL DEFAULT '',
    created_at   TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_credit_notes_tenant_invoice
    ON credit_notes (tenant_id, invoice_id);

CREATE TABLE IF NOT EXISTS coupons (
    id               TEXT      PRIMARY KEY,
    tenant_id        TEXT      NOT NULL,
    code             TEXT      NOT NULL,
    kind             TEXT      NOT NULL,
    percent_off      INTEGER   NOT NULL DEFAULT 0,
    amount_off_cents BIGINT    NOT NULL DEFAULT 0,
    currency         TEXT      NOT NULL DEFAULT '',
    duration         TEXT      NOT NULL,
    duration_cycles  INTEGER   NOT NULL DEFAULT 0,
    max_redemptions  INTEGER   NOT NULL DEFAULT 0,
    times_redeemed   INTEGER   NOT NULL DEFAULT 0,
    expires_at       TIMESTAMP NULL,
    active           BOOLEAN   NOT NULL DEFAULT TRUE
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_coupons_tenant_code
    ON coupons (tenant_id, code);

CREATE TABLE IF NOT EXISTS audit_logs (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    subject_kind  TEXT      NOT NULL,
    subject_id    TEXT      NOT NULL,
    actor_id      TEXT      NOT NULL DEFAULT '',
    action        TEXT      NOT NULL,
    resource_type TEXT      NOT NULL,
    resource_id   TEXT      NOT NULL,
    reason        TEXT      NOT NULL DEFAULT '',
    before_json   TEXT      NOT NULL DEFAULT '{}',
    after_json    TEXT      NOT NULL DEFAULT '{}',
    occurred_at   TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_tenant_subject
    ON audit_logs (tenant_id, subject_kind, subject_id, occurred_at);

CREATE TABLE IF NOT EXISTS billing_sequences (
    tenant_id TEXT    NOT NULL,
    kind      TEXT    NOT NULL,
    year      INTEGER NOT NULL,
    last_val  BIGINT  NOT NULL DEFAULT 0,
    PRIMARY KEY (tenant_id, kind, year)
);
