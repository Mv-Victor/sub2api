-- 136_add_chat_sessions.sql
-- Chat sessions and messages tables for the built-in chat UI feature.
-- This migration is idempotent (uses IF NOT EXISTS throughout).

CREATE TABLE IF NOT EXISTS chat_sessions (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title      VARCHAR(200) NOT NULL DEFAULT 'New Chat',
    model      VARCHAR(100) NOT NULL DEFAULT 'gpt-4o-mini',
    api_key_id BIGINT    REFERENCES api_keys(id) ON DELETE SET NULL,
    pinned     BOOLEAN   NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_sessions_user_updated
    ON chat_sessions(user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS chat_messages (
    id                BIGSERIAL PRIMARY KEY,
    session_id        BIGINT      NOT NULL REFERENCES chat_sessions(id) ON DELETE CASCADE,
    role              VARCHAR(20) NOT NULL,                         -- user | assistant | system
    content           TEXT        NOT NULL DEFAULT '',              -- text body
    -- images: JSON array of {type:'input'|'output', url:string, data_url?:string}
    images            JSONB       NOT NULL DEFAULT '[]'::jsonb,
    model             VARCHAR(100),                                 -- model that produced this message (assistant only)
    prompt_tokens     INTEGER,
    completion_tokens INTEGER,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_session_created
    ON chat_messages(session_id, created_at);
