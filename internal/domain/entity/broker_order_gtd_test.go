package entity

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newGTDCandidate dựng lệnh LO hợp lệ về giá, chỉ khác ở TimeInForce/ExpireDate —
// để test chỉ đo đúng luật GTD, không vướng luật giá.
func newGTDCandidate(tif TimeInForce, expire *time.Time) *BrokerOrder {
	return &BrokerOrder{
		SubAccountNo: "045C000123-1",
		Side:         SideBuy,
		OrderType:    OrderTypeLO,
		ContractCode: "ZLEK25",
		Quantity:     2,
		Price:        decimal.RequireFromString("1040.5000"),
		TimeInForce:  tif,
		ExpireDate:   expire,
	}
}

// AC-2: GTD bắt buộc có ngày hết hạn, và ngày đó phải nằm ở tương lai.
func TestBrokerOrder_GTD_RequireExpireDate(t *testing.T) {
	t.Run("GTD khong co ngay het han => loi", func(t *testing.T) {
		err := newGTDCandidate(TIFGTD, nil).Validate(decimal.Zero, decimal.Zero)
		require.ErrorIs(t, err, ErrOrderExpireDateRequired)
	})

	t.Run("GTD co ngay het han da qua => loi", func(t *testing.T) {
		past := time.Now().Add(-24 * time.Hour)
		err := newGTDCandidate(TIFGTD, &past).Validate(decimal.Zero, decimal.Zero)
		require.ErrorIs(t, err, ErrOrderExpireDateInPast)
	})

	t.Run("GTD co ngay het han tuong lai => hop le", func(t *testing.T) {
		future := time.Now().Add(48 * time.Hour)
		require.NoError(t, newGTDCandidate(TIFGTD, &future).Validate(decimal.Zero, decimal.Zero))
	})

	t.Run("GTD ngay het han bang dung bay gio => loi", func(t *testing.T) {
		// Biên: `After` là so sánh nghiêm ngặt nên "bằng hiện tại" phải rơi vào nhánh
		// quá khứ. Chốt lại để không ai đổi thành `!Before` rồi hở 1 giây.
		now := time.Now()
		err := newGTDCandidate(TIFGTD, &now).Validate(decimal.Zero, decimal.Zero)
		require.ErrorIs(t, err, ErrOrderExpireDateInPast)
	})
}

// AC-2 tiếp: KHÔNG phá lệnh cũ — TIF khác GTD thì không đòi ExpireDate.
func TestBrokerOrder_NonGTD_DoesNotRequireExpireDate(t *testing.T) {
	for _, tif := range []TimeInForce{TIFDay, TIFGTC, TIFIOC, TIFFOK, ""} {
		t.Run("TIF="+string(tif), func(t *testing.T) {
			// Không truyền ExpireDate ở đâu cả — lệnh cũ vẫn phải hợp lệ.
			require.NoError(t, newGTDCandidate(tif, nil).Validate(decimal.Zero, decimal.Zero))
		})
	}
}

// Lệnh GTD vẫn phải qua các luật cũ: STP/STL không được đòi ExpireDate, và luật
// giá của STP/STL vẫn còn hiệu lực (07-15 chỉ thêm luật, không nới luật).
func TestBrokerOrder_GTD_DoesNotWeakenExistingRules(t *testing.T) {
	future := time.Now().Add(time.Hour)

	// STP vẫn đòi stop_price.
	stp := newGTDCandidate(TIFGTD, &future)
	stp.OrderType = OrderTypeSTP
	stp.StopPrice = decimal.Zero
	require.Error(t, stp.Validate(decimal.Zero, decimal.Zero))

	// STL vẫn đòi cả price và stop_price.
	stl := newGTDCandidate(TIFGTD, &future)
	stl.OrderType = OrderTypeSTL
	stl.StopPrice = decimal.Zero
	require.Error(t, stl.Validate(decimal.Zero, decimal.Zero))

	// STP đủ stop_price thì hợp lệ.
	stpOK := newGTDCandidate(TIFGTD, &future)
	stpOK.OrderType = OrderTypeSTP
	stpOK.StopPrice = decimal.RequireFromString("1030.0000")
	assert.NoError(t, stpOK.Validate(decimal.Zero, decimal.Zero))
}

// `Order` aggregate phải mang được TIF + ExpireDate — đây là chỗ quickfix_gateway
// đọc thay cho giá trị hardcode "0" (07-15 root cause F2).
func TestOrder_CarriesTimeInForceAndExpireDate(t *testing.T) {
	future := time.Now().Add(72 * time.Hour)
	o, err := NewOrder(1, "cl-1", "sub-1", "ZLEK25", SideBuy, OrderTypeLO,
		decimal.RequireFromString("1040.5000"), 2)
	require.NoError(t, err)

	o.TimeInForce = TIFGTD
	o.ExpireDate = &future
	assert.Equal(t, TIFGTD, o.TimeInForce)
	assert.Equal(t, future, *o.ExpireDate)
}
