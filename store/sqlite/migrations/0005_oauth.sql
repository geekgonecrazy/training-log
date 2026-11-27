-- 0005_oauth.sql -- OAuth 2.1 authorization server + MCP support
--
-- refresh_tokens: OAuth-issued tokens link to their DCR client (empty
-- client_id = browser session). scope records what was granted.
ALTER TABLE refresh_tokens ADD COLUMN client_id TEXT NOT NULL DEFAULT '';
ALTER TABLE refresh_tokens ADD COLUMN scope TEXT NOT NULL DEFAULT '';
ALTER TABLE refresh_tokens ADD COLUMN last_used_at INTEGER;
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_client ON refresh_tokens(client_id);

-- Dynamically registered MCP clients (RFC 7591). One row per connected app;
-- deleting a row revokes its tokens via the FK cascade... which we don't rely
-- on for refresh_tokens (no FK there by design) — RevokeByClient handles it.
CREATE TABLE IF NOT EXISTS oauth_clients (
    client_id     TEXT PRIMARY KEY,
    name          TEXT NOT NULL DEFAULT '',
    redirect_uris TEXT NOT NULL DEFAULT '[]',  -- JSON array of exact-match URIs
    created_at    INTEGER NOT NULL
);

-- One-time authorization codes (RFC 6749 §4.1.2). Hashed like refresh tokens.
-- Short TTL; consumed_at marks single use.
CREATE TABLE IF NOT EXISTS oauth_codes (
    code_hash        TEXT PRIMARY KEY,
    user_id          INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id        TEXT NOT NULL REFERENCES oauth_clients(client_id) ON DELETE CASCADE,
    redirect_uri     TEXT NOT NULL,
    scope            TEXT NOT NULL DEFAULT '',
    code_challenge   TEXT NOT NULL,
    challenge_method TEXT NOT NULL DEFAULT 'S256',
    expires_at       INTEGER NOT NULL,
    consumed_at      INTEGER,
    created_at       INTEGER NOT NULL
);
