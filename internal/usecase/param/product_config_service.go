package param

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/security"

	"github.com/shopspring/decimal"
)

var (
	ErrSoDViolation   = errors.New("[SOD BREACH SEV-1]: Kiểm soát viên (Checker) không được trùng với Người tạo yêu cầu (Maker)")
	ErrTxNotFound     = errors.New("không tìm thấy giao dịch chờ duyệt GD 9999/9998/9997")
	ErrAlreadyDecided = errors.New("giao dịch đã được phê duyệt hoặc từ chối trước đó")
)

type ProductConfigService struct {
	repo  persistence.ProductConfigRepository
	guard *security.RBACGuard
}

func NewProductConfigService(repo persistence.ProductConfigRepository, guard *security.RBACGuard) *ProductConfigService {
	return &ProductConfigService{
		repo:  repo,
		guard: guard,
	}
}

// ---------------------------------------------------------
// MAKER ACTIONS: SÁNG TẠO YÊU CẦU GD 9999 / 9998 / 9997
// ---------------------------------------------------------

// SubmitApprovalTransaction tạo giao dịch chờ duyệt GD 9999 (Add), GD 9998 (Edit), GD 9997 (Delete)
func (s *ProductConfigService) SubmitApprovalTransaction(
	ctx context.Context,
	transCode string, // 9999, 9998, 9997
	entityType string,
	entityID string,
	oldData interface{},
	newData interface{},
	actor security.Actor,
) (*entity.ApprovalTransaction, error) {
	var oldJSON, newJSON string
	if oldData != nil {
		b, _ := json.Marshal(oldData)
		oldJSON = string(b)
	}
	if newData != nil {
		b, _ := json.Marshal(newData)
		newJSON = string(b)
	}

	tx := &entity.ApprovalTransaction{
		ID:         fmt.Sprintf("GD-%s-%d", transCode, time.Now().UnixNano()),
		TransCode:  transCode,
		EntityType: entityType,
		EntityID:   entityID,
		OldData:    oldJSON,
		NewData:    newJSON,
		Status:     "PENDING",
		MakerID:    actor.UserID,
		CreatedAt:  time.Now(),
	}

	if err := s.repo.SaveApprovalTransaction(ctx, tx); err != nil {
		return nil, fmt.Errorf("không thể khởi tạo GD %s: %w", transCode, err)
	}
	return tx, nil
}

// ---------------------------------------------------------
// CHECKER ACTIONS: DUYỆT (APPROVE) / TỪ CHỐI (REJECT) GD 9999/9998/9997
// ---------------------------------------------------------

