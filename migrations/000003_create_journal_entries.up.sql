CREATE TYPE entry_direction AS ENUM ('debit', 'credit');

CREATE TABLE journal_entries (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES transactions (id),
    account_id     UUID NOT NULL REFERENCES accounts (id),
    direction      entry_direction NOT NULL,
    amount         NUMERIC(20, 8) NOT NULL,
    currency       CHAR(3) NOT NULL,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_journal_entries_account ON journal_entries (account_id, created_at DESC);
CREATE INDEX idx_journal_entries_transaction ON journal_entries (transaction_id);
