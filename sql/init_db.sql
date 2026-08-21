-- ==============================================================================
-- 💰 FINANCE BACKEND API - COMPLETE DATABASE INITIALIZATION SCRIPT
-- ==============================================================================
-- File ini dirancang agar dapat dieksekusi langsung (zero-setup) di PostgreSQL.
-- Perintah: psql -U postgres -f sql/init_db.sql
-- ==============================================================================

-- ------------------------------------------------------------------------------
-- 0. BUAT DATABASE & PINDAH KONEKSI (Hanya dieksekusi jika DB belum ada)
-- ------------------------------------------------------------------------------
SELECT 'CREATE DATABASE db_finance_app'
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = 'db_finance_app')\gexec

-- Pindah koneksi sesi aktif ke db_finance_app
\connect db_finance_app


-- ------------------------------------------------------------------------------
-- 1. SETUP ROLE & SCHEMA
-- ------------------------------------------------------------------------------

-- Membuat role khusus backend secara idempotent (hanya jika belum ada)
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'backend_worker') THEN
        CREATE ROLE backend_worker WITH LOGIN PASSWORD 'backend_secret_123';
    END IF;
END
$$;

-- Mengaktifkan ekstensi UUID generator
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Membuat schema terpisah dari 'public' agar lebih terisolasi dan aman
CREATE SCHEMA IF NOT EXISTS finance_app;

-- Berikan izin akses schema ke backend_worker
GRANT USAGE ON SCHEMA finance_app TO backend_worker;

-- Atur default privileges agar tabel/sequence baru otomatis bisa diakses oleh backend_worker
ALTER DEFAULT PRIVILEGES IN SCHEMA finance_app GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO backend_worker;
ALTER DEFAULT PRIVILEGES IN SCHEMA finance_app GRANT USAGE, SELECT ON SEQUENCES TO backend_worker;

-- Menetapkan default search_path untuk sesi inisialisasi ini
SET search_path TO finance_app, public;


-- ------------------------------------------------------------------------------
-- 2. ENUMS & SEQUENCES
-- ------------------------------------------------------------------------------

-- Tipe transaksi (income, expense, transfer)
DO $$ BEGIN
    CREATE TYPE transaction_type AS ENUM ('income', 'expense', 'transfer');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Tipe Hutang/Piutang (payable: hutang kita, receivable: piutang kita)
DO $$ BEGIN
    CREATE TYPE debt_type AS ENUM ('payable', 'receivable');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Status Hutang/Piutang (active, paid_off)
DO $$ BEGIN
    CREATE TYPE debt_status AS ENUM ('active', 'paid_off');
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Sequence untuk generator kode referensi transaksi (TRX-001, dst)
CREATE SEQUENCE IF NOT EXISTS trx_ref_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 20;


-- ------------------------------------------------------------------------------
-- 3. TABLES (DDL)
-- ------------------------------------------------------------------------------

-- Tabel Users
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Categories
CREATE TABLE IF NOT EXISTS categories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    type transaction_type NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Wallets (Dompet / Akun)
CREATE TABLE IF NOT EXISTS wallets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(100) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Debts (Hutang / Piutang)
CREATE TABLE IF NOT EXISTS debts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    counterparty_name VARCHAR(150) NOT NULL,
    type debt_type NOT NULL,
    total_amount BIGINT NOT NULL DEFAULT 0,
    paid_amount BIGINT NOT NULL DEFAULT 0,
    status debt_status NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Transactions
CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type transaction_type NOT NULL,
    reference_code VARCHAR(50) UNIQUE DEFAULT 'TRX-' || nextval('trx_ref_seq')::VARCHAR,
    
    -- Relasi
    wallet_id UUID NOT NULL REFERENCES wallets(id),
    to_wallet_id UUID REFERENCES wallets(id),
    debt_id UUID REFERENCES debts(id),
    category_id UUID REFERENCES categories(id),
    
    -- Denormalisasi Nominal
    total_amount BIGINT NOT NULL DEFAULT 0, 
    personal_amount BIGINT NOT NULL DEFAULT 0, 
    split_amount BIGINT NOT NULL DEFAULT 0, 
    
    description TEXT,
    transaction_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Tabel Transaction Items (Struk Rinci & Split Bill)
CREATE TABLE IF NOT EXISTS transaction_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id UUID NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    item_name VARCHAR(200) NOT NULL,
    qty INTEGER NOT NULL DEFAULT 1,
    price BIGINT NOT NULL DEFAULT 0,
    subtotal BIGINT NOT NULL DEFAULT 0, 
    is_split BOOLEAN DEFAULT FALSE, 
    debt_id UUID REFERENCES debts(id)
);


-- ------------------------------------------------------------------------------
-- 4. FUNCTIONS & TRIGGERS (Otomatisasi Mutasi Saldo & Status Hutang)
-- ------------------------------------------------------------------------------

