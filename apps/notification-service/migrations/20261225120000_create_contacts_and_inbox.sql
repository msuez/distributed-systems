-- migrate:up
CREATE TABLE contacts (
  user_id BINARY(16) NOT NULL PRIMARY KEY,
  -- Both are NULL once the contact is deleted: the row stays as a tombstone.
  name VARCHAR(255) NULL,
  email VARCHAR(320) NULL,
  deleted_at DATETIME(3) NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

-- Commands already processed, with the reply to repeat when one is delivered again.
CREATE TABLE inbox (
  message_id BINARY(16) NOT NULL PRIMARY KEY,
  reply_id BINARY(16) NULL,
  reply_key VARCHAR(64) NULL,
  reply_payload JSON NULL,
  processed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3)
) ENGINE = InnoDB;

-- migrate:down
DROP TABLE inbox;
DROP TABLE contacts;
