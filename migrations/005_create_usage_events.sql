-- +goose Up
CREATE TABLE usage_events (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type   TEXT NOT NULL,
    occurred_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    platform     TEXT,
    app_version  TEXT,
    session_id   TEXT,
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_usage_events_type_time ON usage_events (event_type, occurred_at DESC);
CREATE INDEX idx_usage_events_user_time ON usage_events (user_id, occurred_at DESC);
CREATE INDEX idx_usage_events_metadata ON usage_events USING gin (metadata);

-- +goose Down
DROP TABLE IF EXISTS usage_events;
