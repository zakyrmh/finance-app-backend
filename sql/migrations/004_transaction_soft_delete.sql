-- Migrasi 004: soft delete transaksi + dukungan UPDATE pada trigger saldo & hutang
-- Fitur: edit transaksi (revert OLD + apply NEW) & batalkan/hapus transaksi (soft delete, revert saldo)
-- PENTING: non-destruktif & idempotent. Aman di-reapply ke DB server tanpa menghapus data.
-- Dibungkus transaksi atomik: jika ada 1 statement gagal, seluruh migrasi rollback.

BEGIN;

-- 1. Kolom soft delete pada transactions
ALTER TABLE finance_app.transactions
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

CREATE INDEX IF NOT EXISTS idx_transactions_deleted_at
    ON finance_app.transactions(deleted_at)
    WHERE deleted_at IS NOT NULL;

-- 2. Trigger saldo dompet: sekarang menangani INSERT OR UPDATE OR DELETE.
--    - INSERT: apply efek transaksi baru
--    - UPDATE normal (edit): revert efek OLD lalu apply efek NEW (wallet/type/total bisa berubah)
--    - UPDATE soft-delete: hanya revert efek OLD (mengembalikan saldo)
--    - DELETE (hard delete masa depan): hanya revert jika belum soft-deleted
CREATE OR REPLACE FUNCTION finance_app.trg_func_update_wallet_balance() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- Logika untuk INSERT: terapkan efek transaksi baru
    IF TG_OP = 'INSERT' THEN
        IF NEW.type = 'income' THEN
            UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'expense' THEN
            UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'transfer' THEN
            UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
            IF NEW.to_wallet_id IS NOT NULL THEN
                UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.to_wallet_id;
            END IF;
        END IF;

    -- Logika untuk UPDATE
    ELSIF TG_OP = 'UPDATE' THEN
        -- Soft delete: kembalikan saldo (revert efek OLD)
        IF OLD.deleted_at IS NULL AND NEW.deleted_at IS NOT NULL THEN
            IF OLD.type = 'income' THEN
                UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
            ELSIF OLD.type = 'expense' THEN
                UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
            ELSIF OLD.type = 'transfer' THEN
                UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
                IF OLD.to_wallet_id IS NOT NULL THEN
                    UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.to_wallet_id;
                END IF;
            END IF;
        ELSE
            -- Edit normal: revert efek lama (jika sebelumnya belum dihapus)
            IF OLD.deleted_at IS NULL THEN
                IF OLD.type = 'income' THEN
                    UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
                ELSIF OLD.type = 'expense' THEN
                    UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
                ELSIF OLD.type = 'transfer' THEN
                    UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
                    IF OLD.to_wallet_id IS NOT NULL THEN
                        UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.to_wallet_id;
                    END IF;
                END IF;
            END IF;
            -- Lalu terapkan efek baru
            IF NEW.type = 'income' THEN
                UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
            ELSIF NEW.type = 'expense' THEN
                UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
            ELSIF NEW.type = 'transfer' THEN
                UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
                IF NEW.to_wallet_id IS NOT NULL THEN
                    UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.to_wallet_id;
                END IF;
            END IF;
        END IF;

    -- Logika untuk DELETE (hard delete masa depan): hanya revert jika belum soft-deleted
    ELSIF TG_OP = 'DELETE' THEN
        IF OLD.deleted_at IS NULL THEN
            IF OLD.type = 'income' THEN
                UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
            ELSIF OLD.type = 'expense' THEN
                UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
            ELSIF OLD.type = 'transfer' THEN
                UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
                IF OLD.to_wallet_id IS NOT NULL THEN
                    UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.to_wallet_id;
                END IF;
            END IF;
        END IF;
    END IF;

    RETURN NEW;
END;
$$;

