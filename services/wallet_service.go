package services

import (
	"context"
	"finance-app/models"
)

// WalletRepository interface untuk dependency inversion
type WalletRepository interface {
	Create(ctx context.Context, wallet *models.Wallet) error
	GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]models.Wallet, error)
	Update(ctx context.Context, id string, userID string, name string) error
	Delete(ctx context.Context, id string, userID string) error
	HasTransactions(ctx context.Context, walletID string) (bool, error)
}

type WalletService struct {
	Repo WalletRepository
}

func NewWalletService(repo WalletRepository) *WalletService {
	return &WalletService{Repo: repo}
}

func (s *WalletService) CreateWallet(ctx context.Context, req models.WalletCreateRequest) (models.Wallet, error) {
	if req.Name == "" || req.UserID == "" {
		return models.Wallet{}, models.ErrBadRequest("nama dompet dan user id wajib diisi")
	}

	wallet := models.Wallet{
		UserID:  req.UserID,
		Name:    req.Name,
		Balance: 0, // Saldo awal selalu 0, mengikuti aturan akuntansi
	}

	err := s.Repo.Create(ctx, &wallet)
	return wallet, err
}

func (s *WalletService) GetUserWallets(ctx context.Context, userID string, pagination models.Pagination) ([]models.Wallet, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.Repo.GetAllByUserID(ctx, userID, pagination.Limit, pagination.Offset())
}

func (s *WalletService) UpdateWallet(ctx context.Context, id string, userID string, req models.WalletUpdateRequest) error {
	if req.Name == "" {
		return models.ErrBadRequest("nama dompet tidak boleh kosong")
	}
	return s.Repo.Update(ctx, id, userID, req.Name)
}

func (s *WalletService) DeleteWallet(ctx context.Context, id string, userID string) error {
	// Cek apakah dompet masih memiliki transaksi terkait
	hasTrx, err := s.Repo.HasTransactions(ctx, id)
	if err != nil {
		return err
	}
	if hasTrx {
		return models.ErrConflict("dompet tidak bisa dihapus karena masih memiliki riwayat transaksi")
	}

	return s.Repo.Delete(ctx, id, userID)
}

