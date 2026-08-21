package models

import "time"

// Category merepresentasikan tabel categories di database
type Category struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"` // 'income' atau 'expense'
	CreatedAt time.Time `json:"created_at"`
}

// CategoryCreateRequest payload untuk membuat kategori baru
type CategoryCreateRequest struct {
	UserID string `json:"user_id,omitempty"`
	Name   string `json:"name"`
	Type   string `json:"type"` // 'income' atau 'expense'
}

// CategoryUpdateRequest payload untuk update kategori
type CategoryUpdateRequest struct {
	Name string `json:"name"`
}
