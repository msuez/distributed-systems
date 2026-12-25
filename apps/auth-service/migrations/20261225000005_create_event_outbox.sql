-- migrate:up
-- A new table only. Events get their own, apart from outbox: the previous version must not see them
-- while it still runs, and Kafka being down must not hold up commands, or RabbitMQ events.
-- The id is the message id, and as a UUIDv7 it is their order.
CREATE TABLE event_outbox (
    id uuid PRIMARY KEY,
    topic text NOT NULL,
    key text NOT NULL,
    payload bytea NOT NULL,
    headers jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- migrate:down
DROP TABLE event_outbox;
