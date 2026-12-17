CREATE TABLE IF NOT EXISTS cloudtrim_scans (
 account_id text NOT NULL,
 scan_id text NOT NULL,
 observed_at timestamptz NOT NULL,
 report jsonb NOT NULL,
 PRIMARY KEY (account_id, scan_id)
);
CREATE INDEX IF NOT EXISTS cloudtrim_recent ON cloudtrim_scans(account_id, observed_at DESC);
