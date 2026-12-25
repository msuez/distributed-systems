-- migrate:up
-- One row per event that was notified. Rows are kept: they stop a replay from sending again.
CREATE TABLE notifications (
  id BINARY(16) NOT NULL PRIMARY KEY,
  user_id BINARY(16) NOT NULL,
  kind VARCHAR(32) NOT NULL,
  sent_at DATETIME(3) NOT NULL
) ENGINE = InnoDB;

-- migrate:down
DROP TABLE notifications;
