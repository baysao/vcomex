package postgres

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

// 07-15 — AC-1/AC-5, phần **bằng chứng trên PostgreSQL thật**.
//
// Vì sao bắt buộc có file này: lỗi CHECK constraint KHÔNG BAO GIỜ lộ ra khi test
// in-memory — RAM không có CHECK. Đó chính là lý do 09-24 mất thời gian phát
// hiện `CANCELED` bị PostgreSQL từ chối trong khi mọi test RAM đều xanh.

const ord0715Prefix = "ORD15T"

func newOrder0715(sub, id string, tif entity.TimeInForce, expire *time.Time) *entity.BrokerOrder {
	return &entity.BrokerOrder{
		OrderID: id, SubAccountNo: sub, CustomerID: "C1",
		Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
		ContractCode: "ZLEK26", Quantity: 2, Price: dec24("1040.5000"),
		TimeInForce: tif, ExpireDate: expire,
		Status: entity.OrderStatusPending, MakerID: "user-001",
	}
}

// TestPgOrder_GTDPassesTimeInForceCheck chứng minh CHECK `time_in_force` trên
// PostgreSQL thật đã nhận 'GTD'.
//
// CÁCH CHỨNG MINH ĐỎ→XANH (bắt buộc, xem SUMMARY 07-15): test này được viết
// TRƯỚC khi migration chạy và FAIL với SQLSTATE 23514. Sau khi chạy
// `07_15_broker_orders_gtd.up.sql` thì xanh trên CHÍNH test này, không đổi mã.
func TestPgOrder_GTDPassesTimeInForceCheck(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	sub := ord0715Prefix + tag
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM broker_orders WHERE sub_account_no LIKE '`+ord0715Prefix+"%'")
	})

	// Ghi thẳng bằng SQL, KHÔNG qua repo: nếu qua repo thì hàm insert đang kiểm
	// được chính là thứ ta muốn kiểm — viết thẳng mới chỉ ra giới hạn của schema.
	expire := time.Now().Add(72 * time.Hour)
	_, err := pool.Exec(ctx, `INSERT INTO broker_orders
		(order_id, sub_account_no, customer_id, side, order_type, contract_code,
		 quantity, price, stop_price, time_in_force, expire_date, status, maker_id)
		VALUES ($1,$2,$3,'BUY','LO','ZLEK26',2,$4,0,'GTD',$5,'PENDING','user-001')`,
		ord0715Prefix+"RAW"+tag, sub, "C1", dec24("1040.5000"), expire)
	if err != nil {
		t.Fatalf("PG tu choi time_in_force='GTD': %v\n"+
			"Neu dang loi 23514 thi migration 07_15 chua chay — day CHINH la loi ma 07-15 sua.",
			err)
	}

	// Và cột `expire_date` phải tồn tại, đọc lại đúng giá trị.
	var got *time.Time
	if err := pool.QueryRow(ctx,
		`SELECT expire_date FROM broker_orders WHERE order_id = $1`, ord0715Prefix+"RAW"+tag).
		Scan(&got); err != nil {
		t.Fatalf("doc lai expire_date: %v", err)
	}
	if got == nil {
		t.Fatal("expire_date NULL sau khi gia tri GTD")
	}
	if diff := got.UTC().Sub(expire.UTC()); diff > time.Second || diff < -time.Second {
		t.Errorf("expire_date doc lai = %v, da ghi %v", got.UTC(), expire.UTC())
	}
}

// CHECK vẫn phải chặn giá trị ngoài danh sách — nới cho GTD KHÔNG được biến
// thành bỏ CHECK.
func TestPgOrder_CheckStillRejectsUnknownTIF(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)

	_, err := pool.Exec(ctx, `INSERT INTO broker_orders
		(order_id, sub_account_no, customer_id, side, order_type, contract_code,
		 quantity, price, stop_price, time_in_force, status, maker_id)
		VALUES ($1,$2,$3,'BUY','LO','ZLEK26',2,$4,0,'GTX','PENDING','user-001')`,
		ord0715Prefix+"BAD"+tag, ord0715Prefix+tag, "C1", dec24("1040.5000"))
	if err == nil {
		t.Fatal("CHECK van nhan 'GTX' — CHECK da bi noi qua mau!")
	}
	t.Logf("PG chan gia tri la nhu ky vong: %v", err)
}

