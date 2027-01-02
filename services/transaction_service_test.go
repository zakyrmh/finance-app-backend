package services

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"finance-app/models"
)

// ---- fakes ----

type fakeTrxRepo struct {
	created *models.Transaction
	updated *models.Transaction
	deleted bool
	err     error
	calls   int
}

func (f *fakeTrxRepo) Create(ctx context.Context, trx *models.Transaction) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	f.created = trx
	return nil
}

func (f *fakeTrxRepo) GetAll(ctx context.Context, userID string, limit, offset int) ([]models.Transaction, error) {
	return nil, nil
}

func (f *fakeTrxRepo) GetByID(ctx context.Context, id, userID string) (*models.Transaction, error) {
	return nil, nil
}

func (f *fakeTrxRepo) Update(ctx context.Context, id, userID string, trx *models.Transaction) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	f.updated = trx
	return nil
}

func (f *fakeTrxRepo) SoftDelete(ctx context.Context, id, userID string) error {
	f.calls++
	if f.err != nil {
		return f.err
	}
	f.deleted = true
	return nil
}

type fakeCategoryLookup struct {
	byID map[string]*models.Category
	err  error
}

func (f *fakeCategoryLookup) GetByID(ctx context.Context, id string) (*models.Category, error) {
	if f.err != nil {
		return nil, f.err
	}
	c, ok := f.byID[id]
	if !ok {
		return nil, models.ErrNotFound("kategori tidak ditemukan")
	}
	return c, nil
}

// ---- helpers ----

const (
	userA        = "11111111-1111-1111-1111-111111111111"
	userB        = "22222222-2222-2222-2222-222222222222"
	wallet       = "33333333-3333-3333-3333-333333333333"
	catMakanan   = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	catMinuman   = "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	catGaji      = "cccccccc-cccc-cccc-cccc-cccccccccccc"
	catTransfer  = "dddddddd-dddd-dddd-dddd-dddddddddddd"
	catOtherUser = "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"
	missingID    = "ffffffff-ffff-ffff-ffff-ffffffffffff"
)

func newSvc() (*TransactionService, *fakeTrxRepo) {
	repo := &fakeTrxRepo{}
	cats := &fakeCategoryLookup{byID: map[string]*models.Category{
		catMakanan:   {ID: catMakanan, UserID: userA, Name: "Makanan", Type: "expense"},
		catMinuman:   {ID: catMinuman, UserID: userA, Name: "Minuman", Type: "expense"},
		catGaji:      {ID: catGaji, UserID: userA, Name: "Gaji", Type: "income"},
		catTransfer:  {ID: catTransfer, UserID: userA, Name: "Transfer Internal", Type: "transfer"},
		catOtherUser: {ID: catOtherUser, UserID: userB, Name: "Makanan", Type: "expense"},
	}}
	return NewTransactionService(repo, cats, nil, nil), repo
}

func expenseReq(items ...models.CreateTransactionItemRequest) models.TransactionCreateRequest {
	return models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: wallet,
		Items:    items,
	}
}

func assertUnprocessable(t *testing.T, err error, wantSubstr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	var appErr *models.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *AppError, got %T: %v", err, err)
	}
	if appErr.Code != 422 {
		t.Fatalf("expected 422, got %d: %s", appErr.Code, appErr.Message)
	}
	if wantSubstr != "" && !strings.Contains(appErr.Message, wantSubstr) {
		t.Fatalf("expected message to contain %q, got %q", wantSubstr, appErr.Message)
	}
}

// ---- tests ----

func TestCreateTransaction_ItemTanpaCategoryID(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000},
	))
	assertUnprocessable(t, err, "item[0].category_id")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_KategoriTidakAda(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: missingID},
	))
	assertUnprocessable(t, err, "item[0].category_id: kategori tidak ditemukan")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called")
	}
}

func TestCreateTransaction_KategoriMilikUserLain(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catOtherUser},
	))
	assertUnprocessable(t, err, "item[0].category_id: kategori bukan milik user ini")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called")
	}
}

func TestCreateTransaction_KategoriBedaTipe(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Es Teh", Qty: 1, Price: 5000, CategoryID: catGaji},
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan},
	))
	assertUnprocessable(t, err, "item[0].category_id: category type 'income' tidak cocok dengan transaksi bertipe 'expense'")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called")
	}
}

