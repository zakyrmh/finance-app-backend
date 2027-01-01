-- Migrasi: Tambah kolom to_wallet_id dan from_wallet_id pada tabel debts (khusus receivable/piutang)

ALTER TABLE finance_app.debts
    ADD COLUMN IF NOT EXISTS to_wallet_id UUID REFERENCES finance_app.wallets(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS from_wallet_id UUID REFERENCES finance_app.wallets(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_debts_to_wallet_id
    ON finance_app.debts(to_wallet_id);

CREATE INDEX IF NOT EXISTS idx_debts_from_wallet_id
    ON finance_app.debts(from_wallet_id);
