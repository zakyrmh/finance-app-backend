package services

import (
	"context"
	"errors"
	"os"
	"time"

	"finance-app/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthRepository interface untuk dependency inversion
type AuthRepository interface {
	GetByEmail(ctx context.Context, email string) (models.User, string, error)
}

type AuthService struct {
	Repo AuthRepository
}

func NewAuthService(repo AuthRepository) *AuthService {
	return &AuthService{Repo: repo}
}

// Claims kustom untuk menyimpan user_id di dalam JWT payload
type JwtCustomClaims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (string, models.User, error) {
	if req.Email == "" || req.Password == "" {
		return "", models.User{}, models.ErrBadRequest("email dan password wajib diisi")
	}

	user, hashedPassword, err := s.Repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return "", models.User{}, models.ErrUnauthorized("email atau password salah")
	}

	// Verifikasi password dengan bcrypt
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password))
	if err != nil {
		return "", models.User{}, models.ErrUnauthorized("email atau password salah")
	}

	// Buat JWT Token yang berlaku selama 24 jam
	secretKey := os.Getenv("JWT_SECRET_KEY")
	claims := JwtCustomClaims{
		UserID: user.ID,
		Email:  user.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", models.User{}, errors.New("gagal menghasilkan token autentikasi")
	}

	return tokenString, user, nil
}
