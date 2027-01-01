# 💰 Finance Backend API

Sistem RESTful API backend untuk pencatatan dan manajemen keuangan pribadi, multi-dompet, kategori, transaksi cerdas (*split-bill*, transfer, pemasukan, pengeluaran), serta pelacakan hutang/piutang. Dibangun dengan **Go (Golang)**, **Fiber v3**, dan **PostgreSQL** yang memanfaatkan *database triggers* untuk kalkulasi otomatis dan konsistensi data tingkat tinggi (ACID).

---

## 🛠️ Tech Stack & Architecture

- **Language:** Go (Golang) `1.27`
- **HTTP Framework:** [Fiber v3](https://docs.gofiber.io/next) (`v3.5.0`)
- **Database Driver & Pool:** [pgx/v5](https://github.com/jackc/pgx) (`pgxpool`)
- **Database Engine:** PostgreSQL 18+ (Custom schema `finance_app`, Enums, Triggers, Views)
- **Authentication:** JWT (`golang-jwt/jwt/v5`) dengan *HttpOnly Cookie* & *Bearer Token fallback*
- **Hashing:** `golang.org/x/crypto/bcrypt`
- **Design Pattern:** *Layered Clean Architecture* (Dependency Injection & Interface-driven)

```
[ HTTP Request ]
       │
       ▼
 [ Fiber v3 Router & Middleware ] (CORS, Logger, JWT Auth)
       │
       ▼
  [ Handlers Layer ] (HTTP Binding, Validation, Unified Error Handling)
       │
       ▼
  [ Services Layer (Interfaces) ] (Business Logic, Validation Rules)
       │
       ▼
 [ Repositories Layer ] (Row-Level Security, SQL Queries via pgxpool)
       │
       ▼
 [ PostgreSQL Database ] (Triggers, Sequences, Views, Foreign Keys)
```

---

## 🌟 Fitur Utama

- **💼 Manajemen Multi-Dompet (Wallets):** Kelola saldo rekening bank, e-wallet, dan uang tunai secara terpisah dengan dukungan paginasi.
- **🏷️ Kategori Keuangan (Categories):** Pengelompokan jenis pengeluaran (*expense*) dan pemasukan (*income*).
- **💸 Transaksi Cerdas (Transactions):**
  - Pencatatan multi-item per transaksi.
  - Tipe: Pemasukan (*income*), Pengeluaran (*expense*), dan Transfer antar dompet.
  - Fitur **Split-Bill**: Memisahkan porsi pengeluaran pribadi (*personal amount*) dan porsi patungan teman (*split amount*).
  - Integrasi pembayaran cicilan hutang/piutang via transaksi.
- **🤝 Hutang & Piutang (Debts):**
  - Pelacakan hutang (*payable*) dan piutang (*receivable*).
  - Status otomatis berubah menjadi `paid_off` saat akumulasi pembayaran mencukupi melalui database trigger.
- **⚡ Otomatisasi Database (Triggers & Views):** Mutasi saldo dompet dan cicilan hutang dihitung langsung di engine database via PostgreSQL Triggers untuk performa maksimal.
- **🔒 Keamanan Kelas Industri:**
  - Pencegahan **IDOR** dengan *Row-Level Authorization* di setiap endpoint.
  - JWT Algorithm Whitelist (`HS256`) & Expiration Check.
  - *HttpOnly SameSite Cookie* untuk mitigasi XSS.
  - Restrictive CORS (whitelist origin dari environment).

---

## 📁 Struktur Direktori

```
finance-app/
├── database/            # Inisialisasi koneksi pgxpool PostgreSQL
│   └── db.go
├── handlers/            # HTTP controller & routing handlers
│   ├── auth_handler.go
│   ├── category_handler.go
│   ├── debt_handler.go
│   ├── response.go      # Centralized error & response helper
│   ├── transaction_handler.go
│   └── wallet_handler.go
├── models/              # Entity models, DTO request/response, AppError, Pagination
│   ├── apperror.go
│   ├── category.go
│   ├── debt.go
│   ├── pagination.go
│   ├── transaction.go
│   ├── user.go
│   └── wallet.go
├── repositories/        # Database query layer (pgxpool)
│   ├── auth_repository.go
│   ├── category_repository.go
│   ├── debt_repository.go
│   ├── transaction_repository.go
│   └── wallet_repository.go
├── routes/              # Registrasi route publik & privat (JWT middleware)
│   └── api.go
├── services/            # Business logic layer (Interface-driven)
│   ├── auth_service.go
│   ├── category_service.go
│   ├── debt_service.go
│   ├── transaction_service.go
│   └── wallet_service.go
├── sql/                 # Skrip DDL, Triggers, Views, & Schema PostgreSQL
│   ├── init_db.sql      # Setup schema, role backend_worker, tabel, trigger, view
│   ├── skema_db.sql     # Referensi skema
│   ├── seed_categories.sql
│   └── migrations/      # Migrasi incremental (NNN_deskripsi.sql)
├── .env                 # Environment configuration (di-gitignore)
├── .env.example         # Contoh environment configuration (di-commit)
├── .gitignore           # Git ignore rules
├── go.mod
├── go.sum
├── main.go              # Entry point aplikasi
└── README.md
```

---

## 🚀 Panduan Memulai (Getting Started)

### 1. Prasyarat
- **Go:** Versi `1.27` atau lebih baru (sesuai `go.mod`)
- **PostgreSQL:** Versi `14` atau lebih baru

### 2. Setup Database PostgreSQL
Jalankan skrip DDL yang ada pada file `sql/init_db.sql` di database PostgreSQL Anda:

```bash
psql -U postgres -d postgres -f sql/init_db.sql
```
> Skrip di atas akan membuat schema `finance_app`, role `backend_worker`, tabel-tabel, triggers, sequences, dan views analitik.

### 3. Konfigurasi Environment (`.env`)
Salin contoh konfigurasi lalu sesuaikan dengan kredensial database Anda:

```bash
cp .env.example .env
```

Isi `.env.example` (semua variabel yang dibaca aplikasi):

```env
# Format: postgres://username:password@host:port/dbname?options
DATABASE_URL=postgres://backend_worker:backend_secret_123@localhost:5432/db_finance_app?sslmode=disable&search_path=finance_app

# Kunci rahasia untuk menandatangani JWT (Wajib, minimal 32 karakter, bukan placeholder)
# Generate: openssl rand -base64 48
JWT_SECRET_KEY=ganti_dengan_kunci_rahasia_acak_minimal_32_karakter_64_lebih_baik

# Whitelist domain frontend untuk CORS, dipisah koma (opsional, default: http://localhost:3000)
ALLOWED_ORIGINS=http://localhost:3000,http://127.0.0.1:3000

# Port server (opsional, default: 8080)
PORT=8080

# Lingkungan aplikasi: 'development'/'local' membuat cookie auth Secure=false (untuk HTTP localhost)
APP_ENV=development

# (Opsional) Paksa flag Secure cookie auth true/false; mengalahkan APP_ENV
# COOKIE_SECURE=false
```

> `JWT_SECRET_KEY` divalidasi saat startup: jika kosong, kurang dari 32 karakter, atau berisi placeholder (`ganti`, `changeme`, `placeholder`), server menolak berjalan.

### 4. Menjalankan Aplikasi

```bash
# Unduh dependency
go mod tidy

# Jalankan server
go run main.go
```

Atau lakukan *build* binary:
```bash
go build -o finance-app.exe main.go
./finance-app.exe
```

Server akan aktif di `http://localhost:8080`. Cek cepat dengan:

```bash
curl http://localhost:8080/api/v1/health
# {"status":"success"}
```

---

## 🔗 Menghubungkan Backend ke Frontend

Frontend Nuxt (`finance-app-frontend/`) memanggil API lewat `useApi()` dengan `baseURL` dari `runtimeConfig.public.apiBase` (`NUXT_PUBLIC_API_BASE`, default `/api/v1`). Ada dua mode koneksi:

### A. Mode Development (disarankan, via proxy Nuxt)
Di `finance-app-frontend/nuxt.config.ts` sudah ada `routeRules` yang mem-proxy `/api/v1/**` ke `http://127.0.0.1:8080/api/v1/**`.

1. Jalankan backend:
   ```bash
   go run main.go   # http://localhost:8080
   ```
2. Di `finance-app-frontend/.env`, cukup:
   ```env
   NUXT_PUBLIC_API_BASE=/api/v1
   ```
3. Jalankan frontend:
   ```bash
   pnpm dev         # http://localhost:3000
   ```
Browser memanggil `http://localhost:3000/api/v1/...` → diteruskan Nuxt ke backend. Cookie auth (`token`) terpasang di origin frontend, jadi *same-origin* dan tidak terkena CORS.

### B. Mode Langsung (tanpa proxy) / Produksi
Set `NUXT_PUBLIC_API_BASE` ke URL absolut backend:
```env
NUXT_PUBLIC_API_BASE=http://localhost:8080/api/v1
```
Lalu daftarkan origin frontend di backend (`ALLOWED_ORIGINS`), karena request menjadi lintas-origin (CORS + `credentials: 'include'`):
```env
# finance-app-backend/.env
ALLOWED_ORIGINS=http://localhost:3000
```
Syarat agar cookie auth tetap jalan di mode ini:
- `AllowCredentials: true` (sudah aktif di `main.go`) dan origin **tidak boleh** `*`.
- Di HTTPS produksi, biarkan `APP_ENV` kosong / `COOKIE_SECURE=true` agar cookie ber-flag `Secure`.
- Jika backend & frontend beda *site* (bukan sekadar beda port di `localhost`), cookie `SameSite=Lax` tidak akan terkirim lintas-site; letakkan keduanya di belakang domain yang sama (reverse proxy) atau gunakan Bearer token.

### Ringkasan variabel yang harus sinkron

| Backend (`finance-app-backend/.env`) | Frontend (`finance-app-frontend/.env`) | Keterangan |
| --- | --- | --- |
| `PORT=8080` | proxy `routeRules` di `nuxt.config.ts` (default `127.0.0.1:8080`) | Samakan port bila diubah |
| `ALLOWED_ORIGINS=http://localhost:3000` | URL asal tempat frontend dibuka | Wajib saat mode langsung/produksi |
| `APP_ENV=development` (kosong di produksi) | - | Mengatur flag `Secure` cookie `token` |

---

## 📚 Dokumentasi API Endpoint

Semua request dan response menggunakan format `application/json`. Endpoint privat memerlukan autentikasi melalui **HttpOnly Cookie (`token`)** atau header **`Authorization: Bearer <token>`**.

### 1. Health Check
- **`GET /api/v1/health`**
  - **Response (200 OK):**
    ```json
    { "status": "success" }
    ```

---

### 2. Autentikasi (Auth)
- **`POST /api/v1/auth/register`**
  - **Request Body:**
    ```json
    {
      "name": "John Doe",
      "email": "user@example.com",
      "password": "password123"
    }
    ```
  - **Validasi:**
    - `name`, `email`, dan `password` wajib diisi.
    - `name` maksimal 100 karakter.
    - `email` harus valid dan maksimal 150 karakter.
    - `password` minimal 8 karakter.
    - `email` harus unik.
  - **Response (201 Created):**
    ```json
    {
      "message": "Register berhasil",
      "data": {
        "id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "name": "John Doe",
        "email": "user@example.com",
        "created_at": "2026-08-21T10:00:00Z"
      }
    }
    ```
  > Password di-hash menggunakan bcrypt sebelum disimpan. Setelah register berhasil, token JWT otomatis diset ke `HttpOnly` Cookie bernama `token` (berlaku 24 jam), sama seperti login.

- **`POST /api/v1/auth/login`**
  - **Request Body:**
    ```json
    {
      "email": "user@example.com",
      "password": "password123"
    }
    ```
  - **Response (200 OK):**
    ```json
    {
      "message": "Login berhasil",
      "data": {
        "id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "name": "John Doe",
        "email": "user@example.com",
        "created_at": "2026-08-21T10:00:00Z"
      }
    }
    ```
  > Token JWT diset secara otomatis ke dalam `HttpOnly` Cookie bernama `token` (berlaku 24 jam).

- **`POST /api/v1/auth/logout`**
  - **Response (200 OK):**
    ```json
    {
      "message": "Logout berhasil"
    }
    ```
  > Menghapus cookie `token` dari browser dengan mengirimkan `Set-Cookie` expire.

- **`GET /api/v1/auth/me`** (Private)
  - **Headers / Cookie:** Membutuhkan `token` cookie atau header `Authorization: Bearer <token>`
  - **Response (200 OK):**
    ```json
    {
      "message": "Data user berhasil diambil",
      "data": {
        "id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "name": "John Doe",
        "email": "user@example.com",
        "created_at": "2026-08-21T10:00:00Z"
      }
    }
    ```

---

### 3. Dompet (Wallets)
- **`POST /api/v1/wallets`** — Buat dompet baru
  - **Request Body:**
    ```json
    {
      "name": "BCA Utama"
    }
    ```
  - **Response (201 Created):**
    ```json
    {
      "message": "Dompet berhasil dibuat",
      "data": {
        "id": "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22",
        "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
        "name": "BCA Utama",
        "balance": 0,
        "created_at": "2026-08-21T10:05:00Z",
        "updated_at": "2026-08-21T10:05:00Z"
      }
    }
    ```

- **`GET /api/v1/wallets?page=1&limit=20`** — Ambil daftar dompet (Paginasi)
  - **Response (200 OK):**
    ```json
    {
      "message": "Data dompet berhasil diambil",
      "page": 1,
      "limit": 20,
      "data": [
        {
          "id": "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22",
          "user_id": "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11",
          "name": "BCA Utama",
          "balance": 5000000,
          "created_at": "2026-08-21T10:05:00Z",
          "updated_at": "2026-08-21T10:05:00Z"
        }
      ]
    }
    ```

- **`PUT /api/v1/wallets/:id`** — Ubah nama dompet
  - **Request Body:**
    ```json
    {
      "name": "BCA Tabungan"
    }
    ```

- **`DELETE /api/v1/wallets/:id`** — Hapus dompet *(ditolak dengan 409 jika masih memiliki riwayat transaksi)*

---

### 4. Kategori (Categories)
- **`POST /api/v1/categories`** — Buat kategori baru
  - **Request Body:**
    ```json
    {
      "name": "Makanan & Minuman",
      "type": "expense"
    }
    ```
    *(Tipe yang valid: `income` atau `expense`)*

- **`GET /api/v1/categories`** — Ambil daftar kategori milik user
- **`PUT /api/v1/categories/:id`** — Ubah nama kategori
- **`DELETE /api/v1/categories/:id`** — Hapus kategori *(ditolak dengan 409 jika masih dipakai di transaksi)*

---

### 5. Transaksi (Transactions)
- **`POST /api/v1/transactions`** — Catat transaksi baru
  - **Contoh Transaksi Pengeluaran + Split Bill:**
    ```json
    {
      "type": "expense",
      "wallet_id": "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22",
      "category_id": "c1eebc99-9c0b-4ef8-bb6d-6bb9bd380a33",
      "description": "Makan siang bersama tim",
      "items": [
        {
          "item_name": "Nasi Goreng Spesial (Pribadi)",
          "qty": 1,
          "price": 35000,
          "is_split": false
        },
        {
          "item_name": "Es Teh Manis (Pribadi)",
          "qty": 1,
          "price": 5000,
          "is_split": false
        },
        {
          "item_name": "Pizza Sharing (Uang Budi)",
          "qty": 1,
          "price": 100000,
          "is_split": true,
          "debt_id": "d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a44"
        }
      ]
    }
    ```
  - **Contoh Transaksi Transfer Antar Dompet:**
    ```json
    {
      "type": "transfer",
      "wallet_id": "b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22",
      "to_wallet_id": "b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a55",
      "description": "Top-up Gopay dari BCA",
      "items": [
        {
          "item_name": "Transfer Saldo",
          "qty": 1,
          "price": 200000,
          "is_split": false
        }
      ]
    }
    ```

- **`GET /api/v1/transactions?page=1&limit=20`** — Riwayat transaksi (Paginasi)

---

### 6. Hutang & Piutang (Debts)
- **`POST /api/v1/debts`** — Catat hutang / piutang baru
  - **Request Body:**
    ```json
    {
      "counterparty_name": "Budi",
      "type": "receivable",
      "total_amount": 100000
    }
    ```
    *(Tipe: `payable` untuk hutang kita ke orang, `receivable` untuk piutang orang ke kita)*

- **`GET /api/v1/debts?page=1&limit=20`** — Daftar hutang/piutang (diurutkan dari status `active` lalu tanggal)
- **`PUT /api/v1/debts/:id`** — Koreksi data hutang/piutang (hanya jika masih berstatus `active`)
- **`DELETE /api/v1/debts/:id`** — Hapus hutang/piutang (hanya jika belum memiliki riwayat pembayaran)

---

## 🛡️ Keamanan & Standar Error

Aplikasi menggunakan standarisasi response error melalui model `AppError`:

| Status Code | Kondisi | Keterangan |
| --- | --- | --- |
| **`400 Bad Request`** | Input / format JSON tidak valid | Validasi kolom kosong, tipe transaksi salah, nominal negatif |
| **`401 Unauthorized`** | Token hilang, invalid, atau kedaluwarsa | JWT verification gagal atau email/password salah |
| **`404 Not Found`** | Resource tidak ditemukan | ID tidak ada atau mencoba akses data milik pengguna lain (*IDOR prevention*) |
| **`409 Conflict`** | Pelanggaran dependensi relasi / duplikasi data | Email sudah terdaftar atau mencoba menghapus dompet/kategori/hutang yang masih memiliki relasi transaksi |
| **`500 Internal Server Error`** | Gangguan database / sistem | Error internal di-log di console server dan tidak membocorkan struktur query/tabel ke client |

---

## 📄 Lisensi
Didistribusikan di bawah lisensi MIT.
