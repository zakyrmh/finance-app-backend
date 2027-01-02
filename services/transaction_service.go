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
	Update(ctx context.Context, id, userID string, trx *models.Transaction) error
	SoftDelete(ctx context.Context, id, userID string) error
}

// CategoryLookup kebutuhan minimal service transaksi untuk validasi kategori item.
type CategoryLookup interface {
	GetByID(ctx context.Context, id string) (*models.Category, error)
}

// OwnershipChecker kebutuhan minimal service transaksi untuk validasi kepemilikan wallet/debt (H-01).
type OwnershipChecker interface {
	ExistsByIDAndUser(ctx context.Context, id, userID string) (bool, error)
}

type TransactionService struct {
	Repo       TransactionRepository
	Categories CategoryLookup
	Wallets    OwnershipChecker
	Debts      OwnershipChecker
}

func NewTransactionService(
	repo TransactionRepository,
	categories CategoryLookup,
	wallets OwnershipChecker,
	debts OwnershipChecker,
) *TransactionService {
	return &TransactionService{
		Repo:       repo,
		Categories: categories,
		Wallets:    wallets,
		Debts:      debts,
	}
}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (s *TransactionService) CreateTransaction(ctx context.Context, req models.TransactionCreateRequest) (models.Transaction, error) {
	if err := s.validateTransactionHeader(req.Type, req.WalletID, req.UserID, req.ToWalletID, req.CategoryID, req.Items); err != nil {
		return models.Transaction{}, err
	}

	// Validasi ownership wallet & to_wallet sebelum ACID transaction dibuka (H-01).
	if err := s.validateWalletOwnership(ctx, req.WalletID, req.ToWalletID, req.UserID); err != nil {
		return models.Transaction{}, err
	}

	items, total, personal, split, mainDebtID, err := s.buildItemsFromRequest(
		ctx, req.UserID, req.Type, req.Items,
	)
	if err != nil {
		return models.Transaction{}, err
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

	err = s.Repo.Create(ctx, &trx)
	return trx, err
}

// UpdateTransaction mengedit transaksi milik user: semua field + seluruh item.
// Saldo dompet & paid_amount hutang di-update otomatis oleh DB trigger (revert OLD + apply NEW).
func (s *TransactionService) UpdateTransaction(ctx context.Context, id, userID string, req models.UpdateTransactionRequest) (models.Transaction, error) {
	if err := s.validateTransactionHeader(req.Type, req.WalletID, userID, req.ToWalletID, req.CategoryID, req.Items); err != nil {
		return models.Transaction{}, err
	}

	// Validasi ownership wallet & to_wallet sebelum ACID transaction dibuka (H-01).
	if err := s.validateWalletOwnership(ctx, req.WalletID, req.ToWalletID, userID); err != nil {
		return models.Transaction{}, err
	}

	items, total, personal, split, mainDebtID, err := s.buildItemsFromRequest(
		ctx, userID, req.Type, req.Items,
	)
	if err != nil {
		return models.Transaction{}, err
	}

	trx := models.Transaction{
		UserID:          userID,
		Type:            req.Type,
		WalletID:        req.WalletID,
		ToWalletID:      req.ToWalletID,
		Description:     req.Description,
		Items:           items,
		TotalAmount:     total,
		PersonalAmount:  personal,
		SplitAmount:     split,
		DebtID:          mainDebtID,
		TransactionDate: req.TransactionDate,
	}

	if err := s.Repo.Update(ctx, id, userID, &trx); err != nil {
		return models.Transaction{}, err
	}
	return trx, nil
}

// SoftDeleteTransaction membatalkan transaksi (soft delete).
// DB trigger otomatis mengembalikan saldo dompet & paid_amount hutang efek transaksi ini.
func (s *TransactionService) SoftDeleteTransaction(ctx context.Context, id, userID string) error {
	if id == "" || userID == "" {
		return models.ErrBadRequest("id dan user id tidak valid")
	}
	return s.Repo.SoftDelete(ctx, id, userID)
}

// validateTransactionHeader mengecek aturan bisnis level header yang identik untuk create & update.
func (s *TransactionService) validateTransactionHeader(
	trxType, walletID, userID, toWalletID, headerCategoryID string,
	reqItems []models.CreateTransactionItemRequest,
) error {
	if walletID == "" || userID == "" {
		return models.ErrBadRequest("wallet_id dan user_id wajib diisi")
	}
	if trxType != "income" && trxType != "expense" && trxType != "transfer" {
		return models.ErrBadRequest("tipe transaksi harus 'income', 'expense', atau 'transfer'")
	}
	if len(reqItems) == 0 {
		return models.ErrBadRequest("transaksi minimal harus memiliki 1 item")
	}
	if len(reqItems) > maxItemsPerTrx {
		return models.ErrUnprocessable(fmt.Sprintf("items: maksimal %d item per transaksi", maxItemsPerTrx))
	}
	if trxType == "transfer" && toWalletID == "" {
		return models.ErrBadRequest("to_wallet_id wajib diisi untuk transaksi transfer")
	}
	if toWalletID != "" && walletID == toWalletID {
		return models.ErrUnprocessable("to_wallet_id: tidak boleh sama dengan wallet_id")
	}
	// Kategori hanya boleh di item; header transactions.category_id harus kosong.
	if headerCategoryID != "" {
		return models.ErrUnprocessable("transactions.category_id: kategori transaksi harus kosong, isi kategori di item")
	}
	return nil
}

// validateWalletOwnership memvalidasi wallet & to_wallet milik user (H-01, tanpa oracle).
func (s *TransactionService) validateWalletOwnership(ctx context.Context, walletID, toWalletID, userID string) error {
	if s.Wallets == nil {
		return nil
	}
	ok, err := s.Wallets.ExistsByIDAndUser(ctx, walletID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return models.ErrUnprocessable("wallet_id: not found or unauthorized")
	}
	if toWalletID != "" {
		ok, err := s.Wallets.ExistsByIDAndUser(ctx, toWalletID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return models.ErrUnprocessable("to_wallet_id: not found or unauthorized")
		}
	}
	return nil
}

// buildItemsFromRequest memvalidasi setiap item (kategori, qty, price, subtotal, debt) dan
// menghitung total, personal, split. Dipakai oleh create & update.
func (s *TransactionService) buildItemsFromRequest(
	ctx context.Context,
	userID, trxType string,
	reqItems []models.CreateTransactionItemRequest,
) (items []models.TransactionItem, total, personal, split int64, mainDebtID string, err error) {
	items = make([]models.TransactionItem, len(reqItems))

	for i, reqItem := range reqItems {
		if reqItem.CategoryID == "" {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori wajib diisi", i))
		}
		if !uuidPattern.MatchString(reqItem.CategoryID) {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: format uuid tidak valid", i))
		}
		cat, err := s.Categories.GetByID(ctx, reqItem.CategoryID)
		if err != nil {
			var appErr *models.AppError
			if errors.As(err, &appErr) && appErr.Code == 404 {
				return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori tidak ditemukan", i))
			}
			return nil, 0, 0, 0, "", err
		}
		if cat.UserID != userID {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].category_id: kategori bukan milik user ini", i))
		}
		if cat.Type != trxType {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf(
				"item[%d].category_id: category type '%s' tidak cocok dengan transaksi bertipe '%s'", i, cat.Type, trxType))
		}
		if reqItem.Qty <= 0 || reqItem.Qty > maxQty {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].qty: harus antara 1 dan %d", i, maxQty))
		}
		if reqItem.Price < 0 || reqItem.Price > maxPrice {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].price: harus antara 0 dan %d", i, maxPrice))
		}
		if reqItem.Price > 0 && int64(reqItem.Qty) > math.MaxInt64/reqItem.Price {
			return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d]: subtotal melebihi batas maksimum", i))
		}

		subtotal := int64(reqItem.Qty) * reqItem.Price
		if subtotal > maxTotalAmount-total {
			return nil, 0, 0, 0, "", models.ErrUnprocessable("total_amount melebihi batas maksimum")
		}
		total += subtotal
		if reqItem.IsSplit {
			split += subtotal
		} else {
			personal += subtotal
		}
		if reqItem.DebtID != "" {
			if s.Debts != nil {
				ok, err := s.Debts.ExistsByIDAndUser(ctx, reqItem.DebtID, userID)
				if err != nil {
					return nil, 0, 0, 0, "", err
				}
				if !ok {
					return nil, 0, 0, 0, "", models.ErrUnprocessable(fmt.Sprintf("item[%d].debt_id: not found or unauthorized", i))
				}
			}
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

	return items, total, personal, split, mainDebtID, nil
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