-- 3. Trigger hutang/piutang (paid_amount & status): sekarang menangani INSERT OR UPDATE OR DELETE
CREATE OR REPLACE FUNCTION finance_app.trg_func_update_debt_installment() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        IF NEW.debt_id IS NOT NULL THEN
            UPDATE finance_app.debts SET
                paid_amount = paid_amount + NEW.total_amount,
                updated_at = CURRENT_TIMESTAMP
            WHERE id = NEW.debt_id;

            UPDATE finance_app.debts SET status = 'paid_off'
            WHERE id = NEW.debt_id AND paid_amount >= total_amount;
        END IF;

    ELSIF TG_OP = 'UPDATE' THEN
        -- Soft delete: revert pembayaran yang terlanjur tercatat
        IF OLD.debt_id IS NOT NULL AND OLD.deleted_at IS NULL AND NEW.deleted_at IS NOT NULL THEN
            UPDATE finance_app.debts SET
                paid_amount = paid_amount - OLD.total_amount,
                updated_at = CURRENT_TIMESTAMP
            WHERE id = OLD.debt_id;

            UPDATE finance_app.debts SET status = 'active'
            WHERE id = OLD.debt_id AND paid_amount < total_amount;
        ELSE
            -- Edit normal: revert OLD, lalu apply NEW (debt_id bisa berubah)
            IF OLD.debt_id IS NOT NULL AND OLD.deleted_at IS NULL THEN
                UPDATE finance_app.debts SET
                    paid_amount = paid_amount - OLD.total_amount,
                    updated_at = CURRENT_TIMESTAMP
                WHERE id = OLD.debt_id;

                UPDATE finance_app.debts SET status = 'active'
                WHERE id = OLD.debt_id AND paid_amount < total_amount;
            END IF;

            IF NEW.debt_id IS NOT NULL THEN
                UPDATE finance_app.debts SET
                    paid_amount = paid_amount + NEW.total_amount,
                    updated_at = CURRENT_TIMESTAMP
                WHERE id = NEW.debt_id;

                UPDATE finance_app.debts SET status = 'paid_off'
                WHERE id = NEW.debt_id AND paid_amount >= total_amount;
            END IF;
        END IF;

    ELSIF TG_OP = 'DELETE' THEN
        IF OLD.debt_id IS NOT NULL AND OLD.deleted_at IS NULL THEN
            UPDATE finance_app.debts SET
                paid_amount = paid_amount - OLD.total_amount,
                updated_at = CURRENT_TIMESTAMP
            WHERE id = OLD.debt_id;

            UPDATE finance_app.debts SET status = 'active'
            WHERE id = OLD.debt_id AND paid_amount < total_amount;
        END IF;
    END IF;

    RETURN NEW;
END;
$$;

-- 4. Re-create kedua trigger agar mencakup UPDATE
DROP TRIGGER IF EXISTS trg_transaction_wallet_update ON finance_app.transactions;
CREATE TRIGGER trg_transaction_wallet_update
    AFTER INSERT OR UPDATE OR DELETE ON finance_app.transactions
    FOR EACH ROW EXECUTE FUNCTION finance_app.trg_func_update_wallet_balance();

DROP TRIGGER IF EXISTS trg_transaction_debt_update ON finance_app.transactions;
CREATE TRIGGER trg_transaction_debt_update
    AFTER INSERT OR UPDATE OR DELETE ON finance_app.transactions
    FOR EACH ROW EXECUTE FUNCTION finance_app.trg_func_update_debt_installment();

-- 5. Recreate view laporan bulanan agar mengecualikan transaksi yang dibatalkan (soft deleted)
CREATE OR REPLACE VIEW finance_app.v_monthly_personal_expenses AS
 SELECT user_id,
    to_char(transaction_date, 'YYYY-MM'::text) AS month_year,
    sum(personal_amount) AS total_expense
   FROM finance_app.transactions
  WHERE (type = 'expense'::finance_app.transaction_type) AND (deleted_at IS NULL)
  GROUP BY user_id, (to_char(transaction_date, 'YYYY-MM'::text));

COMMIT;
