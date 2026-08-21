--
-- PostgreSQL database dump
--

\restrict gnV4VQUUMdYCx3kc62Q5MUWK2P0TkrQZjBxwibnnasV1FVtp5qxfF0FhDtHeAOQ

-- Dumped from database version 18.6
-- Dumped by pg_dump version 18.6

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: finance_app; Type: SCHEMA; Schema: -; Owner: postgres
--

CREATE SCHEMA finance_app;


ALTER SCHEMA finance_app OWNER TO postgres;

--
-- Name: uuid-ossp; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;


--
-- Name: EXTENSION "uuid-ossp"; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION "uuid-ossp" IS 'generate universally unique identifiers (UUIDs)';


--
-- Name: debt_status; Type: TYPE; Schema: finance_app; Owner: postgres
--

CREATE TYPE finance_app.debt_status AS ENUM (
    'active',
    'paid_off'
);


ALTER TYPE finance_app.debt_status OWNER TO postgres;

--
-- Name: debt_type; Type: TYPE; Schema: finance_app; Owner: postgres
--

CREATE TYPE finance_app.debt_type AS ENUM (
    'payable',
    'receivable'
);


ALTER TYPE finance_app.debt_type OWNER TO postgres;

--
-- Name: transaction_type; Type: TYPE; Schema: finance_app; Owner: postgres
--

CREATE TYPE finance_app.transaction_type AS ENUM (
    'income',
    'expense',
    'transfer'
);


ALTER TYPE finance_app.transaction_type OWNER TO postgres;

--
-- Name: trg_func_update_debt_installment(); Type: FUNCTION; Schema: finance_app; Owner: postgres
--

CREATE FUNCTION finance_app.trg_func_update_debt_installment() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'INSERT' AND NEW.debt_id IS NOT NULL THEN
        UPDATE finance_app.debts SET 
            paid_amount = paid_amount + NEW.total_amount,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = NEW.debt_id;
        
        UPDATE finance_app.debts SET status = 'paid_off' 
        WHERE id = NEW.debt_id AND paid_amount >= total_amount;
        
    ELSIF TG_OP = 'DELETE' AND OLD.debt_id IS NOT NULL THEN
        UPDATE finance_app.debts SET 
            paid_amount = paid_amount - OLD.total_amount,
            updated_at = CURRENT_TIMESTAMP
        WHERE id = OLD.debt_id;
        
        UPDATE finance_app.debts SET status = 'active'
        WHERE id = OLD.debt_id AND paid_amount < total_amount;
    END IF;

    RETURN NEW;
END;
$$;


ALTER FUNCTION finance_app.trg_func_update_debt_installment() OWNER TO postgres;

--
-- Name: trg_func_update_wallet_balance(); Type: FUNCTION; Schema: finance_app; Owner: postgres
--

CREATE FUNCTION finance_app.trg_func_update_wallet_balance() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- Logika untuk INSERT
    IF TG_OP = 'INSERT' THEN
        IF NEW.type = 'income' THEN
            UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'expense' THEN
            UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
        ELSIF NEW.type = 'transfer' THEN
            UPDATE finance_app.wallets SET balance = balance - NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.wallet_id;
            UPDATE finance_app.wallets SET balance = balance + NEW.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = NEW.to_wallet_id;
        END IF;
        
    -- Logika untuk DELETE
    ELSIF TG_OP = 'DELETE' THEN
        IF OLD.type = 'income' THEN
            UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
        ELSIF OLD.type = 'expense' THEN
            UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
        ELSIF OLD.type = 'transfer' THEN
            UPDATE finance_app.wallets SET balance = balance + OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.wallet_id;
            UPDATE finance_app.wallets SET balance = balance - OLD.total_amount, updated_at = CURRENT_TIMESTAMP WHERE id = OLD.to_wallet_id;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$;


ALTER FUNCTION finance_app.trg_func_update_wallet_balance() OWNER TO postgres;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: categories; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.categories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name character varying(100) NOT NULL,
    type finance_app.transaction_type NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE finance_app.categories OWNER TO postgres;

--
-- Name: debts; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.debts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    counterparty_name character varying(150) NOT NULL,
    type finance_app.debt_type NOT NULL,
    total_amount bigint DEFAULT 0 NOT NULL,
    paid_amount bigint DEFAULT 0 NOT NULL,
    status finance_app.debt_status DEFAULT 'active'::finance_app.debt_status NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE finance_app.debts OWNER TO postgres;

