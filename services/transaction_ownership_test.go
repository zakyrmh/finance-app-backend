package services

import (
	"context"
	"errors"
	"testing"

	"finance-app/models"
)

// fakeOwnershipChecker memetakan id -> ownerUserID untuk menguji H-01 (BOLA wallet/debt).
type fakeOwnershipChecker struct {
	owners map[string]string
	err    error
}

func (f *fakeOwnershipChecker) ExistsByIDAndUser(ctx context.Context, id, userID string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	owner, ok := f.owners[id]
	return ok && owner == userID, nil
}

const (
	walletA  = "33333333-3333-3333-3333-333333333333"
	walletA2 = "44444444-4444-4444-4444-444444444444"
	walletB  = "55555555-5555-5555-5555-555555555555"
	debtA    = "66666666-6666-6666-6666-666666666666"
	debtB    = "77777777-7777-7777-7777-777777777777"
)

func newOwnershipSvc() (*TransactionService, *fakeTrxRepo) {
	repo := &fakeTrxRepo{}
	cats := &fakeCategoryLookup{byID: map[string]*models.Category{
		catMakanan:   {ID: catMakanan, UserID: userA, Name: "Makanan", Type: "expense"},
		catMinuman:   {ID: catMinuman, UserID: userA, Name: "Minuman", Type: "expense"},
		catGaji:      {ID: catGaji, UserID: userA, Name: "Gaji", Type: "income"},
		catTransfer:  {ID: catTransfer, UserID: userA, Name: "Transfer Internal", Type: "transfer"},
		catOtherUser: {ID: catOtherUser, UserID: userB, Name: "Makanan", Type: "expense"},
	}}
	wallets := &fakeOwnershipChecker{owners: map[string]string{
		walletA:  userA,
		walletA2: userA,
		walletB:  userB,
	}}
	debts := &fakeOwnershipChecker{owners: map[string]string{
		debtA: userA,
		debtB: userB,
	}}
	return NewTransactionService(repo, cats, wallets, debts), repo
}

func TestCreateTransaction_H01_WalletMilikUserLain(t *testing.T) {
	svc, repo := newOwnershipSvc()
	_, err := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: walletB,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan},
		},
	})
	assertUnprocessable(t, err, "wallet_id: not found or unauthorized")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_H01_ToWalletMilikUserLain(t *testing.T) {
	svc, repo := newOwnershipSvc()
	_, err := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:     userA,
		Type:       "transfer",
		WalletID:   walletA,
		ToWalletID: walletB,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Transfer", Qty: 1, Price: 50000, CategoryID: catTransfer},
		},
	})
	assertUnprocessable(t, err, "to_wallet_id: not found or unauthorized")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_H01_ToWalletSamaDenganWallet(t *testing.T) {
	svc, repo := newOwnershipSvc()
	_, err := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:     userA,
		Type:       "transfer",
		WalletID:   walletA,
		ToWalletID: walletA,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Transfer", Qty: 1, Price: 50000, CategoryID: catTransfer},
		},
	})
	assertUnprocessable(t, err, "to_wallet_id: tidak boleh sama dengan wallet_id")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_H01_DebtMilikUserLain(t *testing.T) {
	svc, repo := newOwnershipSvc()
	_, err := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: walletA,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Patungan", Qty: 1, Price: 25000, CategoryID: catMakanan, IsSplit: true, DebtID: debtB},
		},
	})
	assertUnprocessable(t, err, "item[0].debt_id: not found or unauthorized")
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_H01_WalletTidakAda(t *testing.T) {
	svc, repo := newOwnershipSvc()

	_, errMissing := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: missingID,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan},
		},
	})
	_, errOtherUser := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: walletB,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan},
		},
	})

	assertUnprocessable(t, errMissing, "wallet_id: not found or unauthorized")
	assertUnprocessable(t, errOtherUser, "wallet_id: not found or unauthorized")

	var appMissing, appOther *models.AppError
	if !errors.As(errMissing, &appMissing) || !errors.As(errOtherUser, &appOther) {
		t.Fatalf("expected *models.AppError for both errors")
	}
	if appMissing.Code != appOther.Code || appMissing.Message != appOther.Message {
		t.Fatalf("oracle leak: missing=(%d,%q) != other=(%d,%q)",
			appMissing.Code, appMissing.Message, appOther.Code, appOther.Message)
	}
	if repo.calls != 0 {
		t.Fatalf("repo.Create should not be called, got %d calls", repo.calls)
	}
}

func TestCreateTransaction_H01_TwoUsersIsolated(t *testing.T) {
	svc, repo := newOwnershipSvc()
	balances := map[string]int64{
		walletA: 100000,
		walletB: 200000,
	}

	trx, err := svc.CreateTransaction(context.Background(), models.TransactionCreateRequest{
		UserID:   userA,
		Type:     "expense",
		WalletID: walletA,
		Items: []models.CreateTransactionItemRequest{
			{ItemName: "Bakso", Qty: 1, Price: 15000, CategoryID: catMakanan, IsSplit: true, DebtID: debtA},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.calls != 1 {
		t.Fatalf("expected repo.Create once, got %d", repo.calls)
	}
	if trx.UserID != userA || trx.WalletID != walletA || trx.DebtID != debtA {
		t.Fatalf("unexpected transaction fields: %+v", trx)
	}

	// Simulasi efek transaksi pada walletA saja; walletB tidak tersentuh.
	balances[trx.WalletID] -= trx.TotalAmount
	if balances[walletA] != 85000 {
		t.Fatalf("expected walletA balance 85000, got %d", balances[walletA])
	}
	if balances[walletB] != 200000 {
		t.Fatalf("expected walletB balance unchanged (200000), got %d", balances[walletB])
	}
}
