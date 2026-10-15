package entity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

// BotType là 5 loại trading-bot đợt 1 (16-20 AC-2). Khớp CHECK ở migration.
type BotType string

const (
	BotTypeFuturesGrid BotType = "futures-grid"
	BotTypeSnowball    BotType = "snowball"
	BotTypeDCAFutures  BotType = "dca-futures"
	BotTypeArbitrage   BotType = "arbitrage"
	BotTypeTwapFutures BotType = "twap-futures"
)

// BotStatus là vòng đời paper (16-21 service chuyển trạng thái).
type BotStatus string

const (
	BotStatusDraft   BotStatus = "DRAFT"
	BotStatusRunning BotStatus = "RUNNING"
	BotStatusPaused  BotStatus = "PAUSED"
	BotStatusStopped BotStatus = "STOPPED"
)

var ErrTradingBotInvalid = errors.New("trading bot invalid")

// Money là decimal bắt buộc JSON string (14-06 EC-6: số JSON thô → lỗi, không đoán).
type Money struct {
	decimal.Decimal
}

// ParseMoney nhận chuỗi thập phân ("12,40" VI hoặc "12.40"), rỗng/không parse ⇒ lỗi.
func ParseMoney(s string) (Money, error) {
	t := strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if t == "" {
		return Money{}, fmt.Errorf("%w: tiền rỗng", ErrTradingBotInvalid)
	}
	d, err := decimal.NewFromString(t)
	if err != nil {
		return Money{}, fmt.Errorf("%w: tiền '%s' không parse được", ErrTradingBotInvalid, s)
	}
	return Money{Decimal: d}, nil
}

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.Decimal.StringFixed(4))
}

func (m *Money) UnmarshalJSON(raw []byte) error {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || raw[0] != '"' {
		return fmt.Errorf("%w: tiền phải là decimal string (nhận %s)", ErrTradingBotInvalid, string(raw))
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return err
	}
	d, err := decimal.NewFromString(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("%w: tiền '%s' không parse được", ErrTradingBotInvalid, s)
	}
	m.Decimal = d
	return nil
}

// GridParams ứng form Thủ Công futures-grid (16-19): khung giá + lưới + đầu tư.
type GridParams struct {
	Lower      Money `json:"lower"`
	Upper      Money `json:"upper"`
	N          int   `json:"n"`
	Arithmetic bool  `json:"arithmetic"`
	Capital    Money `json:"capital"`
	TrailingUp bool  `json:"trailingUp"`
	// TakeProfit/SL là %; 0 = tắt.
	TakeProfitPct Money `json:"takeProfitPct"`
	StopLossPct   Money `json:"stopLossPct"`
	SellAllAtStop bool  `json:"sellAllAtStop"`
}

func (p GridParams) Validate() error {
	if p.N < 2 || p.N > 500 {
		return fmt.Errorf("%w: grid N phải trong 2-500 (nhận %d)", ErrTradingBotInvalid, p.N)
	}
	if p.Lower.LessThanOrEqual(decimal.Zero) || p.Upper.LessThanOrEqual(p.Lower.Decimal) {
		return fmt.Errorf("%w: cần 0 < lower < upper", ErrTradingBotInvalid)
	}
	if p.Capital.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: capital phải > 0", ErrTradingBotInvalid)
	}
	if p.TakeProfitPct.IsNegative() || p.StopLossPct.IsNegative() {
		return fmt.Errorf("%w: TP/SL không âm", ErrTradingBotInvalid)
	}
	return nil
}

// SnowballParams ứng form snowball (16-19): side + tỷ lệ + đòn bẩy + min 108.12.
type SnowballParams struct {
	Side      string `json:"side"`
	RatioPct  Money  `json:"ratioPct"`
	LeverageX int    `json:"leverageX"`
	Amount    Money  `json:"amount"`
	AutoClose bool   `json:"autoClose"`
}

var snowballMin = decimal.NewFromFloat(108.12)

func (p SnowballParams) Validate() error {
	if p.Side != "BUY" && p.Side != "SELL" {
		return fmt.Errorf("%w: side phải BUY/SELL", ErrTradingBotInvalid)
	}
	if p.RatioPct.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: tỷ lệ phải > 0", ErrTradingBotInvalid)
	}
	switch p.LeverageX {
	case 1, 3, 5, 10:
	default:
		return fmt.Errorf("%w: leverageX phải thuộc {1,3,5,10} (nhận %d)", ErrTradingBotInvalid, p.LeverageX)
	}
	if p.Amount.LessThan(snowballMin) {
		return fmt.Errorf("%w: số tiền tối thiểu 108.12 USDT", ErrTradingBotInvalid)
	}
	return nil
}

// DcaParams ứng form thủ công DCA (16-19).
type DcaParams struct {
	Side        string `json:"side"`
	StepDownPct Money  `json:"stepDownPct"`
	ProfitPct   Money  `json:"profitPct"`
	LeverageX   int    `json:"leverageX"`
	BaseMargin  Money  `json:"baseMargin"`
	DcaMargin   Money  `json:"dcaMargin"`
	MaxOrders   int    `json:"maxOrders"`
	AutoMargin  bool   `json:"autoMargin"`
}

