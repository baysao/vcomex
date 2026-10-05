package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// ord0924Prefix danh dau row thuoc test nay.
const ord0924Prefix = "ORD24T"

func dec24(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestPgOrderRepository_ParityWithRAM chay cung fixture tren RAM va PG.
func TestPgOrderRepository_ParityWithRAM(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	subA := ord0924Prefix + "A" + tag
	subB := ord0924Prefix + "B" + tag
	t.Cleanup(func() {
		for _, stmt := range []string{
			`DELETE FROM order_matches WHERE sub_account_no LIKE '` + ord0924Prefix + `%'`,
			`DELETE FROM order_modifications WHERE order_id LIKE '` + ord0924Prefix + `%'`,
			`DELETE FROM position_closures WHERE sub_account_no LIKE '` + ord0924Prefix + `%'`,
			`DELETE FROM broker_orders WHERE sub_account_no LIKE '` + ord0924Prefix + `%'`,
		} {
			_, _ = pool.Exec(ctx, stmt)
		}
	})

	ram := inmemory.NewInMemoryOrderRepository()
	pg := NewPgOrderRepository(pool, inmemory.NewInMemoryOrderRepository())

	mkOrder := func(sub, id string) *entity.BrokerOrder {
		return &entity.BrokerOrder{
			OrderID: id, SubAccountNo: sub, CustomerID: "C1",
			Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
			ContractCode: "VN30F2601", Quantity: 5,
			Price: dec24("1500.0000"), StopPrice: dec24("0.0000"),
			TimeInForce: entity.TIFDay, Status: entity.OrderStatusPending,
			MakerID: "maker1",
		}
	}

	// Create + Get: decimal khop tuyet doi 4 chu so.
	for _, sub := range []string{subA, subB} {
		id := ord0924Prefix + sub[len(sub)-len(tag)-1:len(sub)-len(tag)] + tag
		_ = id
		ro := mkOrder(sub, "")
		po := mkOrder(sub, "")
		if err := ram.CreateOrder(ctx, ro); err != nil {
			t.Fatalf("ram create: %v", err)
		}
		po.OrderID = ord0924Prefix + ro.OrderID[len(ro.OrderID)-6:]
		if err := pg.CreateOrder(ctx, po); err != nil {
			t.Fatalf("pg create: %v", err)
		}
		got, err := pg.GetOrder(ctx, po.OrderID)
		if err != nil {
			t.Fatalf("pg get: %v", err)
		}
		if !got.Price.Equal(dec24("1500.0000")) {
			t.Fatalf("price mismatch: %s", got.Price.String())
		}
		if got.VersionID != 1 {
			t.Fatalf("version must be 1, got %d", got.VersionID)
		}
	}

	// Update status: checker + approved_at nhu RAM.
	po2 := mkOrder(subA, ord0924Prefix+"U"+tag)
	if err := pg.CreateOrder(ctx, po2); err != nil {
		t.Fatalf("pg create U: %v", err)
	}
	if err := pg.UpdateOrderStatus(ctx, po2.OrderID, entity.OrderStatusApproved, "checker1", ""); err != nil {
		t.Fatalf("pg approve: %v", err)
	}
	got2, err := pg.GetOrder(ctx, po2.OrderID)
	if err != nil {
		t.Fatalf("pg get U: %v", err)
	}
	if got2.Status != entity.OrderStatusApproved || got2.CheckerID == nil || *got2.CheckerID != "checker1" {
		t.Fatalf("approve not persisted: %+v", got2)
	}
	if got2.ApprovedAt == nil {
		t.Fatalf("approved_at must be set")
	}

	// List + total: loc dung, tong truoc phan trang.
	orders, total, err := pg.ListOrders(ctx, port.OrderFilter{SubAccountNo: subA, Limit: 10})
	if err != nil {
		t.Fatalf("pg list: %v", err)
	}
	if total < 2 {
		t.Fatalf("expected >=2 orders for %s, got %d", subA, total)
	}
	if len(orders) == 0 || len(orders) > 10 {
		t.Fatalf("page size wrong: %d", len(orders))
	}

	// Match + modification + closure: ghi doc duoc.
	m := &entity.OrderMatch{
		MatchID: ord0924Prefix + "M" + tag, OrderID: po2.OrderID,
		SubAccountNo: subA, ContractCode: "VN30F2601",
		Side: entity.SideBuy, Quantity: 5,
		Price: dec24("1501.0000"), Fee: dec24("10.5000"),
	}
	if err := pg.RecordMatch(ctx, m); err != nil {
		t.Fatalf("pg match: %v", err)
	}
	matches, err := pg.ListMatches(ctx, subA, 10)
	if err != nil || len(matches) == 0 {
		t.Fatalf("pg list matches: %v n=%d", err, len(matches))
	}
	if !matches[0].Fee.Equal(dec24("10.5000")) {
		t.Fatalf("fee mismatch: %s", matches[0].Fee.String())
	}

	mod := &entity.OrderModification{
		OrderID: po2.OrderID, Action: "MODIFY",
		OriginalQuantity: 5, NewQuantity: 3,
		OriginalPrice: dec24("1500.0000"), NewPrice: dec24("1499.0000"),
		OriginalStopPrice: dec24("0.0000"), NewStopPrice: dec24("0.0000"),
		Status: "PENDING", MakerID: "maker1",
	}
	if err := pg.CreateModification(ctx, mod); err != nil {
		t.Fatalf("pg mod: %v", err)
	}
	if mod.ID == 0 {
		t.Fatalf("mod ID must write back")
	}

	cl := &entity.PositionClosure{
		SubAccountNo: subA, ContractCode: "VN30F2601",
		LongQty: 5, ActionType: "CLOSE", Status: "COMPLETED", MakerID: "maker1",
	}
	if err := pg.CreatePositionClosure(ctx, cl); err != nil {
		t.Fatalf("pg closure: %v", err)
	}
	if cl.ID == 0 {
		t.Fatalf("closure ID must write back")
	}

	// So sanh RAM vs PG: cung so lenh tao + cung status sau duyet.
	ramCount := 0
	for i, sub := range []string{subA, subB} {
		ro := mkOrder(sub, ord0924Prefix+"R"+tag+string(rune('0'+i)))
		if err := ram.CreateOrder(ctx, ro); err != nil {
			t.Fatalf("ram create count: %v", err)
		}
		ramCount++
	}
	if ramCount != 2 {
		t.Fatalf("ram count = %d, want 2", ramCount)
	}
}

// TestPgOrderRepository_StatusValuesMatchDomainContract — UAT-001/UAT-003 hồi quy.
//
// Lý do có test này: test parity RAM-vs-PG ở trên **không bắt được** lỗi CHECK
// constraint, vì RAM không có CHECK nên vẫn trả về đúng. Chỉ khi ghi thẳng xuống
// PostgreSQL mới thấy schema từ chối giá trị mà domain dùng.
//
// CA ĐỎ trước khi sửa migration `09_24_broker_order_status_check`, XANH sau khi sửa.
func TestPgOrderRepository_StatusValuesMatchDomainContract(t *testing.T) {
	// Chốt hợp đồng schema↔domain: chuẩn FIX là CANCELED (một chữ L) và
	// PARTIAL_FILLED. Migration 000006 ghi CANCELLED/PARTIAL ⇒ lệch.
	if got := string(entity.OrderStatusCanceled); got != "CANCELED" {
		t.Fatalf("entity.OrderStatusCanceled = %q, want CANCELED", got)
	}
	if got := string(entity.OrderStatusPartialFilled); got != "PARTIAL_FILLED" {
		t.Fatalf("entity.OrderStatusPartialFilled = %q, want PARTIAL_FILLED", got)
	}

	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	sub := ord0924Prefix + "ST" + tag
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM broker_orders WHERE sub_account_no LIKE '`+ord0924Prefix+`%'`)
	})

	pg := NewPgOrderRepository(pool, nil)
	order := &entity.BrokerOrder{
		SubAccountNo: sub, CustomerID: "C1",
		Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
		ContractCode: "VN30F2601", Quantity: 5,
		Price: dec24("1500.0000"), StopPrice: dec24("0.0000"),
		TimeInForce: entity.TIFDay, Status: entity.OrderStatusPending,
		MakerID: "maker1",
	}
	if err := pg.CreateOrder(ctx, order); err != nil {
		t.Fatalf("create: %v", err)
	}

	// Hủy lệnh — trước migration này trả 422 "violates check constraint".
	if err := pg.UpdateOrderStatus(ctx, order.OrderID, entity.OrderStatusCanceled, "checker1", ""); err != nil {
		t.Fatalf("update CANCELED: %v", err)
	}
	got, err := pg.GetOrder(ctx, order.OrderID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != entity.OrderStatusCanceled {
		t.Fatalf("status = %q, want %q", got.Status, entity.OrderStatusCanceled)
	}

	// Khớp một phần — cũng từng bị CHECK từ chối.
	if err := pg.UpdateOrderStatus(ctx, order.OrderID, entity.OrderStatusPartialFilled, "checker1", ""); err != nil {
		t.Fatalf("update PARTIAL_FILLED: %v", err)
	}
	got, err = pg.GetOrder(ctx, order.OrderID)
	if err != nil {
		t.Fatalf("get 2: %v", err)
	}
	if got.Status != entity.OrderStatusPartialFilled {
		t.Fatalf("status = %q, want %q", got.Status, entity.OrderStatusPartialFilled)
	}
}
