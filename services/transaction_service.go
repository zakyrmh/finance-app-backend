package services

import (
	"context"
	"finance-app/models"
)

// TransactionRepository interface untuk dependency inversion
type TransactionRepository interface {
	Create(ctx context.Context, trx *models.Transaction) error
	GetAll(ctx context.Context, userID string, limit, offset int) ([]models.Transaction, error)
}

type TransactionService struct {
	Repo TransactionRepository
}

func NewTransactionService(repo TransactionRepository) *TransactionService {
	return &TransactionService{Repo: repo}
}

func (s *TransactionService) CreateTransaction(ctx context.Context, req models.TransactionCreateRequest) (models.Transaction, error) {
	if req.WalletID == "" || req.UserID == "" {
		return models.Transaction{}, models.ErrBadRequest("wallet_id dan user_id wajib diisi")
	}
	// Validasi tipe transaksi — harus sesuai dengan enum di database
	if req.Type != "income" && req.Type != "expense" && req.Type != "transfer" {
		return models.Transaction{}, models.ErrBadRequest("tipe transaksi harus 'income', 'expense', atau 'transfer'")
	}
	if len(req.Items) == 0 {
		return models.Transaction{}, models.ErrBadRequest("transaksi minimal harus memiliki 1 item")
	}
	if req.Type == "transfer" && req.ToWalletID == "" {
		return models.Transaction{}, models.ErrBadRequest("to_wallet_id wajib diisi untuk transaksi transfer")
	}
	if req.Type == "transfer" && req.WalletID == req.ToWalletID {
		return models.Transaction{}, models.ErrBadRequest("dompet asal dan tujuan transfer tidak boleh sama")
	}

	trx := models.Transaction{
		UserID:      req.UserID,
		Type:        req.Type,
		WalletID:    req.WalletID,
		ToWalletID:  req.ToWalletID,
		CategoryID:  req.CategoryID,
		Description: req.Description,
		Items:       req.Items,
	}

	// Hitung total dari item secara dinamis
	var total, personal, split int64

	var mainDebtID string

	for i, item := range trx.Items {
		if item.Qty <= 0 || item.Price < 0 {
			return models.Transaction{}, models.ErrBadRequest("qty harus > 0 dan price tidak boleh negatif")
		}

		subtotal := int64(item.Qty) * item.Price
		trx.Items[i].Subtotal = subtotal // Set subtotal item

		total += subtotal
		if item.IsSplit {
			split += subtotal
		} else {
			personal += subtotal
		}

		if item.DebtID != "" {
			mainDebtID = item.DebtID
		}
	}

	trx.TotalAmount = total
	trx.PersonalAmount = personal
	trx.SplitAmount = split
	trx.DebtID = mainDebtID

	err := s.Repo.Create(ctx, &trx)
	return trx, err
}

func (s *TransactionService) GetUserTransactions(ctx context.Context, userID string, pagination models.Pagination) ([]models.Transaction, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.Repo.GetAll(ctx, userID, pagination.Limit, pagination.Offset())
}