// ApproveTransaction thực hiện duyệt GD 9999/9998/9997 và áp dụng dữ liệu vào bảng chính thức
func (s *ProductConfigService) ApproveTransaction(ctx context.Context, txID string, actor security.Actor) error {
	tx, err := s.repo.GetApprovalTransaction(ctx, txID)
	if err != nil {
		return ErrTxNotFound
	}
	if tx.Status != "PENDING" {
		return ErrAlreadyDecided
	}

	// 1. Enforce Segregation of Duties (SoD): Checker != Maker
	if tx.MakerID == actor.UserID {
		return ErrSoDViolation
	}

	// 2. Áp dụng thay đổi dựa trên EntityType và TransCode
	switch tx.EntityType {
	case "SYSTEM_PARAM":
		var param entity.SystemParameter
		if err := json.Unmarshal([]byte(tx.NewData), &param); err != nil {
			return err
		}
		param.CheckerID = actor.UserID
		// 09-34: gỡ trạng thái maker-checker ⇒ không còng `status`.
		// `checker_id` vẫn ghi người kiểm duyệt.
		if err := s.repo.SaveSystemParam(ctx, &param); err != nil {
			return err
		}

	case "FX_RATE":
		var rate entity.CurrencyExchangeRate
		if err := json.Unmarshal([]byte(tx.NewData), &rate); err != nil {
			return err
		}
		rate.CheckerID = actor.UserID
		if err := s.repo.SaveFXRate(ctx, &rate); err != nil {
			return err
		}

		// Tự động tính lại ký quỹ VND cho tất cả các Hàng hóa liên quan tới currency này
		commodities, _ := s.repo.ListCommodities(ctx)
		for _, comm := range commodities {
			if comm.CurrencyCode == rate.CurrencyCode {
				comm.CalculateVNDMargin(rate.ExchangeRate)
				_ = s.repo.SaveCommodity(ctx, &comm)
			}
		}

	case "TRADING_MEMBER":
		var member entity.TradingMember
		if err := json.Unmarshal([]byte(tx.NewData), &member); err != nil {
			return err
		}
		// 09-36: khoá tự nhiên của thành viên là `member_code`; cột `id` (PK
		// NOT NULL) mirror theo mẫu `commodities` (`comm.ID = comm.CommodityCode`).
		if strings.TrimSpace(member.ID) == "" {
			member.ID = member.MemberCode
		}
		member.CheckerID = actor.UserID
		now := time.Now()
		member.ApprovedAt = &now
		if tx.TransCode == entity.TransCodeDelete {
			member.Status = "TERMINATED"
		} else {
			member.Status = "ACTIVE"
		}
		if err := s.repo.SaveTradingMember(ctx, &member); err != nil {
			return err
		}

	case "COMMODITY":
		var comm entity.CommodityConfig
		if err := json.Unmarshal([]byte(tx.NewData), &comm); err != nil {
			return err
		}
		comm.CheckerID = actor.UserID
		if tx.TransCode == entity.TransCodeDelete {
			comm.Status = "INACTIVE"
		} else {
			comm.Status = "ACTIVE"
		}

		// Calculate VND Margin via FX Rate if available
		if rate, err := s.repo.GetFXRate(ctx, comm.CurrencyCode); err == nil {
			comm.CalculateVNDMargin(rate.ExchangeRate)
		} else {
			comm.CalculateVNDMargin(decimal.NewFromFloat(25450)) // Default USD fallback
		}

		if err := s.repo.SaveCommodity(ctx, &comm); err != nil {
			return err
		}

	case "CONTRACT":
		var contract entity.ContractConfig
		if err := json.Unmarshal([]byte(tx.NewData), &contract); err != nil {
			return err
		}
		contract.CheckerID = actor.UserID
		if tx.TransCode == entity.TransCodeDelete {
			contract.Status = "EXPIRED"
		} else {
			contract.Status = "TRADING"
		}
		if err := s.repo.SaveContract(ctx, &contract); err != nil {
			return err
		}

	case "MARGIN_BASKET":
		var basket entity.MarginRatioBasket
		if err := json.Unmarshal([]byte(tx.NewData), &basket); err != nil {
			return err
		}
		basket.CheckerID = actor.UserID
		basket.ApprovalStatus = "ACTIVE"
		if err := s.repo.SaveMarginBasket(ctx, &basket); err != nil {
			return err
		}

	case "LIMIT_BASKET":
		var basket entity.PositionLimitBasket
		if err := json.Unmarshal([]byte(tx.NewData), &basket); err != nil {
			return err
		}
		basket.CheckerID = actor.UserID
		basket.ApprovalStatus = "ACTIVE"
		if err := s.repo.SaveLimitBasket(ctx, &basket); err != nil {
			return err
		}

	case "FEE_SCHEDULE":
		var fee entity.FeeScheduleConfig
		if err := json.Unmarshal([]byte(tx.NewData), &fee); err != nil {
			return err
		}
		fee.CheckerID = actor.UserID
		fee.Status = "ACTIVE"
		if err := s.repo.SaveFeeSchedule(ctx, &fee); err != nil {
			return err
		}

	case "ACCOUNT_TYPE":
		var accType entity.AccountTypeConfig
		if err := json.Unmarshal([]byte(tx.NewData), &accType); err != nil {
			return err
		}
		if err := accType.Validate(); err != nil {
			return err
		}
		accType.CheckerID = actor.UserID
		accType.Status = "ACTIVE"
		if err := s.repo.SaveAccountType(ctx, &accType); err != nil {
			return err
		}
	}

	// 3. Cập nhật trạng thái Approval Transaction thành APPROVED
	tx.Status = "APPROVED"
	tx.CheckerID = actor.UserID
	now := time.Now()
	tx.ApprovedAt = &now
	return s.repo.SaveApprovalTransaction(ctx, tx)
}

// RejectTransaction từ chối yêu cầu GD 9999/9998/9997
func (s *ProductConfigService) RejectTransaction(ctx context.Context, txID string, reason string, actor security.Actor) error {
	tx, err := s.repo.GetApprovalTransaction(ctx, txID)
	if err != nil {
		return ErrTxNotFound
	}
	if tx.Status != "PENDING" {
		return ErrAlreadyDecided
	}

	// SoD Check
	if tx.MakerID == actor.UserID {
		return ErrSoDViolation
	}

	tx.Status = "REJECTED"
	tx.CheckerID = actor.UserID
	tx.RejectReason = reason
	now := time.Now()
	tx.ApprovedAt = &now

	return s.repo.SaveApprovalTransaction(ctx, tx)
}

func (s *ProductConfigService) GetPendingApprovalQueue(ctx context.Context) ([]entity.ApprovalTransaction, error) {
	return s.repo.ListPendingApprovalTransactions(ctx)
}

// ValidateProductPackageHierarchy kiểm tra tính hợp lệ của tham số gói sản phẩm theo HDSD 2.2.4 (SYSTEM >= NORMAL >= COMPLIANCE)
func (s *ProductConfigService) ValidateProductPackageHierarchy(
	accType *entity.AccountTypeConfig,
	marginBasket *entity.MarginRatioBasket,
	limitBasket *entity.PositionLimitBasket,
) error {
	if accType == nil {
		return errors.New("loại hình tài khoản không được để trống")
	}
	if marginBasket != nil {
		if accType.Nature == entity.NatureCompliance && marginBasket.Nature == entity.NatureSystem {
			return fmt.Errorf("tài khoản tuân thủ (Compliance) không thể gắn Rổ ký quỹ hệ thống (System)")
		}
	}
	return nil
}
