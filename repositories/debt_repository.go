package repositories

import (
	"context"
	"finance-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DebtRepository struct {
	pool *pgxpool.Pool
}

func NewDebtRepository(pool *pgxpool.Pool) *DebtRepository {
	return &DebtRepository{pool: pool}
}

func (r *DebtRepository) Create(ctx context.Context, debt *models.Debt) error {
	query := `
		INSERT INTO debts (user_id, counterparty_name, type, total_amount, to_wallet_id, from_wallet_id)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, paid_amount, status, created_at, updated_at`

	var toWalletID interface{}
	if debt.ToWalletID != "" {
		toWalletID = debt.ToWalletID
	}

	var fromWalletID interface{}
	if debt.FromWalletID != "" {
		fromWalletID = debt.FromWalletID
	}

	return r.pool.QueryRow(ctx, query,
		debt.UserID, debt.CounterpartyName, debt.Type, debt.TotalAmount, toWalletID, fromWalletID,
	).Scan(&debt.ID, &debt.PaidAmount, &debt.Status, &debt.CreatedAt, &debt.UpdatedAt)
}

func (r *DebtRepository) GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]models.Debt, error) {
	// Mengambil daftar hutang/piutang, diurutkan dari yang belum lunas (active) lalu berdasarkan waktu dengan pagination
	query := `
		SELECT id, user_id, counterparty_name, type, total_amount, paid_amount, status, to_wallet_id, from_wallet_id, created_at, updated_at
		FROM debts 
		WHERE user_id = $1 
		ORDER BY status ASC, created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := r.pool.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var debts []models.Debt
	for rows.Next() {
		var d models.Debt
		if err := rows.Scan(&d.ID, &d.UserID, &d.CounterpartyName, &d.Type, &d.TotalAmount, &d.PaidAmount, &d.Status, &d.ToWalletID, &d.FromWalletID, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		debts = append(debts, d)
	}
	return debts, nil
}

// Update - Mengubah data hutang/piutang (hanya jika masih berstatus 'active')
func (r *DebtRepository) Update(ctx context.Context, id string, userID string, req models.DebtUpdateRequest) error {
	query := `UPDATE debts SET counterparty_name = $1, total_amount = $2, updated_at = CURRENT_TIMESTAMP 
	          WHERE id = $3 AND user_id = $4 AND status = 'active'`
	cmdTag, err := r.pool.Exec(ctx, query, req.CounterpartyName, req.TotalAmount, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("hutang/piutang tidak ditemukan, bukan milik Anda, atau sudah lunas")
	}
	return nil
}

// Delete - Menghapus hutang/piutang
func (r *DebtRepository) Delete(ctx context.Context, id string, userID string) error {
	query := `DELETE FROM debts WHERE id = $1 AND user_id = $2`
	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("hutang/piutang tidak ditemukan atau bukan milik Anda")
	}
	return nil
}

// HasTransactions - Mengecek apakah hutang/piutang masih terkait dengan transaksi
func (r *DebtRepository) HasTransactions(ctx context.Context, debtID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM transactions WHERE debt_id = $1)`,
		debtID,
	).Scan(&exists)
	return exists, err
}

// ExistsByIDAndUser - Mengecek apakah hutang/piutang ada dan dimiliki oleh user tertentu (H-01)
func (r *DebtRepository) ExistsByIDAndUser(ctx context.Context, debtID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM debts WHERE id = $1 AND user_id = $2)`,
		debtID, userID,
	).Scan(&exists)
	return exists, err
}

