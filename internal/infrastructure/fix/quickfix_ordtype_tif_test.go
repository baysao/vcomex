package fix_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/fix"
)

// ordType/timeInForce của 07-15. Tách file riêng vì đây là một bộ luật mapping
// độc lập (bảng tra cứu domain -> FIX), khác với test cấu trúc 35=D/35=F cũ.

// tagValue rút giá trị một tag từ chuỗi FIX (delimiter '|').
// Assert trên CHUỖI THẬT do gateway sinh ra — không assert trên bảng map, vì bảng
// map có thể đúng mà chuỗi ghép ra vẫn sai.
func tagValue(raw, tag string) string {
	for _, kv := range strings.Split(raw, "|") {
		if k, v, ok := strings.Cut(kv, "="); ok && k == tag {
			return v
		}
	}
	return ""
}

func gwOrder(tif entity.TimeInForce, ot entity.OrderType, expire *time.Time) *entity.Order {
	o, err := entity.NewOrder(1, "cl-1", "045C000123-1", "ZLEK26",
		entity.SideBuy, ot, decimal.RequireFromString("1040.5000"), 2)
	if err != nil {
		panic(err)
	}
	o.TimeInForce = tif
	o.ExpireDate = expire
	return o
}

// AC-3: ordType đúng chuẩn FIX 4.4 — đặc biệt STP=3, STL=4 (không phải 4/5 như
// 07-BACKEND-DISCUSS.md ghi sai).
func TestGateway_OrdType_FIX44Mapping(t *testing.T) {
	cases := []struct {
		name    string
		ot      entity.OrderType
		wantTag string
		stopPx  string
	}{
		{"MKT -> 1", entity.OrderTypeMKT, "1", ""},
		{"LO -> 2", entity.OrderTypeLO, "2", ""},
		{"STP -> 3", entity.OrderTypeSTP, "3", "1030.0000"},
		{"STL -> 4", entity.OrderTypeSTL, "4", "1030.0000"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := gwOrder(entity.TIFDay, c.ot, nil)
			if c.stopPx != "" {
				sv := decimal.RequireFromString(c.stopPx)
				o.StopPrice = &sv
			}
			raw, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
				SendNewOrderSingle(context.Background(), o)
			require.NoError(t, err)
			assert.Equal(t, c.wantTag, tagValue(raw, "40"), "FIX tag 40 (OrdType) sai")
		})
	}
}

// AC-3: TimeInForce trước đây hardcode "0" ⇒ IOC/FOK/GTC đều đi ra sàn nhãn Day.
func TestGateway_TimeInForce_FIX44Mapping(t *testing.T) {
	cases := []struct {
		name string
		tif  entity.TimeInForce
		want string
	}{
		{"DAY -> 0", entity.TIFDay, "0"},
		{"GTC -> 1", entity.TIFGTC, "1"},
		{"GTD -> 2", entity.TIFGTD, "2"},
		{"IOC -> 3", entity.TIFIOC, "3"},
		{"FOK -> 4", entity.TIFFOK, "4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var expire *time.Time
			if c.tif == entity.TIFGTD {
				f := time.Now().Add(48 * time.Hour)
				expire = &f
			}
			raw, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
				SendNewOrderSingle(context.Background(), gwOrder(c.tif, entity.OrderTypeLO, expire))
			require.NoError(t, err)
			assert.Equal(t, c.want, tagValue(raw, "59"), "FIX tag 59 (TimeInForce) sai")
		})
	}
}

// TIF rỗng = Day (FIX 4.4 §59: "Absence of this field is interpreted as DAY").
// Giữ hành vi cũ để không phá call site chưa khai báo TIF.
func TestGateway_EmptyTimeInForce_DefaultsToDay(t *testing.T) {
	o := gwOrder("", entity.OrderTypeLO, nil)
	raw, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
		SendNewOrderSingle(context.Background(), o)
	require.NoError(t, err)
	assert.Equal(t, "0", tagValue(raw, "59"))
}

// AC-3: ngày hết hạn đi ở tag 126 (ExpireTime), KHÔNG phải tag 59 — 59 là
// TimeInForce và đã dùng ở trên. Định dạng UTCTimestamp `YYYYMMDD-HH:MM:SS`.
func TestGateway_GTD_EmitsExpireTimeTag126(t *testing.T) {
	expire := time.Date(2026, 12, 31, 15, 4, 5, 0, time.UTC)
	raw, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
		SendNewOrderSingle(context.Background(), gwOrder(entity.TIFGTD, entity.OrderTypeLO, &expire))
	require.NoError(t, err)

	assert.Equal(t, "2", tagValue(raw, "59"), "TimeInForce phải là 2 (GTD)")
	assert.Equal(t, "20261231-15:04:05", tagValue(raw, "126"), "ExpireTime tag 126 sai định dạng")

	// Chốt chắc chắn ngày được chuyển sang UTC, không phải múi giờ máy.
	nonUTC := time.Date(2026, 12, 31, 15, 4, 5, 0, time.FixedZone("ICT", 7*3600))
	raw2, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
		SendNewOrderSingle(context.Background(), gwOrder(entity.TIFGTD, entity.OrderTypeLO, &nonUTC))
	require.NoError(t, err)
	assert.Equal(t, "20261231-08:04:05", tagValue(raw2, "126"), "phải quy về UTC (+07:00 -> 08:04:05Z)")
}

