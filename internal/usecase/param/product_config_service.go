package param

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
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
	repo         persistence.ProductConfigRepository
	guard        *security.RBACGuard
	customerRepo port.CustomerRepository // optional — set qua SetCustomerRepository (09-53 lane CUSTOMER)
	mxvSubmitter MXVSubmitter            // optional — set qua SetMXVSubmitter (09-68 lane DC01)
}

// MXVSubmitter interface nhỏ để tránh import cycle param ↔ customer (09-68).
// CustomerService đã có method SubmitToMXV(ctx, customerID, actor) error — fulfill interface này.
type MXVSubmitter interface {
	SubmitToMXV(ctx context.Context, customerID string, actor security.Actor) error
}

func NewProductConfigService(repo persistence.ProductConfigRepository, guard *security.RBACGuard) *ProductConfigService {
	return &ProductConfigService{
		repo:  repo,
		guard: guard,
	}
}

// SetCustomerRepository gán repo KH cho lane duyệt CUSTOMER 9999/9998/9997
// (setter pattern house — tránh đổi constructor).
func (s *ProductConfigService) SetCustomerRepository(r port.CustomerRepository) {
	s.customerRepo = r
}

// SetMXVSubmitter gán submitter cho lane DC01 (09-68) — setter pattern house.
func (s *ProductConfigService) SetMXVSubmitter(m MXVSubmitter) {
	s.mxvSubmitter = m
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

	// 1. Enforce Segregation of Duties (SoD): Checker != Maker — đi qua guard
	// để vi phạm được ghi SEV-1 WORM (09-47: thay so sánh trần).
	if err := s.guard.EnforceSoD(actor.UserID, tx.MakerID, tx.EntityType); err != nil {
		return ErrSoDViolation
	}

	// 2. Áp dụng thay đổi dựa trên EntityType và TransCode
	switch tx.EntityType {
	case "SYSTEM_PARAM":
		var param entity.SystemParameter
		if err := json.Unmarshal([]byte(tx.NewData), &param); err != nil {
			return err
		}
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteSystemParam(ctx, param.ParamKey, param.VersionID); err != nil {
				return err
			}
		} else {
			param.CheckerID = actor.UserID
			if err := s.repo.SaveSystemParam(ctx, &param); err != nil {
				return err
			}
		}

	case "FX_RATE":
		var rate entity.CurrencyExchangeRate
		if err := json.Unmarshal([]byte(tx.NewData), &rate); err != nil {
			return err
		}
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteFXRate(ctx, rate.CurrencyCode, rate.VersionID); err != nil {
				return err
			}
		} else {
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
		}

	case "TRADING_MEMBER":
		var member entity.TradingMember
		if err := json.Unmarshal([]byte(tx.NewData), &member); err != nil {
			return err
		}
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteTradingMember(ctx, member.MemberCode, member.VersionID); err != nil {
				return err
			}
		} else {
			// 09-36: khoá tự nhiên của thành viên là `member_code`; cột `id` (PK
			// NOT NULL) mirror theo mẫu `commodities` (`comm.ID = comm.CommodityCode`).
			if strings.TrimSpace(member.ID) == "" {
				member.ID = member.MemberCode
			}
			member.CheckerID = actor.UserID
			now := time.Now()
			member.ApprovedAt = &now
			member.Status = "ACTIVE"
			if err := s.repo.SaveTradingMember(ctx, &member); err != nil {
				return err
			}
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
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteMarginBasket(ctx, basket.ID, basket.VersionID); err != nil {
				return err
			}
		} else {
			basket.CheckerID = actor.UserID
			basket.ApprovalStatus = "ACTIVE"
			if err := s.repo.SaveMarginBasket(ctx, &basket); err != nil {
				return err
			}
		}

	case "LIMIT_BASKET":
		var basket entity.PositionLimitBasket
		if err := json.Unmarshal([]byte(tx.NewData), &basket); err != nil {
			return err
		}
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteLimitBasket(ctx, basket.ID, basket.VersionID); err != nil {
				return err
			}
		} else {
			basket.CheckerID = actor.UserID
			basket.ApprovalStatus = "ACTIVE"
			if err := s.repo.SaveLimitBasket(ctx, &basket); err != nil {
				return err
			}
		}

	case "FEE_SCHEDULE":
		var fee entity.FeeScheduleConfig
		if err := json.Unmarshal([]byte(tx.NewData), &fee); err != nil {
			return err
		}
		if tx.TransCode == entity.TransCodeDelete {
			if err := s.repo.DeleteFeeSchedule(ctx, fee.ID, fee.VersionID); err != nil {
				return err
			}
		} else {
			fee.CheckerID = actor.UserID
			fee.Status = "ACTIVE"
			if err := s.repo.SaveFeeSchedule(ctx, &fee); err != nil {
				return err
			}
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
		// 09-47 D9: GD 9997 (xóa) duyệt => INACTIVE, không xóa vật lý —
		// `sub_accounts.account_type_id` FK chặn xóa dòng đã gắn tài khoản.
		if tx.TransCode == "9997" {
			accType.Status = "INACTIVE"
		} else {
			accType.Status = "ACTIVE"
		}
		if err := s.repo.SaveAccountType(ctx, &accType); err != nil {
			return err
		}

	case "CUSTOMER":
		// 09-53: lane duyệt KH qua approval_transactions (spec §2.4.1).
		// 9999 = tạo KH (duyệt → ACTIVE); 9998 = sửa (giữ status);
		// 9997 = đóng KH (→ CLOSED).
		if s.customerRepo == nil {
			return errors.New("customer repository chưa được cấu hình")
		}
		checkerID, _ := strconv.ParseInt(actor.UserID, 10, 64)
		cust, err := s.customerRepo.GetByID(ctx, tx.EntityID)
		if err != nil {
			return ErrTxNotFound
		}
		if strings.TrimSpace(tx.NewData) != "" {
			if err := json.Unmarshal([]byte(tx.NewData), cust); err != nil {
				return err
			}
		}
		switch tx.TransCode {
		case "9997":
			if err := s.customerRepo.Update(ctx, cust); err != nil {
				return err
			}
			if err := s.customerRepo.UpdateStatus(ctx, tx.EntityID, entity.CustomerStatusClosed, checkerID, "GD 9997 đóng hồ sơ"); err != nil {
				return err
			}
		case "9998":
			cust.CheckerID = checkerID
			if err := s.customerRepo.Update(ctx, cust); err != nil {
				return err
			}
		default: // 9999
			cust.CheckerID = checkerID
			if err := s.customerRepo.Update(ctx, cust); err != nil {
				return err
			}
			if err := s.customerRepo.UpdateStatus(ctx, tx.EntityID, entity.CustomerStatusActive, checkerID, ""); err != nil {
				return err
			}
		}

	case "SUB_ACCOUNT":
		// 09-68: lane DC01 — duyệt → push MXV thật qua CustomerService.SubmitToMXV.
		// Gọi SubmitToMXV TRƯỚC khi flip APPROVED: nếu MXV fail → return error,
		// GD vẫn PENDING để retry, không kẹt APPROVED nhưng chưa push.
		if s.mxvSubmitter == nil {
			return errors.New("mxv submitter chưa được cấu hình")
		}
		if err := s.mxvSubmitter.SubmitToMXV(ctx, tx.EntityID, actor); err != nil {
			return fmt.Errorf("push MXV thất bại: %w", err)
		}
		// Reject path không cần case riêng — RejectTransaction flip REJECTED chung.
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

	// SoD Check — qua guard để ghi vết SEV-1 WORM (09-47).
	if err := s.guard.EnforceSoD(actor.UserID, tx.MakerID, tx.EntityType); err != nil {
		return ErrSoDViolation
	}

	// 09-53: lane CUSTOMER — từ chối tạo KH (9999) → REJECTED (spec §2.4.1
	// image37: từ chối không duyệt); sửa/đóng KH từ chối → không áp dữ liệu.
	if tx.EntityType == "CUSTOMER" && s.customerRepo != nil {
		checkerID, _ := strconv.ParseInt(actor.UserID, 10, 64)
		if tx.TransCode == "9999" {
			if err := s.customerRepo.UpdateStatus(ctx, tx.EntityID, entity.CustomerStatusRejected, checkerID, reason); err != nil {
				return err
			}
		}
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

// GetAccountType đọc1 loại hình theo id hoặc account_type_code — pass-through
// cho AC-5 09-57 (handler CreateSubAccount kiểm tra account_type_id tồn tại
// trước khi ghi tiểu khoản; key = id hoặc code, repo trả
// persistence.ErrProductConfigNotFound khi không có).
func (s *ProductConfigService) GetAccountType(ctx context.Context, key string) (*entity.AccountTypeConfig, error) {
	return s.repo.GetAccountType(ctx, key)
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
