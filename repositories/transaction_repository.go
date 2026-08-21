package repositories

import (
	"context"
	"finance-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// Create mengeksekusi insert ke transactions dan transaction_items dalam satu ACID Block
func (r *TransactionRepository) Create(ctx context.Context, trx *models.Transaction) error {
	// 1. Mulai ACID Transaction
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	// Defer rollback jika terjadi panic atau error sebelum Commit
	defer tx.Rollback(ctx)

	var dbDebtID interface{}
	if trx.DebtID != "" {
		dbDebtID = trx.DebtID
	} else {
		dbDebtID = nil
	}

	var dbToWalletID interface{}
	if trx.ToWalletID != "" {
		dbToWalletID = trx.ToWalletID
	} else {
		dbToWalletID = nil
	}

	var dbCategoryID interface{}
	if trx.CategoryID != "" {
		dbCategoryID = trx.CategoryID
	} else {
		dbCategoryID = nil
	}

	// 2. Insert ke tabel transactions (Trigger DB akan otomatis update saldo dompet di sini!)
	queryTrx := `
        INSERT INTO transactions (user_id, type, wallet_id, total_amount, personal_amount, split_amount, description, debt_id, to_wallet_id, category_id)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
        RETURNING id, reference_code, created_at`

	err = tx.QueryRow(ctx, queryTrx,
		trx.UserID, trx.Type, trx.WalletID, trx.TotalAmount, trx.PersonalAmount, trx.SplitAmount, trx.Description, dbDebtID, dbToWalletID, dbCategoryID,
	).Scan(&trx.ID, &trx.ReferenceCode, &trx.CreatedAt)

	if err != nil {
		return err // Otomatis rollback karena defer
	}

	// 3. Insert ke tabel transaction_items
	queryItem := `
		INSERT INTO transaction_items (transaction_id, item_name, qty, price, subtotal, is_split, debt_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	for i, item := range trx.Items {
		var itemDebtID interface{}
		if item.DebtID != "" {
			itemDebtID = item.DebtID
		} else {
			itemDebtID = nil
		}

		_, err = tx.Exec(ctx, queryItem, trx.ID, item.ItemName, item.Qty, item.Price, item.Subtotal, item.IsSplit, itemDebtID)
		if err != nil {
			return err
		}
		trx.Items[i].TransactionID = trx.ID
	}

	// 4. Jika semua lancar, Commit secara permanen
	return tx.Commit(ctx)
}

// GetAll mendapatkan riwayat transaksi dengan pagination
func (r *TransactionRepository) GetAll(ctx context.Context, userID string, limit, offset int) ([]models.Transaction, error) {
	query := `SELECT id, type, reference_code, wallet_id, total_amount, description, created_at 
	          FROM transactions 
	          WHERE user_id = $1 
	          ORDER BY created_at DESC 
	          LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trxs []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.Type, &t.ReferenceCode, &t.WalletID, &t.TotalAmount, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		trxs = append(trxs, t)
	}
	return trxs, nil
}
