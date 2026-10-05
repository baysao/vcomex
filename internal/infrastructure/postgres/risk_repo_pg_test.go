package postgres

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
)

// ── fixture ───────────────────────────────────────────────────────────────────

func cleanRiskAggregate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	// Thứ tự: con trước cha (FK ON DELETE CASCADE).
	for _, statement := range []string{
		`DELETE FROM pending_orders_for_cancel WHERE id LIKE 'T26-%'`,
		`DELETE FROM positions_for_force_close  WHERE id LIKE 'T26-%'`,
		`DELETE FROM margin_violations          WHERE id LIKE 'T26-%'`,
		`DELETE FROM account_risk_status        WHERE id LIKE 'T26-%'`,
		`DELETE FROM sub_accounts               WHERE sub_account_no LIKE 'T26-%'`,
		`DELETE FROM trading_accounts           WHERE account_number LIKE 'T26-%'`,
		`DELETE FROM customers                  WHERE customer_id LIKE 'T26-%'`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("clean %s: %v", statement, err)
		}
	}
}

// seedCustomerChain dựng đủ `customers` → `trading_accounts` → `sub_accounts`
// để chứng minh LEFT JOIN lấy được tên thật (bảng risk không có cột
// `customer_name`).
func seedCustomerChain(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `
INSERT INTO customers (customer_id, full_name, customer_type, id_type, id_number, email, phone_number)
VALUES ('T26-CUST','Nguyen Van Risk','INDIVIDUAL','CMND','T26001','t26@fcom.vn','0900000001')
ON CONFLICT (customer_id) DO NOTHING`); err != nil {
		t.Fatalf("seed customers: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO trading_accounts (account_number, customer_id) VALUES ('T26-ACC','T26-CUST')
ON CONFLICT (account_number) DO NOTHING`); err != nil {
		t.Fatalf("seed trading_accounts: %v", err)
	}
	if _, err := pool.Exec(ctx, `
INSERT INTO sub_accounts (sub_account_no, account_number, sub_account_type)
VALUES ('T26-SUB','T26-ACC','PERSONAL')
ON CONFLICT (sub_account_no) DO NOTHING`); err != nil {
		t.Fatalf("seed sub_accounts: %v", err)
	}
	return "Nguyen Van Risk"
}

func sampleRiskStatus(id, subAccountID, customerID string) *entity.AccountRiskStatus {
	return &entity.AccountRiskStatus{
		ID:                id,
		SubAccountID:      subAccountID,
		CustomerID:        customerID,
		TVKDBalance:       dec4("1000000000.0000"),
		MXVBalance:        dec4("250000000.0000"),
		TotalEquity:       dec4("1250000000.0000"),
		RequiredMargin:    dec4("500000000.0000"),
		MaintenanceMargin: dec4("300000000.0000"),
		AFRatio:           dec4("72.50"),
		Status:            entity.RiskLevelCallMargin,
	}
}

func sampleViolation(id, subAccountID string) *entity.MarginViolation {
	action := "Called customer"
	by := "admin-1"
	return &entity.MarginViolation{
		ID:                 id,
		SubAccountID:       subAccountID,
		ViolationType:      entity.ViolationMXVCallMargin,
		AFRatioAtViolation: dec4("70.10"),
		Status:             entity.ViolationStatusPending,
		ActionTaken:        &action,
		ActionBy:           &by,
	}
}

// ── 1. Account risk status (3 method) ────────────────────────────────────────

// AC-1: vòng tròn đủ 13 method trên PG thật + tên khách hàng JOIN được.
func TestPgRiskRepository_AccountRiskStatusRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()
	name := seedCustomerChain(t, pool)

	st := sampleRiskStatus("T26-ARS-1", "T26-SUB", "T26-CUST")
	if err := repo.SaveAccountRiskStatus(ctx, st); err != nil {
		t.Fatalf("SaveAccountRiskStatus: %v", err)
	}

	got, err := repo.GetAccountRiskStatus(ctx, "T26-SUB")
	if err != nil {
		t.Fatalf("GetAccountRiskStatus: %v", err)
	}
	if got.ID != st.ID || got.SubAccountID != st.SubAccountID {
		t.Errorf("identity mismatch: %+v", got)
	}
	// Cột không tồn tại ⇒ tên phải đến từ JOIN, không phải chuỗi rỗng.
	if got.CustomerName != name {
		t.Errorf("CustomerName = %q, cần JOIN ra %q", got.CustomerName, name)
	}
	if !got.AFRatio.Equal(dec4("72.50")) {
		t.Errorf("AFRatio = %s, cần 72.50", got.AFRatio)
	}
	if got.Status != entity.RiskLevelCallMargin {
		t.Errorf("Status = %q", got.Status)
	}

	// Lọc theo mức rủi ro, rồi theo mức không khớp.
	all, err := repo.ListAccountRiskStatus(ctx, "")
	if err != nil {
		t.Fatalf("ListAccountRiskStatus(\"\"): %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("ListAccountRiskStatus(\"\") = %d dòng, cần 1", len(all))
	}
	hit, err := repo.ListAccountRiskStatus(ctx, string(entity.RiskLevelCallMargin))
	if err != nil || len(hit) != 1 {
		t.Errorf("List theo CALL_MARGIN: %d dòng, err=%v (cần 1)", len(hit), err)
	}
	miss, err := repo.ListAccountRiskStatus(ctx, string(entity.RiskLevelSafe))
	if err != nil || len(miss) != 0 {
		t.Errorf("List theo SAFE: %d dòng, err=%v (cần 0)", len(miss), err)
	}

	if _, err := repo.GetAccountRiskStatus(ctx, "KHONG-CO"); err == nil {
		t.Error("GetAccountRiskStatus với sub_account_id không tồn tại phải lỗi")
	}
}

// RAM khoá `SaveAccountRiskStatus` theo `SubAccountID`, KHÔNG theo `ID` ⇒
// gọi lần hai với `ID` khác phải ghi đè đúng dòng cũ, không tạo dòng mới.
func TestPgRiskRepository_SaveAccountRiskStatusUpsertsBySubAccount(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()

	first := sampleRiskStatus("T26-ARS-A", "T26-SUB-1", "T26-CUST")
	if err := repo.SaveAccountRiskStatus(ctx, first); err != nil {
		t.Fatalf("lần 1: %v", err)
	}
	second := sampleRiskStatus("T26-ARS-B", "T26-SUB-1", "T26-CUST")
	second.AFRatio = dec4("55.25")
	second.Status = entity.RiskLevelForceClose
	if err := repo.SaveAccountRiskStatus(ctx, second); err != nil {
		t.Fatalf("lần 2 phải upsert, không lỗi: %v", err)
	}

	all, err := repo.ListAccountRiskStatus(ctx, "")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("có %d dòng, cần đúng 1 (upsert theo sub_account_id)", len(all))
	}
	if all[0].AFRatio.String() != "55.25" || all[0].Status != entity.RiskLevelForceClose {
		t.Errorf("dòng chưa bị ghi đè: %+v", all[0])
	}
	// `id` là PK ⇒ giá trị mới phải thay.
	if all[0].ID != "T26-ARS-B" {
		t.Errorf("ID = %q, cần T26-ARS-B", all[0].ID)
	}
}

// Không có dòng khớp `customers` thì CustomerName rỗng nhưng **dòng vẫn phải
// trả về** — đây là lý do dùng LEFT JOIN.
func TestPgRiskRepository_LeftJoinKeepsRowsWithoutCustomer(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()

	st := sampleRiskStatus("T26-ARS-ORPHAN", "T26-SUB-ORPHAN", "T26-KHONG-CO")
	if err := repo.SaveAccountRiskStatus(ctx, st); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := repo.GetAccountRiskStatus(ctx, "T26-SUB-ORPHAN")
	if err != nil {
		t.Fatalf("phải đọc được dù không có khách hàng: %v", err)
	}
	if got.CustomerName != "" {
		t.Errorf("CustomerName = %q, cần rỗng", got.CustomerName)
	}
	if got.CustomerID != "T26-KHONG-CO" {
		t.Errorf("CustomerID = %q", got.CustomerID)
	}
}

// ── 2. Margin violations (4 method) ───────────────────────────────────────────

func TestPgRiskRepository_MarginViolationRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()
	name := seedCustomerChain(t, pool)

	v := sampleViolation("T26-MV-1", "T26-SUB")
	if err := repo.CreateMarginViolation(ctx, v); err != nil {
		t.Fatalf("CreateMarginViolation: %v", err)
	}

	got, err := repo.GetMarginViolation(ctx, "T26-MV-1")
	if err != nil {
		t.Fatalf("GetMarginViolation: %v", err)
	}
	if got.ViolationType != entity.ViolationMXVCallMargin {
		t.Errorf("ViolationType = %q", got.ViolationType)
	}
	// 3-hop JOIN (sub_accounts → trading_accounts → customers).
	if got.CustomerName != name {
		t.Errorf("CustomerName = %q, cần JOIN ra %q", got.CustomerName, name)
	}
	if got.ActionTaken == nil || *got.ActionTaken != "Called customer" {
		t.Errorf("ActionTaken = %v", got.ActionTaken)
	}
	if !got.AFRatioAtViolation.Equal(dec4("70.10")) {
		t.Errorf("AFRatioAtViolation = %s", got.AFRatioAtViolation)
	}

	// Bộ lọc kép.
	if list, err := repo.ListMarginViolations(ctx, entity.ViolationMXVCallMargin, ""); err != nil || len(list) != 1 {
		t.Errorf("lọc theo type: %d dòng, err=%v", len(list), err)
	}
	if list, err := repo.ListMarginViolations(ctx, entity.ViolationType(""), ""); err != nil || len(list) != 1 {
		t.Errorf("không lọc: %d dòng, err=%v", len(list), err)
	}
	if list, err := repo.ListMarginViolations(ctx, entity.ViolationType(""), "RESOLVED"); err != nil || len(list) != 0 {
		t.Errorf("lọc RESOLVED: %d dòng, err=%v (cần 0)", len(list), err)
	}

	// Update toàn bộ.
	v.Status = entity.ViolationStatusResolved
	v.ActionTaken = nil
	if err := repo.UpdateMarginViolation(ctx, v); err != nil {
		t.Fatalf("UpdateMarginViolation: %v", err)
	}
	got, err = repo.GetMarginViolation(ctx, "T26-MV-1")
	if err != nil {
		t.Fatalf("đọc lại: %v", err)
	}
	if got.Status != entity.ViolationStatusResolved || got.ActionTaken != nil {
		t.Errorf("Update không áp dụng: status=%q action=%v", got.Status, got.ActionTaken)
	}

	// Update dòng không tồn tại ⇒ lỗi, không phải im lặng.
	missing := sampleViolation("T26-MV-NOPE", "T26-SUB")
	if err := repo.UpdateMarginViolation(ctx, missing); err == nil {
		t.Error("UpdateMarginViolation với id không tồn tại phải lỗi")
	}
	if _, err := repo.GetMarginViolation(ctx, "T26-MV-NOPE"); err == nil {
		t.Error("GetMarginViolation với id không tồn tại phải lỗi")
	}
}

// ── 3. Pending orders for cancel (3 method) ───────────────────────────────────

func TestPgRiskRepository_PendingOrderCancelRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()

	// FK violation_id → margin_violations: phải có phiếu trước.
	if err := repo.CreateMarginViolation(ctx, sampleViolation("T26-MV-OC", "T26-SUB-OC")); err != nil {
		t.Fatalf("CreateMarginViolation: %v", err)
	}

	o := &entity.PendingOrderCancel{
		ID:           "T26-OC-1",
		ViolationID:  "T26-MV-OC",
		OrderID:      "ORD-1",
		ContractCode: "H26",
		Side:         "BUY",
		RemainingQty: dec4("12.0000"),
		Status:       "PENDING",
	}
	if err := repo.AddPendingOrderCancel(ctx, o); err != nil {
		t.Fatalf("AddPendingOrderCancel: %v", err)
	}
	if err := repo.AddPendingOrderCancel(ctx, o); err != nil {
		t.Fatalf("gọi lại phải upsert, không lỗi: %v", err)
	}

	list, err := repo.ListPendingOrdersForViolation(ctx, "T26-MV-OC")
	if err != nil {
		t.Fatalf("ListPendingOrdersForViolation: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("%d dòng, cần 1", len(list))
	}
	if !list[0].RemainingQty.Equal(dec4("12.0000")) || list[0].Status != "PENDING" {
		t.Errorf("nội dung sai: %+v", list[0])
	}

	if err := repo.UpdatePendingOrderCancelStatus(ctx, "T26-OC-1", "CANCELLED"); err != nil {
		t.Fatalf("UpdatePendingOrderCancelStatus: %v", err)
	}
	list, _ = repo.ListPendingOrdersForViolation(ctx, "T26-MV-OC")
	if list[0].Status != "CANCELLED" {
		t.Errorf("Status = %q, cần CANCELLED", list[0].Status)
	}

	if err := repo.UpdatePendingOrderCancelStatus(ctx, "KHONG-CO", "CANCELLED"); err == nil {
		t.Error("Update trên id không tồn tại phải lỗi")
	}
	if list, err := repo.ListPendingOrdersForViolation(ctx, "T26-MV-KHONG-CO"); err != nil || len(list) != 0 {
		t.Errorf("List với violation không tồn tại: %d dòng, err=%v", len(list), err)
	}
}

// ── 4. Positions for force close (3 method) ───────────────────────────────────

func TestPgRiskRepository_PositionForceCloseRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()

	if err := repo.CreateMarginViolation(ctx, sampleViolation("T26-MV-FC", "T26-SUB-FC")); err != nil {
		t.Fatalf("CreateMarginViolation: %v", err)
	}

	p := &entity.PositionForceClose{
		ID:           "T26-PFC-1",
		ViolationID:  "T26-MV-FC",
		SubAccountID: "T26-SUB-FC",
		ContractCode: "H26",
		LongQty:      dec4("7.0000"),
		ShortQty:     dec4("2.0000"),
		AvgCost:      dec4("1180.5000"),
		Status:       "PENDING",
	}
	if err := repo.AddPositionForceClose(ctx, p); err != nil {
		t.Fatalf("AddPositionForceClose: %v", err)
	}
	if err := repo.AddPositionForceClose(ctx, p); err != nil {
		t.Fatalf("gọi lại phải upsert, không lỗi: %v", err)
	}

	list, err := repo.ListPositionsForViolation(ctx, "T26-MV-FC")
	if err != nil {
		t.Fatalf("ListPositionsForViolation: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("%d dòng, cần 1", len(list))
	}
	if !list[0].AvgCost.Equal(dec4("1180.5000")) || !list[0].ShortQty.Equal(dec4("2.0000")) {
		t.Errorf("số học sai: %+v", list[0])
	}

	if err := repo.UpdatePositionForceCloseStatus(ctx, "T26-PFC-1", "CLOSED"); err != nil {
		t.Fatalf("UpdatePositionForceCloseStatus: %v", err)
	}
	list, _ = repo.ListPositionsForViolation(ctx, "T26-MV-FC")
	if list[0].Status != "CLOSED" {
		t.Errorf("Status = %q, cần CLOSED", list[0].Status)
	}
	if err := repo.UpdatePositionForceCloseStatus(ctx, "KHONG-CO", "CLOSED"); err == nil {
		t.Error("Update trên id không tồn tại phải lỗi")
	}
}

// ── CHECK constraint ──────────────────────────────────────────────────────────

// RAM **không** có CHECK nên test parity với RAM luôn xanh kể cả khi trạng
// thái sai. PG thì từ chối — đây là chỗ PG chặn đúng, không phải lệch parity.
// Khoá lại bằng test để đừng ai xoá CHECK trong migration.
func TestPgRiskRepository_CheckConstraintsMatchDomainContract(t *testing.T) {
	pool := requirePostgres(t)
	cleanRiskAggregate(t, pool)
	repo := NewPgRiskRepository(pool)
	ctx := context.Background()

	if err := repo.CreateMarginViolation(ctx, sampleViolation("T26-MV-CC", "T26-SUB-CC")); err != nil {
		t.Fatalf("CreateMarginViolation: %v", err)
	}

	err := repo.AddPendingOrderCancel(ctx, &entity.PendingOrderCancel{
		ID: "T26-OC-BAD", ViolationID: "T26-MV-CC", OrderID: "O",
		ContractCode: "H26", Side: "BUY", RemainingQty: dec4("1"),
		Status: "KHONG_HOP_LE",
	})
	if err == nil {
		t.Error("trạng thái ngoài CHECK phải bị PostgreSQL từ chối")
	} else if !strings.Contains(err.Error(), "pending_orders_for_cancel_status_check") {
		t.Errorf("lỗi không nói về CHECK: %v", err)
	}

	// `status` rỗng phải rơi về DEFAULT 'PENDING', không phải vi phạm CHECK.
	o := &entity.PendingOrderCancel{
		ID: "T26-OC-EMPTY", ViolationID: "T26-MV-CC", OrderID: "O",
		ContractCode: "H26", Side: "BUY", RemainingQty: dec4("1"),
	}
	if err := repo.AddPendingOrderCancel(ctx, o); err != nil {
		t.Fatalf("status rỗng phải dùng DEFAULT, không lỗi: %v", err)
	}
	list, err := repo.ListPendingOrdersForViolation(ctx, "T26-MV-CC")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, item := range list {
		if item.ID == "T26-OC-EMPTY" && item.Status != "PENDING" {
			t.Errorf("status rỗng → %q, cần PENDING", item.Status)
		}
	}

	// Mức rủi ro ngoài CHECK cũng phải bị chặn.
	badStatus := sampleRiskStatus("T26-ARS-BAD", "T26-SUB-BAD", "T26-CUST")
	badStatus.Status = entity.AccountRiskLevel("SUPER_SAFE")
	if err := repo.SaveAccountRiskStatus(ctx, badStatus); err == nil {
		t.Error("AccountRiskLevel ngoài CHECK phải bị từ chối")
	}
}
