-- Migrasi: Kategori wajib per item transaksi
-- Fase 1: Tambah category_id pada transaction_items (NOT NULL), index
-- Transactions.category_id tetap ada di skema tapi harus selalu NULL untuk transaksi baru (ditangani di service)

TRUNCATE finance_app.transaction_items, finance_app.transactions CASCADE;

ALTER TABLE finance_app.transaction_items
    ADD COLUMN category_id uuid NOT NULL
    REFERENCES finance_app.categories(id) ON DELETE RESTRICT;

CREATE INDEX idx_transaction_items_category_id
    ON finance_app.transaction_items(category_id);
