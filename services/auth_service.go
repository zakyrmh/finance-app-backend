package services

import (
	"context"
	"errors"
	"net/mail"
	"os"
	"strings"
	"time"

	"finance-app/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthRepository interface untuk dependency inversion
type AuthRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByEmail(ctx context.Context, email string) (models.User, string, error)
	GetByID(ctx context.Context, id string) (models.User, error)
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

func (s *AuthService) Register(ctx context.Context, req models.RegisterRequest) (string, models.User, error) {
	name := strings.TrimSpace(req.Name)
	email := normalizeEmail(req.Email)
	password := strings.TrimSpace(req.Password)

	if name == "" || email == "" || password == "" {
		return "", models.User{}, models.ErrBadRequest("nama, email, dan password wajib diisi")
	}
	if len(name) > 100 {
		return "", models.User{}, models.ErrBadRequest("nama maksimal 100 karakter")
	}
	if len(email) > 150 || !isValidEmail(email) {
		return "", models.User{}, models.ErrBadRequest("format email tidak valid")
	}
	if len(password) < 8 {
		return "", models.User{}, models.ErrBadRequest("password minimal 8 karakter")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", models.User{}, errors.New("gagal mengamankan password")
	}

	user := models.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
	}

	if err := s.Repo.Create(ctx, &user); err != nil {
		return "", models.User{}, err
	}

	tokenString, err := generateToken(user)
	if err != nil {
		return "", models.User{}, err
	}

	return tokenString, user, nil
}

func (s *AuthService) Login(ctx context.Context, req models.LoginRequest) (string, models.User, error) {
	req.Email = normalizeEmail(req.Email)
	req.Password = strings.TrimSpace(req.Password)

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

	tokenString, err := generateToken(user)
	if err != nil {
		return "", models.User{}, err
	}

	return tokenString, user, nil
}

func (s *AuthService) GetMe(ctx context.Context, userID string) (models.User, error) {
	if strings.TrimSpace(userID) == "" {
		return models.User{}, models.ErrUnauthorized("Unauthorized: Silakan login terlebih dahulu")
	}

	return s.Repo.GetByID(ctx, userID)
}


func generateToken(user models.User) (string, error) {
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
		return "", errors.New("gagal menghasilkan token autentikasi")
	}

	return tokenString, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func isValidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}
