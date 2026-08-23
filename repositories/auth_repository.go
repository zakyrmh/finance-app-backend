package repositories

import (
	"context"
	"errors"
	"finance-app/models"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

// Create menyimpan user baru dan mengembalikan field yang digenerate PostgreSQL.
func (r *AuthRepository) Create(ctx context.Context, user *models.User) error {
	query := `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	err := r.pool.QueryRow(ctx, query, user.Name, user.Email, user.PasswordHash).
		Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return models.ErrConflict("email sudah terdaftar")
		}
		return err
	}

	return nil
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

// GetByID mencari data user berdasarkan ID untuk endpoint /auth/me
func (r *AuthRepository) GetByID(ctx context.Context, id string) (models.User, error) {
	query := `SELECT id, name, email, created_at FROM users WHERE id = $1`

	var user models.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&user.ID, &user.Name, &user.Email, &user.CreatedAt,
	)
	if err != nil {
		return models.User{}, models.ErrNotFound("user tidak ditemukan")
	}

	return user, nil
}

