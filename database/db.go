package database

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool adalah variabel global yang akan digunakan oleh repository/service lain
// untuk mengeksekusi query.
var Pool *pgxpool.Pool

// Connect berfungsi untuk menginisialisasi pool koneksi ke PostgreSQL
func Connect() (*pgxpool.Pool, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, fmt.Errorf("variabel DATABASE_URL belum diatur di .env")
	}

	// Mengatur context dengan timeout 10 detik untuk proses koneksi awal
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Parse konfigurasi dari URL
	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("gagal mem-parsing URL database: %v", err)
	}

	// Optional: Anda bisa melakukan tuning koneksi di sini (cocok untuk efisiensi resource)
	config.MaxConns = 20
	config.MinConns = 5
	config.MaxConnIdleTime = 30 * time.Minute

	// Membuat koneksi pool
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat connection pool: %v", err)
	}

	// Ping database untuk memastikan koneksi benar-benar terjalin
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("database tidak merespon (ping gagal): %v", err)
	}

	Pool = pool
	fmt.Println("✅ Berhasil terkoneksi ke PostgreSQL (Schema: finance_app)")
	return pool, nil
}

// Close menutup pool koneksi database
func Close(pool *pgxpool.Pool) {
	if pool != nil {
		pool.Close()
		fmt.Println("🔌 Koneksi database ditutup.")
	} else if Pool != nil {
		Pool.Close()
		fmt.Println("🔌 Koneksi database ditutup.")
	}
}