// Tag 126 CHỈ đi kèm GTD. Gửi field ngoài mong đợi thì sàn có thể từ chối cả
// thông điệp.
func TestGateway_NonGTD_NoExpireTimeTag(t *testing.T) {
	for _, tif := range []entity.TimeInForce{entity.TIFDay, entity.TIFGTC, entity.TIFIOC, entity.TIFFOK} {
		t.Run("TIF="+string(tif), func(t *testing.T) {
			raw, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
				SendNewOrderSingle(context.Background(), gwOrder(tif, entity.OrderTypeLO, nil))
			require.NoError(t, err)
			assert.Empty(t, tagValue(raw, "126"), "lệnh không GTD không được mang tag 126")
			assert.NotContains(t, raw, "126=")
		})
	}
}

// GTD thiếu ngày ⇒ lỗi tường minh ở tầng FIX, không phải im lặng gửi lệnh vô
// hạn ra sàn.
func TestGateway_GTD_WithoutExpireDate_Errors(t *testing.T) {
	_, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
		SendNewOrderSingle(context.Background(), gwOrder(entity.TIFGTD, entity.OrderTypeLO, nil))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "126")
}

// OrdType lạ (OCO/TRAILING_STOP có trong entity nhưng chưa map FIX) phải báo lỗi
// thay vì rơi vào nhánh else gửi nhầm 40=2 — đó chính là lỗi gốc của 07-15.
func TestGateway_UnknownOrdTypeAndTIF_Errors(t *testing.T) {
	t.Run("ord type chua map", func(t *testing.T) {
		_, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
			SendNewOrderSingle(context.Background(), gwOrder(entity.TIFDay, entity.OrderTypeOCO, nil))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "40")
	})
	t.Run("tif chua map", func(t *testing.T) {
		o := gwOrder(entity.TIFDay, entity.OrderTypeLO, nil)
		o.TimeInForce = entity.TimeInForce("GTX")
		_, err := fix.NewQuickFIXGatewayAdapter("FCOM_TV045", "MXV_GW").
			SendNewOrderSingle(context.Background(), o)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "59")
	})
}

// AC-4: simulator phải nhận ordType 3/4 thay vì trả "unsupported OrdType".
func TestSimulator_AcceptsStopOrderTypes(t *testing.T) {
	for _, ordType := range []string{"1", "2", "3", "4"} {
		t.Run("40="+ordType, func(t *testing.T) {
			sim := fix.NewMXVTestnetSimulator()
			raw := "8=FIX.4.4|35=D|49=MXV_GW|56=FCOM_TV045|11=cl-1|55=ZLEK26|54=1|" +
				"38=2|40=" + ordType + "|44=1040.5000|59=0|1=045C000123-1|"
			reply, err := sim.HandleInboundFIX(raw)
			require.NoError(t, err, "ordType %s phải được simulator chấp nhận", ordType)
			assert.Contains(t, reply, "35=8")
		})
	}
}

// AC-4: loại lệnh đã bị hỗ trợ vẫn phải cho đúng trạng thái: MKT khớp ngay,
// còn LO/STP/STL nghỉm chờ khớp.
func TestSimulator_OrderTypeSemantics(t *testing.T) {
	send := func(ordType string) string {
		sim := fix.NewMXVTestnetSimulator()
		raw := "8=FIX.4.4|35=D|49=MXV_GW|56=FCOM_TV045|11=cl-1|55=ZLEK26|54=1|" +
			"38=2|40=" + ordType + "|44=1040.5000|59=0|1=045C000123-1|"
		reply, err := sim.HandleInboundFIX(raw)
		require.NoError(t, err)
		return reply
	}
	// MKT (40=1) khớp ngay => OrdStatus=2.
	assert.Contains(t, send("1"), "150=2")
	// LO/STP/STL nghỉm => OrdStatus=0, chưa khớp.
	for _, ordType := range []string{"2", "3", "4"} {
		assert.Contains(t, send(ordType), "150=0", "ordType %s phải nghỉm chờ khớp", ordType)
	}
}

// Lệnh có tag 126 (GTD) vẫn phải qua được simulator.
func TestSimulator_AcceptsGTDWithExpireTime(t *testing.T) {
	sim := fix.NewMXVTestnetSimulator()
	raw := "8=FIX.4.4|35=D|49=MXV_GW|56=FCOM_TV045|11=cl-1|55=ZLEK26|54=1|" +
		"38=2|40=2|44=1040.5000|59=2|126=20261231-15:04:05|1=045C000123-1|"
	reply, err := sim.HandleInboundFIX(raw)
	require.NoError(t, err)
	assert.Contains(t, reply, "35=8")
}
