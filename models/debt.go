package models

import "time"

type Debt struct {
	ID               string    `json:"id,omitempty"`
	UserID           string    `json:"user_id"`
	CounterpartyName string    `json:"counterparty_name"`
	Type             string    `json:"type"` // 'payable' (Hutang) atau 'receivable' (Piutang)
	TotalAmount      int64     `json:"total_amount"`
	PaidAmount       int64     `json:"paid_amount"` // Otomatis diisi oleh Trigger DB
	Status           string    `json:"status"`      // 'active' atau 'paid_off'
	ToWalletID       string    `json:"to_wallet_id,omitempty"`      // Khusus piutang: dompet tujuan uang masuk
	FromWalletID     string    `json:"from_wallet_id,omitempty"`    // Khusus piutang: dompet asal uang keluar
	CreatedAt        time.Time `json:"created_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}

type DebtCreateRequest struct {
	UserID           string `json:"user_id"`
	CounterpartyName string `json:"counterparty_name"`
	Type             string `json:"type"`
	TotalAmount      int64  `json:"total_amount"`
	ToWalletID       string `json:"to_wallet_id,omitempty"`      // Khusus receivable: dompet tujuan
	FromWalletID     string `json:"from_wallet_id,omitempty"`    // Khusus receivable: dompet asal uang keluar (wajib)
}

type DebtUpdateRequest struct {
	CounterpartyName string `json:"counterparty_name"`
	TotalAmount      int64  `json:"total_amount"` // Hanya untuk koreksi salah input awal
}
