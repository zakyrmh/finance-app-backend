package repositories

import (
	"context"
	"finance-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type WalletRepository struct {
	pool *pgxpool.Pool
}

func NewWalletRepository(pool *pgxpool.Pool) *WalletRepository {
	return &WalletRepository{pool: pool}
}

// Create - Membuat dompet baru
func (r *WalletRepository) Create(ctx context.Context, wallet *models.Wallet) error {
	query := `
		INSERT INTO wallets (user_id, name, balance) 
		VALUES ($1, $2, $3) 
		RETURNING id, created_at, updated_at`

	// RETURNING menangkap ID dan Timestamp yang digenerate otomatis oleh PostgreSQL
	err := r.pool.QueryRow(ctx, query, wallet.UserID, wallet.Name, wallet.Balance).
		Scan(&wallet.ID, &wallet.CreatedAt, &wallet.UpdatedAt)
	return err
}

// GetAllByUserID - Mengambil semua dompet milik satu user dengan pagination
func (r *WalletRepository) GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]models.Wallet, error) {
	query := `SELECT id, user_id, name, balance, created_at, updated_at 
	          FROM wallets 
	          WHERE user_id = $1 
	          ORDER BY created_at DESC 
	          LIMIT $2 OFFSET $3`
	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var wallets []models.Wallet
	for rows.Next() {
		var w models.Wallet
		if err := rows.Scan(&w.ID, &w.UserID, &w.Name, &w.Balance, &w.CreatedAt, &w.UpdatedAt); err != nil {
			return nil, err
		}
		wallets = append(wallets, w)
	}
	return wallets, nil
}

// Update - Mengubah nama dompet (hanya jika milik user yang bersangkutan)
func (r *WalletRepository) Update(ctx context.Context, id string, userID string, name string) error {
	query := `UPDATE wallets SET name = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2 AND user_id = $3`
	cmdTag, err := r.pool.Exec(ctx, query, name, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("dompet tidak ditemukan atau bukan milik Anda")
	}
	return nil
}

// Delete - Menghapus dompet (hanya jika milik user yang bersangkutan)
func (r *WalletRepository) Delete(ctx context.Context, id string, userID string) error {
	query := `DELETE FROM wallets WHERE id = $1 AND user_id = $2`
	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("dompet tidak ditemukan atau bukan milik Anda")
	}
	return nil
}

// HasTransactions - Mengecek apakah dompet masih memiliki transaksi terkait
func (r *WalletRepository) HasTransactions(ctx context.Context, walletID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM transactions WHERE wallet_id = $1 OR to_wallet_id = $1)`,
		walletID,
	).Scan(&exists)
	return exists, err
}

// ExistsByIDAndUser - Mengecek apakah dompet ada dan dimiliki oleh user tertentu (H-01)
func (r *WalletRepository) ExistsByIDAndUser(ctx context.Context, walletID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM wallets WHERE id = $1 AND user_id = $2)`,
		walletID, userID,
	).Scan(&exists)
	return exists, err
}

