package inmemory

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// ==============================================================================
// Phase 14 - Margin Lending (Vay Ký quỹ, EPC-10) - Repository in-memory
// ==============================================================================
// CHƯA có adapter CSDL thật cho domain tín dụng (giống cash: `inmemory_cash_repo.go`
// phục vụ cả dev lẫn test). Các repo này là nguồn sự thật cho 14-02…14-05.
//
// HAI BẢO ĐẢM ĐƯỢC CỐ Ý ĐẶT Ở ĐÂY (không chỉ dựa vào tên hàm):
//   1. `UpdateFacilityWithVersion` trả lỗi và KHÔNG ghi đè khi version lệch.
//   2. `InMemoryLoanAccrualRepository.Save` từ chối trùng (facility, trade date).
// Cả hai đều có test chứng minh bằng giá trị (xem `loan_repo_test.go`).
// ==============================================================================

// tradeDateKey chuẩn hóa trade date thành khóa YYYY-MM-DD (khớp cột kiểu DATE)
func tradeDateKey(t time.Time) string {
	return t.Format("2006-01-02")
}

// accrualKey khóa tổng hợp facility + ngày — tương ứng UNIQUE (facility_id, trade_date)
func accrualKey(facilityID string, tradeDate time.Time) string {
	return facilityID + "|" + tradeDateKey(tradeDate)
}

// ── LoanProductRepository ────────────────────────────────────────────────────

type InMemoryLoanProductRepository struct {
	mu       sync.RWMutex
	products map[string]*entity.LoanProduct // Key: ProductCode
}

func NewInMemoryLoanProductRepository() *InMemoryLoanProductRepository {
	return &InMemoryLoanProductRepository{products: make(map[string]*entity.LoanProduct)}
}

func (r *InMemoryLoanProductRepository) GetByCode(ctx context.Context, productCode string) (*entity.LoanProduct, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	product, ok := r.products[productCode]
	if !ok {
		return nil, entity.ErrLoanProductNotFound
	}
	copied := *product
	return &copied, nil
}

func (r *InMemoryLoanProductRepository) List(ctx context.Context) ([]*entity.LoanProduct, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*entity.LoanProduct, 0, len(r.products))
	for _, product := range r.products {
		copied := *product
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ProductCode < result[j].ProductCode })
	return result, nil
}

// Save tạo hoặc cập nhật cấu hình sản phẩm. KHÔNG áp khóa lạc quan ở đây —
// cấu hình tham chiếu không đụng tiền thật; động tiền nằm ở loan_facilities.
func (r *InMemoryLoanProductRepository) Save(ctx context.Context, product *entity.LoanProduct) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Chuẩn hóa TRƯỚC khi validate (xem InMemoryLoanFacilityRepository.Save)
	if product.VersionID <= 0 {
		product.VersionID = 1
	}
	if product.CreatedAt.IsZero() {
		product.CreatedAt = time.Now()
	}
	product.UpdatedAt = time.Now()

	if err := product.Validate(); err != nil {
		return err
	}

	copied := *product
	r.products[product.ProductCode] = &copied
	return nil
}

// ── LoanFacilityRepository ───────────────────────────────────────────────────

type InMemoryLoanFacilityRepository struct {
	mu         sync.RWMutex
	facilities map[string]*entity.LoanFacility // Key: FacilityID
}

func NewInMemoryLoanFacilityRepository() *InMemoryLoanFacilityRepository {
	return &InMemoryLoanFacilityRepository{facilities: make(map[string]*entity.LoanFacility)}
}

func (r *InMemoryLoanFacilityRepository) GetByID(ctx context.Context, facilityID string) (*entity.LoanFacility, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	facility, ok := r.facilities[facilityID]
	if !ok {
		return nil, entity.ErrLoanFacilityNotFound
	}
	copied := *facility
	return &copied, nil
}

func (r *InMemoryLoanFacilityRepository) FindBySubAccount(ctx context.Context, subAccountNo string) ([]*entity.LoanFacility, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.LoanFacility
	for _, facility := range r.facilities {
		if facility.SubAccountNo != subAccountNo {
			continue
		}
		copied := *facility
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].FacilityID < result[j].FacilityID })
	return result, nil
}

