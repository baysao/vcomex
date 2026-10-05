package postgres

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// cash0923Prefix đánh dấu row thuộc test này. Cleanup xoá đúng scope theo thứ
// tự FK ngược (cash_transactions RESTRICT nên phải xoá giao dịch trước sub).
const cash0923Prefix = "CASH23"

func seedCashChain(t *testing.T, pool *pgxpool.Pool, tag string) (custID, tradingAcc, subNo string) {
	t.Helper()
	ctx := context.Background()
	// id_number có unique index toàn bảng: hậu tố nano để không đụng row sót
	// từ lần chạy dở trước (cleanup chỉ xoá đúng prefix customer_id).
	idNum := "CASH23ID" + tag + fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	custID = cash0923Prefix + "C" + tag
	tradingAcc = cash0923Prefix + "T" + tag
	subNo = tradingAcc + "-1"
	if _, err := pool.Exec(ctx, `INSERT INTO customers
		(customer_id, full_name, customer_type, id_type, id_number, email, phone_number)
		VALUES ($1,'Cash Test','INDIVIDUAL','CCCD',$2,$3,'0900000001')
		ON CONFLICT (customer_id) DO NOTHING`,
		custID, idNum, "cash23"+tag+fmt.Sprintf("%d", time.Now().UnixNano()%1000000)+"@fcom.local"); err != nil {
		t.Fatalf("seed customer error: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO trading_accounts (account_number, customer_id)
		VALUES ($1,$2) ON CONFLICT (account_number) DO NOTHING`, tradingAcc, custID); err != nil {
		t.Fatalf("seed trading account error: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO sub_accounts (sub_account_no, account_number, sub_account_type)
		VALUES ($1,$2,'STANDARD') ON CONFLICT (sub_account_no) DO NOTHING`, subNo, tradingAcc); err != nil {
		t.Fatalf("seed sub account error: %v", err)
	}
	return custID, tradingAcc, subNo
}

func cleanCashScope(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for _, stmt := range []string{
		`DELETE FROM cash_transactions WHERE sub_account_no LIKE '` + cash0923Prefix + `%'`,
		`DELETE FROM cash_balances WHERE sub_account_no LIKE '` + cash0923Prefix + `%'`,
		`DELETE FROM position_cost_basis WHERE sub_account_no LIKE '` + cash0923Prefix + `%'`,
		`DELETE FROM sub_accounts WHERE sub_account_no LIKE '` + cash0923Prefix + `%'`,
		`DELETE FROM trading_accounts WHERE account_number LIKE '` + cash0923Prefix + `%'`,
		`DELETE FROM customers WHERE customer_id LIKE '` + cash0923Prefix + `%'`,
	} {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("cleanup %q error: %v", stmt, err)
		}
	}
}

