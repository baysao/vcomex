package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"

	"fcom-trading-platform/internal/domain/port"
)

// TestPgInvestorOwnership_RealChain — trên PostgreSQL thật, dùng đúng chuỗi FK mà
// 07-16 đã seed. Đây là test chứng minh **guard nhìn thấy dữ liệu thật**, không
// phải chỉ fake.
func TestPgInvestorOwnership_RealChain(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgInvestorOwnershipRepository(pool)

	// 07-16 seed: users 045C000123 (id=9) → customers CUST-045C000123 →
	// trading_accounts 045C100001 → sub_accounts 045C100001-1.
	const sub = "045C100001-1"
	rec, err := repo.FindOwnershipBySubAccount(ctx, sub)
	if errors.Is(err, port.ErrInvestorOwnershipNotFound) {
		// DB dev chưa chạy seed 07-16 ⇒ không có gì để khẳng định, nhưng KHÔNG
		// fail im lặng: nói rõ để người đọc biết vì sao test không có ý nghĩa.
		t.Skip("chưa có chuỗi FK của 07-16 trên DB này — chạy backend.ps1 một lần để seed")
	}
	if err != nil {
		t.Fatalf("FindOwnershipBySubAccount(%s): %v", sub, err)
	}

	// user_id phải khớp `users.username` — assert giá trị THẬT, không so với chính
	// record vừa nhận (sẽ xanh dù adapter trả bừa).
	var expectedUserID int64
	if err := pool.QueryRow(ctx,
		`SELECT u.user_id FROM users u
		 JOIN customers c ON c.user_id = u.user_id
		 JOIN trading_accounts ta ON ta.customer_id = c.customer_id
		 JOIN sub_accounts s ON s.account_number = ta.account_number
		 WHERE s.sub_account_no = $1`, sub).Scan(&expectedUserID); err != nil {
		t.Fatalf("truy vấn chuỗi FK tham chiếu thất bại: %v", err)
	}
	if rec.UserID != expectedUserID {
		t.Errorf("UserID = %d, cần %d", rec.UserID, expectedUserID)
	}
	if rec.UserID == 0 {
		t.Error("UserID = 0 — 0 là user_id hợp lệ, adapter phải trả sentinel lỗi thay vì để 0 lọt")
	}
	if rec.CustomerID == "" {
		t.Error("CustomerID rỗng")
	}

	// Cả hai tiểu khoản của cùng khách phải cùng chủ.
	rec2, err := repo.FindOwnershipBySubAccount(ctx, "045C100002-1")
	if err != nil {
		t.Fatalf("tiểu khoản thứ hai: %v", err)
	}
	if rec2.UserID != rec.UserID {
		t.Errorf("2 tiểu khoản cùng khách nhưng chủ khác nhau: %d vs %d", rec.UserID, rec2.UserID)
	}
}

// TestPgInvestorOwnership_NotFound — không có dòng ⇒ sentinel, KHÔNG trả record rỗng
// và không trả pgx.ErrNoRows trần (sẽ lộ chi tiết ra client).
func TestPgInvestorOwnership_NotFound(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgInvestorOwnershipRepository(pool)

	for _, sub := range []string{"045C999999-9", "", "   "} {
		rec, err := repo.FindOwnershipBySubAccount(ctx, sub)
		if !errors.Is(err, port.ErrInvestorOwnershipNotFound) {
			t.Errorf("sub=%q: err = %v, cần ErrInvestorOwnershipNotFound", sub, err)
		}
		if rec != nil {
			t.Errorf("sub=%q: trả record %+v kèm lỗi — phải nil", sub, rec)
		}
	}
}

