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
}

type Transaction struct {
	ID             string            `json:"id,omitempty"`
	UserID         string            `json:"user_id"`
	Type           string            `json:"type"` // 'income' atau 'expense'
	ReferenceCode  string            `json:"reference_code,omitempty"`
	WalletID       string            `json:"wallet_id"`
	ToWalletID     string            `json:"to_wallet_id,omitempty"`
	TotalAmount    int64             `json:"total_amount"`
	PersonalAmount int64             `json:"personal_amount"`
	SplitAmount    int64             `json:"split_amount"`
	Description    string            `json:"description"`
	CreatedAt      time.Time         `json:"created_at,omitempty"`
	Items          []TransactionItem `json:"items,omitempty"`
	DebtID         string            `json:"debt_id,omitempty"`
	CategoryID     string            `json:"category_id,omitempty"`
}

type TransactionCreateRequest struct {
	UserID      string            `json:"user_id"`
	Type        string            `json:"type"` // "income" atau "expense"
	WalletID    string            `json:"wallet_id"`
	ToWalletID  string            `json:"to_wallet_id,omitempty"`
	CategoryID  string            `json:"category_id,omitempty"`
	Description string            `json:"description"`
	Items       []TransactionItem `json:"items"` // Minimal 1 item
}