func dec4(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestPgCashRepository_ParityWithRAM chạy cùng fixture trên RAM và PG rồi so
// sánh: 8 method, decimal khớp tuyệt đối 4 chữ số, tổng lọc đúng.
func TestPgCashRepository_ParityWithRAM(t *testing.T) {
	pool := requirePostgres(t)
	cleanCashScope(t, pool)
	_, _, subA := seedCashChain(t, pool, "A")
	_, _, subB := seedCashChain(t, pool, "B")
	t.Cleanup(func() { cleanCashScope(t, pool) })

	ctx := context.Background()
	ram := inmemory.NewInMemoryCashRepository()
	pg := NewPgCashRepository(pool)

	mkTx := func(sub, code string, status entity.TransStatus, amt string) *entity.CashTransaction {
		return &entity.CashTransaction{
			SubAccountNo: sub, TransCode: entity.TransCode(code), Status: status,
			Amount: dec4(amt), FeeAmount: dec4("100.0000"),
			BeforeBalance: dec4("1000000.0000"), AfterBalance: dec4("2000000.0000"),
			MakerID: "MAKER01",
		}
	}
	fixture := []*entity.CashTransaction{
		mkTx(subA, "DT01", entity.TransStatusPending, "5000000.1234"),
		mkTx(subA, "DT60", entity.TransStatusApproved, "2500000.5000"),
		mkTx(subB, "DT01", entity.TransStatusPending, "1000000.0001"),
	}
	for _, tx := range fixture {
		r, p := *tx, *tx
		if err := ram.CreateTransaction(ctx, &r); err != nil {
			t.Fatalf("ram create: %v", err)
		}
		if err := pg.CreateTransaction(ctx, &p); err != nil {
			t.Fatalf("pg create: %v", err)
		}
	}

	// ListTransactions: lọc subA + tổng khớp lọc.
	for _, repo := range []struct {
		name string
		r    port.CashRepository
	}{{"ram", ram}, {"pg", pg}} {
		list, total, err := repo.r.ListTransactions(ctx, port.CashFilter{SubAccountNo: subA, Limit: 10})
		if err != nil {
			t.Fatalf("%s list: %v", repo.name, err)
		}
		if total != 2 || len(list) != 2 {
			t.Fatalf("%s: want total=2 len=2, got total=%d len=%d", repo.name, total, len(list))
		}
	}
	ramList, ramTotal, _ := ram.ListTransactions(ctx, port.CashFilter{SubAccountNo: subA, Limit: 10})
	pgList, pgTotal, _ := pg.ListTransactions(ctx, port.CashFilter{SubAccountNo: subA, Limit: 10})
	if ramTotal != pgTotal {
		t.Fatalf("total mismatch ram=%d pg=%d", ramTotal, pgTotal)
	}
	sort.Slice(ramList, func(i, j int) bool { return ramList[i].Amount.LessThan(ramList[j].Amount) })
	sort.Slice(pgList, func(i, j int) bool { return pgList[i].Amount.LessThan(pgList[j].Amount) })
	for i := range ramList {
		if !ramList[i].Amount.Equal(pgList[i].Amount) {
			t.Fatalf("amount mismatch: ram=%s pg=%s", ramList[i].Amount, pgList[i].Amount)
		}
		if pgList[i].Amount.StringFixed(4) != ramList[i].Amount.StringFixed(4) {
			t.Fatalf("4-digit mismatch: %s vs %s", ramList[i].Amount.StringFixed(4), pgList[i].Amount.StringFixed(4))
		}
	}

	// UpdateTransactionStatus: PENDING -> APPROVED ghi checker + approved_at.
	ramTx, _, _ := ram.ListTransactions(ctx, port.CashFilter{SubAccountNo: subB, Limit: 1})
	pgTx, _, _ := pg.ListTransactions(ctx, port.CashFilter{SubAccountNo: subB, Limit: 1})
	if err := ram.UpdateTransactionStatus(ctx, ramTx[0].TransID, entity.TransStatusApproved, "C1", ""); err != nil {
		t.Fatalf("ram status: %v", err)
	}
	if err := pg.UpdateTransactionStatus(ctx, pgTx[0].TransID, entity.TransStatusApproved, "C1", ""); err != nil {
		t.Fatalf("pg status: %v", err)
	}
	got, err := pg.GetTransaction(ctx, pgTx[0].TransID)
	if err != nil {
		t.Fatalf("pg get: %v", err)
	}
	if got.Status != entity.TransStatusApproved || got.ApprovedAt == nil {
		t.Fatalf("want APPROVED + approved_at, got %s approved=%v", got.Status, got.ApprovedAt)
	}
	// Chuyển sai quy luật APPROVED -> PENDING phải lỗi cả hai bên.
	if err := pg.UpdateTransactionStatus(ctx, pgTx[0].TransID, entity.TransStatusPending, "C1", ""); err == nil {
		t.Fatalf("pg: illegal transition APPROVED->PENDING must fail")
	}

	// Balances: zero-default rồi update + usable tính như RAM.
	rb, _ := ram.GetBalance(ctx, subA)
	pb, _ := pg.GetBalance(ctx, subA)
	if rb.VersionID != 1 || pb.VersionID != 1 {
		t.Fatalf("zero-default version want 1, ram=%d pg=%d", rb.VersionID, pb.VersionID)
	}
	for _, b := range []*entity.CashBalance{rb, pb} {
		b.TVKDBalance = dec4("5000000000.0000")
		b.MXVBalance = dec4("3000000000.0000")
		b.PendingWithdrawalTVKD = dec4("1000000.0000")
		b.PendingWithdrawalNH = dec4("500000.0000")
	}
	if err := ram.UpdateBalance(ctx, rb); err != nil {
		t.Fatalf("ram balance: %v", err)
	}
	if err := pg.UpdateBalance(ctx, pb); err != nil {
		t.Fatalf("pg balance: %v", err)
	}
	if !rb.UsableBalanceTVKD.Equal(pb.UsableBalanceTVKD) {
		t.Fatalf("usable tvkd mismatch ram=%s pg=%s", rb.UsableBalanceTVKD, pb.UsableBalanceTVKD)
	}
	want := dec4("5000000000.0000").Sub(dec4("1000000.0000")).Sub(dec4("500000.0000"))
	if !pb.UsableBalanceTVKD.Equal(want) {
		t.Fatalf("usable tvkd want %s got %s", want, pb.UsableBalanceTVKD)
	}
	// Lệch version phải conflict.
	stale := *pb
	stale.VersionID = pb.VersionID - 1
	stale.TVKDBalance = dec4("1.0000")
	if err := pg.UpdateBalance(ctx, &stale); err == nil {
		t.Fatalf("pg: stale version must conflict")
	}

	// Cost basis: zero-default rồi upsert, avg khớp 4 chữ số.
	rc, _ := ram.GetPositionCostBasis(ctx, subA, "ZLEK25")
	pc, _ := pg.GetPositionCostBasis(ctx, subA, "ZLEK25")
	for _, c := range []*entity.PositionCostBasis{rc, pc} {
		c.LongQty = 10
		c.AvgLongCost = dec4("1040.5000")
		c.AvgShortCost = dec4("1039.2500")
	}
	if err := ram.UpdatePositionCostBasis(ctx, rc); err != nil {
		t.Fatalf("ram cost: %v", err)
	}
	if err := pg.UpdatePositionCostBasis(ctx, pc); err != nil {
		t.Fatalf("pg cost: %v", err)
	}
	gotC, err := pg.GetPositionCostBasis(ctx, subA, "ZLEK25")
	if err != nil {
		t.Fatalf("pg get cost: %v", err)
	}
	if !gotC.AvgLongCost.Equal(dec4("1040.5000")) || gotC.LongQty != 10 {
		t.Fatalf("cost mismatch: %+v", gotC)
	}
}

// TestPgCashRepository_TxRepoForLoan khoá 3 method CashTransactionRepository
// mà loan services dùng (AC-6: cùng instance, cùng bảng).
func TestPgCashRepository_TxRepoForLoan(t *testing.T) {
	pool := requirePostgres(t)
	cleanCashScope(t, pool)
	_, _, subNo := seedCashChain(t, pool, "L")
	t.Cleanup(func() { cleanCashScope(t, pool) })

	ctx := context.Background()
	var repo port.CashTransactionRepository = NewPgCashRepository(pool)

	tx := &entity.CashTransaction{
		SubAccountNo: subNo, TransCode: entity.TransCodeDT70,
		Status: entity.TransStatusPending, Amount: dec4("100000000.0000"),
		MakerID: "LOAN",
	}
	if err := repo.Save(ctx, tx); err != nil {
		t.Fatalf("save: %v", err)
	}
	if tx.TransID == 0 {
		t.Fatalf("save must write back trans_id")
	}
	found, err := repo.FindByID(ctx, tx.TransID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if !found.Amount.Equal(dec4("100000000.0000")) {
		t.Fatalf("amount mismatch: %s", found.Amount)
	}
	pending, err := repo.FindPendingApproval(ctx, 10)
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	seen := false
	for _, p := range pending {
		if p.TransID == tx.TransID {
			seen = true
		}
	}
	if !seen {
		t.Fatalf("saved PENDING tx not in FindPendingApproval")
	}
}

// TestPgSubAccountRepository_Basic khoá Save/Find/upsert + optimistic lock.
func TestPgSubAccountRepository_Basic(t *testing.T) {
	pool := requirePostgres(t)
	cleanCashScope(t, pool)
	_, tradingAcc, subNo := seedCashChain(t, pool, "S")
	t.Cleanup(func() { cleanCashScope(t, pool) })

	ctx := context.Background()
	repo := NewPgSubAccountRepository(pool)

	if _, err := repo.FindBySubAccountNo(ctx, "NOPE-404"); err == nil {
		t.Fatalf("missing sub must error")
	}
	s, err := repo.FindBySubAccountNo(ctx, subNo)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if s.AccountNumber != tradingAcc {
		t.Fatalf("account_number want %s got %s", tradingAcc, s.AccountNumber)
	}
	s.CashBalanceTVKD = dec4("5000000000.0000")
	s.CashBalanceMXV = dec4("3000000000.0000")
	s.VersionID = 1
	if err := repo.Save(ctx, s); err != nil {
		t.Fatalf("save: %v", err)
	}
	// Luồng thật: entity tự tăng version (DepositTVKD) rồi ghi với expected cũ.
	s.VersionID = 2
	if err := repo.UpdateBalanceWithVersion(ctx, s, 1); err != nil {
		t.Fatalf("update version 1: %v", err)
	}
	stale := *s
	stale.VersionID = 2
	if err := repo.UpdateBalanceWithVersion(ctx, &stale, 1); err == nil {
		t.Fatalf("stale version must conflict")
	} else if err != entity.ErrOptimisticLockConflict {
		// Chấp nhận wrap chứa sentinel.
		t.Fatalf("want ErrOptimisticLockConflict, got %v", err)
	}
}