func (r *InMemoryLoanFacilityRepository) ListByStatus(ctx context.Context, status entity.LoanStatus) ([]*entity.LoanFacility, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.LoanFacility
	for _, facility := range r.facilities {
		if facility.Status != status {
			continue
		}
		copied := *facility
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].FacilityID < result[j].FacilityID })
	return result, nil
}

// ListAll trả mọi hồ sơ bất kể trạng thái, sắp theo FacilityID (thêm ở 14-06).
// Thứ tự ổn định là BẮT BUỘC: màn hình Backoffice phân trang theo chỉ số, nếu
// thứ tự đổi giữa hai lần gọi thì trang 2 sẽ lặp/mất dòng so với trang 1.
func (r *InMemoryLoanFacilityRepository) ListAll(ctx context.Context) ([]*entity.LoanFacility, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*entity.LoanFacility, 0, len(r.facilities))
	for _, facility := range r.facilities {
		copied := *facility
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].FacilityID < result[j].FacilityID })
	return result, nil
}

// Save tạo hồ sơ mới (hoặc ghi đè khi đã tồn tại) KHÔNG kiểm tra version.
// Mọi cập nhật số dư hạn mức PHẢI đi qua UpdateFacilityWithVersion (Rule #3).
func (r *InMemoryLoanFacilityRepository) Save(ctx context.Context, facility *entity.LoanFacility) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Chuẩn hóa TRƯỚC khi validate: entity vừa khởi tạo có version_id = 0, repo
	// gán version khởi đầu 1 rồi mới kiểm tra bản ghi sắp ghi.
	if facility.VersionID <= 0 {
		facility.VersionID = 1
	}
	if facility.CreatedAt.IsZero() {
		facility.CreatedAt = time.Now()
	}
	facility.UpdatedAt = time.Now()

	if err := facility.Validate(); err != nil {
		return err
	}

	copied := *facility
	r.facilities[facility.FacilityID] = &copied
	return nil
}

// UpdateFacilityWithVersion ghi có kiểm tra khóa lạc quan (Rule #3).
//
// Ngữ nghĩa: caller đã đọc bản ghi ở version `expectedVersion`, sau đó đưa đúng
// version đó vào đây. Repo so với version ĐANG LƯU:
//   - lệch  -> trả lỗi bọc %w entity.ErrOptimisticLockConflict, BẢN GHI GIỮ NGUYÊN
//   - khớp  -> ghi bản mới ở version + 1
func (r *InMemoryLoanFacilityRepository) UpdateFacilityWithVersion(ctx context.Context, facility *entity.LoanFacility, expectedVersion int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, ok := r.facilities[facility.FacilityID]
	if !ok {
		return entity.ErrLoanFacilityNotFound
	}

	if existing.VersionID != expectedVersion {
		return fmt.Errorf("%w: facility %s expected version %d, stored version %d",
			entity.ErrOptimisticLockConflict, facility.FacilityID, expectedVersion, existing.VersionID)
	}

	// Version mới = version đang lưu + 1, KHÔNG tin vào giá trị do caller mang vào
	facility.VersionID = existing.VersionID + 1
	facility.UpdatedAt = time.Now()

	copied := *facility
	r.facilities[facility.FacilityID] = &copied
	return nil
}

// ── LoanTransactionRepository ────────────────────────────────────────────────

type InMemoryLoanTransactionRepository struct {
	mu           sync.RWMutex
	transactions map[int64]*entity.LoanTransaction // Key: LoanTxID
	nextLoanTxID int64
}

func NewInMemoryLoanTransactionRepository() *InMemoryLoanTransactionRepository {
	return &InMemoryLoanTransactionRepository{
		transactions: make(map[int64]*entity.LoanTransaction),
		nextLoanTxID: 1,
	}
}

func (r *InMemoryLoanTransactionRepository) Save(ctx context.Context, tx *entity.LoanTransaction) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Chuẩn hóa TRƯỚC khi validate (xem InMemoryLoanFacilityRepository.Save)
	if tx.LoanTxID == 0 {
		tx.LoanTxID = r.nextLoanTxID
		r.nextLoanTxID++
	}
	if tx.CreatedAt.IsZero() {
		tx.CreatedAt = time.Now()
	}

	if err := tx.Validate(); err != nil {
		return err
	}

	copied := *tx
	r.transactions[tx.LoanTxID] = &copied
	return nil
}

