package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"regexp"

	"finance-app/models"
)

const (
	maxQty         = 1_000_000
	maxPrice       = int64(10_000_000_000_000)    // 10^13
	maxTotalAmount = int64(1_000_000_000_000_000) // 10^15
	maxItemsPerTrx = 100
)

// TransactionRepository interface untuk dependency inversion
type TransactionRepository interface {
	Create(ctx context.Context, trx *models.Transaction) error
	GetAll(ctx context.Context, userID string, limit, offset int) ([]models.Transaction, error)
	GetByID(ctx context.Context, id, userID string) (*models.Transaction, error)
}

// CategoryLookup kebutuhan minimal service transaksi untuk validasi kategori item.
type CategoryLookup interface {
	GetByID(ctx context.Context, id string) (*models.Category, error)
}

type TransactionService struct {
	Repo       TransactionRepository
	Categories CategoryLookup
}

func NewTransactionService(repo TransactionRepository, categories CategoryLookup) *TransactionService {
	return &TransactionService{Repo: repo, Categories: categories}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *TransactionService) CreateTransaction(ctx context.Context, req models.TransactionCreateRequest) (models.Transaction, error) {
	if req.WalletID == "" || req.UserID == "" {
		return models.Transaction{}, models.ErrBadRequest("wallet_id dan user_id wajib diisi")
	}
	if req.Type != "income" && req.Type != "expense" && req.Type != "transfer" {
		return models.Transaction{}, models.ErrBadRequest("tipe transaksi harus 'income', 'expense', atau 'transfer'")
	}
	if len(req.Items) == 0 {
		return models.Transaction{}, models.ErrBadRequest("transaksi minimal harus memiliki 1 item")
	}
	if len(req.Items) > maxItemsPerTrx {
		return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("items: maksimal %d item per transaksi", maxItemsPerTrx))
	}
	if req.Type == "transfer" && req.ToWalletID == "" {
		return models.Transaction{}, models.ErrBadRequest("to_wallet_id wajib diisi untuk transaksi transfer")
	}
	if req.Type == "transfer" && req.WalletID == req.ToWalletID {
		return models.Transaction{}, models.ErrBadRequest("dompet asal dan tujuan transfer tidak boleh sama")
	}
	// Kategori hanya boleh di item; header transactions.category_id harus kosong.
	if req.CategoryID != "" {
		return models.Transaction{}, models.ErrUnprocessable("transactions.category_id: kategori transaksi harus kosong, isi kategori di item")
	}

	items := make([]models.TransactionItem, len(req.Items))
	var total, personal, split int64
	var mainDebtID string

	// Semua validasi kategori dijalankan di sini, sebelum repository membuka ACID transaction.
	for i, reqItem := range req.Items {
		if reqItem.CategoryID == "" {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori wajib diisi", i))
		}
		if !uuidPattern.MatchString(reqItem.CategoryID) {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: format uuid tidak valid", i))
		}
		cat, err := s.Categories.GetByID(ctx, reqItem.CategoryID)
		if err != nil {
			var appErr *models.AppError
			if errors.As(err, &appErr) && appErr.Code == 404 {
				return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori tidak ditemukan", i))
			}
			return models.Transaction{}, err
		}
		if cat.UserID != req.UserID {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori bukan milik user ini", i))
		}
		if cat.Type != req.Type {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf(
				"item[%d].category_id: category type '%s' tidak cocok dengan transaksi bertipe '%s'", i, cat.Type, req.Type))
		}
		if reqItem.Qty <= 0 || reqItem.Qty > maxQty {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].qty: harus antara 1 dan %d", i, maxQty))
		}
		if reqItem.Price < 0 || reqItem.Price > maxPrice {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d].price: harus antara 0 dan %d", i, maxPrice))
		}
		if reqItem.Price > 0 && int64(reqItem.Qty) > math.MaxInt64/reqItem.Price {
			return models.Transaction{}, models.ErrUnprocessable(fmt.Sprintf("item[%d]: subtotal melebihi batas maksimum", i))
		}

		subtotal := int64(reqItem.Qty) * reqItem.Price
		if subtotal > maxTotalAmount-total {
			return models.Transaction{}, models.ErrUnprocessable("total_amount melebihi batas maksimum")
		}
		total += subtotal
		if reqItem.IsSplit {
			split += subtotal
		} else {
			personal += subtotal
		}
		if reqItem.DebtID != "" {
			mainDebtID = reqItem.DebtID
		}

		items[i] = models.TransactionItem{
			ItemName:     reqItem.ItemName,
			Qty:          reqItem.Qty,
			Price:        reqItem.Price,
			Subtotal:     subtotal,
			IsSplit:      reqItem.IsSplit,
			DebtID:       reqItem.DebtID,
			CategoryID:   reqItem.CategoryID,
			CategoryName: cat.Name,
			CategoryType: cat.Type,
		}
	}

	trx := models.Transaction{
		UserID:         req.UserID,
		Type:           req.Type,
		WalletID:       req.WalletID,
		ToWalletID:     req.ToWalletID,
		Description:    req.Description,
		Items:          items,
		TotalAmount:    total,
		PersonalAmount: personal,
		SplitAmount:    split,
		DebtID:         mainDebtID,
	}

	err := s.Repo.Create(ctx, &trx)
	return trx, err
}

func (s *TransactionService) GetUserTransactions(ctx context.Context, userID string, pagination models.Pagination) ([]models.Transaction, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.Repo.GetAll(ctx, userID, pagination.Limit, pagination.Offset())
}

func (s *TransactionService) GetTransactionByID(ctx context.Context, id, userID string) (*models.Transaction, error) {
	if userID == "" {
		return nil, models.ErrBadRequest("user id tidak valid")
	}
	return s.Repo.GetByID(ctx, id, userID)
}
