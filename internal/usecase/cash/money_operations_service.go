package cash

import (
	"context"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

type MoneyOperationsService struct {
	cashRepo  port.CashRepository
	rbacGuard *security.RBACGuard
}

func NewMoneyOperationsService(cashRepo port.CashRepository, rbacGuard *security.RBACGuard) *MoneyOperationsService {
	return &MoneyOperationsService{
		cashRepo:  cashRepo,
		rbacGuard: rbacGuard,
	}
}

type DepositTVKDRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	Amount       decimal.Decimal `json:"amount"`
	MakerID      string          `json:"maker_id"`
	Description  string          `json:"description"`
}

type DepositMXVRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	Amount       decimal.Decimal `json:"amount"`
	MakerID      string          `json:"maker_id"`
	Description  string          `json:"description"`
}

type WithdrawMXVRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	Amount       decimal.Decimal `json:"amount"`
	MakerID      string          `json:"maker_id"`
	Description  string          `json:"description"`
}

type WithdrawNHRequest struct {
	SubAccountNo       string          `json:"sub_account_no"`
	Amount             decimal.Decimal `json:"amount"`
	FeeAmount          decimal.Decimal `json:"fee_amount"`
	FeeType            entity.FeeType  `json:"fee_type"`
	BeneficiaryAccount string          `json:"beneficiary_account"`
	BeneficiaryBank    string          `json:"beneficiary_bank"`
	BeneficiaryName    string          `json:"beneficiary_name"`
	MakerID            string          `json:"maker_id"`
	Description        string          `json:"description"`
}

type AdjustBalanceRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	TVKDBalance  decimal.Decimal `json:"tvkd_balance"`
	MXVBalance   decimal.Decimal `json:"mxv_balance"`
	MakerID      string          `json:"maker_id"`
	Description  string          `json:"description"`
}

type UpdatePositionCostRequest struct {
	SubAccountNo string          `json:"sub_account_no"`
	ContractCode string          `json:"contract_code"`
	LongQty      int32           `json:"long_qty"`
	ShortQty     int32           `json:"short_qty"`
	AvgLongCost  decimal.Decimal `json:"avg_long_cost"`
	AvgShortCost decimal.Decimal `json:"avg_short_cost"`
	MakerID      string          `json:"maker_id"`
	Description  string          `json:"description"`
}

// DT01: Nộp tiền tại TVKD
func (s *MoneyOperationsService) CreateDepositTVKD(ctx context.Context, req DepositTVKDRequest) (*entity.CashTransaction, error) {
	if !req.Amount.IsPositive() {
		return nil, entity.ErrInvalidAmount
	}

	bal, err := s.cashRepo.GetBalance(ctx, req.SubAccountNo)
	if err != nil {
		return nil, err
	}

	before := bal.TVKDBalance
	after := before.Add(req.Amount)

	tx := &entity.CashTransaction{
		SubAccountNo:  req.SubAccountNo,
		TransCode:     entity.TransCodeDT01,
		Status:        entity.TransStatusCompleted, // Direct deposit completed
		Amount:        req.Amount,
		BeforeBalance: before,
		AfterBalance:  after,
		MakerID:       req.MakerID,
		Description:   req.Description,
		CreatedAt:     time.Now(),
	}

	if err := s.cashRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	bal.TVKDBalance = after
	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return nil, err
	}

	return tx, nil
}

// DT02: Nộp tiền lên MXV (Lập YC)
func (s *MoneyOperationsService) CreateDepositMXV(ctx context.Context, req DepositMXVRequest) (*entity.CashTransaction, error) {
	if !req.Amount.IsPositive() {
		return nil, entity.ErrInvalidAmount
	}

	bal, err := s.cashRepo.GetBalance(ctx, req.SubAccountNo)
	if err != nil {
		return nil, err
	}

	if bal.UsableBalanceTVKD.LessThan(req.Amount) {
		return nil, entity.ErrInsufficientBalance
	}

	tx := &entity.CashTransaction{
		SubAccountNo:  req.SubAccountNo,
		TransCode:     entity.TransCodeDT02,
		Status:        entity.TransStatusPending,
		Amount:        req.Amount,
		BeforeBalance: bal.MXVBalance,
		AfterBalance:  bal.MXVBalance,
		MakerID:       req.MakerID,
		Description:   req.Description,
		CreatedAt:     time.Now(),
	}

	if err := s.cashRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	bal.PendingDepositMargin = bal.PendingDepositMargin.Add(req.Amount)
	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return nil, err
	}

	return tx, nil
}

