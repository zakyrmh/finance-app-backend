package repositories

import (
	"context"
	"finance-app/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

// GetByEmail mencari data user berdasarkan email untuk keperluan login
func (r *AuthRepository) GetByEmail(ctx context.Context, email string) (models.User, string, error) {
	query := `SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`

	var user models.User
	var passwordHash string

	err := r.pool.QueryRow(ctx, query, email).Scan(
		&user.ID, &user.Name, &user.Email, &passwordHash, &user.CreatedAt,
	)

	return user, passwordHash, err
}