func TestCreateTransaction_HeaderCategoryIDDikirim(t *testing.T) {
	svc, repo := newSvc()
	req := expenseReq(models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan})
	req.CategoryID = catMakanan
	_, err := svc.CreateTransaction(context.Background(), req)
	assertUnprocessable(t, err, "transactions.category_id: kategori transaksi harus kosong, isi kategori di item")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called")
	}
}

func TestCreateTransaction_HappyPath_ExpenseDuaKategoriBeda(t *testing.T) {
	svc, repo := newSvc()
	trx, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan},
		models.CreateTransactionItemRequest{ItemName: "Es Teh", Qty: 2, Price: 5000, CategoryID: catMinuman},
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("expected repo.Create once, got %d", repo.calls)
	}
	if trx.TotalAmount != 25000 || trx.PersonalAmount != 25000 || trx.SplitAmount != 0 {
		t.Fatalf("unexpected totals: total=%d personal=%d split=%d", trx.TotalAmount, trx.PersonalAmount, trx.SplitAmount)
	}
	if len(trx.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(trx.Items))
	}
	if trx.Items[0].CategoryName != "Makanan" || trx.Items[1].CategoryName != "Minuman" {
		t.Fatalf("unexpected category names: %+v", trx.Items)
	}
	if trx.CategoryID != nil {
		t.Fatalf("header transactions.category_id must be nil, got %q", *trx.CategoryID)
	}
}

func TestCreateTransaction_HappyPath_TransferDenganKategoriTransfer(t *testing.T) {
	svc, repo := newSvc()
	req := models.TransactionCreateRequest{
		UserID:     userA,
		Type:       "transfer",
		WalletID:   wallet,
		ToWalletID: "44444444-4444-4444-4444-444444444444",
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Top-up", Qty: 1, Price: 200000, CategoryID: catTransfer},
		},
	}
	trx, err := svc.CreateTransaction(context.Background(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("expected repo.Create once, got %d", repo.calls)
	}
	if trx.Type != "transfer" || trx.Items[0].CategoryID != catTransfer {
		t.Fatalf("unexpected trx: %+v", trx)
	}
}

// ---- H-02: batas qty/price/items/total (overflow) ----

func TestCreateTransaction_H02_QtyMelebihiBatas(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1_000_001, Price: 1000, CategoryID: catMakanan},
	))
	assertUnprocessable(t, err, "item[0].qty")
	if repo.calls != 0 {
		t.Fatal("repo.Create should not be called")
	}
}

func TestCreateTransaction_H02_PriceMelebihiBatas(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 10_000_000_000_001, CategoryID: catMakanan},
	))
	assertUnprocessable(t, err, "item[0].price")
	if repo.calls != 0 {
		t.Fatal("repo.Create should not be called")
	}
}

func TestCreateTransaction_H02_QtyMaxInt64TidakOverflow(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: int(^uint(0) >> 1), Price: 2, CategoryID: catMakanan},
	))
	assertUnprocessable(t, err, "item[0].qty")
	if repo.calls != 0 {
		t.Fatal("repo.Create should not be called")
	}
}

func TestCreateTransaction_H02_ItemsLebihDari100(t *testing.T) {
	svc, repo := newSvc()
	items := make([]models.CreateTransactionItemRequest, 101)
	for i := range items {
		items[i] = models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 1000, CategoryID: catMakanan}
	}
	_, err := svc.CreateTransaction(context.Background(), expenseReq(items...))
	assertUnprocessable(t, err, "maksimal 100 item")
	if repo.calls != 0 {
		t.Fatal("repo.Create should not be called")
	}
}

func TestCreateTransaction_H02_TotalMelebihiBatas(t *testing.T) {
	svc, repo := newSvc()
	// 100 item x (1_000_000 qty x 10^10 price = 10^16) > 10^15
	items := make([]models.CreateTransactionItemRequest, 100)
	for i := range items {
		items[i] = models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1_000_000, Price: 10_000_000_000, CategoryID: catMakanan}
	}
	_, err := svc.CreateTransaction(context.Background(), expenseReq(items...))
	assertUnprocessable(t, err, "total_amount")
	if repo.calls != 0 {
		t.Fatal("repo.Create should not be called")
	}
}

