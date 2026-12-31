package repositories

import (
	"context"
	"errors"
	"finance-app/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepository struct {
	pool *pgxpool.Pool
}

func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{pool: pool}
}

// Create membuat kategori baru
func (r *CategoryRepository) Create(ctx context.Context, category *models.Category) error {
	query := `
		INSERT INTO categories (user_id, name, type)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	return r.pool.QueryRow(ctx, query, category.UserID, category.Name, category.Type).
		Scan(&category.ID, &category.CreatedAt)
}

// GetByID mengambil satu kategori milik user (untuk validasi item transaksi)
func (r *CategoryRepository) GetByID(ctx context.Context, id string) (*models.Category, error) {
	query := `SELECT id, user_id, name, type, created_at FROM categories WHERE id = $1`
	var c models.Category
	err := r.pool.QueryRow(ctx, query, id).Scan(&c.ID, &c.UserID, &c.Name, &c.Type, &c.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, models.ErrNotFound("kategori tidak ditemukan")
		}
		return nil, err
	}
	return &c, nil
}

// GetAllByUserID mengambil seluruh kategori milik user
func (r *CategoryRepository) GetAllByUserID(ctx context.Context, userID string) ([]models.Category, error) {
	query := `SELECT id, user_id, name, type, created_at FROM categories WHERE user_id = $1 ORDER BY name ASC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &c.Type, &c.CreatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// Update mengubah nama kategori
func (r *CategoryRepository) Update(ctx context.Context, id string, userID string, name string) error {
	query := `UPDATE categories SET name = $1 WHERE id = $2 AND user_id = $3`
	cmdTag, err := r.pool.Exec(ctx, query, name, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("kategori tidak ditemukan atau bukan milik Anda")
	}
	return nil
}

// Delete menghapus kategori
func (r *CategoryRepository) Delete(ctx context.Context, id string, userID string) error {
	query := `DELETE FROM categories WHERE id = $1 AND user_id = $2`
	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return models.ErrNotFound("kategori tidak ditemukan atau bukan milik Anda")
	}
	return nil
}

// HasTransactions mengecek apakah kategori masih terkait dengan transaksi
func (r *CategoryRepository) HasTransactions(ctx context.Context, categoryID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM transactions WHERE category_id = $1)
		    OR EXISTS(SELECT 1 FROM transaction_items WHERE category_id = $1)`,
		categoryID,
	).Scan(&exists)
	return exists, err
}
