package models

import (
	"time"
)

type TransactionItem struct {
	ID            string `json:"id,omitempty"`
	TransactionID string `json:"transaction_id,omitempty"`
	ItemName      string `json:"item_name"`
	Qty           int    `json:"qty"`
	Price         int64  `json:"price"`
	Subtotal      int64  `json:"subtotal"`
	IsSplit       bool   `json:"is_split"`
	DebtID        string `json:"debt_id,omitempty"`
	CategoryID    string `json:"category_id"`
	CategoryName  string `json:"category_name,omitempty"`
	CategoryType  string `json:"category_type,omitempty"`
}

// CreateTransactionItemRequest payload item transaksi dari client.
// CategoryID wajib (kategori adalah satu-satunya sumber kategori per transaksi).
type CreateTransactionItemRequest struct {
	ItemName   string `json:"item_name"`
	Qty        int    `json:"qty"`
	Price      int64  `json:"price"`
	IsSplit    bool   `json:"is_split"`
	DebtID     string `json:"debt_id,omitempty"`
	CategoryID string `json:"category_id"`
}

type Transaction struct {
	ID              string            `json:"id,omitempty"`
	UserID          string            `json:"user_id"`
	Type            string            `json:"type"` // 'income', 'expense', atau 'transfer'
	ReferenceCode   string            `json:"reference_code,omitempty"`
	WalletID        string            `json:"wallet_id"`
	ToWalletID      string            `json:"to_wallet_id,omitempty"`
	TotalAmount     int64             `json:"total_amount"`
	PersonalAmount  int64             `json:"personal_amount"`
	SplitAmount     int64             `json:"split_amount"`
	Description     string            `json:"description"`
	TransactionDate time.Time         `json:"transaction_date,omitempty"`
	CreatedAt       time.Time         `json:"created_at,omitempty"`
	Items           []TransactionItem `json:"items,omitempty"`
	DebtID          string            `json:"debt_id,omitempty"`
	DeletedAt       *time.Time        `json:"deleted_at,omitempty"`
	// CategoryID selalu NULL: kategori kini hanya ada di item (policy dijaga service).
	CategoryID *string `json:"category_id"`
}

type TransactionCreateRequest struct {
	UserID      string                         `json:"user_id"`
	Type        string                         `json:"type"` // "income", "expense", atau "transfer"
	WalletID    string                         `json:"wallet_id"`
	ToWalletID  string                         `json:"to_wallet_id,omitempty"`
	CategoryID  string                         `json:"category_id,omitempty"` // header — harus kosong
	Description string                         `json:"description"`
	Items       []CreateTransactionItemRequest `json:"items"` // Minimal 1 item
}

// UpdateTransactionRequest payload untuk mengedit transaksi.
// Mirip create, plus transaction_date wajib (semua field bisa diedit).
type UpdateTransactionRequest struct {
	UserID          string                         `json:"user_id"`
	Type            string                         `json:"type"` // "income", "expense", atau "transfer"
	WalletID        string                         `json:"wallet_id"`
	ToWalletID      string                         `json:"to_wallet_id,omitempty"`
	CategoryID      string                         `json:"category_id,omitempty"` // header — harus kosong
	Description     string                         `json:"description,omitempty"`
	TransactionDate time.Time                      `json:"transaction_date"`
	Items           []CreateTransactionItemRequest `json:"items"` // Minimal 1 item
}
