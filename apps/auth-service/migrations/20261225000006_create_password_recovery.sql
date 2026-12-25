-- migrate:up
-- New tables only, so the previous version keeps working while this runs.

-- A queue of users waiting for a rescue link. The id is a UUIDv7, so the primary key serves the
-- oldest first. There is no foreign key: it would make queuing a user that exists lock their row and
-- cost more than finding none, and the worker checks the user anyway.
CREATE TABLE recovery_requests (
    id uuid PRIMARY KEY,
    user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Serves the removal of a user's requests when the password is reset.
CREATE INDEX recovery_requests_user_id_idx ON recovery_requests (user_id);

-- Only the SHA-256 of a rescue token is kept.
CREATE TABLE recovery_tokens (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at timestamptz
);

-- Serves asking whether a user got a token lately, and using up the open ones. A user has few rows.
CREATE INDEX recovery_tokens_user_id_created_at_idx ON recovery_tokens (user_id, created_at);
-- Serves the periodic removal of expired tokens.
CREATE INDEX recovery_tokens_expires_at_idx ON recovery_tokens (expires_at);

-- migrate:down
DROP TABLE recovery_tokens;
DROP TABLE recovery_requests;
