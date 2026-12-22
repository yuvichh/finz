PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS settings (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  payday_day INTEGER NOT NULL DEFAULT 30,
  timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
  current_floor_minor INTEGER NOT NULL DEFAULT 0,
  api_token_hash TEXT
);

CREATE TABLE IF NOT EXISTS accounts (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  type TEXT NOT NULL,
  institution TEXT NOT NULL DEFAULT '',
  currency TEXT NOT NULL DEFAULT 'INR',
  balance_minor INTEGER NOT NULL DEFAULT 0,
  include_in_safe_to_spend INTEGER NOT NULL DEFAULT 1,
  statement_day INTEGER,
  due_day INTEGER,
  notes TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS transactions (
  id TEXT PRIMARY KEY,
  account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  amount_minor INTEGER NOT NULL,
  type TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  note TEXT NOT NULL DEFAULT '',
  occurred_on TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_txn_account ON transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_txn_occurred ON transactions(occurred_on);
CREATE INDEX IF NOT EXISTS idx_txn_category ON transactions(category);

CREATE TABLE IF NOT EXISTS floor_changes (
  id TEXT PRIMARY KEY,
  date TEXT NOT NULL,
  previous_amount_minor INTEGER NOT NULL,
  new_amount_minor INTEGER NOT NULL,
  reason TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS checkins (
  id TEXT PRIMARY KEY,
  checked_at TEXT NOT NULL,
  notes TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS checkin_balances (
  checkin_id TEXT NOT NULL REFERENCES checkins(id) ON DELETE CASCADE,
  account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
  reported_balance_minor INTEGER NOT NULL,
  PRIMARY KEY (checkin_id, account_id)
);

CREATE TABLE IF NOT EXISTS commitments (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  kind TEXT NOT NULL,
  amount_minor INTEGER NOT NULL,
  due_day INTEGER NOT NULL,
  remaining_installments INTEGER,
  account_id TEXT REFERENCES accounts(id) ON DELETE SET NULL,
  category TEXT NOT NULL DEFAULT '',
  active INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS commitment_payments (
  commitment_id TEXT NOT NULL REFERENCES commitments(id) ON DELETE CASCADE,
  month TEXT NOT NULL,
  paid INTEGER NOT NULL DEFAULT 0,
  paid_at TEXT,
  transaction_id TEXT,
  PRIMARY KEY (commitment_id, month)
);

CREATE TABLE IF NOT EXISTS savings_goals (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  target_amount_minor INTEGER NOT NULL,
  current_saved_minor INTEGER NOT NULL DEFAULT 0,
  target_date TEXT NOT NULL DEFAULT '',
  monthly_contribution_minor INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS deposits (
  id TEXT PRIMARY KEY,
  institution TEXT NOT NULL,
  type TEXT NOT NULL,
  principal_minor INTEGER NOT NULL DEFAULT 0,
  monthly_installment_minor INTEGER NOT NULL DEFAULT 0,
  annual_rate_bps INTEGER NOT NULL,
  compounding_per_year INTEGER NOT NULL DEFAULT 4,
  start_date TEXT NOT NULL,
  maturity_date TEXT NOT NULL,
  currency TEXT NOT NULL DEFAULT 'INR',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS holdings (
  id TEXT PRIMARY KEY,
  broker TEXT NOT NULL,
  symbol TEXT NOT NULL,
  market TEXT NOT NULL,
  quantity REAL NOT NULL,
  avg_buy_price_minor INTEGER NOT NULL,
  currency TEXT NOT NULL,
  latest_price_minor INTEGER,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS fx_rates (
  pair TEXT PRIMARY KEY,
  rate_micros INTEGER NOT NULL,
  as_of TEXT NOT NULL
);

INSERT OR IGNORE INTO settings (id, payday_day, timezone, current_floor_minor)
VALUES (1, 30, 'Asia/Kolkata', 0);

INSERT OR IGNORE INTO fx_rates (pair, rate_micros, as_of)
VALUES ('USDINR', 83500000, '2026-01-01');
