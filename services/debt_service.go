package services

import (
	"context"
	"finance-app/models"
)

// DebtRepository interface untuk dependency inversion
type DebtRepository interface {
	Create(ctx context.Context, debt *models.Debt) error
	GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]models.Debt, error)
	Update(ctx context.Context, id string, userID string, req models.DebtUpdateRequest) error
	Delete(ctx context.Context, id string, userID string) error
	HasTransactions(ctx context.Context, debtID string) (bool, error)
}

type DebtService struct {
	Repo DebtRepository
}

func NewDebtService(repo DebtRepository) *DebtService {
	return &DebtService{Repo: repo}
}

func (s *DebtService) CreateDebt(ctx context.Context, req models.DebtCreateRequest) (models.Debt, error) {
	if req.UserID == "" || req.CounterpartyName == "" {
		return models.Debt{}, models.ErrBadRequest("user_id dan nama pihak terkait tidak boleh kosong")
	}
	if req.Type != "payable" && req.Type != "receivable" {
		return models.Debt{}, models.ErrBadRequest("tipe harus 'payable' atau 'receivable'")
	}
	if req.TotalAmount <= 0 {
		return models.Debt{}, models.ErrBadRequest("jumlah nominal harus lebih besar dari 0")
	}

	debt := models.Debt{
		UserID:           req.UserID,
		CounterpartyName: req.CounterpartyName,
		Type:             req.Type,
		TotalAmount:      req.TotalAmount,
	}

	err := s.Repo.Create(ctx, &debt)
	return debt, err
}

func (s *DebtService) GetUserDebts(ctx context.Context, userID string, pagination models.Pagination) ([]models.Debt, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.Repo.GetAllByUserID(ctx, userID, pagination.Limit, pagination.Offset())
}

func (s *DebtService) UpdateDebt(ctx context.Context, id string, userID string, req models.DebtUpdateRequest) error {
	if req.CounterpartyName == "" || req.TotalAmount <= 0 {
		return models.ErrBadRequest("nama pihak terkait dan jumlah nominal harus valid")
	}
	// Repository sudah menambahkan AND status = 'active', jadi debt yang sudah lunas tidak bisa diubah
	return s.Repo.Update(ctx, id, userID, req)
}

func (s *DebtService) DeleteDebt(ctx context.Context, id string, userID string) error {
	// Cek apakah hutang/piutang masih terkait dengan transaksi (cicilan)
	hasTrx, err := s.Repo.HasTransactions(ctx, id)
	if err != nil {
		return err
	}
	if hasTrx {
		return models.ErrConflict("hutang/piutang tidak bisa dihapus karena masih memiliki transaksi terkait")
	}

	return s.Repo.Delete(ctx, id, userID)
}