// DT03: Từ chối Nộp tiền MXV
func (s *MoneyOperationsService) RejectDepositMXV(ctx context.Context, transID int64, checkerID string, reason string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	bal.PendingDepositMargin = bal.PendingDepositMargin.Sub(tx.Amount)
	if bal.PendingDepositMargin.IsNegative() {
		bal.PendingDepositMargin = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusRejected, checkerID, reason)
}

// DT04: Hoàn tất Nộp tiền MXV
func (s *MoneyOperationsService) CompleteDepositMXV(ctx context.Context, transID int64, checkerID string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	bal.TVKDBalance = bal.TVKDBalance.Sub(tx.Amount)
	bal.MXVBalance = bal.MXVBalance.Add(tx.Amount)
	bal.PendingDepositMargin = bal.PendingDepositMargin.Sub(tx.Amount)
	if bal.PendingDepositMargin.IsNegative() {
		bal.PendingDepositMargin = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusCompleted, checkerID, "")
}

// DT31: Rút tiền từ MXV (Lập YC)
func (s *MoneyOperationsService) CreateWithdrawalMXV(ctx context.Context, req WithdrawMXVRequest) (*entity.CashTransaction, error) {
	if !req.Amount.IsPositive() {
		return nil, entity.ErrInvalidAmount
	}

	bal, err := s.cashRepo.GetBalance(ctx, req.SubAccountNo)
	if err != nil {
		return nil, err
	}

	if bal.UsableBalanceMXV.LessThan(req.Amount) {
		return nil, entity.ErrInsufficientBalance
	}

	tx := &entity.CashTransaction{
		SubAccountNo:  req.SubAccountNo,
		TransCode:     entity.TransCodeDT31,
		Status:        entity.TransStatusPending,
		Amount:        req.Amount,
		BeforeBalance: bal.MXVBalance,
		AfterBalance:  bal.MXVBalance,
		MakerID:       req.MakerID,
		Description:   req.Description,
		CreatedAt:     time.Now(),
	}

	if err := s.cashRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	bal.PendingWithdrawalMXV = bal.PendingWithdrawalMXV.Add(req.Amount)
	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return nil, err
	}

	return tx, nil
}

// DT32: Từ chối Rút tiền MXV
func (s *MoneyOperationsService) RejectWithdrawalMXV(ctx context.Context, transID int64, checkerID string, reason string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	bal.PendingWithdrawalMXV = bal.PendingWithdrawalMXV.Sub(tx.Amount)
	if bal.PendingWithdrawalMXV.IsNegative() {
		bal.PendingWithdrawalMXV = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusRejected, checkerID, reason)
}

// DT33: Hoàn tất Rút tiền MXV
func (s *MoneyOperationsService) CompleteWithdrawalMXV(ctx context.Context, transID int64, checkerID string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	bal.MXVBalance = bal.MXVBalance.Sub(tx.Amount)
	bal.TVKDBalance = bal.TVKDBalance.Add(tx.Amount)
	bal.PendingWithdrawalMXV = bal.PendingWithdrawalMXV.Sub(tx.Amount)
	if bal.PendingWithdrawalMXV.IsNegative() {
		bal.PendingWithdrawalMXV = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusCompleted, checkerID, "")
}

// DT60: Rút tiền về TKNH (Lập YC)
func (s *MoneyOperationsService) CreateWithdrawalNH(ctx context.Context, req WithdrawNHRequest) (*entity.CashTransaction, error) {
	if !req.Amount.IsPositive() {
		return nil, entity.ErrInvalidAmount
	}

	bal, err := s.cashRepo.GetBalance(ctx, req.SubAccountNo)
	if err != nil {
		return nil, err
	}

	totalDeduction := req.Amount
	if req.FeeType == entity.FeeTypeOut {
		totalDeduction = totalDeduction.Add(req.FeeAmount)
	}

	if bal.UsableBalanceTVKD.LessThan(totalDeduction) {
		return nil, entity.ErrInsufficientBalance
	}

	tx := &entity.CashTransaction{
		SubAccountNo:       req.SubAccountNo,
		TransCode:          entity.TransCodeDT60,
		Status:             entity.TransStatusPending,
		Amount:             req.Amount,
		FeeAmount:          req.FeeAmount,
		FeeType:            req.FeeType,
		BeforeBalance:      bal.TVKDBalance,
		AfterBalance:       bal.TVKDBalance,
		BeneficiaryAccount: req.BeneficiaryAccount,
		BeneficiaryBank:    req.BeneficiaryBank,
		BeneficiaryName:    req.BeneficiaryName,
		MakerID:            req.MakerID,
		Description:        req.Description,
		CreatedAt:          time.Now(),
	}

	if err := s.cashRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	bal.PendingWithdrawalNH = bal.PendingWithdrawalNH.Add(totalDeduction)
	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return nil, err
	}

	return tx, nil
}

