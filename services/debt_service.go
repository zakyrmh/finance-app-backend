package services

import (
	"context"
	"fmt"

	"finance-app/models"
)

type DebtRepository interface {
	Create(ctx context.Context, debt *models.Debt) error
	GetAllByUserID(ctx context.Context, userID string, limit, offset int) ([]models.Debt, error)
	Update(ctx context.Context, id string, userID string, req models.DebtUpdateRequest) error
	Delete(ctx context.Context, id string, userID string) error
	HasTransactions(ctx context.Context, debtID string) (bool, error)
}

type TransactionWriter interface {
	Create(ctx context.Context, trx *models.Transaction) error
}

type CategoryProvider interface {
	GetAllByUserID(ctx context.Context, userID string) ([]models.Category, error)
	Create(ctx context.Context, category *models.Category) error
}

type DebtService struct {
	Repo       DebtRepository
	Wallets    OwnershipChecker
	TransWriter TransactionWriter
	CatRepo    CategoryProvider
}

func NewDebtService(
	repo DebtRepository,
	wallets OwnershipChecker,
	trxWriter TransactionWriter,
	catRepo CategoryProvider,
) *DebtService {
	return &DebtService{Repo: repo, Wallets: wallets, TransWriter: trxWriter, CatRepo: catRepo}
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

	// Untuk piutang, from_wallet_id wajib diisi (dompet sumber dana, uang keluar)
	if req.Type == "receivable" && req.FromWalletID == "" {
		return models.Debt{}, models.ErrBadRequest("from_wallet_id wajib diisi untuk piutang (dompet sumber dana)")
	}
	// Sumber dan tujuan tidak boleh sama (hanya berlaku bila to_wallet_id diisi)
	if req.Type == "receivable" && req.ToWalletID != "" && req.FromWalletID == req.ToWalletID {
		return models.Debt{}, models.ErrUnprocessable("from_wallet_id dan to_wallet_id tidak boleh sama")
	}

	// Validasi wallet milik user jika to_wallet_id diisi (H-01)
	if req.ToWalletID != "" && s.Wallets != nil {
		ok, err := s.Wallets.ExistsByIDAndUser(ctx, req.ToWalletID, req.UserID)
		if err != nil {
			return models.Debt{}, err
		}
		if !ok {
			return models.Debt{}, models.ErrUnprocessable("to_wallet_id: not found or unauthorized")
		}
	}

	// Validasi wallet milik user untuk from_wallet_id (H-01)
	if req.FromWalletID != "" && s.Wallets != nil {
		ok, err := s.Wallets.ExistsByIDAndUser(ctx, req.FromWalletID, req.UserID)
		if err != nil {
			return models.Debt{}, err
		}
		if !ok {
			return models.Debt{}, models.ErrUnprocessable("from_wallet_id: not found or unauthorized")
		}
	}

	// Validasi wallet milik user jika from_wallet_id diisi (H-01)
	if req.FromWalletID != "" && s.Wallets != nil {
		ok, err := s.Wallets.ExistsByIDAndUser(ctx, req.FromWalletID, req.UserID)
		if err != nil {
			return models.Debt{}, err
		}
		if !ok {
			return models.Debt{}, models.ErrUnprocessable("from_wallet_id: not found or unauthorized")
		}
	}

	debt := models.Debt{
		UserID:           req.UserID,
		CounterpartyName: req.CounterpartyName,
		Type:             req.Type,
		TotalAmount:      req.TotalAmount,
		ToWalletID:       req.ToWalletID,
		FromWalletID:     req.FromWalletID,
	}

	err := s.Repo.Create(ctx, &debt)
	if err != nil {
		return debt, err
	}

	// Opsi B: saat piutang dicatat, uang BENAR-BENAR keluar dari dompet sumber (balance berkurang).
	// Dibuat sebagai transaksi expense (penyaluran pinjaman) langsung via repository agar
	// trigger DB mengurangi saldo, tanpa menyentuh paid_amount debt.
	if req.Type == "receivable" {
		trxErr := s.createDisbursementTransaction(ctx, req.UserID, req.FromWalletID, req.CounterpartyName, req.TotalAmount)
		if trxErr != nil {
			// Rollback debt supaya data tidak parsial (balance harus selaras).
			_ = s.Repo.Delete(ctx, debt.ID, debt.UserID)
			return debt, trxErr
		}
	}

	return debt, nil
}

func (s *DebtService) createDisbursementTransaction(
	ctx context.Context,
	userID string,
	fromWallet string,
	counterparty string,
	amount int64,
) error {
	catID, err := s.findOrCreateCategory(ctx, userID, "Pinjaman Diberikan", "expense")
	if err != nil {
		return err
	}

	trx := models.Transaction{
		UserID:         userID,
		Type:           "expense",
		WalletID:       fromWallet,
		TotalAmount:    amount,
		PersonalAmount: amount,
		Description:    fmt.Sprintf("Piutang diberikan ke %s - Rp%d", counterparty, amount),
		Items: []models.TransactionItem{
			{
				ItemName:   counterparty,
				Qty:        1,
				Price:      amount,
				Subtotal:   amount,
				IsSplit:    false,
				CategoryID: catID,
			},
		},
	}
	return s.TransWriter.Create(ctx, &trx)
}

func (s *DebtService) findOrCreateCategory(ctx context.Context, userID, name, typ string) (string, error) {
	if s.CatRepo == nil {
		return "", models.ErrBadRequest("category provider tidak tersedia")
	}
	cats, err := s.CatRepo.GetAllByUserID(ctx, userID)
	if err != nil {
		return "", err
	}
	for _, cat := range cats {
		if cat.Name == name && cat.Type == typ {
			return cat.ID, nil
		}
	}
	cat := &models.Category{UserID: userID, Name: name, Type: typ}
	if err := s.CatRepo.Create(ctx, cat); err != nil {
		return "", err
	}
	return cat.ID, nil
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
	return s.Repo.Update(ctx, id, userID, req)
}

func (s *DebtService) DeleteDebt(ctx context.Context, id string, userID string) error {
	hasTrx, err := s.Repo.HasTransactions(ctx, id)
	if err != nil {
		return err
	}
	if hasTrx {
		return models.ErrConflict("hutang/piutang tidak bisa dihapus karena masih memiliki transaksi terkait")
	}
	return s.Repo.Delete(ctx, id, userID)
}