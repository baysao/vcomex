package port

import (
	"context"
	"errors"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
)

// Lỗi repo trading-bot (16-20 AC-3).
var ErrTradingBotNotFound = errors.New("trading bot: not found")

var ErrTradingBotExists = errors.New("trading bot: already exists")

var ErrTradingBotVersionConflict = errors.New("trading bot: version conflict")

var ErrTradingBotFillExists = errors.New("trading bot fill: duplicate code")

// TradingBotFill là một fill paper (simulated=true khi do simulator sinh).
type TradingBotFill struct {
	ID         int64
	InstanceID string
	Code       string
	Side       string
	Price      decimal.Decimal
	Qty        decimal.Decimal
	Fee        decimal.Decimal
	Simulated  bool
	FilledAt   *time.Time
}

// TradingBotRepository là driven port cho instances + fills (16-20 AC-3).
type TradingBotRepository interface {
	// Save tạo instance mới (trùng id ⇒ ErrTradingBotExists, không ghi đè).
	Save(ctx context.Context, b *entity.TradingBot) error
	// FindByID trả instance theo id; không có ⇒ ErrTradingBotNotFound.
	FindByID(ctx context.Context, id string) (*entity.TradingBot, error)
	// ListByOwner trả instances của chủ, mới nhất trước.
	ListByOwner(ctx context.Context, ownerSubNo string) ([]*entity.TradingBot, error)
	// UpdateStatus đổi trạng thái có version-guard (sai version ⇒ ErrTradingBotVersionConflict).
	UpdateStatus(ctx context.Context, id string, version int64, status entity.BotStatus) error
	// AppendFill ghi fill (trùng code ⇒ ErrTradingBotFillExists, không ghi đè).
	AppendFill(ctx context.Context, f *TradingBotFill) error
	// ListFills trả fills của instance theo thứ tự ghi.
	ListFills(ctx context.Context, instanceID string) ([]*TradingBotFill, error)
}
