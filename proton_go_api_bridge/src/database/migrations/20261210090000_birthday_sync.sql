-- +goose Up
CREATE TABLE birthday_syncs (
  account_id text PRIMARY KEY NOT NULL,
  calendar_id text NOT NULL DEFAULT '',
  calendar_name text NOT NULL DEFAULT '',
  enabled numeric NOT NULL DEFAULT 0,
  resetting numeric NOT NULL DEFAULT 0,
  cursor text NOT NULL DEFAULT '',
  last_error text NOT NULL DEFAULT ''
);

CREATE TABLE birthday_series (
  uid text PRIMARY KEY NOT NULL,
  account_id text NOT NULL,
  calendar_id text NOT NULL,
  contact_id text NOT NULL,
  kind text NOT NULL,
  event_id text NOT NULL DEFAULT '',
  title text NOT NULL DEFAULT '',
  start_date text NOT NULL DEFAULT '',
  needs_lookup numeric NOT NULL DEFAULT 1,
  create_attempted_at integer NOT NULL DEFAULT 0
);
CREATE INDEX idx_birthday_series_account_id ON birthday_series (account_id);
CREATE INDEX idx_birthday_series_calendar_id ON birthday_series (calendar_id);

-- +goose Down
DROP TABLE birthday_series;
DROP TABLE birthday_syncs;
