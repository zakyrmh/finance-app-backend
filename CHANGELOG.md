# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.3.0] - 2026-08-23

### Added
- **User Logout API:** Added public `POST /api/v1/auth/logout` endpoint that expires and clears the `HttpOnly` JWT cookie (`token`) with matching `Path: "/"`, `SameSite: "Lax"`, and negative `Max-Age` to terminate user sessions.
- **User Profile API:** Added authenticated `GET /api/v1/auth/me` endpoint to retrieve current user details (`id`, `name`, `email`, `created_at`) directly from validated JWT claims and database lookup, removing the need for frontend workaround queries.

### Changed
- **Explicit Cookie Path:** Explicitly standardized `Path: "/"` across cookie setters (`Login`, `Register`, and `Logout`) to guarantee proper browser cookie scoping and deletion.

## [1.2.0] - 2026-08-22

### Added
- **User Registration API:** Added public `POST /api/v1/auth/register` endpoint with validation for required fields, email format, maximum field lengths, minimum password length, and unique email handling.
- **Register Auto-Login:** Successful registration now issues the same 24-hour JWT `HttpOnly` cookie (`token`) used by login, allowing clients to continue directly into authenticated flows.

### Changed
- **Auth Token Generation:** Extracted JWT creation into a shared service helper so login and register use the same signing algorithm, claims, and expiration behavior.
- **Email Normalization:** Login and register now trim and lowercase email input before database lookup or insert for more predictable account behavior.

### Security
- **Secure Password Storage:** Registration hashes passwords with `golang.org/x/crypto/bcrypt` before persistence; raw passwords are never stored or returned.
- **PostgreSQL Conflict Handling:** Registration uses `INSERT ... RETURNING` via `pgxpool.QueryRow` and maps PostgreSQL unique constraint violation `23505` to a safe `409 Conflict` response without leaking database internals.

## [1.1.0] - 2026-08-21

### Added
- **Categories Feature:** Full CRUD support for transaction categories (`POST`, `GET`, `PUT`, `DELETE` at `/api/v1/categories`) with row-level security.
- **Transaction Category Association:** Added optional `category_id` field in `Transaction` model and `TransactionCreateRequest`.
- **Pagination Support:** Added `models.Pagination` helper and query parameter parsing (`?page=1&limit=20`) across `GET /wallets`, `GET /debts`, and `GET /transactions` endpoints.
- **Structured Error Handling:** Introduced `models.AppError` (`ErrBadRequest`, `ErrUnauthorized`, `ErrNotFound`, `ErrConflict`) and centralized `handleError` helper to standardize HTTP status codes and prevent internal database error leakage to clients.
- **Relational Dependency Protection:** Added `HasTransactions` validation before deleting wallets, categories, or debts, returning `409 Conflict` if dependent transactions exist.
- **Transaction Input Validation:** Added strict validation for transaction types (`income`, `expense`, `transfer`), disallowing transfers to the same wallet, and enforcing positive item quantities and prices.
- **Zero-Setup Database Script:** Enhanced `sql/init_db.sql` to be fully self-contained and idempotent, automatically creating the database `db_finance_app`, role `backend_worker`, schema, extensions, tables, triggers, indexes, and views.
- **Environment Configurations:** Added `ALLOWED_ORIGINS` and `PORT` environment variable support.
- **Documentation:** Comprehensive `README.md` containing architectural flowcharts, tech stack breakdown, getting started guide, and complete API endpoint specifications.

### Changed
- **Dependency Injection for Database Pool:** Refactored all repository constructors (`NewAuthRepository`, `NewWalletRepository`, `NewDebtRepository`, `NewTransactionRepository`, `NewCategoryRepository`) to accept `*pgxpool.Pool` directly, eliminating reliance on the global `database.Pool` variable.
- **Interface-Driven Services:** Decoupled `services` package from concrete `repositories` by defining repository interfaces within the service layer to adhere to the Dependency Inversion Principle (SOLID) and enable mock testing.
- **Dependency Management:** Tidied `go.mod` and `go.sum` to properly categorize direct and indirect dependencies.

### Fixed
- **Database Trigger Return Semantics:** Fixed `trg_func_update_wallet_balance` and `trg_func_update_debt_installment` PostgreSQL trigger functions to return `OLD` instead of `NEW` on `DELETE` operations.
- **No-Op Status Code on Foreign/Missing Records:** Fixed repository `UPDATE` and `DELETE` queries to check `cmdTag.RowsAffected() == 0` and return `404 Not Found` instead of false `200 OK`.
- **Debt Modification on Settled Debts:** Enforced `AND status = 'active'` condition on debt updates to prevent altering debts that are already marked as `paid_off`.

### Security
- **IDOR Vulnerability Fix:** Resolved Insecure Direct Object Reference (IDOR) vulnerabilities across `wallets` and `debts` endpoints by strictly sourcing `user_id` from verified JWT claims (`c.Locals("user_id")`) and adding row-level `AND user_id = $N` filters to all update and delete queries.
- **JWT Signing Algorithm Whitelist:** Enforced HMAC (`HS256`) algorithm validation and mandatory expiration checks via `jwt.WithValidMethods` and `jwt.WithExpirationRequired` to eliminate algorithm confusion attacks (e.g., `alg: none` or RSA/HMAC switching).
- **Startup Secret Validation:** Enforced fatal server termination if `JWT_SECRET_KEY` is missing or empty, preventing tokens from being signed or verified with an empty secret.
- **Restrictive CORS:** Replaced permissive wildcard CORS with configurable origin whitelisting (`ALLOWED_ORIGINS`), `AllowCredentials: true`, and restricted HTTP methods/headers.
- **Credential Leak Prevention:** Created `.gitignore` to prevent sensitive `.env` files, build binaries, test outputs, and IDE configurations from being committed to version control.

---

## [1.0.0] - 2026-08-21

### Added
- Initial release of Finance Backend API using Go and Fiber v3.
- PostgreSQL integration with `pgx/v5` connection pool.
- JWT-based authentication with `HttpOnly` cookie storage and `Bearer` header fallback.
- Multi-wallet management (Create, Read, Update, Delete).
- Transaction recording supporting multi-items, Split Bill calculations, and wallet transfers.
- Debt and loan tracking with automated settlement status.
- PostgreSQL triggers for automatic wallet balance mutations and installment calculations.
- PostgreSQL views for monthly personal expense analytics and active debt summaries.