--
-- Name: transaction_items; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.transaction_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    transaction_id uuid NOT NULL,
    item_name character varying(200) NOT NULL,
    qty integer DEFAULT 1 NOT NULL,
    price bigint DEFAULT 0 NOT NULL,
    subtotal bigint DEFAULT 0 NOT NULL,
    is_split boolean DEFAULT false,
    debt_id uuid
);


ALTER TABLE finance_app.transaction_items OWNER TO postgres;

--
-- Name: trx_ref_seq; Type: SEQUENCE; Schema: finance_app; Owner: postgres
--

CREATE SEQUENCE finance_app.trx_ref_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 20;


ALTER SEQUENCE finance_app.trx_ref_seq OWNER TO postgres;

--
-- Name: transactions; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.transactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    type finance_app.transaction_type NOT NULL,
    reference_code character varying(50) DEFAULT ('TRX-'::text || ((nextval('finance_app.trx_ref_seq'::regclass))::character varying)::text),
    wallet_id uuid NOT NULL,
    to_wallet_id uuid,
    debt_id uuid,
    category_id uuid,
    total_amount bigint DEFAULT 0 NOT NULL,
    personal_amount bigint DEFAULT 0 NOT NULL,
    split_amount bigint DEFAULT 0 NOT NULL,
    description text,
    transaction_date timestamp with time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE finance_app.transactions OWNER TO postgres;

--
-- Name: users; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL,
    email character varying(150) NOT NULL,
    password_hash character varying(255) NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE finance_app.users OWNER TO postgres;

--
-- Name: v_debt_summary; Type: VIEW; Schema: finance_app; Owner: postgres
--

CREATE VIEW finance_app.v_debt_summary AS
 SELECT user_id,
    type AS debt_type,
    sum(total_amount) AS total_debt,
    sum(paid_amount) AS total_paid,
    sum((total_amount - paid_amount)) AS total_remaining
   FROM finance_app.debts
  WHERE (status = 'active'::finance_app.debt_status)
  GROUP BY user_id, type;


ALTER VIEW finance_app.v_debt_summary OWNER TO postgres;

--
-- Name: v_monthly_personal_expenses; Type: VIEW; Schema: finance_app; Owner: postgres
--

CREATE VIEW finance_app.v_monthly_personal_expenses AS
 SELECT user_id,
    to_char(transaction_date, 'YYYY-MM'::text) AS month_year,
    sum(personal_amount) AS total_expense
   FROM finance_app.transactions
  WHERE (type = 'expense'::finance_app.transaction_type)
  GROUP BY user_id, (to_char(transaction_date, 'YYYY-MM'::text));


ALTER VIEW finance_app.v_monthly_personal_expenses OWNER TO postgres;

--
-- Name: wallets; Type: TABLE; Schema: finance_app; Owner: postgres
--

CREATE TABLE finance_app.wallets (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name character varying(100) NOT NULL,
    balance bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp with time zone DEFAULT CURRENT_TIMESTAMP
);


ALTER TABLE finance_app.wallets OWNER TO postgres;

--
-- Name: categories categories_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.categories
    ADD CONSTRAINT categories_pkey PRIMARY KEY (id);


--
-- Name: debts debts_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.debts
    ADD CONSTRAINT debts_pkey PRIMARY KEY (id);


--
-- Name: transaction_items transaction_items_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transaction_items
    ADD CONSTRAINT transaction_items_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_pkey PRIMARY KEY (id);


--
-- Name: transactions transactions_reference_code_key; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_reference_code_key UNIQUE (reference_code);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: wallets wallets_pkey; Type: CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.wallets
    ADD CONSTRAINT wallets_pkey PRIMARY KEY (id);


--
-- Name: idx_debts_user_status; Type: INDEX; Schema: finance_app; Owner: postgres
--

CREATE INDEX idx_debts_user_status ON finance_app.debts USING btree (user_id, status) WHERE (status = 'active'::finance_app.debt_status);


--
-- Name: idx_transactions_user_date; Type: INDEX; Schema: finance_app; Owner: postgres
--

CREATE INDEX idx_transactions_user_date ON finance_app.transactions USING btree (user_id, transaction_date DESC);


--
-- Name: idx_transactions_wallet; Type: INDEX; Schema: finance_app; Owner: postgres
--