// Đường ghi qua repo phải mang được `expire_date` xuống PostgreSQL. Nếu INSERT
// bỏ sót cột này thì lệnh GTD sống vô hạn — đây là test bắt đúng lỗi đó.
func TestPgOrder_GTDExpireDateRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	sub := ord0715Prefix + tag
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM broker_orders WHERE sub_account_no LIKE '`+ord0715Prefix+"%'")
	})

	pg := NewPgOrderRepository(pool, inmemory.NewInMemoryOrderRepository())
	expire := time.Now().Add(48 * time.Hour).Truncate(time.Second)

	in := newOrder0715(sub, ord0715Prefix+"RT"+tag, entity.TIFGTD, &expire)
	if err := pg.CreateOrder(ctx, in); err != nil {
		t.Fatalf("CreateOrder GTD that bai: %v", err)
	}

	got, err := pg.GetOrder(ctx, in.OrderID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if got.TimeInForce != entity.TIFGTD {
		t.Errorf("time_in_force doc lai = %q, want GTD", got.TimeInForce)
	}
	if got.ExpireDate == nil {
		t.Fatal("expire_date NULL sau round-trip — INSERT da bo sot cot")
	}
	if diff := got.ExpireDate.UTC().Sub(expire.UTC()); diff > time.Second || diff < -time.Second {
		t.Errorf("expire_date doc lai = %v, da ghi %v", got.ExpireDate.UTC(), expire.UTC())
	}
}

// Hồi quy: lệnh KHÔNG phải GTD thì expire_date phải là NULL, và phải đọc lại
// được (bẫy NULL — quét vào *time.Time trần sẽ vỡ ở đây).
func TestPgOrder_NonGTD_NullExpireDateRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	sub := ord0715Prefix + tag
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM broker_orders WHERE sub_account_no LIKE '`+ord0715Prefix+"%'")
	})

	pg := NewPgOrderRepository(pool, inmemory.NewInMemoryOrderRepository())

	in := newOrder0715(sub, ord0715Prefix+"DAY"+tag, entity.TIFDay, nil)
	if err := pg.CreateOrder(ctx, in); err != nil {
		t.Fatalf("CreateOrder DAY that bai: %v", err)
	}

	got, err := pg.GetOrder(ctx, in.OrderID)
	if err != nil {
		t.Fatalf("GetOrder lenh DAY that bai (nghi van NULL): %v", err)
	}
	if got.ExpireDate != nil {
		t.Errorf("lenh DAY phai co expire_date = nil, doc duoc %v", got.ExpireDate)
	}
	if got.TimeInForce != entity.TIFDay {
		t.Errorf("time_in_force = %q, want DAY", got.TimeInForce)
	}
}

// Trường hợp biên: lệnh có `expire_date` nhưng TIF không phải GTD vẫn phải ghi
// được và đọc lại được — không âm thầm làm mất dữ liệu.
func TestPgOrder_ExpireDateSetButNotGTD(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	tag := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)
	sub := ord0715Prefix + tag
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM broker_orders WHERE sub_account_no LIKE '`+ord0715Prefix+"%'")
	})

	pg := NewPgOrderRepository(pool, inmemory.NewInMemoryOrderRepository())
	expire := time.Now().Add(24 * time.Hour).Truncate(time.Second)

	in := newOrder0715(sub, ord0715Prefix+"ODD"+tag, entity.TIFDay, &expire)
	if err := pg.CreateOrder(ctx, in); err != nil {
		t.Fatalf("CreateOrder that bai: %v", err)
	}
	got, err := pg.GetOrder(ctx, in.OrderID)
	if err != nil {
		t.Fatalf("GetOrder: %v", err)
	}
	if got.ExpireDate == nil {
		t.Error("expire_date bi mat khi TIF khong phai GTD")
	}
}

// Cảm biến schema: nếu `expire_date` bi ai đó xoá, test phải đỏ với thông báo rõ,
// không phải lỗi SQL mơ hồ.
func TestPgOrder_ExpireDateColumnExists(t *testing.T) {
	pool := requirePostgres(t)
	var n int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM information_schema.columns
		 WHERE table_name='broker_orders' AND column_name='expire_date'`).Scan(&n); err != nil {
		t.Fatalf("truy van information_schema that bai: %v", err)
	}
	if n != 1 {
		t.Fatalf("cot broker_orders.expire_date khong ton tai (count=%d) — migration 07_15 chua chay?", n)
	}
}

// GTD vẫn phải qua Validate của domain trước khi ghi — nhắc lại rằng luật nghiệp
// vụ nằm ở tầng domain, không phải ở CHECK constraint.
func TestPgOrder_GTDWithoutExpireDate_FailsValidationBeforeWrite(t *testing.T) {
	o := newOrder0715("045C000123-1", "", entity.TIFGTD, nil)
	if err := o.Validate(decimal.Zero, decimal.Zero); err == nil {
		t.Fatal("GTD khong co expire_date van Validate xanh — sai")
	}
}