// DT61: Từ chối chuyển tiền NH
func (s *MoneyOperationsService) RejectTransferNH(ctx context.Context, transID int64, checkerID string, reason string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	totalDeduction := tx.Amount
	if tx.FeeType == entity.FeeTypeOut {
		totalDeduction = totalDeduction.Add(tx.FeeAmount)
	}

	bal.PendingWithdrawalNH = bal.PendingWithdrawalNH.Sub(totalDeduction)
	if bal.PendingWithdrawalNH.IsNegative() {
		bal.PendingWithdrawalNH = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusRejected, checkerID, reason)
}

// DT62: Hoàn tất chuyển tiền NH
func (s *MoneyOperationsService) CompleteTransferNH(ctx context.Context, transID int64, checkerID string) error {
	tx, err := s.cashRepo.GetTransaction(ctx, transID)
	if err != nil {
		return err
	}

	if err := s.rbacGuard.EnforceSoD(checkerID, tx.MakerID, "cash_transaction"); err != nil {
		return err
	}

	bal, err := s.cashRepo.GetBalance(ctx, tx.SubAccountNo)
	if err != nil {
		return err
	}

	totalDeduction := tx.Amount
	if tx.FeeType == entity.FeeTypeOut {
		totalDeduction = totalDeduction.Add(tx.FeeAmount)
	}

	bal.TVKDBalance = bal.TVKDBalance.Sub(totalDeduction)
	bal.PendingWithdrawalNH = bal.PendingWithdrawalNH.Sub(totalDeduction)
	if bal.PendingWithdrawalNH.IsNegative() {
		bal.PendingWithdrawalNH = decimal.Zero
	}

	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return err
	}

	return s.cashRepo.UpdateTransactionStatus(ctx, transID, entity.TransStatusCompleted, checkerID, "")
}

// DC04: Thay đổi số dư tài sản
func (s *MoneyOperationsService) AdjustBalance(ctx context.Context, req AdjustBalanceRequest) (*entity.CashTransaction, error) {
	bal, err := s.cashRepo.GetBalance(ctx, req.SubAccountNo)
	if err != nil {
		return nil, err
	}

	tx := &entity.CashTransaction{
		SubAccountNo:  req.SubAccountNo,
		TransCode:     entity.TransCodeDC04,
		Status:        entity.TransStatusCompleted,
		Amount:        req.TVKDBalance.Abs(),
		BeforeBalance: bal.TVKDBalance,
		AfterBalance:  req.TVKDBalance,
		MakerID:       req.MakerID,
		Description:   fmt.Sprintf("Dieu chinh so du direct: TVKD=%s, MXV=%s", req.TVKDBalance, req.MXVBalance),
		CreatedAt:     time.Now(),
	}

	if err := s.cashRepo.CreateTransaction(ctx, tx); err != nil {
		return nil, err
	}

	bal.TVKDBalance = req.TVKDBalance
	bal.MXVBalance = req.MXVBalance
	if err := s.cashRepo.UpdateBalance(ctx, bal); err != nil {
		return nil, err
	}

	return tx, nil
}

// DC05: Cập nhật giá vốn vị thế
func (s *MoneyOperationsService) UpdatePositionCost(ctx context.Context, req UpdatePositionCostRequest) error {
	pc, err := s.cashRepo.GetPositionCostBasis(ctx, req.SubAccountNo, req.ContractCode)
	if err != nil {
		return err
	}

	pc.LongQty = req.LongQty
	pc.ShortQty = req.ShortQty
	pc.AvgLongCost = req.AvgLongCost
	pc.AvgShortCost = req.AvgShortCost

	return s.cashRepo.UpdatePositionCostBasis(ctx, pc)
}
