package order_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/order"
)

// MockRiskValidator giả lập kiểm tra rủi ro
type MockRiskValidator struct {
	shouldFail bool
	failErr    error
}

func (m *MockRiskValidator) ValidatePreTradeRisk(
	ctx context.Context,
	ord *entity.Order,
	sub *entity.SubAccount,
	ctr *entity.Contract,
) error {
	if m.shouldFail {
		if m.failErr != nil {
			return m.failErr
		}
		return errors.New("usable margin insufficient: required=50000000, available=10000000")
	}
	return nil
}

// MockFIXGateway giả lập cổng QuickFIX/Go
type MockFIXGateway struct {
	sentOrders []*entity.Order
	shouldFail bool
}

func (m *MockFIXGateway) SendNewOrderSingle(ctx context.Context, ord *entity.Order) (string, error) {
	if m.shouldFail {
		return "", errors.New("network drop on FIX socket")
	}
	m.sentOrders = append(m.sentOrders, ord)
	return "MXV-EXEC-123456", nil
}

func (m *MockFIXGateway) SendOrderCancelRequest(ctx context.Context, ord *entity.Order) error {
	return nil
}

// MockEventPublisher giả lập Kafka Event Publisher
type MockEventPublisher struct {
	placedEvents   []*entity.Order
	rejectedEvents []*entity.Order
}

func (m *MockEventPublisher) PublishExecutionReport(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (m *MockEventPublisher) PublishOrderPlaced(ctx context.Context, ord *entity.Order) error {
	m.placedEvents = append(m.placedEvents, ord)
	return nil
}

func (m *MockEventPublisher) PublishOrderExecution(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (m *MockEventPublisher) PublishOrderCanceled(ctx context.Context, ord *entity.Order) error {
	return nil
}

func (m *MockEventPublisher) PublishOrderRejected(ctx context.Context, ord *entity.Order, reason string) error {
	m.rejectedEvents = append(m.rejectedEvents, ord)
	return nil
}

func setupTestEnvironment(t *testing.T) (
	*inmemory.InMemorySubAccountRepository,
	*inmemory.InMemoryContractRepository,
	*inmemory.InMemoryOrderRepository,
) {
	subAccountRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()

	// Seed active sub-account with initial margin
	activeSub := &entity.SubAccount{
		SubAccountNo:        "045C000123-1",
		AccountNumber:       "045C000123",
		SubAccountType:      entity.SubAccountStandard,
		AccountTypeID:       "NORMAL",
		CashBalanceTVKD:     decimal.RequireFromString("500000000.0000"),
		CashBalanceMXV:      decimal.RequireFromString("300000000.0000"),
		PendingDepositMXV:   decimal.Zero,
		PendingWithdrawMXV:  decimal.Zero,
		PendingWithdrawBank: decimal.Zero,
		VersionID:           1,
		Status:              "ACTIVE",
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	require.NoError(t, subAccountRepo.Save(context.Background(), activeSub))

	// Seed active commodity contract
	contract := &entity.Contract{
		ContractCode:    "ZLEK25",
		CommodityCode:   "ZLE",
		ContractName:    "Dầu đậu tương kỳ hạn Tháng 5/2026",
		ExpiryMonth:     5,
		ExpiryYear:      2026,
		LastTradingDate: time.Now().AddDate(0, 2, 0),
		RefPrice:        decimal.RequireFromString("62.5000"),
		CeilingPrice:    decimal.RequireFromString("65.0000"),
		FloorPrice:      decimal.RequireFromString("60.0000"),
		SettlementPrice: decimal.RequireFromString("62.5000"),
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
	}
	require.NoError(t, contractRepo.Save(context.Background(), contract))

	return subAccountRepo, contractRepo, orderRepo
}

func TestPlaceOrderUseCase_Success(t *testing.T) {
	subAccountRepo, contractRepo, orderRepo := setupTestEnvironment(t)
	riskValidator := &MockRiskValidator{shouldFail: false}
	fixGateway := &MockFIXGateway{}
	eventPublisher := &MockEventPublisher{}

	uc := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		riskValidator,
		fixGateway,
		eventPublisher,
	)

	input := order.PlaceOrderInput{
		OrderID:       888001,
		ClientOrderID: "CL-UUID-123456",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK25",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      2,
	}

	output, err := uc.Execute(context.Background(), input)
	require.NoError(t, err)
	require.NotNil(t, output)
	require.NotNil(t, output.Order)

	// Verify order state
	assert.Equal(t, int64(888001), output.Order.OrderID)
	assert.Equal(t, entity.OrderStatusSent, output.Order.Status)
	assert.Equal(t, "MXV-EXEC-123456", *output.Order.MXVOrderID)
	assert.Equal(t, int64(2), output.Order.Quantity)
	assert.True(t, output.Order.Price.Equal(decimal.RequireFromString("62.5000")))

	// Verify persisted order in repository
	saved, err := orderRepo.FindByID(context.Background(), 888001)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusSent, saved.Status)

	// Verify FIX Gateway was called
	assert.Len(t, fixGateway.sentOrders, 1)

	// Verify Kafka event published
	assert.Len(t, eventPublisher.placedEvents, 1)
}

func TestPlaceOrderUseCase_PreTradeRiskRejection(t *testing.T) {
	subAccountRepo, contractRepo, orderRepo := setupTestEnvironment(t)
	riskValidator := &MockRiskValidator{
		shouldFail: true,
		failErr:    errors.New("margin shortfall: required 90000000 > available 50000000"),
	}
	fixGateway := &MockFIXGateway{}
	eventPublisher := &MockEventPublisher{}

	uc := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		riskValidator,
		fixGateway,
		eventPublisher,
	)

	input := order.PlaceOrderInput{
		OrderID:       888002,
		ClientOrderID: "CL-UUID-RISK-FAIL",
		SubAccountNo:  "045C000123-1",
		ContractCode:  "ZLEK25",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      10,
	}

	output, err := uc.Execute(context.Background(), input)
	assert.Error(t, err)
	assert.Nil(t, output)
	assert.ErrorIs(t, err, entity.ErrPreTradeRiskFailed)

	// Verify order was rejected and saved as REJECTED
	saved, err := orderRepo.FindByID(context.Background(), 888002)
	require.NoError(t, err)
	assert.Equal(t, entity.OrderStatusRejected, saved.Status)
	assert.Contains(t, *saved.RejectReason, "margin shortfall")

	// Ensure no FIX dispatch happened
	assert.Empty(t, fixGateway.sentOrders)

	// Ensure rejection event was published
	assert.Len(t, eventPublisher.rejectedEvents, 1)
}

