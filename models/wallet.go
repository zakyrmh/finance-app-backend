package models

import (
	"time"
)

// Wallet merepresentasikan tabel wallets di database
type Wallet struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Balance   int64     `json:"balance"` // Menggunakan int64 sesuai BIGINT
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WalletCreateRequest adalah payload untuk membuat dompet baru
type WalletCreateRequest struct {
	UserID string `json:"user_id"` // Sementara dikirim manual, nanti bisa dari Token JWT
	Name   string `json:"name"`
}

// WalletUpdateRequest adalah payload untuk mengedit nama dompet
type WalletUpdateRequest struct {
	Name string `json:"name"`
}
