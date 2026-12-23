-- +goose Up
CREATE TABLE settings (
  id SMALLINT PRIMARY KEY CHECK (id = 1),
  payday_day INTEGER NOT NULL DEFAULT 30 CHECK (payday_day BETWEEN 1 AND 31),
  timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
  current_floor_minor BIGINT NOT NULL DEFAULT 0,
  api_token_hash TEXT
);

CREATE TABLE accounts (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('bank', 'cash', 'credit_card', 'brokerage')),
  institution TEXT NOT NULL DEFAULT '',
  currency TEXT NOT NULL DEFAULT 'INR',
  balance_minor BIGINT NOT NULL DEFAULT 0,
  include_in_safe_to_spend BOOLEAN NOT NULL DEFAULT TRUE,
  statement_day INTEGER CHECK (statement_day IS NULL OR statement_day BETWEEN 1 AND 31),
  due_day INTEGER CHECK (due_day IS NULL OR due_day BETWEEN 1 AND 31),
  notes TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_accounts_type_name ON accounts (type, name);

CREATE TABLE transactions (
  id TEXT PRIMARY KEY,
  account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  amount_minor BIGINT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('expense', 'income', 'transfer', 'adjustment')),
  category TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  occurred_on DATE NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_txn_account ON transactions (account_id);
CREATE INDEX idx_txn_occurred ON transactions (occurred_on DESC, created_at DESC);
CREATE INDEX idx_txn_category ON transactions (category);
CREATE INDEX idx_txn_account_occurred ON transactions (account_id, occurred_on, created_at);

CREATE TABLE floor_changes (
  id TEXT PRIMARY KEY,
  date DATE NOT NULL,
  previous_amount_minor BIGINT NOT NULL,
  new_amount_minor BIGINT NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_floor_changes_date ON floor_changes (date DESC, created_at DESC);

CREATE TABLE balance_checkins (
  id TEXT PRIMARY KEY,
  checked_at TIMESTAMPTZ NOT NULL,
  notes TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_balance_checkins_checked_at ON balance_checkins (checked_at DESC);

CREATE TABLE checkin_balances (
  checkin_id TEXT NOT NULL REFERENCES balance_checkins(id) ON DELETE CASCADE,
  account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  reported_balance_minor BIGINT NOT NULL,
  PRIMARY KEY (checkin_id, account_id)
);

CREATE INDEX idx_checkin_balances_account ON checkin_balances (account_id);

CREATE TABLE commitments (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  kind TEXT NOT NULL CHECK (kind IN ('bill', 'emi')),
  amount_minor BIGINT NOT NULL,
  due_day INTEGER NOT NULL CHECK (due_day BETWEEN 1 AND 31),
  remaining_installments INTEGER,
  account_id TEXT REFERENCES accounts(id) ON DELETE SET NULL,
  category TEXT NOT NULL DEFAULT '',
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_commitments_due ON commitments (due_day, name);

CREATE TABLE commitment_payments (
  commitment_id TEXT NOT NULL REFERENCES commitments(id) ON DELETE CASCADE,
  month TEXT NOT NULL CHECK (month ~ '^[0-9]{4}-[0-9]{2}$'),
  paid BOOLEAN NOT NULL DEFAULT FALSE,
  paid_at TIMESTAMPTZ,
  transaction_id TEXT,
  PRIMARY KEY (commitment_id, month)
);

CREATE TABLE savings_goals (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  target_amount_minor BIGINT NOT NULL,
  current_saved_minor BIGINT NOT NULL DEFAULT 0,
  target_date DATE,
  monthly_contribution_minor BIGINT NOT NULL DEFAULT 0,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_savings_goals_name ON savings_goals (name);

CREATE TABLE deposits (
  id TEXT PRIMARY KEY,
  institution TEXT NOT NULL,
  type TEXT NOT NULL CHECK (type IN ('fd', 'rd')),
  principal_minor BIGINT NOT NULL DEFAULT 0,
  monthly_installment_minor BIGINT NOT NULL DEFAULT 0,
  annual_rate_bps INTEGER NOT NULL,
  compounding_per_year INTEGER NOT NULL DEFAULT 4 CHECK (compounding_per_year > 0),
  start_date DATE NOT NULL,
  maturity_date DATE NOT NULL,
  currency TEXT NOT NULL DEFAULT 'INR',
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_deposits_maturity ON deposits (maturity_date);

CREATE TABLE holdings (
  id TEXT PRIMARY KEY,
  broker TEXT NOT NULL,
  symbol TEXT NOT NULL,
  market TEXT NOT NULL,
  quantity DOUBLE PRECISION NOT NULL,
  avg_buy_price_minor BIGINT NOT NULL,
  currency TEXT NOT NULL,
  latest_price_minor BIGINT,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  UNIQUE (broker, symbol, market)
);

CREATE INDEX idx_holdings_market_symbol ON holdings (market, symbol);

CREATE TABLE fx_rates (
  pair TEXT PRIMARY KEY,
  rate_micros BIGINT NOT NULL,
  as_of DATE NOT NULL
);

CREATE TABLE broker_credentials (
  name TEXT PRIMARY KEY,
  ciphertext BYTEA NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE import_fingerprints (
  fingerprint TEXT PRIMARY KEY,
  transaction_id TEXT,
  created_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE quote_cache (
  symbol TEXT PRIMARY KEY,
  price_minor BIGINT NOT NULL,
  currency TEXT NOT NULL,
  as_of TIMESTAMPTZ NOT NULL
);

INSERT INTO settings (id, payday_day, timezone, current_floor_minor)
VALUES (1, 30, 'Asia/Kolkata', 0);

INSERT INTO fx_rates (pair, rate_micros, as_of)
VALUES ('USDINR', 83500000, DATE '2026-01-01');

-- +goose Down
DROP TABLE IF EXISTS quote_cache;
DROP TABLE IF EXISTS import_fingerprints;
DROP TABLE IF EXISTS broker_credentials;
DROP TABLE IF EXISTS fx_rates;
DROP TABLE IF EXISTS holdings;
DROP TABLE IF EXISTS deposits;
DROP TABLE IF EXISTS savings_goals;
DROP TABLE IF EXISTS commitment_payments;
DROP TABLE IF EXISTS commitments;
DROP TABLE IF EXISTS checkin_balances;
DROP TABLE IF EXISTS balance_checkins;
DROP TABLE IF EXISTS floor_changes;
DROP TABLE IF EXISTS transactions;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS settings;
