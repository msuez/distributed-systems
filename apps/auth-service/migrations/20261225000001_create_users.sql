-- migrate:up
CREATE TABLE users (
    id uuid PRIMARY KEY, -- UUIDv7: time-ordered, so listing newest first uses the primary key
    name text NOT NULL,
    email text NOT NULL, -- normalized by the domain
    password_hash text NOT NULL,
    status text NOT NULL CHECK (status IN ('pending', 'active', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- A rejected registration releases its email.
CREATE UNIQUE INDEX users_email_key ON users (email) WHERE status <> 'rejected';

-- migrate:down
DROP TABLE users;