func TestCreateTransaction_H02_HappyPathBatasMasihValid(t *testing.T) {
	svc, repo := newSvc()
	trx, err := svc.CreateTransaction(context.Background(), expenseReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 3, Price: 10_000_000_000, CategoryID: catMakanan},
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("expected repo.Create once, got %d", repo.calls)
	}
	if trx.TotalAmount != 30_000_000_000 {
		t.Fatalf("unexpected total: %d", trx.TotalAmount)
	}
}

// ---- UpdateTransaction ----

func updateReq(items ...models.CreateTransactionItemRequest) models.UpdateTransactionRequest {
	return models.UpdateTransactionRequest{
		UserID:          userA,
		Type:            "expense",
		WalletID:        wallet,
		Description:     "Makan siang",
		TransactionDate: time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC),
		Items:           items,
	}
}

func TestUpdateTransaction_HappyPath_RecalcSemuaField(t *testing.T) {
	svc, repo := newSvc()
	trx, err := svc.UpdateTransaction(context.Background(), "trx-1", userA, updateReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 2, Price: 20000, CategoryID: catMakanan},
		models.CreateTransactionItemRequest{ItemName: "Es Teh", Qty: 1, Price: 5000, CategoryID: catMinuman},
	))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("expected repo.Update once, got %d", repo.calls)
	}
	if trx.TotalAmount != 45000 || trx.PersonalAmount != 45000 || trx.SplitAmount != 0 {
		t.Fatalf("unexpected totals: total=%d personal=%d split=%d", trx.TotalAmount, trx.PersonalAmount, trx.SplitAmount)
	}
	if len(trx.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(trx.Items))
	}
	if !trx.TransactionDate.Equal(time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)) {
		t.Fatalf("expected transaction_date to persist, got %v", trx.TransactionDate)
	}
	if trx.UserID != userA {
		t.Fatalf("expected userID from token, got %q", trx.UserID)
	}
}

func TestUpdateTransaction_KategoriMilikUserLain(t *testing.T) {
	svc, repo := newSvc()
	_, err := svc.UpdateTransaction(context.Background(), "trx-1", userA, updateReq(
		models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catOtherUser},
	))
	assertUnprocessable(t, err, "item[0].category_id: kategori bukan milik user ini")
	if repo.calls != 0 {
		t.Fatalf("repo.Update should not be called, got %d", repo.calls)
	}
}

func TestUpdateTransaction_H01_WalletMilikUserLain(t *testing.T) {
	svc, repo := newOwnershipSvc()
	req := updateReq(models.CreateTransactionItemRequest{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan})
	req.WalletID = walletB
	_, err := svc.UpdateTransaction(context.Background(), "trx-1", userA, req)
	assertUnprocessable(t, err, "wallet_id: not found or unauthorized")
	if repo.calls != 0 {
		t.Fatalf("repo.Update should not be called, got %d", repo.calls)
	}
}

func TestUpdateTransaction_TipeTransferWajibToWallet(t *testing.T) {
	svc, repo := newSvc()
	req := updateReq(models.CreateTransactionItemRequest{ItemName: "Transfer", Qty: 1, Price: 50000, CategoryID: catTransfer})
	req.Type = "transfer"
	req.WalletID = "44444444-4444-4444-4444-444444444444"
	_, err := svc.UpdateTransaction(context.Background(), "trx-1", userA, req)
	if err == nil {
		t.Fatal("expected error for transfer without to_wallet_id")
	}
	var appErr *models.AppError
	if !errors.As(err, &appErr) || appErr.Code != 400 {
		t.Fatalf("expected 400 BadRequest, got %+v", err)
	}
	if repo.calls != 0 {
		t.Fatalf("repo.Update should not be called, got %d", repo.calls)
	}
}

// ---- SoftDeleteTransaction ----

func TestSoftDeleteTransaction_HappyPath(t *testing.T) {
	svc, repo := newSvc()
	err := svc.SoftDeleteTransaction(context.Background(), "trx-1", userA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.deleted {
		t.Fatal("expected repo.SoftDelete to be called")
	}
}

func TestSoftDeleteTransaction_IDKosong(t *testing.T) {
	svc, repo := newSvc()
	err := svc.SoftDeleteTransaction(context.Background(), "", userA)
	if err == nil {
		t.Fatal("expected error for empty id")
	}
	if repo.calls != 0 {
		t.Fatalf("repo.SoftDelete should not be called, got %d", repo.calls)
	}
}