-- A. Function & Trigger untuk Update Saldo Dompet Otomatis
CREATE OR REPLACE FUNCTION trg_func_update_wallet_balance() 
RETURNS TRIGGER AS $$
BEGIN
    -- Logika untuk INSERT transaksi baru
    IF TG_OP = 'INSERT' THEN
        IF NEW.type = 'income' THEN
            UPDATE wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'expense' THEN
            UPDATE wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'transfer' THEN
            UPDATE wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
            UPDATE wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.to_wallet_id;
        END IF;
        
    -- Logika untuk DELETE transaksi (Rollback saldo jika transaksi dibatalkan)
    ELSIF TG_OP = 'DELETE' THEN
        IF OLD.type = 'income' THEN
            UPDATE wallets SET balance = balance - OLD.total_amount WHERE id = OLD.wallet_id;
        ELSIF OLD.type = 'expense' THEN
            UPDATE wallets SET balance = balance + OLD.total_amount WHERE id = OLD.wallet_id;
        ELSIF OLD.type = 'transfer' THEN
            UPDATE wallets SET balance = balance + OLD.total_amount WHERE id = OLD.wallet_id;
            UPDATE wallets SET balance = balance - OLD.total_amount WHERE id = OLD.to_wallet_id;
        END IF;
        RETURN OLD;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_transaction_wallet_update ON transactions;
CREATE TRIGGER trg_transaction_wallet_update
AFTER INSERT OR DELETE ON transactions
FOR EACH ROW
EXECUTE FUNCTION trg_func_update_wallet_balance();


-- B. Function & Trigger untuk Update Status Hutang/Piutang (Cicilan) Otomatis
CREATE OR REPLACE FUNCTION trg_func_update_debt_installment()
RETURNS TRIGGER AS $$
BEGIN
    -- Jika transaksi terkait dengan debt_id (Cicilan dibayar)
    IF TG_OP = 'INSERT' AND NEW.debt_id IS NOT NULL THEN
        -- Tambahkan nominal pembayaran ke paid_amount
        UPDATE debts SET 
            paid_amount = paid_amount + NEW.total_amount,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = NEW.debt_id;
        
        -- Cek jika sudah lunas
        UPDATE debts SET status = 'paid_off' 
        WHERE id = NEW.debt_id AND paid_amount >= total_amount;
        
    ELSIF TG_OP = 'DELETE' AND OLD.debt_id IS NOT NULL THEN
        -- Kurangi paid_amount jika transaksi dihapus
        UPDATE debts SET 
            paid_amount = paid_amount - OLD.total_amount,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = OLD.debt_id;
        
        -- Kembalikan status ke active jika uang kurang dari total_amount
        UPDATE debts SET status = 'active'
        WHERE id = OLD.debt_id AND paid_amount < total_amount;
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_transaction_debt_update ON transactions;
CREATE TRIGGER trg_transaction_debt_update
AFTER INSERT OR DELETE ON transactions
FOR EACH ROW
EXECUTE FUNCTION trg_func_update_debt_installment();


-- ------------------------------------------------------------------------------
-- 5. INDEXES (Optimasi Query Mutasi & Dashboard)
-- ------------------------------------------------------------------------------

CREATE INDEX IF NOT EXISTS idx_transactions_user_date ON transactions(user_id, transaction_date DESC);
CREATE INDEX IF NOT EXISTS idx_transactions_wallet ON transactions(wallet_id);
CREATE INDEX IF NOT EXISTS idx_trx_items_trx_id ON transaction_items(transaction_id);
CREATE INDEX IF NOT EXISTS idx_debts_user_status ON debts(user_id, status) WHERE status = 'active';


-- ------------------------------------------------------------------------------
-- 6. VIEWS (Agregasi Data Siap Pakai untuk Dashboard)
-- ------------------------------------------------------------------------------

-- View untuk Chart Pengeluaran Bulanan Pribadi (Split amount tidak dihitung sebagai pengeluaran pribadi)
CREATE OR REPLACE VIEW v_monthly_personal_expenses AS
SELECT 
    user_id,
    TO_CHAR(transaction_date, 'YYYY-MM') AS month_year,
    SUM(personal_amount) AS total_expense
FROM transactions
WHERE type = 'expense'
GROUP BY 1, 2;

-- View untuk Rekap Status Hutang & Piutang Aktif
CREATE OR REPLACE VIEW v_debt_summary AS
SELECT 
    user_id,
    type AS debt_type,
    SUM(total_amount) AS total_debt,
    SUM(paid_amount) AS total_paid,
    SUM(total_amount - paid_amount) AS total_remaining
FROM debts
WHERE status = 'active'
GROUP BY 1, 2;


-- ------------------------------------------------------------------------------
-- 7. GRANT PERMISSIONS KE ROLE BACKEND
-- ------------------------------------------------------------------------------

GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA finance_app TO backend_worker;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA finance_app TO backend_worker;

-- Selesai
SELECT 'Database db_finance_app berhasil diinisialisasi secara sempurna!' AS status;