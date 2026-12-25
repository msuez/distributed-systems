-- migrate:up
-- Only new tables, so the previous version keeps working while this runs.
CREATE TABLE signup_sagas (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    status text NOT NULL CHECK (status IN ('started', 'completed', 'compensated')),
    deadline_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- Serves the sweeper, and holds only the sagas still waiting.
CREATE INDEX signup_sagas_deadline_idx ON signup_sagas (deadline_at) WHERE status = 'started';

-- Messages waiting to be published. The id is the message id, and as a UUIDv7 it is their order.
CREATE TABLE outbox (
    id uuid PRIMARY KEY,
    type text NOT NULL,
    payload bytea NOT NULL,
    headers jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Messages whose effect is applied. UUIDv7 ids make the primary key serve the removal of old ones.
CREATE TABLE inbox (
    message_id uuid PRIMARY KEY,
    processed_at timestamptz NOT NULL DEFAULT now()
);

-- migrate:down
DROP TABLE inbox;
DROP TABLE outbox;
DROP TABLE signup_sagas;