func (r *InMemoryLoanTransactionRepository) FindByID(ctx context.Context, loanTxID int64) (*entity.LoanTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tx, ok := r.transactions[loanTxID]
	if !ok {
		return nil, entity.ErrLoanTransactionNotFound
	}
	copied := *tx
	return &copied, nil
}

// ListByFacility trả giao dịch theo thứ tự LoanTxID tăng dần (thứ tự phát sinh),
// để đối soát sổ cái của 14-03 có thứ tự xác định.
func (r *InMemoryLoanTransactionRepository) ListByFacility(ctx context.Context, facilityID string) ([]*entity.LoanTransaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []*entity.LoanTransaction
	for _, tx := range r.transactions {
		if tx.FacilityID != facilityID {
			continue
		}
		copied := *tx
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].LoanTxID < result[j].LoanTxID })
	return result, nil
}

// ── LoanInterestAccrualRepository ────────────────────────────────────────────

type InMemoryLoanAccrualRepository struct {
	mu            sync.RWMutex
	accruals      map[string]*entity.LoanInterestAccrual // Key: facilityID|YYYY-MM-DD
	nextAccrualID int64
}

func NewInMemoryLoanAccrualRepository() *InMemoryLoanAccrualRepository {
	return &InMemoryLoanAccrualRepository{
		accruals:      make(map[string]*entity.LoanInterestAccrual),
		nextAccrualID: 1,
	}
}

// Save từ chối bản ghi trùng (facility_id, trade_date) — bảo đảm idempotency của
// job lãi (EC-3) ở tầng ứng dụng, đối ứng với UNIQUE ở tầng schema.
// Trả entity.ErrLoanAccrualExists và KHÔNG ghi đè bản ghi cũ.
func (r *InMemoryLoanAccrualRepository) Save(ctx context.Context, accrual *entity.LoanInterestAccrual) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Kiểm tra trùng TRƯỚC khi cấp ID, để bản ghi trùng không làm hao ID
	key := accrualKey(accrual.FacilityID, accrual.TradeDate)
	if _, exists := r.accruals[key]; exists {
		return fmt.Errorf("%w: facility %s trade date %s",
			entity.ErrLoanAccrualExists, accrual.FacilityID, tradeDateKey(accrual.TradeDate))
	}

	// Chuẩn hóa TRƯỚC khi validate (xem InMemoryLoanFacilityRepository.Save)
	if accrual.AccrualID == 0 {
		accrual.AccrualID = r.nextAccrualID
		r.nextAccrualID++
	}
	if accrual.CreatedAt.IsZero() {
		accrual.CreatedAt = time.Now()
	}

	if err := accrual.Validate(); err != nil {
		return err
	}

	copied := *accrual
	r.accruals[key] = &copied
	return nil
}

func (r *InMemoryLoanAccrualRepository) FindByFacilityAndDate(ctx context.Context, facilityID string, tradeDate time.Time) (*entity.LoanInterestAccrual, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	accrual, ok := r.accruals[accrualKey(facilityID, tradeDate)]
	if !ok {
		return nil, entity.ErrLoanAccrualNotFound
	}
	copied := *accrual
	return &copied, nil
}

// ListByFacilityRange trả bản ghi trong khoảng [from, to] theo thứ tự ngày tăng dần
func (r *InMemoryLoanAccrualRepository) ListByFacilityRange(ctx context.Context, facilityID string, from, to time.Time) ([]*entity.LoanInterestAccrual, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	fromKey := tradeDateKey(from)
	toKey := tradeDateKey(to)

	var result []*entity.LoanInterestAccrual
	for _, accrual := range r.accruals {
		if accrual.FacilityID != facilityID {
			continue
		}
		key := tradeDateKey(accrual.TradeDate)
		if key < fromKey || key > toKey {
			continue
		}
		copied := *accrual
		result = append(result, &copied)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].TradeDate.Equal(result[j].TradeDate) {
			return result[i].AccrualID < result[j].AccrualID
		}
		return result[i].TradeDate.Before(result[j].TradeDate)
	})
	return result, nil
}
