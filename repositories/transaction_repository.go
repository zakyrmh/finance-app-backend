package repositories

import (
	"context"
	"errors"
	"finance-app/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) *TransactionRepository {
	return &TransactionRepository{pool: pool}
}

// Create mengeksekusi insert ke transactions dan transaction_items dalam satu ACID Block.
// Kategori tidak lagi di header transactions.category_id (selalu NULL); kategori hanya di item.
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

	// 2. Insert ke tabel transactions (Trigger DB akan otomatis update saldo dompet di sini!)
	queryTrx := `
        INSERT INTO transactions (user_id, type, wallet_id, total_amount, personal_amount, split_amount, description, debt_id, to_wallet_id)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
        RETURNING id, reference_code, created_at`

	err = tx.QueryRow(ctx, queryTrx,
		trx.UserID, trx.Type, trx.WalletID, trx.TotalAmount, trx.PersonalAmount, trx.SplitAmount, trx.Description, dbDebtID, dbToWalletID,
	).Scan(&trx.ID, &trx.ReferenceCode, &trx.CreatedAt)

	if err != nil {
		return err // Otomatis rollback karena defer
	}

	// 3. Insert ke tabel transaction_items (termasuk category_id)
	queryItem := `
		INSERT INTO transaction_items (transaction_id, item_name, qty, price, subtotal, is_split, debt_id, category_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	for i, item := range trx.Items {
		var itemDebtID interface{}
		if item.DebtID != "" {
			itemDebtID = item.DebtID
		} else {
			itemDebtID = nil
		}

		_, err = tx.Exec(ctx, queryItem, trx.ID, item.ItemName, item.Qty, item.Price, item.Subtotal, item.IsSplit, itemDebtID, item.CategoryID)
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
	query := `SELECT id, user_id, type, reference_code, wallet_id, to_wallet_id, total_amount, personal_amount, split_amount, description, created_at 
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
		var toWalletID *string
		if err := rows.Scan(&t.ID, &t.UserID, &t.Type, &t.ReferenceCode, &t.WalletID, &toWalletID, &t.TotalAmount, &t.PersonalAmount, &t.SplitAmount, &t.Description, &t.CreatedAt); err != nil {
			return nil, err
		}
		if toWalletID != nil {
			t.ToWalletID = *toWalletID
		}
		trxs = append(trxs, t)
	}
	return trxs, nil
}

// GetByID mengambil satu transaksi milik user beserta item-nya.
// Items di-LEFT JOIN ke categories untuk mengisi category_name dan category_type.
// transactions.category_id selalu NULL untuk transaksi baru (policy service).
func (r *TransactionRepository) GetByID(ctx context.Context, id, userID string) (*models.Transaction, error) {
	var t models.Transaction
	var catID *string
	var toWalletID *string

	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, type, reference_code, wallet_id, to_wallet_id, total_amount, personal_amount, split_amount, description, category_id, created_at
		FROM transactions
		WHERE id = $1 AND user_id = $2`, id, userID,
	).Scan(&t.ID, &t.UserID, &t.Type, &t.ReferenceCode, &t.WalletID, &toWalletID, &t.TotalAmount, &t.PersonalAmount, &t.SplitAmount, &t.Description, &catID, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound("transaksi tidak ditemukan atau bukan milik Anda")
		}
		return nil, err
	}
	t.CategoryID = catID
	if toWalletID != nil {
		t.ToWalletID = *toWalletID
	}

	rows, err := r.pool.Query(ctx, `
		SELECT ti.id, ti.transaction_id, ti.item_name, ti.qty, ti.price, ti.subtotal, ti.is_split, ti.debt_id,
		       ti.category_id, c.name, c.type
		FROM transaction_items ti
		LEFT JOIN categories c ON c.id = ti.category_id
		WHERE ti.transaction_id = $1
		ORDER BY ti.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	t.Items = []models.TransactionItem{}
	for rows.Next() {
		var it models.TransactionItem
		var debtID *string
		var categoryName *string
		var categoryType *string

		if err := rows.Scan(&it.ID, &it.TransactionID, &it.ItemName, &it.Qty, &it.Price, &it.Subtotal, &it.IsSplit,
			&debtID, &it.CategoryID, &categoryName, &categoryType); err != nil {
			return nil, err
		}
		if debtID != nil {
			it.DebtID = *debtID
		}
		if categoryName != nil {
			it.CategoryName = *categoryName
		}
		if categoryType != nil {
			it.CategoryType = *categoryType
		}
		t.Items = append(t.Items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &t, nil
}