func TestPlaceOrderUseCase_LockedSubAccount(t *testing.T) {
	subAccountRepo, contractRepo, orderRepo := setupTestEnvironment(t)
	lockedSub := &entity.SubAccount{
		SubAccountNo:   "045C999999-1",
		Status:         "LOCKED",
		VersionID:      1,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	require.NoError(t, subAccountRepo.Save(context.Background(), lockedSub))

	uc := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		&MockRiskValidator{},
		&MockFIXGateway{},
		&MockEventPublisher{},
	)

	input := order.PlaceOrderInput{
		OrderID:       888003,
		ClientOrderID: "CL-LOCKED",
		SubAccountNo:  "045C999999-1",
		ContractCode:  "ZLEK25",
		Side:          entity.SideBuy,
		OrderType:     entity.OrderTypeLO,
		Price:         decimal.RequireFromString("62.5000"),
		Quantity:      1,
	}

	_, err := uc.Execute(context.Background(), input)
	assert.ErrorIs(t, err, entity.ErrAccountLocked)

	// SubAccount not found
	inputNotFound := input
	inputNotFound.SubAccountNo = "NON_EXISTENT_SUB"
	_, err = uc.Execute(context.Background(), inputNotFound)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "lookup sub-account")

	// Contract not found
	inputBadContract := input
	inputBadContract.SubAccountNo = "045C000123-1" // valid sub
	inputBadContract.ContractCode = "NON_EXISTENT_CONTRACT"
	_, err = uc.Execute(context.Background(), inputBadContract)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "lookup contract")

	// Invalid order quantity <= 0
	inputBadQty := input
	inputBadQty.SubAccountNo = "045C000123-1"
	inputBadQty.Quantity = 0
	_, err = uc.Execute(context.Background(), inputBadQty)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "create order entity")

	// Auto-generate OrderID when OrderID == 0
	inputAutoID := input
	inputAutoID.SubAccountNo = "045C000123-1"
	inputAutoID.OrderID = 0
	inputAutoID.ClientOrderID = "CL-AUTO-ID"
	outAuto, err := uc.Execute(context.Background(), inputAutoID)
	require.NoError(t, err)
	assert.NotZero(t, outAuto.Order.OrderID)

	// FIX gateway error
	failFixGateway := &MockFIXGateway{shouldFail: true}
	ucFailFIX := order.NewPlaceOrderUseCase(
		subAccountRepo,
		contractRepo,
		orderRepo,
		&MockRiskValidator{},
		failFixGateway,
		&MockEventPublisher{},
	)
	inputFIXFail := input
	inputFIXFail.SubAccountNo = "045C000123-1"
	inputFIXFail.ClientOrderID = "CL-FIX-FAIL"
	_, err = ucFailFIX.Execute(context.Background(), inputFIXFail)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "fix gateway send order")
}
