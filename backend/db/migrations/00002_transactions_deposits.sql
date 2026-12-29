-- +goose Up
ALTER TABLE transactions
  ADD COLUMN client_id TEXT;

CREATE UNIQUE INDEX idx_txn_client_id
  ON transactions (client_id)
  WHERE client_id IS NOT NULL AND client_id <> '';

ALTER TABLE deposits
  ADD COLUMN status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
  ADD COLUMN closed_on DATE,
  ADD COLUMN closed_value_minor BIGINT;

CREATE INDEX idx_deposits_status ON deposits (status, maturity_date);

-- +goose Down
DROP INDEX IF EXISTS idx_deposits_status;
ALTER TABLE deposits
  DROP COLUMN IF EXISTS closed_value_minor,
  DROP COLUMN IF EXISTS closed_on,
  DROP COLUMN IF EXISTS status;

DROP INDEX IF EXISTS idx_txn_client_id;
ALTER TABLE transactions
  DROP COLUMN IF EXISTS client_id;
