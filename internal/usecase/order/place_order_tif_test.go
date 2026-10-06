package order_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
	orderuc "fcom-trading-platform/internal/usecase/order"
)

// TestSetTimeInForce_HopDong — bảng hợp đồng của setter. Ghi rõ TIF rỗng = DAY và
// TIF lạ bị từ chối tường minh (KHÔNG rơi về Day âm thầm — đó là cách một lệnh FOK
// đi ra sàn thành Day mà không ai thấy).
func TestSetTimeInForce_HopDong(t *testing.T) {
	future := time.Now().Add(48 * time.Hour)
	past := time.Now().Add(-time.Hour)

	cases := []struct {
		name    string
		tif     entity.TimeInForce
		expire  *time.Time
		wantErr error
	}{
		{"rỗng ⇒ DAY", "", nil, nil},
		{"DAY bình thường", entity.TIFDay, nil, nil},
		{"GTC", entity.TIFGTC, nil, nil},
		{"IOC", entity.TIFIOC, nil, nil},
		{"FOK", entity.TIFFOK, nil, nil},
		{"GTD + ngày tương lai", entity.TIFGTD, &future, nil},
		{"GTD thiếu ngày", entity.TIFGTD, nil, entity.ErrOrderExpireDateRequired},
		{"GTD ngày đã qua", entity.TIFGTD, &past, entity.ErrOrderExpireDateInPast},
		{"DAY kèm ngày ⇒ thừa, lỗi", entity.TIFDay, &future, entity.ErrOrderExpireDateRequired},
		{"TIF lạ", entity.TimeInForce("XYZ"), nil, entity.ErrInvalidOrderStateTransition},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o, err := entity.NewOrder(1, "CLI-"+tc.name, "045C100001-1", "ZLEK25",
				entity.SideBuy, entity.OrderTypeLO, decimal.RequireFromString("1040.5"), 3)
			if err != nil {
				t.Fatalf("NewOrder: %v", err)
			}
			err = o.SetTimeInForce(tc.tif, tc.expire)
			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("cần lỗi %v, nhận nil (TIF=%q)", tc.wantErr, tc.tif)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("err = %v, cần %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("không cần lỗi, nhận %v", err)
			}
			want := tc.tif
			if want == "" {
				want = entity.TIFDay
			}
			if o.TimeInForce != want {
				t.Errorf("TimeInForce = %q, cần %q", o.TimeInForce, want)
			}
		})
	}
}

// TestPlaceOrderInput_DenTruongFIX — AC-3: đi từ `PlaceOrderInput` xuyên qua use
// case tới **chuỗi FIX 35=D thật**.
//
// Vì sao phải có test này thay vì chỉ test setter: 07-15 đã dở ở chính chỗ này —
// field có trong entity, gateway đọc được, nhưng **không tầng nào truyền giá trị
// xuống** nên `ord.TimeInForce` luôn rỗng và mọi lệnh vẫn ra Day. Test riêng lẻ
// cho từng tầng đều xanh trong khi hệ thống vẫn sai.
func TestPlaceOrderInput_DenTruongFIX(t *testing.T) {
	future := time.Now().Add(72 * time.Hour)

	cases := []struct {
		name     string
		tif      entity.TimeInForce
		expire   *time.Time
		wantTags []string
	}{
		{"không khai TIF ⇒ DAY", "", nil, []string{"59=0"}},
		{"IOC", entity.TIFIOC, nil, []string{"59=3"}},
		{"FOK", entity.TIFFOK, nil, []string{"59=4"}},
		{"GTC", entity.TIFGTC, nil, []string{"59=1"}},
		{"GTD có ngày", entity.TIFGTD, &future, []string{"59=2", "126="}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			uc, gw := newTIFUseCase(t)
			_, err := uc.Execute(context.Background(), orderuc.PlaceOrderInput{
				OrderID: 100, ClientOrderID: "CLI-" + tc.name, SubAccountNo: "045C100001-1",
				ContractCode: "ZLEK25", Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
				Price: decimal.RequireFromString("1040.5"), Quantity: 3,
				TimeInForce: tc.tif, ExpireDate: tc.expire,
			})
			if err != nil {
				t.Fatalf("Execute: %v", err)
			}
			raw := gw.GetSentRawMessage("CLI-" + tc.name)
			if raw == "" {
				t.Fatal("không có bản ghi FIX đã gửi")
			}
			for _, tag := range tc.wantTags {
				if !strings.Contains(raw, tag) {
					t.Errorf("chuỗi FIX thiếu %q\n  raw = %s", tag, raw)
				}
			}
			// Ngược lại: lệnh KHÔNG phải GTD thì không được mang tag 126.
			if tc.tif != entity.TIFGTD && strings.Contains(raw, "126=") {
				t.Errorf("TIF=%s mà vẫn gửi tag 126 (ExpireTime) — sàn có thể từ chối cả thông điệp", tc.tif)
			}
		})
	}
}

// TestPlaceOrderInput_GTDLoiChanSom — GTD thiếu ngày phải bị chặn TRƯỚC bước risk
// và trước khi lưu repo, để không sinh rác.
func TestPlaceOrderInput_GTDLoiChanSom(t *testing.T) {
	uc, gw := newTIFUseCase(t)
	_, err := uc.Execute(context.Background(), orderuc.PlaceOrderInput{
		OrderID: 200, ClientOrderID: "CLI-GTD-BAD", SubAccountNo: "045C100001-1",
		ContractCode: "ZLEK25", Side: entity.SideBuy, OrderType: entity.OrderTypeLO,
		Price: decimal.RequireFromString("1040.5"), Quantity: 3,
		TimeInForce: entity.TIFGTD,
	})
	if err == nil {
		t.Fatal("GTD thiếu expire_date phải bị từ chối")
	}
	if raw := gw.GetSentRawMessage("CLI-GTD-BAD"); raw != "" {
		t.Errorf("đã gửi gói tin FIX dù lệnh sai: %s", raw)
	}
}

func newTIFUseCase(t *testing.T) (*orderuc.PlaceOrderUseCase, *fix.QuickFIXGatewayAdapter) {
	t.Helper()
	sub := &entity.SubAccount{SubAccountNo: "045C100001-1", Status: "ACTIVE"}
	contract := &entity.Contract{ContractCode: "ZLEK25", CeilingPrice: decimal.RequireFromString("1450"), FloorPrice: decimal.RequireFromString("650"), RefPrice: decimal.RequireFromString("1040.5")}

	subRepo := inmemory.NewInMemorySubAccountRepository()
	if err := subRepo.Save(context.Background(), sub); err != nil {
		t.Fatalf("Save sub: %v", err)
	}
	contractRepo := inmemory.NewInMemoryContractRepository()
	if err := contractRepo.Save(context.Background(), contract); err != nil {
		t.Fatalf("Save contract: %v", err)
	}

	gw := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW")
	return orderuc.NewPlaceOrderUseCase(subRepo, contractRepo, inmemory.NewInMemoryOrderRepository(),
		&MockRiskValidator{}, gw, &MockEventPublisher{}), gw
}