CREATE INDEX idx_transactions_wallet ON finance_app.transactions USING btree (wallet_id);


--
-- Name: idx_trx_items_trx_id; Type: INDEX; Schema: finance_app; Owner: postgres
--

CREATE INDEX idx_trx_items_trx_id ON finance_app.transaction_items USING btree (transaction_id);


--
-- Name: transactions trg_transaction_debt_update; Type: TRIGGER; Schema: finance_app; Owner: postgres
--

CREATE TRIGGER trg_transaction_debt_update AFTER INSERT OR DELETE ON finance_app.transactions FOR EACH ROW EXECUTE FUNCTION finance_app.trg_func_update_debt_installment();


--
-- Name: transactions trg_transaction_wallet_update; Type: TRIGGER; Schema: finance_app; Owner: postgres
--

CREATE TRIGGER trg_transaction_wallet_update AFTER INSERT OR DELETE ON finance_app.transactions FOR EACH ROW EXECUTE FUNCTION finance_app.trg_func_update_wallet_balance();


--
-- Name: categories categories_user_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.categories
    ADD CONSTRAINT categories_user_id_fkey FOREIGN KEY (user_id) REFERENCES finance_app.users(id) ON DELETE CASCADE;


--
-- Name: debts debts_user_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.debts
    ADD CONSTRAINT debts_user_id_fkey FOREIGN KEY (user_id) REFERENCES finance_app.users(id) ON DELETE CASCADE;


--
-- Name: transaction_items transaction_items_debt_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transaction_items
    ADD CONSTRAINT transaction_items_debt_id_fkey FOREIGN KEY (debt_id) REFERENCES finance_app.debts(id);


--
-- Name: transaction_items transaction_items_transaction_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transaction_items
    ADD CONSTRAINT transaction_items_transaction_id_fkey FOREIGN KEY (transaction_id) REFERENCES finance_app.transactions(id) ON DELETE CASCADE;


--
-- Name: transactions transactions_category_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_category_id_fkey FOREIGN KEY (category_id) REFERENCES finance_app.categories(id);


--
-- Name: transactions transactions_debt_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_debt_id_fkey FOREIGN KEY (debt_id) REFERENCES finance_app.debts(id);


--
-- Name: transactions transactions_to_wallet_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_to_wallet_id_fkey FOREIGN KEY (to_wallet_id) REFERENCES finance_app.wallets(id);


--
-- Name: transactions transactions_user_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_user_id_fkey FOREIGN KEY (user_id) REFERENCES finance_app.users(id) ON DELETE CASCADE;


--
-- Name: transactions transactions_wallet_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.transactions
    ADD CONSTRAINT transactions_wallet_id_fkey FOREIGN KEY (wallet_id) REFERENCES finance_app.wallets(id);


--
-- Name: wallets wallets_user_id_fkey; Type: FK CONSTRAINT; Schema: finance_app; Owner: postgres
--

ALTER TABLE ONLY finance_app.wallets
    ADD CONSTRAINT wallets_user_id_fkey FOREIGN KEY (user_id) REFERENCES finance_app.users(id) ON DELETE CASCADE;


--
-- Name: SCHEMA finance_app; Type: ACL; Schema: -; Owner: postgres
--

GRANT USAGE ON SCHEMA finance_app TO backend_worker;


--
-- Name: TABLE categories; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.categories TO backend_worker;


--
-- Name: TABLE debts; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.debts TO backend_worker;


--
-- Name: TABLE transaction_items; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.transaction_items TO backend_worker;


--
-- Name: SEQUENCE trx_ref_seq; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,USAGE ON SEQUENCE finance_app.trx_ref_seq TO backend_worker;


--
-- Name: TABLE transactions; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.transactions TO backend_worker;


--
-- Name: TABLE users; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.users TO backend_worker;


--
-- Name: TABLE v_debt_summary; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.v_debt_summary TO backend_worker;


--
-- Name: TABLE v_monthly_personal_expenses; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.v_monthly_personal_expenses TO backend_worker;


--
-- Name: TABLE wallets; Type: ACL; Schema: finance_app; Owner: postgres
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE finance_app.wallets TO backend_worker;


--
-- PostgreSQL database dump complete
--

\unrestrict gnV4VQUUMdYCx3kc62Q5MUWK2P0TkrQZjBxwibnnasV1FVtp5qxfF0FhDtHeAOQ

