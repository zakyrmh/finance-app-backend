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
	CreatedAt        time.Time `json:"created_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at,omitempty"`
}

type DebtCreateRequest struct {
	UserID           string `json:"user_id"`
	CounterpartyName string `json:"counterparty_name"`
	Type             string `json:"type"`
	TotalAmount      int64  `json:"total_amount"`
}

type DebtUpdateRequest struct {
	CounterpartyName string `json:"counterparty_name"`
	TotalAmount      int64  `json:"total_amount"` // Hanya untuk koreksi salah input awal
}
