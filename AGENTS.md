# AGENTS.md — Finance App Backend

Panduan singkat konteks project untuk agent. Selalu baca file ini sebelum mengubah kode.

## Stack
- Bahasa: Go `1.27.0` (module `finance-app`)
- HTTP framework: Fiber v3 (`github.com/gofiber/fiber/v3 v3.5.0`) + middleware `logger`, `recover`, `cors`
- Database: PostgreSQL dengan driver `pgx/v5` (`github.com/jackc/pgx/v5 v5.10.0`, `pgxpool`)
- Auth: JWT HS256 (`github.com/golang-jwt/jwt/v5 v5.3.1`), cookie `HttpOnly` + fallback header `Authorization: Bearer`
- Password hashing: `golang.org/x/crypto v0.55.0` (bcrypt)
- Env loader: `github.com/joho/godotenv v1.5.1`

## Struktur folder
- `database/` — koneksi & close `pgxpool.Pool` (`db.go`)
- `routes/` — registrasi route `/api/v1` dan dependency injection (`api.go`)
- `handlers/` — HTTP handler Fiber, parsing JSON/query, response, dan `JWTMiddleware` (tidak ada folder `middleware/` terpisah)
- `services/` — business logic, validasi input & ownership, unit test `*_test.go`
- `repositories/` — query PostgreSQL via `pgxpool` (termasuk transaksi ACID)
- `models/` — DTO request/response, pagination, dan `AppError`
- `sql/` — `skema_db.sql`, `init_db.sql`, `seed_categories.sql`, dan `migrations/`
- `docs/` — dokumentasi API (`API.md`)

## Konvensi (dari kode nyata)
- **Error**: gunakan `models.AppError` (`ErrBadRequest` 400, `ErrUnauthorized` 401, `ErrNotFound` 404, `ErrConflict` 409, `ErrUnprocessable` 422). Handler memanggil `handleError(c, err)` dari `handlers/response.go`; error non-`AppError` di-log ke server dan mengembalikan `500` generik.
- **SQL**: semua query wajib pakai placeholder parameter `$1, $2, ...` (`pgx`), jangan `fmt.Sprintf`. Query multi-tabel yang atomik pakai `pool.Begin(ctx)` + `defer tx.Rollback(ctx)` + `tx.Commit(ctx)`.
- **Auth**: `handlers.JWTMiddleware()` mengekstrak `user_id` dari klaim JWT HS256 ke `c.Locals("user_id")`. Handler selalu mengambil `userID` dari `c.Locals("user_id").(string)`, bukan dari request body.
- **Validasi**: validasi aturan bisnis, batas nilai (H-02), kategori item, dan ownership wallet/debt (H-01) dilakukan di `services/` sebelum repository membuka transaksi DB. Pesan error untuk resource tidak-ada vs milik-user-lain wajib identik (`422`) agar tidak membocorkan oracle.
- **Constructor DI**: dependency service di-inject via constructor (contoh: `NewTransactionService(repo, categories, wallets, debts)`), bukan di-set manual lewat field setelah konstruksi.
- **Migration**: format `NNN_deskripsi_snake_case.sql` di `sql/migrations/` (terakhir: `002_category_per_transaction_item.sql`).
- **Test**: standard Go testing (`go test ./... -count=1`) dengan fake/stub di paket yang sama (contoh: `services/transaction_service_test.go`, `services/transaction_ownership_test.go`).

## Env var (nama saja, jangan tulis nilai)
- `DATABASE_URL` — connection string PostgreSQL (`database/db.go`)
- `JWT_SECRET_KEY` — secret key HS256, minimal 32 karakter dan bukan placeholder (`main.go`, `handlers/auth_handler.go`, `services/auth_service.go`)
- `ALLOWED_ORIGINS` — daftar origin CORS dipisah koma; default `http://localhost:3000` (`main.go`)
- `PORT` — port HTTP server; default `8080` (`main.go`)
- `COOKIE_SECURE` — override flag `Secure` cookie auth (`handlers/auth_handler.go`)
- `APP_ENV` — lingkungan aplikasi; jika `development`/`local` dan `COOKIE_SECURE` kosong, cookie `Secure` = `false` (`handlers/auth_handler.go`)

## Perintah
- Build: `go build ./...`
- Vet: `go vet ./...`
- Test: `go test ./... -count=1`
- Migration: `psql -d db_finance_app -f sql/migrations/<file>.sql`

## PANTANGAN
- Hanya Go + SQL. JANGAN menulis Ruby/JS/TS/Python.
- Istilah "RSpec"/"fixtures"/"ActiveRecord"/"migration .rb"/"Rack::Attack" = SALAH, abaikan. Ini project Go + Fiber + pgx.
- JANGAN ubah `sql/skema_db.sql` / `sql/init_db.sql` untuk perubahan baru — pakai file migrasi baru di `sql/migrations/`.
- JANGAN ubah test lama untuk meloloskan fix.
- JANGAN eksekusi migration ke DB live tanpa konfirmasi.
- JANGAN tulis secret (JWT secret, password DB, API key) ke kode/test/log.
- JANGAN `fmt.Sprintf` untuk SQL — wajib parameter `$1, $2, ...`.
- JANGAN sentuh frontend kecuali diminta eksplisit.
- Kalau butuh keputusan desain yang tidak tercakup, TANYA dulu sebelum implementasi.

## Status security audit
- Batch 1 ✅ (H-02, M-02, M-05, M-06) — commit `1c01944`
- Batch 2 ✅ (H-01) — commit `4735cd7`, refactor constructor — `68ee56c`
- Batch 3 ⏳ (M-01 token_version logout, M-03 rate limit)
- Batch 4 ⏳ (M-04 password DB hardcoded)
- Batch 5 ⏳ (L-01..L-05)
