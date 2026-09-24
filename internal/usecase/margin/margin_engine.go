package margin

import (
	"context"
	"fmt"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// MarginEngineService chịu trách nhiệm định giá tài sản đa tiền tệ (USD/VND) và kiểm soát tỷ lệ ký quỹ thời gian thực
type MarginEngineService struct {
	subAccountRepo   port.SubAccountRepository
	positionRepo     port.PositionRepository
	marketDataPort   port.MarketDataPort
	exchangeRatePort port.ExchangeRatePort
}

// NewMarginEngineService khởi tạo MarginEngine
func NewMarginEngineService(
	subAccountRepo port.SubAccountRepository,
	positionRepo port.PositionRepository,
	marketDataPort port.MarketDataPort,
	exchangeRatePort port.ExchangeRatePort,
) *MarginEngineService {
	return &MarginEngineService{
		subAccountRepo:   subAccountRepo,
		positionRepo:     positionRepo,
		marketDataPort:   marketDataPort,
		exchangeRatePort: exchangeRatePort,
	}
}

// CalculateAccountEquity tính toán toàn bộ giá trị tài sản ròng, PnL tạm tính và số dư ký quỹ quy đổi VND
func (m *MarginEngineService) CalculateAccountEquity(ctx context.Context, subAccountNo string) (*entity.AccountEquity, error) {
	subAccount, err := m.subAccountRepo.FindBySubAccountNo(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("find sub account %s: %w", subAccountNo, err)
	}

	positions, err := m.positionRepo.ListOpenPositions(ctx, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("list open positions for %s: %w", subAccountNo, err)
	}

	usdRate, err := m.exchangeRatePort.GetRate(ctx, "USD", "VND")
	if err != nil {
		return nil, fmt.Errorf("get exchange rate USD/VND: %w", err)
	}
	if !usdRate.IsPositive() {
		return nil, fmt.Errorf("invalid exchange rate: %s", usdRate)
	}

	totalUnrealizedUSD := decimal.Zero
	totalIMUSD := decimal.Zero
	totalMMUSD := decimal.Zero

	for _, pos := range positions {
		marketPrice, err := m.marketDataPort.GetLatestPrice(ctx, pos.ContractCode)
		if err != nil {
			return nil, fmt.Errorf("get latest price for %s: %w", pos.ContractCode, err)
		}

		pnlUSD := pos.CalculateUnrealizedPnL(marketPrice)
		totalUnrealizedUSD = totalUnrealizedUSD.Add(pnlUSD)
		totalIMUSD = totalIMUSD.Add(pos.TotalInitialMargin())
		totalMMUSD = totalMMUSD.Add(pos.TotalMaintenanceMargin())
	}

	totalUnrealizedVND := totalUnrealizedUSD.Mul(usdRate)
	totalIMVND := totalIMUSD.Mul(usdRate)
	totalMMVND := totalMMUSD.Mul(usdRate)

	// Total Equity (NAV) = CashTVKD + CashMXV + UnrealizedPnLVND
	totalEquityVND := subAccount.CashBalanceTVKD.Add(subAccount.CashBalanceMXV).Add(totalUnrealizedVND)
	usableMarginVND := totalEquityVND.Sub(totalIMVND)

	return &entity.AccountEquity{
		SubAccountNo:              subAccountNo,
		CashBalanceTVKD:           subAccount.CashBalanceTVKD,
		CashBalanceMXV:            subAccount.CashBalanceMXV,
		TotalUnrealizedPnLUSD:     totalUnrealizedUSD,
		ExchangeRateUSDVND:        usdRate,
		TotalUnrealizedPnLVND:     totalUnrealizedVND,
		TotalEquityVND:            totalEquityVND,
		TotalInitialMarginVND:     totalIMVND,
		TotalMaintenanceMarginVND: totalMMVND,
		UsableMarginVND:           usableMarginVND,
	}, nil
}

// EvaluateMarginRatio đánh giá tỷ lệ ký quỹ % và trạng thái cảnh báo sức khỏe tài khoản
func (m *MarginEngineService) EvaluateMarginRatio(ctx context.Context, subAccountNo string) (*entity.MarginEvaluationResult, error) {
	equity, err := m.CalculateAccountEquity(ctx, subAccountNo)
	if err != nil {
		return nil, err
	}

	hundred := decimal.NewFromInt(100)
	eighty := decimal.NewFromInt(80)

	// Nếu không có vị thế mở (Ký quỹ duy trì = 0)
	if equity.TotalMaintenanceMarginVND.IsZero() {
		return &entity.MarginEvaluationResult{
			SubAccountNo:    subAccountNo,
			Equity:          *equity,
			MarginRatio:     decimal.NewFromInt(999), // An toàn tuyệt đối
			Status:          entity.MarginStatusSafe,
			CanOpenPosition: true,
			CanWithdraw:     equity.CashBalanceMXV.IsPositive(),
		}, nil
	}

	// Margin Ratio % = (Total Equity / Total Maintenance Margin) * 100
	marginRatio := equity.TotalEquityVND.DivRound(equity.TotalMaintenanceMarginVND, 4).Mul(hundred)
	status := entity.DetermineMarginStatus(marginRatio, true)

	canOpen := marginRatio.GreaterThanOrEqual(eighty) && equity.UsableMarginVND.IsPositive()
	canWithdraw := marginRatio.GreaterThanOrEqual(hundred) && equity.CashBalanceMXV.IsPositive()

	return &entity.MarginEvaluationResult{
		SubAccountNo:    subAccountNo,
		Equity:          *equity,
		MarginRatio:     marginRatio,
		Status:          status,
		CanOpenPosition: canOpen,
		CanWithdraw:     canWithdraw,
	}, nil
}

// ValidateWithdrawalAllowed kiểm tra tính khả dụng an toàn khi rút tiền từ ký quỹ MXV
// Quy tắc TC_CASH_003: Nếu số tiền rút làm Margin Ratio rớt xuống dưới 100%, từ chối ngay lập tức
func (m *MarginEngineService) ValidateWithdrawalAllowed(ctx context.Context, subAccountNo string, withdrawAmount decimal.Decimal) (bool, error) {
	if !withdrawAmount.IsPositive() {
		return false, entity.ErrInvalidAmount
	}

	equity, err := m.CalculateAccountEquity(ctx, subAccountNo)
	if err != nil {
		return false, err
	}

	// Số tiền rút không được vượt quá số dư tiền mặt ký quỹ MXV hiện hữu
	if equity.CashBalanceMXV.LessThan(withdrawAmount) {
		return false, fmt.Errorf("%w: cash_mxv=%s, withdraw=%s", entity.ErrInsufficientBalance, equity.CashBalanceMXV, withdrawAmount)
	}

	// Nếu không có vị thế mở, cho phép rút trong hạn mức CashBalanceMXV
	if equity.TotalMaintenanceMarginVND.IsZero() {
		return true, nil
	}

	// Giả lập giá trị tài sản ròng sau khi rút
	remainingEquityVND := equity.TotalEquityVND.Sub(withdrawAmount)

	// Nếu sau khi rút, Total Equity < Total Maintenance Margin Required -> Margin Ratio < 100%
	if remainingEquityVND.LessThan(equity.TotalMaintenanceMarginVND) {
		return false, entity.ErrWithdrawalViolatesMargin
	}

	return true, nil
}