func (p DcaParams) Validate() error {
	if p.Side != "LONG" && p.Side != "SHORT" {
		return fmt.Errorf("%w: side phải LONG/SHORT", ErrTradingBotInvalid)
	}
	if p.StepDownPct.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: bước giảm giá phải > 0", ErrTradingBotInvalid)
	}
	if p.ProfitPct.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: chốt lời mỗi vòng phải > 0", ErrTradingBotInvalid)
	}
	switch p.LeverageX {
	case 1, 3, 5, 10, 20:
	default:
		return fmt.Errorf("%w: leverageX phải thuộc {1,3,5,10,20} (nhận %d)", ErrTradingBotInvalid, p.LeverageX)
	}
	if p.BaseMargin.LessThanOrEqual(decimal.Zero) || p.DcaMargin.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("%w: ký quỹ cơ sở/DCA phải > 0", ErrTradingBotInvalid)
	}
	if p.MaxOrders < 1 || p.MaxOrders > 100 {
		return fmt.Errorf("%w: số lệnh DCA phải trong 1-100 (nhận %d)", ErrTradingBotInvalid, p.MaxOrders)
	}
	return nil
}

// ArbitrageParams ứng form arbitrage (16-19): min 202.50 + spread âm.
type ArbitrageParams struct {
	Amount         Money `json:"amount"`
	UseEntrySpread bool  `json:"useEntrySpread"`
	EntrySpreadPct Money `json:"entrySpreadPct"`
}

var arbitrageMin = decimal.NewFromFloat(202.50)

func (p ArbitrageParams) Validate() error {
	if p.Amount.LessThan(arbitrageMin) {
		return fmt.Errorf("%w: đầu tư tối thiểu 202.50 USDT", ErrTradingBotInvalid)
	}
	if p.UseEntrySpread && !p.EntrySpreadPct.IsNegative() {
		return fmt.Errorf("%w: chênh lệch vào lệnh phải âm", ErrTradingBotInvalid)
	}
	return nil
}

// TwapParams ứng ticket TWAP (16-19): tổng thời gian > 0.
type TwapParams struct {
	Hours      int  `json:"hours"`
	Minutes    int  `json:"minutes"`
	ReduceOnly bool `json:"reduceOnly"`
}

func (p TwapParams) Validate() error {
	if p.Hours < 0 || p.Minutes < 0 || p.Minutes >= 60 || p.Hours+p.Minutes <= 0 {
		return fmt.Errorf("%w: tổng thời gian phải > 0 (phút < 60)", ErrTradingBotInvalid)
	}
	return nil
}

// ParseBotParams decode JSON params theo loại (strict: field lạ ⇒ lỗi).
func ParseBotParams(t BotType, raw json.RawMessage) (any, error) {
	var v interface {
		Validate() error
	}
	switch t {
	case BotTypeFuturesGrid:
		v = &GridParams{}
	case BotTypeSnowball:
		v = &SnowballParams{}
	case BotTypeDCAFutures:
		v = &DcaParams{}
	case BotTypeArbitrage:
		v = &ArbitrageParams{}
	case BotTypeTwapFutures:
		v = &TwapParams{}
	default:
		return nil, fmt.Errorf("%w: loại bot lạ '%s'", ErrTradingBotInvalid, t)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTradingBotInvalid, err)
	}
	if err := v.Validate(); err != nil {
		return nil, err
	}
	return v, nil
}

// TradingBot là instance bot paper (params nằm JSONB, decode qua ParseBotParams).
type TradingBot struct {
	ID         string
	OwnerSubNo string
	Type       BotType
	Symbol     string
	Direction  string
	LeverageX  int
	ParamsJSON json.RawMessage
	Capital    decimal.Decimal
	Status     BotStatus
	Paper      bool
	Version    int64
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NewTradingBot tạo instance DRAFT paper + validate params ngay (fail-fast).
func NewTradingBot(id, ownerSubNo string, t BotType, symbol, direction string, leverageX int, params json.RawMessage, capital decimal.Decimal) (*TradingBot, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(ownerSubNo) == "" {
		return nil, fmt.Errorf("%w: thiếu id/owner", ErrTradingBotInvalid)
	}
	if strings.TrimSpace(symbol) == "" {
		return nil, fmt.Errorf("%w: thiếu symbol", ErrTradingBotInvalid)
	}
	if leverageX <= 0 {
		return nil, fmt.Errorf("%w: leverageX phải > 0", ErrTradingBotInvalid)
	}
	if capital.IsNegative() {
		return nil, fmt.Errorf("%w: capital không âm (min từng loại nằm ở params)", ErrTradingBotInvalid)
	}
	if _, err := ParseBotParams(t, params); err != nil {
		return nil, err
	}
	now := time.Now().Truncate(time.Microsecond).UTC()
	return &TradingBot{
		ID: id, OwnerSubNo: ownerSubNo, Type: t, Symbol: symbol, Direction: direction,
		LeverageX: leverageX, ParamsJSON: params, Capital: capital,
		Status: BotStatusDraft, Paper: true, Version: 1,
		CreatedAt: now, UpdatedAt: now,
	}, nil
}
