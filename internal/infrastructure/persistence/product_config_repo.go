package persistence

import (
	"context"
	"errors"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

var (
	ErrProductConfigNotFound = errors.New("không tìm thấy cấu hình tham số/sản phẩm")
	ErrOptimisticLocking     = errors.New("dữ liệu đã bị thay đổi bởi giao dịch khác (optimistic locking error)")
	ErrDuplicateKey          = errors.New("mã tham số/sản phẩm đã tồn tại")
	// ErrReferenced - dòng đang được tham chiếu (FK 23503) ⇒ 409, không phải 500.
	ErrReferenced = errors.New("dữ liệu đang được tham chiếu bởi dữ liệu khác — không xoá được")
)

// ProductConfigRepository định nghĩa interface cho repository quản lý tham số & gói sản phẩm
type ProductConfigRepository interface {
	// System Parameters
	GetSystemParam(ctx context.Context, key string) (*entity.SystemParameter, error)
	ListSystemParams(ctx context.Context) ([]entity.SystemParameter, error)
	SaveSystemParam(ctx context.Context, param *entity.SystemParameter) error
	// DeleteSystemParam xoá vật lý dòng đã được duyệt xoá (09-32).
	// versionID là khoá lạc quan: sai version ⇒ ErrOptimisticLocking;
	// khoá không còn ⇒ ErrProductConfigNotFound.
	DeleteSystemParam(ctx context.Context, key string, versionID int64) error

	// FX Rates
	GetFXRate(ctx context.Context, currencyCode string) (*entity.CurrencyExchangeRate, error)
	ListFXRates(ctx context.Context) ([]entity.CurrencyExchangeRate, error)
	SaveFXRate(ctx context.Context, rate *entity.CurrencyExchangeRate) error
	// DeleteFXRate xoá vật lý dòng tỷ giá (09-33). versionID là khoá lạc quan:
	// sai version ⇒ ErrOptimisticLocking; khoá không còn ⇒ ErrProductConfigNotFound.
	DeleteFXRate(ctx context.Context, currencyCode string, versionID int64) error

	// Trading Members
	//
	// Khoá tự nhiên là `member_code` (Mã thành viên — HDSD 2.2.7), KHÔNG phải cột
	// `id` (09-36): form người dùng không có trường `id`, và `member_code` là
	// khoá UNIQUE. Cột `id` mirror `member_code` (mẫu `commodities`).
	GetTradingMember(ctx context.Context, code string) (*entity.TradingMember, error)
	ListTradingMembers(ctx context.Context) ([]entity.TradingMember, error)
	SaveTradingMember(ctx context.Context, member *entity.TradingMember) error
	// DeleteTradingMember xoá vật lý dòng thành viên (09-36). versionID là khoá
	// lạc quan: sai version ⇒ ErrOptimisticLocking; khoá không còn ⇒
	// ErrProductConfigNotFound.
	DeleteTradingMember(ctx context.Context, code string, versionID int64) error

	// Commodities & Contracts
	GetCommodity(ctx context.Context, code string) (*entity.CommodityConfig, error)
	ListCommodities(ctx context.Context) ([]entity.CommodityConfig, error)
	SaveCommodity(ctx context.Context, comm *entity.CommodityConfig) error
	// DeleteCommodity xoá vật lý dòng hàng hóa (09-38). versionID là khoá lạc
	// quan: sai version ⇒ ErrOptimisticLocking; khoá không còn ⇒
	// ErrProductConfigNotFound.
	DeleteCommodity(ctx context.Context, code string, versionID int64) error

	GetContract(ctx context.Context, code string) (*entity.ContractConfig, error)
	ListContracts(ctx context.Context, commodityCode string) ([]entity.ContractConfig, error)
	SaveContract(ctx context.Context, contract *entity.ContractConfig) error
	// DeleteContract xoá vật lý dòng hợp đồng (09-39). versionID là khoá lạc
	// quan: sai version ⇒ ErrOptimisticLocking; khoá không còn ⇒
	// ErrProductConfigNotFound.
	DeleteContract(ctx context.Context, code string, versionID int64) error

	// Baskets & Fee Schedules & Account Types
	SaveMarginBasket(ctx context.Context, basket *entity.MarginRatioBasket) error
	// DeleteMarginBasket xoa vat ly mot ro he so ky quy (09-41). versionID la
	// khoa lac quan: sai version => ErrOptimisticLocking; khoa khong con =>
	// ErrProductConfigNotFound.
	DeleteMarginBasket(ctx context.Context, id string, versionID int64) error
	GetMarginBasket(ctx context.Context, id string) (*entity.MarginRatioBasket, error)
	ListMarginBaskets(ctx context.Context) ([]entity.MarginRatioBasket, error)

	SaveLimitBasket(ctx context.Context, basket *entity.PositionLimitBasket) error
	// DeleteLimitBasket xoa vat ly mot ro han muc (09-42). versionID la
	// khoa lac quan: sai version => ErrOptimisticLocking; khoa khong con =>
	// ErrProductConfigNotFound; con duong dan => ErrReferenced (409).
	DeleteLimitBasket(ctx context.Context, id string, versionID int64) error
	GetLimitBasket(ctx context.Context, id string) (*entity.PositionLimitBasket, error)
	ListLimitBaskets(ctx context.Context) ([]entity.PositionLimitBasket, error)

	SaveFeeSchedule(ctx context.Context, fee *entity.FeeScheduleConfig) error
	// DeleteFeeSchedule xoa vat ly mot bieu phi (09-44). versionID la khoa lac quan:
	// sai version => ErrOptimisticLocking; khong con => ErrProductConfigNotFound;
	// con dong chi tiet => ErrReferenced (409).
	DeleteFeeSchedule(ctx context.Context, id string, versionID int64) error
	GetFeeSchedule(ctx context.Context, id string) (*entity.FeeScheduleConfig, error)
	ListFeeSchedules(ctx context.Context) ([]entity.FeeScheduleConfig, error)

	SaveAccountType(ctx context.Context, accType *entity.AccountTypeConfig) error
	GetAccountType(ctx context.Context, id string) (*entity.AccountTypeConfig, error)
	ListAccountTypes(ctx context.Context) ([]entity.AccountTypeConfig, error)

	// Approval Transactions (GD 9999 / 9998 / 9997 Engine)
	SaveApprovalTransaction(ctx context.Context, tx *entity.ApprovalTransaction) error
	GetApprovalTransaction(ctx context.Context, id string) (*entity.ApprovalTransaction, error)
	ListPendingApprovalTransactions(ctx context.Context) ([]entity.ApprovalTransaction, error)
}

// InMemoryProductConfigRepository là in-memory implementation phục vụ unit test và mock dev
type InMemoryProductConfigRepository struct {
	mu            sync.RWMutex
	sysParams     map[string]*entity.SystemParameter
	fxRates       map[string]*entity.CurrencyExchangeRate
	members       map[string]*entity.TradingMember
	commodities   map[string]*entity.CommodityConfig
	contracts     map[string]*entity.ContractConfig
	marginBaskets map[string]*entity.MarginRatioBasket
	limitBaskets  map[string]*entity.PositionLimitBasket
	feeSchedules  map[string]*entity.FeeScheduleConfig
	accountTypes  map[string]*entity.AccountTypeConfig
	approvalTrans map[string]*entity.ApprovalTransaction
}

func NewInMemoryProductConfigRepository() *InMemoryProductConfigRepository {
	return &InMemoryProductConfigRepository{
		sysParams:     make(map[string]*entity.SystemParameter),
		fxRates:       make(map[string]*entity.CurrencyExchangeRate),
		members:       make(map[string]*entity.TradingMember),
		commodities:   make(map[string]*entity.CommodityConfig),
		contracts:     make(map[string]*entity.ContractConfig),
		marginBaskets: make(map[string]*entity.MarginRatioBasket),
		limitBaskets:  make(map[string]*entity.PositionLimitBasket),
		feeSchedules:  make(map[string]*entity.FeeScheduleConfig),
		accountTypes:  make(map[string]*entity.AccountTypeConfig),
		approvalTrans: make(map[string]*entity.ApprovalTransaction),
	}
}

func (r *InMemoryProductConfigRepository) GetSystemParam(ctx context.Context, key string) (*entity.SystemParameter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	param, exists := r.sysParams[key]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *param
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListSystemParams(ctx context.Context) ([]entity.SystemParameter, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.SystemParameter, 0, len(r.sysParams))
	for _, p := range r.sysParams {
		res = append(res, *p)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveSystemParam(ctx context.Context, param *entity.SystemParameter) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.sysParams[param.ParamKey]; exists {
		if existing.VersionID != param.VersionID {
			return ErrOptimisticLocking
		}
		param.VersionID++
	} else {
		param.VersionID = 1
	}
	param.UpdatedAt = time.Now()
	cp := *param
	r.sysParams[param.ParamKey] = &cp
	return nil
}

func (r *InMemoryProductConfigRepository) DeleteSystemParam(ctx context.Context, key string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, exists := r.sysParams[key]
	if !exists {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.sysParams, key)
	return nil
}

func (r *InMemoryProductConfigRepository) GetFXRate(ctx context.Context, currencyCode string) (*entity.CurrencyExchangeRate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rate, exists := r.fxRates[currencyCode]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *rate
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListFXRates(ctx context.Context) ([]entity.CurrencyExchangeRate, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.CurrencyExchangeRate, 0, len(r.fxRates))
	for _, rate := range r.fxRates {
		res = append(res, *rate)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveFXRate(ctx context.Context, rate *entity.CurrencyExchangeRate) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.fxRates[rate.CurrencyCode]; exists {
		if existing.VersionID != rate.VersionID {
			return ErrOptimisticLocking
		}
		rate.VersionID++
	} else {
		rate.VersionID = 1
	}
	rate.UpdatedAt = time.Now()
	cp := *rate
	r.fxRates[rate.CurrencyCode] = &cp
	return nil
}

func (r *InMemoryProductConfigRepository) DeleteFXRate(ctx context.Context, currencyCode string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.fxRates[currencyCode]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.fxRates, currencyCode)
	return nil
}

func (r *InMemoryProductConfigRepository) GetTradingMember(ctx context.Context, code string) (*entity.TradingMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, exists := r.members[code]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *m
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListTradingMembers(ctx context.Context) ([]entity.TradingMember, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.TradingMember, 0, len(r.members))
	for _, m := range r.members {
		res = append(res, *m)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveTradingMember(ctx context.Context, member *entity.TradingMember) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Khoá theo `member_code` (09-36) — xem interface `GetTradingMember`.
	if existing, exists := r.members[member.MemberCode]; exists {
		if existing.VersionID != member.VersionID {
			return ErrOptimisticLocking
		}
		member.VersionID++
	} else {
		member.VersionID = 1
	}
	member.UpdatedAt = time.Now()
	cp := *member
	r.members[member.MemberCode] = &cp
	return nil
}

// DeleteTradingMember xoá vật lý dòng thành viên (09-36) — mirror DeleteFXRate.
func (r *InMemoryProductConfigRepository) DeleteTradingMember(ctx context.Context, code string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.members[code]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.members, code)
	return nil
}

func (r *InMemoryProductConfigRepository) GetCommodity(ctx context.Context, code string) (*entity.CommodityConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, exists := r.commodities[code]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListCommodities(ctx context.Context) ([]entity.CommodityConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.CommodityConfig, 0, len(r.commodities))
	for _, c := range r.commodities {
		res = append(res, *c)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveCommodity(ctx context.Context, comm *entity.CommodityConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.commodities[comm.CommodityCode]; exists {
		if existing.VersionID != comm.VersionID {
			return ErrOptimisticLocking
		}
		comm.VersionID++
	} else {
		comm.VersionID = 1
	}
	cp := *comm
	r.commodities[comm.CommodityCode] = &cp
	return nil
}

// DeleteCommodity xoá vật lý dòng hàng hóa (09-38) — mirror DeleteFXRate.
func (r *InMemoryProductConfigRepository) DeleteCommodity(ctx context.Context, code string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.commodities[code]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.commodities, code)
	return nil
}

func (r *InMemoryProductConfigRepository) GetContract(ctx context.Context, code string) (*entity.ContractConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	c, exists := r.contracts[code]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *c
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListContracts(ctx context.Context, commodityCode string) ([]entity.ContractConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.ContractConfig, 0)
	for _, c := range r.contracts {
		if commodityCode == "" || c.CommodityCode == commodityCode {
			res = append(res, *c)
		}
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveContract(ctx context.Context, contract *entity.ContractConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.contracts[contract.ContractCode]; exists {
		if existing.VersionID != contract.VersionID {
			return ErrOptimisticLocking
		}
		contract.VersionID++
	} else {
		contract.VersionID = 1
	}
	cp := *contract
	r.contracts[contract.ContractCode] = &cp
	return nil
}

// DeleteContract xoá vật lý dòng hợp đồng (09-39) — mirror DeleteCommodity.
func (r *InMemoryProductConfigRepository) DeleteContract(ctx context.Context, code string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.contracts[code]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.contracts, code)
	return nil
}

func (r *InMemoryProductConfigRepository) SaveMarginBasket(ctx context.Context, basket *entity.MarginRatioBasket) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.marginBaskets[basket.ID]; exists {
		if existing.VersionID != basket.VersionID {
			return ErrOptimisticLocking
		}
		basket.VersionID++
	} else {
		basket.VersionID = 1
	}
	cp := *basket
	// 09-41: luu `Items` - truoc do RAM bo qua nen nhanh items khong co duong
	// doc nao trong RAM (va moi lan luu ro se xoa sach items o PG).
	// 09-41: giu phan biet nil (khong dung items) / rong (xoá het items) va
	// khong alias mang cua caller.
	if basket.Items == nil {
		cp.Items = nil
	} else {
		cp.Items = append([]entity.MarginRatioBasketItem{}, basket.Items...)
	}
	r.marginBaskets[basket.ID] = &cp
	return nil
}

// DeleteMarginBasket xoa vat ly mot ro he so ky quy (09-41) - mirror
// DeleteCommodity: sai version => ErrOptimisticLocking, khong ton tai =>
// ErrProductConfigNotFound.
func (r *InMemoryProductConfigRepository) DeleteMarginBasket(ctx context.Context, id string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.marginBaskets[id]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.marginBaskets, id)
	return nil
}

func (r *InMemoryProductConfigRepository) GetMarginBasket(ctx context.Context, id string) (*entity.MarginRatioBasket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, exists := r.marginBaskets[id]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *b
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListMarginBaskets(ctx context.Context) ([]entity.MarginRatioBasket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.MarginRatioBasket, 0, len(r.marginBaskets))
	for _, b := range r.marginBaskets {
		res = append(res, *b)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveLimitBasket(ctx context.Context, basket *entity.PositionLimitBasket) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.limitBaskets[basket.ID]; exists {
		if existing.VersionID != basket.VersionID {
			return ErrOptimisticLocking
		}
		basket.VersionID++
	} else {
		basket.VersionID = 1
	}
	cp := *basket
	// 09-42: luu `Items` + GIU phan biet nil (khong dung) / rong (xoá het).
	// Copy vao mang non-nil de khong alias mang cua caller.
	if basket.Items == nil {
		cp.Items = nil
	} else {
		cp.Items = append([]entity.PositionLimitBasketItem{}, basket.Items...)
	}
	r.limitBaskets[basket.ID] = &cp
	return nil
}

// DeleteLimitBasket xoa vat ly mot ro han muc (09-42) - mirror DeleteMarginBasket:
// sai version => ErrOptimisticLocking, khong ton tai => ErrProductConfigNotFound.
func (r *InMemoryProductConfigRepository) DeleteLimitBasket(ctx context.Context, id string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.limitBaskets[id]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.limitBaskets, id)
	return nil
}

func (r *InMemoryProductConfigRepository) GetLimitBasket(ctx context.Context, id string) (*entity.PositionLimitBasket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, exists := r.limitBaskets[id]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *b
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListLimitBaskets(ctx context.Context) ([]entity.PositionLimitBasket, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.PositionLimitBasket, 0, len(r.limitBaskets))
	for _, b := range r.limitBaskets {
		res = append(res, *b)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveFeeSchedule(ctx context.Context, fee *entity.FeeScheduleConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.feeSchedules[fee.ID]; exists {
		if existing.VersionID != fee.VersionID {
			return ErrOptimisticLocking
		}
		fee.VersionID++
	} else {
		fee.VersionID = 1
	}
	cp := *fee
	// 09-44: copy `Details` va GIU phan biet nil (khong dung) / rong (xoá het).
	// Copy vao mang non-nil de khong alias mang cua caller.
	if fee.Details == nil {
		cp.Details = nil
	} else {
		cp.Details = append([]entity.FeeScheduleItem{}, fee.Details...)
	}
	r.feeSchedules[fee.ID] = &cp
	return nil
}

// DeleteFeeSchedule xoa vat ly mot bieu phi (09-44) - mirror DeleteMarginBasket:
// sai version => ErrOptimisticLocking, khong ton tai => ErrProductConfigNotFound.
func (r *InMemoryProductConfigRepository) DeleteFeeSchedule(ctx context.Context, id string, versionID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	existing, ok := r.feeSchedules[id]
	if !ok {
		return ErrProductConfigNotFound
	}
	if existing.VersionID != versionID {
		return ErrOptimisticLocking
	}
	delete(r.feeSchedules, id)
	return nil
}

func (r *InMemoryProductConfigRepository) GetFeeSchedule(ctx context.Context, id string) (*entity.FeeScheduleConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, exists := r.feeSchedules[id]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *f
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListFeeSchedules(ctx context.Context) ([]entity.FeeScheduleConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.FeeScheduleConfig, 0, len(r.feeSchedules))
	for _, f := range r.feeSchedules {
		res = append(res, *f)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveAccountType(ctx context.Context, accType *entity.AccountTypeConfig) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, exists := r.accountTypes[accType.ID]; exists {
		if existing.VersionID != accType.VersionID {
			return ErrOptimisticLocking
		}
		accType.VersionID++
	} else {
		accType.VersionID = 1
	}
	cp := *accType
	r.accountTypes[accType.ID] = &cp
	return nil
}

func (r *InMemoryProductConfigRepository) GetAccountType(ctx context.Context, id string) (*entity.AccountTypeConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, exists := r.accountTypes[id]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *a
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListAccountTypes(ctx context.Context) ([]entity.AccountTypeConfig, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.AccountTypeConfig, 0, len(r.accountTypes))
	for _, a := range r.accountTypes {
		res = append(res, *a)
	}
	return res, nil
}

func (r *InMemoryProductConfigRepository) SaveApprovalTransaction(ctx context.Context, tx *entity.ApprovalTransaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *tx
	r.approvalTrans[tx.ID] = &cp
	return nil
}

func (r *InMemoryProductConfigRepository) GetApprovalTransaction(ctx context.Context, id string) (*entity.ApprovalTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tx, exists := r.approvalTrans[id]
	if !exists {
		return nil, ErrProductConfigNotFound
	}
	cp := *tx
	return &cp, nil
}

func (r *InMemoryProductConfigRepository) ListPendingApprovalTransactions(ctx context.Context) ([]entity.ApprovalTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	res := make([]entity.ApprovalTransaction, 0)
	for _, tx := range r.approvalTrans {
		if tx.Status == "PENDING" {
			res = append(res, *tx)
		}
	}
	return res, nil
}