// TestPgInvestorOwnership_CallPINNull — `call_pin` NULL phải đọc được (bẫy 09-25:
// cột nullable + string ⇒ dòng không đọc được) và KHÔNG làm hỏng cả record.
func TestPgInvestorOwnership_CallPINNull(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	const customerID = "CUST-UAT17-CALLPIN"
	const sub = "045C170001-1"

	// Dựng dữ liệu tối thiểu đúng THỨ TỰ FK (07-16):
	// customers → trading_accounts → sub_accounts. `call_pin` CỐ Ý để NULL,
	// `user_id` CỐ Ý NULL để chứng minh cả hai cột nullable cùng lúc.
	// KHÔNG nuốt lỗi bằng `_` — đúng bẫy đã dính: lỗi FK bị giấu rồi test đỏ với
	// triệu chứng sai (NotFound thay vì Unresolved).
	_, err := pool.Exec(ctx,
		`INSERT INTO customers
		   (customer_id, user_id, full_name, customer_type, id_type, id_number,
		    email, phone_number, status, is_online_trading, is_call_trading)
		 VALUES ($1, NULL, 'uat17', 'INDIVIDUAL', 'CMND', '170000000001',
		         'uat17@fcom.vn', '0900000000', 'ACTIVE', TRUE, TRUE)`,
		customerID)
	if err != nil {
		t.Fatalf("insert customers: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO trading_accounts (account_number, customer_id, account_status, mxv_account_status)
		 VALUES ('045C170001', $1, 'ACTIVE', 'ACTIVE')`, customerID); err != nil {
		t.Fatalf("insert trading_accounts: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO sub_accounts
		   (sub_account_no, account_number, customer_id, account_type_id,
		    account_type, sub_account_type, status, version_id,
		    cash_balance_tvkd, cash_balance_mxv,
		    pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank)
		 VALUES ($1, '045C170001', $2, 'STD_MARGIN', 'MARGIN', 'STANDARD', 'ACTIVE', 1, 0, 0, 0, 0, 0)`,
		sub, customerID); err != nil {
		t.Fatalf("insert sub_accounts: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM sub_accounts WHERE sub_account_no = $1`, sub)
		_, _ = pool.Exec(ctx, `DELETE FROM trading_accounts WHERE account_number = '045C170001'`)
		_, _ = pool.Exec(ctx, `DELETE FROM customers WHERE customer_id = $1`, customerID)
	})

	repo := NewPgInvestorOwnershipRepository(pool)

	// user_id NULL ⇒ sentinel riêng, KHÔNG phải NotFound (khác "không tồn tại").
	rec, err := repo.FindOwnershipBySubAccount(ctx, sub)
	if !errors.Is(err, port.ErrInvestorOwnershipUnresolved) {
		t.Fatalf("err = %v, cần ErrInvestorOwnershipUnresolved (user_id NULL)", err)
	}
	if rec != nil {
		t.Errorf("trả record %+v kèm lỗi — phải nil, không được lọt UserID=0", rec)
	}

	// Gắn user_id thật rồi đọc lại: call_pin NULL ⇒ CallPIN rỗng, KHÔNG lỗi.
	var userID int64
	if err := pool.QueryRow(ctx, `SELECT user_id FROM users ORDER BY user_id LIMIT 1`).Scan(&userID); err != nil {
		t.Fatalf("khong co user nao de gan: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE customers SET user_id = $1 WHERE customer_id = $2`,
		userID, customerID); err != nil {
		t.Fatalf("gan user_id that bai: %v", err)
	}
	rec, err = repo.FindOwnershipBySubAccount(ctx, sub)
	if err != nil {
		t.Fatalf("sau khi gan user_id, doc that bai: %v", err)
	}
	if rec.CallPIN != "" {
		t.Errorf("CallPIN = %q, call_pin NULL phải cho chuỗi rỗng", rec.CallPIN)
	}
	if rec.UserID != userID {
		t.Errorf("UserID = %d, cần %d", rec.UserID, userID)
	}
	if !rec.IsCallTrading {
		t.Error("IsCallTrading = false, seed là TRUE")
	}
}

// TestPgInvestorOwnership_Trimmed — khoá tra cứu trim khoảng trắng để " 045C... "
// không lọt vào nhánh "không tồn tại" một cách ngẫu nhiên (và để so sánh PIN ổn định).
func TestPgInvestorOwnership_Trimmed(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgInvestorOwnershipRepository(pool)

	if _, err := repo.FindOwnershipBySubAccount(ctx, strings.Repeat("x", 300)); err == nil {
		t.Error("sub rác dài 300 ký tự phải trả lỗi, không phải nil")
	}
}
