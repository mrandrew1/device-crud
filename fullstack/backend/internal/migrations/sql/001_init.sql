CREATE TABLE IF NOT EXISTS devices (
  id uuid PRIMARY KEY,
  hostname text NOT NULL,
  ip inet NOT NULL,
  location text NOT NULL DEFAULT '',
  is_active boolean NOT NULL DEFAULT true,
  is_deleted boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz,
  deleted_at timestamptz
);

CREATE UNIQUE INDEX IF NOT EXISTS devices_ip_uq ON devices (ip);
CREATE INDEX IF NOT EXISTS devices_active_idx ON devices (is_deleted, is_active);
CREATE INDEX IF NOT EXISTS devices_created_at_idx ON devices (created_at DESC);

