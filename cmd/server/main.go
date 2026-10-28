// Command server: may chu DEV/LOAD-TEST toi thieu cho Phase 10 (EPC-16).
//
// Day KHONG phai production wiring: dung in-memory repos (khong DB/Kafka/Redis),
// khong TLS/K8s, risk validator va FIX gateway la dev-stub. Muc dich duy nhat la
// co mot binary chay duoc de chay load test (k6 / Go load runner) cho:
//   - WS Gateway  /ws            (price stream + reconnect throttle TC-WS-THR-01)
//   - Order        POST /orders  (place_order usecase end-to-end de do latency)
//   - Customer     /api/v1/backoffice/customers (09-22: CRUD + 6 route phu, envelope §1.3)
//   - Loan         /api/v1/backoffice/loans (Phase 14 / EPC-10, 14-06: REST + envelope §1.3)
//
// Production wiring duoc ghi nhan cho 10-05 / UNIFY.
package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	deliveryhttp "fcom-trading-platform/internal/delivery/http"
	"fcom-trading-platform/internal/delivery/ws"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/marketdata"
	"fcom-trading-platform/internal/infrastructure/persistence"
	"fcom-trading-platform/internal/infrastructure/postgres"
	"fcom-trading-platform/internal/infrastructure/sact"
	"fcom-trading-platform/internal/infrastructure/security"
	appsec "fcom-trading-platform/internal/security"
	"fcom-trading-platform/internal/usecase/bot"
	"fcom-trading-platform/internal/usecase/copy"
	"fcom-trading-platform/internal/usecase/customer"
	"fcom-trading-platform/internal/usecase/loan"
	"fcom-trading-platform/internal/usecase/order"
	"fcom-trading-platform/internal/usecase/param"
	"fcom-trading-platform/internal/usecase/permission"
	"fcom-trading-platform/internal/usecase/risk"
	"fcom-trading-platform/internal/usecase/spread"
	systemadmin "fcom-trading-platform/internal/usecase/system_admin"
	migrationfiles "fcom-trading-platform/migrations"
)

// ---------- Dev-only adapters (khong phai production) ----------

// devRiskValidator bỏ qua risk de load test (not production).
type devRiskValidator struct{}

func (devRiskValidator) ValidatePreTradeRisk(context.Context, *entity.Order, *entity.SubAccount, *entity.Contract) error {
	return nil
}

// devFIXClient mo phong dien FIX 35=D (khong dinh ket that).
type devFIXClient struct{ seq atomic.Int64 }

func (c *devFIXClient) SendNewOrderSingle(_ context.Context, _ *entity.Order) (string, error) {
	return fmt.Sprintf("MXV-DEV-%06d", c.seq.Add(1)), nil
}

func (c *devFIXClient) SendOrderCancelRequest(context.Context, *entity.Order) error { return nil }

// devEventPublisher no-op publisher (khong Kafka trong repo nay).
type devEventPublisher struct{}

func (devEventPublisher) PublishOrderPlaced(context.Context, *entity.Order) error { return nil }
func (devEventPublisher) PublishOrderRejected(context.Context, *entity.Order, string) error {
	return nil
}
func (devEventPublisher) PublishExecutionReport(context.Context, *entity.Order) error { return nil }
func (devEventPublisher) PublishOrderExecution(context.Context, *entity.Order) error  { return nil }
func (devEventPublisher) PublishOrderCanceled(context.Context, *entity.Order) error   { return nil }

// pgOwnershipFallback là ownership RAM cho bot/copy paper khi DB_HOST unset
// (16-05): mọi sub dev-seed thuộc 1 owner dev (user 9) — đủ cho paper demo,
// không thay guard thật khi có PG (chỉ dùng nhánh in-memory).
type pgOwnershipFallback struct{ subs []string }

func (f *pgOwnershipFallback) FindOwnershipBySubAccount(_ context.Context, sub string) (*port.InvestorOwnershipRecord, error) {
	for _, s := range f.subs {
		if s == sub {
			return &port.InvestorOwnershipRecord{UserID: 9, CustomerID: "CUS-DEV"}, nil
		}
	}
	return nil, port.ErrInvestorOwnershipNotFound
}

// ---------- Seed in-memory ----------

const (
	devSubPrefix = "045C10000"
	devContract  = "ZLEK25"
	// devCommodity là hàng hóa tham chiếu cho `devContract`. Tách thành hằng để
	// test không phải viết chuỗi `"ZLE"` rải rác (07-20: test đã từng xoá đúng
	// cặp mã này và làm sạch market watch của dev).
	devCommodity = "ZLE"
)

// seedSubs seeds subs

func seedSubs(subRepo *inmemory.InMemorySubAccountRepository) (subs []string) {
	ctx := context.Background()
	// 1,000 subs (dev) — đủ để spike 5,000 req/s dàn đều không chạm ngưỡng FRD-03
	// (50 lệnh/5s per sub ≈ 10 req/s; 1000 subs cho thừa biên).
	for i := 1; i <= 1000; i++ {
		no := fmt.Sprintf("%s%d-1", devSubPrefix, i)
		sub := &entity.SubAccount{
			SubAccountNo:    no,
			AccountNumber:   "045C100001",
			SubAccountType:  entity.SubAccountStandard,
			CashBalanceTVKD: decimal.RequireFromString("5000000000.0000"),
			CashBalanceMXV:  decimal.RequireFromString("3000000000.0000"),
			VersionID:       1,
			Status:          "ACTIVE",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		}
		_ = subRepo.Save(ctx, sub)
		subs = append(subs, no)
	}
	return subs
}

func seedContract(contractRepo *inmemory.InMemoryContractRepository) {
	_ = contractRepo.Save(context.Background(), &entity.Contract{
		ContractCode:    devContract,
		CommodityCode:   "ZLE",
		ContractName:    "Dau dau tuong ky han (dev load-test)",
		ExpiryMonth:     5,
		ExpiryYear:      2026,
		LastTradingDate: time.Now().AddDate(0, 2, 0),
		RefPrice:        decimal.RequireFromString("1040.5000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		FloorPrice:      decimal.RequireFromString("650.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		Status:          "ACTIVE",
		CreatedAt:       time.Now(),
	})
}

// seedMarketReference nap 1 commodity + 1 contract vao PostgreSQL (07-11 Task 2).
//
// Day KHONG phai du lieu san xuat. `commodities`/`contracts` la du lieu tham chieu
// hang hoa — thuc te den tu MXV. O day chi dam bao co gi de doc/demo, dung cung
// chinh sach voi `seedPermissionBasics` (09-13).
//
// VI SAO CAN (do tren PostgreSQL that `sact`, 2026-10-05): ca 2 bang deu RONG
// (0 dong) ⇒ khong co gi de hien thi. Va truoc 07-11 con chua co bang gia nao
// (`07_market_data_quotes.up.sql` la bang dau tien).
//
// Gia tri lay DUNG so cua `seedContract` ben tren de hai duong (RAM/PG) cung
// mot moc tham chieu — doi so giua chung moi nghia.
//
// IDEMPOTENT bang cach KIEM TRA TRUOC ROI MOI GHI, dung y `seedPermissionAdmin`:
// `SaveCommodity`/`SaveContract` dung `ON CONFLICT ... DO UPDATE ... WHERE
// version_id = $n` (optimistic lock), nen goi lai khong phai no-op ma tra loi
// concurrent modification. Phai bo qua khi da co.
// seedMarketQuote ghi 1 dong gia dev cho hop dong (07-12).
//
// Idempotent bang `ON CONFLICT (contract_code) DO NOTHING` — chay lai khong ghi de
// gia do nguoi van hanh da sua. Gia tri la HANG DEV, khong phai gia san.
func seedMarketQuote(ctx context.Context, pool *pgxpool.Pool, contractCode string) error {
	_, err := pool.Exec(ctx,
		`INSERT INTO contract_quotes (contract_code, last_price, bid_price, ask_price, volume)
		 VALUES ($1, 1040.5000, 1040.4000, 1040.6000, 0.0000)
		 ON CONFLICT (contract_code) DO NOTHING`,
		contractCode)
	return err
}

// 07-20 — `commodityCode`/`contractCode` là THAM SỐ, không hardcode. Lý do: test
// trước đây xoá `devContract`/`ZLE` để có điểm xuất phát sạch, mà `test-db.ps1`
// chạy sau mỗi lần restart backend ⇒ **chạy test là xoá sạch market watch dev**
// (đã tái hiện trên PG thật: restart → 1/1/1, chạy test → 0/0/0). Test nay gọi
// kèm mã fixture riêng và chỉ dọn fixture, không đụng dữ liệu dev.
func seedMarketReference(ctx context.Context, repo *postgres.PgProductConfigRepository, commodityCode, contractCode string) {
	// `min_price_step > 0` va `initial_margin_orig > 0` la CHECK cua bang
	// `commodities` ⇒ phai cho gia tri khac 0, khong de `decimal.Zero`.
	minStep := decimal.RequireFromString("0.00001")
	marginOrig := decimal.RequireFromString("12.0000")

	if _, err := repo.GetCommodity(ctx, commodityCode); err == nil {
		log.Printf("market_reference: commodity %s da co - bo qua seed", commodityCode)
	} else {
		if err := repo.SaveCommodity(ctx, &entity.CommodityConfig{
			CommodityCode:          commodityCode,
			CommodityName:          "Dau dau tuong ky han",
			CommodityGroup:         "AGRICULTURE",
			MinTickStep:            minStep,
			MarginOriginalCurrency: marginOrig,
			CurrencyCode:           "USD",
			ContractUnit:           "USD",
			PriceQuoteDesc:         "USD",
			Status:                 "ACTIVE",
			VersionID:              1,
		}); err != nil {
			log.Printf("market_reference: seed commodity that bai: %v", err)
		} else {
			log.Printf("market_reference: commodity %s da seed", commodityCode)
		}
	}

	if _, err := repo.GetContract(ctx, contractCode); err == nil {
		log.Printf("market_reference: contract %s da co - bo qua seed", contractCode)
		return
	}

	// `last_trading_date` NOT NULL ⇒ `LastTradingDay` bat buoc co (adapter tu
	// gan `last_trading_date <- last_trading_day`). Dung cung dich +2 thang voi
	// `seedContract` de hai duong khac nhau mot ngay han.
	lastTrading := time.Now().AddDate(0, 2, 0)
	if err := repo.SaveContract(ctx, &entity.ContractConfig{
		CommodityCode:   commodityCode,
		ContractCode:    contractCode,
		ContractName:    "Dau dau tuong ky han (dev load-test)",
		LastTradingDay:  &lastTrading,
		ExpiryMonth:     5,
		ExpiryYear:      2026,
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		FloorPrice:      decimal.RequireFromString("650.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		Status:          "ACTIVE",
		VersionID:       1,
	}); err != nil {
		log.Printf("market_reference: seed contract that bai: %v", err)
		return
	}
	log.Printf("market_reference: contract %s da seed (reference_price=1040.5000)", contractCode)

	// 07-12: `contract_quotes` mới tạo ở 07-11 nên còn rỗng — không có dòng thì
}

// seedPermissionBasics nap 1 group ACTIVE + 1 admin cho dev-server (09-13).
//
// Day KHONG phai du lieu san xuat: giong INITIAL_USERS của frontend — mở lên
// là có gì để bấm. DB thật là nơi lưu bản ghi chính thức (09_08 + 09_13).
func seedPermissionBasics(svc *permission.PermissionService) {
	ctx := context.Background()
	g, err := svc.CreateFunctionalGroup(ctx, permission.CreateFunctionalGroupRequest{
		GroupCode: "GRP_TRADING_OPS", GroupName: "Vận hành giao dịch (dev)",
		Description: "Nhóm mẫu cho dev-server", MakerID: "DEV-MAKER-01",
	})
	if err != nil {
		return
	}
	_ = svc.ApproveFunctionalGroup(ctx, g.ID, "DEV-CHECKER-01")
	u, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: "gdv_an", FullName: "Nguyen Van An", Email: "an.nguyen@fcom.vn",
		Phone: "0901234567", Role: entity.UserRoleMaker,
		StaffCode: "NV001", AccountCode: "0002", CCCD: "45045", CreatorID: "DEV-MAKER-01",
	})
	if err != nil {
		return
	}
	_ = svc.AssignFunctionalGroupsToUser(ctx, u.ID, []string{g.ID}, "DEV-CHECKER-01")
	// 09-15: thêm 1 group PENDING để UI có nút Duyệt/Từ chối mà bấm.
	// Ngủ 2ms: ID sinh từ đồng hồ, tránh trùng tick với group trên (dev-only).
	time.Sleep(2 * time.Millisecond)
	_, _ = svc.CreateFunctionalGroup(ctx, permission.CreateFunctionalGroupRequest{
		GroupCode: "GRP_CASH_OPS", GroupName: "Vận hành tiền (dev)",
		Description: "Nhóm mẫu chờ duyệt", MakerID: "DEV-MAKER-01",
	})
}

// seedPermissionPostgres nhập nhóm dev thẳng vào Postgres để FK của
// user_functional_groups luôn thỏa. Nhóm tạo qua API vẫn còn in-memory theo
// option-a nên chưa gán được cho tới plan sau.
func seedPermissionPostgres(ctx context.Context, pgRepo *postgres.PgPermissionRepository, svc *permission.PermissionService) {
	now := time.Now().UTC()
	checker := "DEV-CHECKER-01"
	active := &entity.FunctionalGroup{
		ID:          "fg_dev_trading_ops",
		GroupCode:   "GRP_TRADING_OPS",
		GroupName:   "Vận hành giao dịch (dev)",
		Description: "Nhóm mẫu cho dev-server",
		Status:      entity.StatusActive,
		MakerID:     "DEV-MAKER-01",
		CheckerID:   &checker,
		ApprovedAt:  &now,
		CreatedAt:   now,
		UpdatedAt:   now,
		VersionID:   1,
	}
	if err := pgRepo.SeedFunctionalGroup(ctx, active); err != nil {
		log.Fatalf("permission seed: cannot seed active group: %v", err)
	}

	existing, err := pgRepo.GetUserByUsername(ctx, "gdv_an")
	if err != nil && !strings.Contains(err.Error(), "not found") {
		log.Fatalf("permission seed: cannot check dev user: %v", err)
	}
	if err != nil {
		created, err := svc.CreateUser(ctx, permission.CreateUserRequest{
			Username: "gdv_an", FullName: "Nguyen Van An", Email: "an.nguyen@fcom.vn",
			Phone: "0901234567", Role: entity.UserRoleMaker,
			StaffCode: "NV001", AccountCode: "0002", CCCD: "45045", CreatorID: "DEV-MAKER-01",
		})
		if err != nil {
			log.Fatalf("permission seed: cannot create dev user: %v", err)
		}
		existing = created
	}
	if err := pgRepo.AssignFunctionalGroupsToUser(ctx, existing.ID, []string{active.ID}, "DEV-CHECKER-01"); err != nil {
		log.Fatalf("permission seed: cannot assign dev group: %v", err)
	}

	pending := &entity.FunctionalGroup{
		ID:          "fg_dev_cash_ops",
		GroupCode:   "GRP_CASH_OPS",
		GroupName:   "Vận hành tiền (dev)",
		Description: "Nhóm mẫu chờ duyệt",
		Status:      entity.StatusPending,
		MakerID:     "DEV-MAKER-01",
		CreatedAt:   now,
		UpdatedAt:   now,
		VersionID:   1,
	}
	if err := pgRepo.SeedFunctionalGroup(ctx, pending); err != nil {
		log.Fatalf("permission seed: cannot seed pending group: %v", err)
	}
}

// adminSeedConfig giữ thông tin seed admin đọc từ env (09-17-FIX).
type adminSeedConfig struct {
	Username string
	Password string
	FullName string
}

// adminSeedConfigFromEnv đọc BACKOFFICE_ADMIN_* từ env.
// dbMode=false (in-memory, DB_HOST unset) ⇒ skip=true, không lỗi để giữ nguyên
// dev flow cũ. Không bao giờ trả password về log — caller chỉ log tên biến.
func adminSeedConfigFromEnv(dbMode bool) (cfg adminSeedConfig, skip bool, err error) {
	if !dbMode {
		return adminSeedConfig{}, true, nil
	}
	username := strings.TrimSpace(os.Getenv("BACKOFFICE_ADMIN_USERNAME"))
	password := os.Getenv("BACKOFFICE_ADMIN_PASSWORD")
	fullName := strings.TrimSpace(os.Getenv("BACKOFFICE_ADMIN_FULL_NAME"))
	var missing []string
	if username == "" {
		missing = append(missing, "BACKOFFICE_ADMIN_USERNAME")
	}
	if strings.TrimSpace(password) == "" {
		missing = append(missing, "BACKOFFICE_ADMIN_PASSWORD")
	}
	if len(missing) > 0 {
		return adminSeedConfig{}, false, fmt.Errorf("missing required admin seed env: %s", strings.Join(missing, ", "))
	}
	if len([]rune(password)) < 8 {
		return adminSeedConfig{}, false, fmt.Errorf("BACKOFFICE_ADMIN_PASSWORD must be at least 8 characters")
	}
	if fullName == "" {
		fullName = username
	}
	return adminSeedConfig{Username: username, Password: password, FullName: fullName}, false, nil
}

// seedPermissionAdmin tạo admin bootstrap nếu chưa có; đã có thì bỏ qua và
// KHÔNG đụng password (tránh reset mật khẩu đã đổi qua API mỗi lần reboot).
func seedPermissionAdmin(ctx context.Context, pgRepo *postgres.PgPermissionRepository, svc *permission.PermissionService, cfg adminSeedConfig) {
	if _, err := pgRepo.GetUserByUsername(ctx, cfg.Username); err == nil {
		log.Printf("permission seed: admin %q already exists — skipping (password untouched)", cfg.Username)
		return
	} else if !strings.Contains(err.Error(), "not found") {
		log.Fatalf("permission seed: cannot check admin user: %v", err)
	}
	created, err := svc.CreateUser(ctx, permission.CreateUserRequest{
		Username: cfg.Username, FullName: cfg.FullName,
		Email: cfg.Username + "@fcom.local", Role: entity.UserRoleAdmin,
		Status: entity.StatusActive, CreatorID: "BOOTSTRAP",
	})
	if err != nil {
		log.Fatalf("permission seed: cannot create admin user: %v", err)
	}
	hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, cfg.Password)
	if err != nil {
		log.Fatalf("permission seed: cannot hash admin password: %v", err)
	}
	created.PasswordHash = hash
	if err := pgRepo.UpdateUser(ctx, created); err != nil {
		log.Fatalf("permission seed: cannot store admin password hash: %v", err)
	}
	log.Printf("permission seed: admin %q created", cfg.Username)
}

// investorSeedConfig giữ thông tin seed tài khoản dev đọc từ env (07-14).
type investorSeedConfig struct {
	Username string
	Password string
	Email    string
}

// investorSeedConfigFromEnv đọc INVESTOR_DEV_* từ env.
// Thiếu biến ⇒ skip=true, KHÔNG lỗi và KHÔNG seed tài khoản mặc định (fail-closed).
// Không bao giờ trả password về log — caller chỉ log tên biến.
func investorSeedConfigFromEnv(dbMode bool) (cfg investorSeedConfig, skip bool) {
	if !dbMode {
		return investorSeedConfig{}, true
	}
	username := strings.TrimSpace(os.Getenv("INVESTOR_DEV_USERNAME"))
	password := os.Getenv("INVESTOR_DEV_PASSWORD")
	email := strings.TrimSpace(os.Getenv("INVESTOR_DEV_EMAIL"))
	if username == "" || strings.TrimSpace(password) == "" {
		log.Printf("investor seed: thiếu INVESTOR_DEV_USERNAME/INVESTOR_DEV_PASSWORD — bỏ qua (không seed tài khoản mặc định)")
		return investorSeedConfig{}, true
	}
	if email == "" {
		email = username + "@fcom.local"
	}
	return investorSeedConfig{Username: username, Password: password, Email: email}, false
}

// seedInvestorDev tạo tài khoản dev nếu chưa có; đã có thì bỏ qua và KHÔNG đụng
// password (tránh reset mật khẩu đã đổi qua API mỗi lần reboot) — đúng ý
// `seedPermissionAdmin`.
func seedInvestorDev(ctx context.Context, repo *postgres.PgInvestorAuthRepository, cfg investorSeedConfig) {
	if _, err := repo.GetByUsername(ctx, cfg.Username); err == nil {
		log.Printf("investor seed: %q already exists — skipping (password untouched)", cfg.Username)
		return
	}
	hash, err := permission.NewBcryptPasswordHasher(0).HashPassword(ctx, cfg.Password)
	if err != nil {
		log.Fatalf("investor seed: cannot hash password: %v", err)
	}
	id, err := repo.Create(ctx, &entity.User{
		Username: cfg.Username, PasswordHash: hash, Email: cfg.Email,
		Status: entity.StatusActive,
	})
	if err != nil {
		log.Fatalf("investor seed: cannot create dev user: %v", err)
	}
	log.Printf("investor seed: %q created (user_id=%d)", cfg.Username, id)
}

// seedLoanProduct nap cau hinh san pham vay ky quy cho moi truong DEV.
//
// Day KHONG phai du lieu san xuat: mau so san pham, lai suat va ky han la thong
// so cua HDTD va phai duoc phe duyet, khong duoc hardcode vao binary. O day chi
// can MOT ban ghi de Backoffice co gi de hien thi; DB that la noi luu ban ghi
// chinh thuc (migration 000010).
func seedLoanProduct(productRepo *inmemory.InMemoryLoanProductRepository) {
	_ = productRepo.Save(context.Background(), &entity.LoanProduct{
		ProductCode:     "VAY_KQ01",
		ProductName:     "Vay ky quy tieu chuan (dev)",
		AnnualRate:      decimal.RequireFromString("0.120000"),
		MinAmount:       decimal.RequireFromString("1000000.0000"),
		MaxAmount:       decimal.RequireFromString("1000000000.0000"),
		TenorDays:       90,
		DayCountBasis:   entity.DayCountBasisACT365,
		RepaymentMethod: entity.RepaymentMethodBullet,
		Status:          "ACTIVE",
		MakerID:         "DEV-MAKER-01",
		VersionID:       1,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	})
}

// ---------- Order HTTP handler ----------

type placeOrderRequest struct {
	ClientOrderID string `json:"client_order_id"`
	SubAccountNo  string `json:"sub_account_no"`
	ContractCode  string `json:"contract_code"`
	Side          string `json:"side"`
	OrderType     string `json:"order_type"`
	Price         string `json:"price"` // decimal string — money khong bao gio float
	Quantity      int64  `json:"quantity"`
}

type orderHandler struct{ uc *order.PlaceOrderUseCase }

func (h *orderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req placeOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	// Input validation (A03/A07): định danh whitelist + money luôn decimal (Rule #1).
	if err := appsec.ValidateID(req.ClientOrderID); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid client_order_id")
		return
	}
	if err := appsec.ValidateID(req.SubAccountNo); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid sub_account_no")
		return
	}
	if err := appsec.ValidateID(req.ContractCode); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid contract_code")
		return
	}

	price, err := appsec.ValidateAmount(req.Price)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "price phai la decimal string")
		return
	}

	input := order.PlaceOrderInput{
		ClientOrderID: req.ClientOrderID,
		SubAccountNo:  strings.TrimSpace(req.SubAccountNo),
		ContractCode:  strings.TrimSpace(req.ContractCode),
		Side:          entity.OrderSide(strings.ToUpper(req.Side)),
		OrderType:     entity.OrderType(strings.ToUpper(req.OrderType)),
		Price:         price,
		Quantity:      req.Quantity,
	}

	out, err := h.uc.Execute(r.Context(), input)
	if err != nil {
		if errors.Is(err, order.ErrOrderSpam) {
			// FRD-03: >50 đặt/hủy trong 5s từ 1 tiểu khoản → tạm khóa 15 phút.
			writeErr(w, http.StatusTooManyRequests, err.Error())
			return
		}
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"data":    out.Order,
	})
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   msg,
	})
}

// ---------- main ----------

func main() {
	httpPort := envOr("FCOM_PORT", "8080")
	wsMaxConns := envIntOr("WS_MAX_CONNS", 60000)
	streamIntervalMS := envIntOr("WS_STREAM_INTERVAL_MS", 100)

	// 07-22: chon nguon gia bang config MARKET_DATA_SOURCE (pg|fix|mock|sact).
	// Key VANG thi mac dinh "pg" (giu hanh vi hom nay); key CO nhung rong/la
	// thi fail-fast o day — KHONG bao gio im lang roi ve mock hay synthetic.
	marketCfg, marketCfgErr := marketdata.LoadMarketConfig(os.LookupEnv)
	if marketCfgErr != nil {
		log.Fatalf("marketdata config: %v", marketCfgErr)
	}

	// Deps in-memory
	subRepo := inmemory.NewInMemorySubAccountRepository()
	contractRepo := inmemory.NewInMemoryContractRepository()
	orderRepo := inmemory.NewInMemoryOrderRepository()
	subs := seedSubs(subRepo)
	seedContract(contractRepo)

	// Order usecase (dev adapters) — có FRD-03 OrderSpamGuard (nil-safe variadic, giữ
	// backward-compat với các consumer 6 tham số trong test infra/fix).
	spamGuard := order.NewOrderSpamGuard(order.WithAlert(func(sub string, count int) {
		log.Printf("RISK ALERT [FRD-03] sub_account=%s orders_in_5s=%d — placement suspended 15m", sub, count)
	}))
	orderUC := order.NewPlaceOrderUseCase(
		subRepo,
		contractRepo,
		orderRepo,
		devRiskValidator{},
		&devFIXClient{},
		devEventPublisher{},
		spamGuard,
	)

	// Customer (09-22): construction moved below the DB block so the PG
	// adapter can be selected when DB_HOST is set. RAM default otherwise.

	// Loan (Phase 14 / EPC-10) — 3 use case dung chung mot bo repo in-memory.
	// `cashTxRepo` tach rieng khoi `subRepo` vi so phai tach hai loai giao dich
	// (giao dich TIEN MAT cua TVKD vs. dong so phai sinh) trong mot bang duy nhat.
	loanProductRepo := inmemory.NewInMemoryLoanProductRepository()
	loanFacilityRepo := inmemory.NewInMemoryLoanFacilityRepository()
	loanTxRepo := inmemory.NewInMemoryLoanTransactionRepository()
	cashTxRepo := inmemory.NewInMemoryCashTransactionRepository()
	seedLoanProduct(loanProductRepo)
	loanGuard := security.NewRBACGuard(nil)
	loanHandler := deliveryhttp.NewLoanHandler(
		loan.NewOriginationService(loanProductRepo, loanFacilityRepo, loanTxRepo, subRepo, cashTxRepo, loanGuard),
		loan.NewServicingService(loanFacilityRepo, loanTxRepo, subRepo, cashTxRepo, loanGuard),
		loan.NewCreditRiskService(loanFacilityRepo, loanTxRepo),
	)

	// Users (Phase 9 / EPC-06, 09-17→09-21) — aggregate users-nhóm dùng Postgres khi
	// DB_HOST được đặt; phần còn lại vẫn in-memory và được log rõ bên dưới.
	permMemRepo := persistence.NewInMemPermissionRepository()
	var permRepo persistence.PermissionRepository = permMemRepo
	var pgUserRepo *postgres.PgPermissionRepository
	var dbPool *pgxpool.Pool
	var readinessCheck func(context.Context) error
	if dbHost := envOr("DB_HOST", ""); dbHost != "" {
		dbCfg := postgres.ConfigFromEnv()
		var err error
		dbPool, err = postgres.Connect(context.Background(), dbCfg)
		if err != nil {
			log.Fatalf("permission: cannot connect PostgreSQL at %s: %v", dbCfg.Host, err)
		}
		if err := postgres.Migrate(context.Background(), dbPool, migrationfiles.FS); err != nil {
			dbPool.Close()
			log.Fatalf("permission: PostgreSQL migration failed: %v", err)
		}
		defer dbPool.Close()
		pgUserRepo = postgres.NewPgPermissionRepository(dbPool)
		// 09-21: aggregate đã đủ 34/34 method trên Postgres nên bỏ composite;
		// không còn method nào rơi về RAM khi restart.
		permRepo = pgUserRepo
		readinessCheck = dbPool.Ping
		log.Printf("permission: PostgreSQL enabled host=%s db=%s; aggregate users-nhom, functional-group, functional_permissions, careby, user_permissions, effective-permissions, matrix deu persistent", dbCfg.Host, dbCfg.Database)
	} else {
		log.Printf("permission: DB_HOST unset — running IN-MEMORY (data not persisted)")
	}
	// Giữ tham chiếu tới guard để `SetAuditLogger` gắn WORM logger sau khi có
	// `dbPool` (09-28) — xem ghi chú ở `RBACGuard.SetAuditLogger`.
	permGuard := security.NewRBACGuard(nil)
	permService := permission.NewPermissionService(permRepo, permGuard)
	if envOr("DB_HOST", "") == "" {
		// Seed 1 group ACTIVE + 1 admin để dev-server mở lên là có dữ liệu mẫu
		// như INITIAL_USERS của frontend.
		seedPermissionBasics(permService)
	} else if pgUserRepo != nil {
		// 09-17-FIX: kiểm tra env admin TRƯỚC khi seed bất kỳ gì để thiếu
		// env thì fail fast sạch, không để lại DB seed nửa vời.
		adminCfg, skipAdmin, err := adminSeedConfigFromEnv(true)
		if err != nil {
			log.Fatalf("permission seed: %v", err)
		}
		seedPermissionPostgres(context.Background(), pgUserRepo, permService)
		if !skipAdmin {
			seedPermissionAdmin(context.Background(), pgUserRepo, permService, adminCfg)
		}
		// 09-49: 2 tài khoản demo MAKER + CHECKER để verify thật luồng
		// maker-checker (09-47/09-48). Thiếu env ⇒ bỏ qua, không lỗi.
		if demoCfg, skipDemo, demoErr := demoUserSeedConfigFromEnv(true); demoErr != nil {
			log.Fatalf("demo backoffice seed: %v", demoErr)
		} else if !skipDemo {
			seedDemoBackofficeUsers(context.Background(), pgUserRepo, permService, demoCfg)
		}
		// 07-14: tài khoản dev cho nhà đầu tư (bảng `users`) — fail-closed khi thiếu
		// env (không seed tài khoản mặc định, không crash).
		if investorCfg, skipInvestor := investorSeedConfigFromEnv(true); !skipInvestor {
			seedInvestorDev(context.Background(), postgres.NewPgInvestorAuthRepository(dbPool), investorCfg)
		}
		// 07-16: chuỗi FK phía investor (customers → trading_accounts →
		// sub_accounts → cash_balances/cash_transactions →
		// customer_bank_accounts). Chạy NGAY SAU seedInvestorDev vì bước đầu tra
		// `users.username` — thiếu user thì cả chuỗi bị bỏ qua. Fail-closed như
		// 07-14: thiếu env ⇒ không seed gì. Xem `dev_seed_chain.go`.
		if chainCfg, skipChain := devChainConfigFromEnv(true); !skipChain {
			seedDevChain(context.Background(), dbPool, chainCfg)
		}
	}
	userHandler := deliveryhttp.NewUserHandler(permService)
	groupsHandler := deliveryhttp.NewGroupsHandler(permService)
	// Customer (09-22): PG adapter khi có DB (sống sót restart), RAM khi
	// in-memory. MockEventPublisher/MockMXVClient giữ nguyên theo Fact 10.
	var custRepo port.CustomerRepository = inmemory.NewInMemoryCustomerRepository()
	if pgUserRepo != nil && dbPool != nil {
		custRepo = postgres.NewPgCustomerRepository(dbPool)
		custCfg := postgres.ConfigFromEnv()
		log.Printf("customer: PostgreSQL enabled host=%s db=%s; aggregate customers + 5 bang phu persistent", custCfg.Host, custCfg.Database)
	} else {
		log.Printf("customer: DB_HOST unset - running IN-MEMORY (data not persisted)")
	}
	// `custGuard` giữ tham chiếu để gắn WORM logger sau (09-28) — xem
	// `RBACGuard.SetAuditLogger`.
	custGuard := security.NewRBACGuard(nil)
	// 09-54: CustomerService cần sub_accounts từ PG khi DB bật (detail tab
	// "Tiểu khoản giao dịch" — ListByCustomerID). `subRepo` in-memory seed
	// không có CustomerID nên tab luôn rỗng. Order/loan/copy giữ in-memory.
	var custSubRepo port.SubAccountRepository = subRepo
	if dbPool != nil {
		custSubRepo = postgres.NewPgSubAccountRepository(dbPool)
	}
	custService := customer.NewCustomerService(
		custRepo,
		custSubRepo,
		custGuard,
		&customer.MockEventPublisher{},
		&customer.MockMXVClient{},
	)
	custHandler := deliveryhttp.NewCustomerHandler(custService)
	// 09-54: đảm bảo thư mục upload tồn tại khi boot (multipart → disk).
	if err := os.MkdirAll(filepath.Join(".", "data", "uploads", "customers"), 0o755); err != nil {
		log.Printf("customer: cannot create upload dir: %v", err)
	}

	// ── 09-28: Audit trail (chuỗi băm bất biến) ────────────────────────────
	//
	// Trước đây `audit_logs` có bảng (từ `000003`) nhưng **không có adapter nào**
	// và `main.go` truyền `nil` cho cả 3 `NewRBACGuard(...)` ⇒ mọi vi phạm SEV-1
	// của RBAC/SoD bị `logViolation` vứt đi im lặng, bảng luôn rỗng.
	//
	// `ChainAuditLogger` là lớp nối duy nhất giữa `RBACGuard` (tầng hạ tầng) và
	// `HashChainService` (tầng domain); nó **không tự tính hash** — `AppendLog` đã
	// lo việc đó. Xem `internal/infrastructure/security/chain_audit_logger.go`.
	//
	// Đặt ở đây (sau khi `dbPool` sẵn sàng) vì `loanGuard`/`permService`/
	// `custService` ở trên đã dựng với logger nil; chúng chỉ dùng logger để ghi
	// vi phạm nên guard **trỏ cùng một** instance sau khi dựng ở đây.
	auditMemRepo := inmemory.NewInMemoryAuditTrailRepository()
	var auditTrailRepo port.AuditTrailRepository = auditMemRepo
	if dbPool != nil {
		auditTrailRepo = postgres.NewPgAuditTrailRepository(dbPool)
		auditCfg := postgres.ConfigFromEnv()
		log.Printf("security: PostgreSQL enabled host=%s db=%s; audit_logs persistent "+
			"(hash chain SHA-256, WORM retention 5 nam)", auditCfg.Host, auditCfg.Database)
	} else {
		log.Printf("security: DB_HOST unset - audit trail IN-MEMORY (khong phai WORM, mat khi restart)")
	}
	auditLogger, err := security.NewChainAuditLogger(auditTrailRepo)
	if err != nil {
		// Không fallback im lặng: mất audit trail là mất dấu vết tuân thủ. Chặn
		// khởi động thành công với log thiếu kiểm toán là cách sai.
		log.Fatalf("khong khoi dong duoc audit logger: %v", err)
	}
	// Gắn lại logger vào các guard đã dựng với nil.
	loanGuard.SetAuditLogger(auditLogger)
	permGuard.SetAuditLogger(auditLogger)
	custGuard.SetAuditLogger(auditLogger)
	// 09-46: guard cho nhóm `params/*` (đường ghi PUT/DELETE — `writeGated`).
	// Cùng pattern loan/perm/cust: dựng với nil rồi gắn WORM logger tại đây
	// ⇒ vi phạm vai trò ghi tham số cũng vào chuỗi audit SEV-1.
	paramsGuard := security.NewRBACGuard(nil)
	paramsGuard.SetAuditLogger(auditLogger)

	// Orders/Operations (09-24): PG adapter khi co DB (song sot restart),
	// RAM khi in-memory. Duong nong FIX (`POST /orders`, orderUC tren
	// core `orders` RAM) giu nguyen — khong mot dong hanh vi doi.
	orderBrokerRepo := port.OrderRepository(inmemory.NewInMemoryOrderRepository())
	opsRepo := port.OperationsRepository(inmemory.NewInMemoryOperationsRepository())
	if pgUserRepo != nil && dbPool != nil {
		orderBrokerRepo = postgres.NewPgOrderRepository(dbPool, orderRepo)
		opsRepo = postgres.NewPgOperationsRepository(dbPool)
		opsCfg := postgres.ConfigFromEnv()
		log.Printf("orders/ops: PostgreSQL enabled host=%s db=%s; broker_orders family + 6 bang van hanh persistent", opsCfg.Host, opsCfg.Database)
	} else {
		log.Printf("orders/ops: DB_HOST unset - running IN-MEMORY (data not persisted)")
	}

	// System admin + params (09-25 Task 2/3/4): PostgreSQL khi co DB (song sot
	// restart), RAM khi in-memory.
	//
	// CHINH SACH CHONG DOC HAI NGUON (09-25 Fact 7 / AC-4): adapter la delegate
	// thang, KHONG fallback ve RAM. 8/10 aggregate tham so quyet dinh chinh sach
	// tai chinh; neu PG va RAM cung ton tai, mot thay doi tren UI co the co
	// hieu luc luc khong. `PgProductConfigRepository` tra `errSchemaDrift` cho 3
	// aggregate bi chan (commodities/contracts/account_types — xem 09-27-PLAN.md)
	// thay vi im lang tra gia tri seed.
	sysAdminRepo := port.SystemAdminRepository(inmemory.NewInMemorySystemAdminRepository())
	productConfigRepo := persistence.ProductConfigRepository(persistence.NewInMemoryProductConfigRepository())
	// Hoist ra ngoài `if`: cả 3 nhóm (system_admin, params, risk) đều log cùng
	// host/db. Gọi `ConfigFromEnv()` lần thứ hai chỉ để log là thừa.
	pgCfg := postgres.ConfigFromEnv()
	if pgUserRepo != nil && dbPool != nil {
		sysAdminRepo = postgres.NewPgSystemAdminRepository(dbPool)
		// Giữ 1 instance: seed và handler phải dùng CÙNG adapter, không tạo
		// thêm instance thứ hai chỉ để ghi dữ liệu tham chiếu.
		pgProductConfig := postgres.NewPgProductConfigRepository(dbPool)
		productConfigRepo = pgProductConfig
		// 07-11 Task 2: `commodities`/`contracts` rong 0 dong ⇒ khong co gi de
		// doc. Chi nap o che do PostgreSQL; nhanh in-memory van dung
		// `seedContract` cho load-test.
		seedMarketReference(context.Background(), pgProductConfig, devCommodity, devContract)

		// 07-12: `contract_quotes` mới tạo ở 07-11 nên còn rỗng — không có dòng thì
		// không có gì để phát qua WebSocket. Ghi 1 dòng giá dev quanh `reference_price`.
		//
		// Đây là HẰNG DEV, không phải giá sàn: quyết định D2 chọn nguồn là PostgreSQL,
		// giá hiển thị là giá trong DB. `ON CONFLICT DO NOTHING` để chạy lại không ghi đè
		// giá mà người vận hành đã sửa.
		if err := seedMarketQuote(context.Background(), dbPool, devContract); err != nil {
			log.Printf("market_quote: seed giá that bai: %v", err)
		} else {
			log.Printf("market_quote: %s co dong gia trong contract_quotes", devContract)
		}
		log.Printf("system_admin: PostgreSQL enabled host=%s db=%s; branches, trading_calendar, message_templates, system_sessions persistent", pgCfg.Host, pgCfg.Database)
		log.Printf("params: PostgreSQL enabled host=%s db=%s; system_parameters, currency_exchange_rates, trading_members, margin/limit baskets, fee_schedules, approval_transactions persistent (3 aggregate bi chan schema drift: xem 09-27)", pgCfg.Host, pgCfg.Database)
	} else {
		log.Printf("system_admin/params: DB_HOST unset - running IN-MEMORY (data not persisted)")
	}
	// Risk (09-26 Task 1): PostgreSQL khi co DB, RAM khi in-memory. Cùng chính
	// sách delegate-thang/KHONG-fallback voi system_admin + params (09-25 Fact 7).
	riskRepo := port.RiskRepository(inmemory.NewInMemoryRiskRepository())
	if pgUserRepo != nil && dbPool != nil {
		riskRepo = postgres.NewPgRiskRepository(dbPool)
		log.Printf("risk: PostgreSQL enabled host=%s db=%s; account_risk_status, margin_violations, pending_orders_for_cancel, positions_for_force_close persistent", pgCfg.Host, pgCfg.Database)
	} else {
		log.Printf("risk: DB_HOST unset - running IN-MEMORY (data not persisted)")
	}
	// Truyền guard CÓ audit logger: hai chỗ SoD của service này (duyệt/từ chối
	// chi nhánh) dùng nó chỉ để ghi vết SEV-1 — xem `logSoDBreach` (09-28).
	sysAdminService := systemadmin.NewSystemAdminService(sysAdminRepo, security.NewRBACGuard(auditLogger))
	adminHandler := deliveryhttp.NewAdminHandler(sysAdminService)
	// 09-47: dựng ProductConfigService TRỪNG guard có audit logger (đã Set ở
	// dòng 734) — SoD Checker ≠ Maker của luồng duyệt account-types đi qua
	// RBACGuard.EnforceSoD nên vi phạm được ghi SEV-1 WORM.
	paramsPCS := param.NewProductConfigService(productConfigRepo, paramsGuard)
	// 09-53: lane duyệt CUSTOMER 9999/9998/9997 — engine ApplyTransaction
	// cần repo KH; handler customers cần PCS để submit GD.
	paramsPCS.SetCustomerRepository(custRepo)
	// 09-68: lane DC01 — SubmitToMXV qua approval; checker approve → push MXV thật.
	paramsPCS.SetMXVSubmitter(custService)
	custHandler.SetApprovalService(paramsPCS)
	paramsHandler := deliveryhttp.NewParamsHandler(productConfigRepo, paramsGuard, paramsPCS)
	// Màn RBAC & Audit Trail: đọc chuỗi băm + xác thực toàn vẹn thật (09-28).
	// `auditChainSvc` dùng chung `auditTrailRepo` với `ChainAuditLogger` nên
	// đỉnh chuỗi mà endpoint báo là cùng chuỗi mà vi phạm SEV-1 được ghi vào.
	auditChainSvc, err := security.NewHashChainService(auditTrailRepo)
	if err != nil {
		log.Fatalf("khong khoi dong duoc hash chain service: %v", err)
	}
	securityHandler := deliveryhttp.NewSecurityHandler(auditTrailRepo, auditChainSvc)
	// `orderBrokerRepo` đã dùng cho `ordersHandler` — truyền chung để RiskService
	// hủy lệnh chờ ghi đúng nơi lệnh đang nằm (PG khi có DB).
	riskService := risk.NewRiskService(riskRepo, orderBrokerRepo)
	riskHandler := deliveryhttp.NewRiskHandler(riskService)
	ordersHandler := deliveryhttp.NewOrdersHandler(orderBrokerRepo)
	operationsHandler := deliveryhttp.NewOperationsHandler(opsRepo)

	// Auth (09-18/09-20): login/logout PUBLIC, các route users/groups qua
	// middleware bên dưới. Revocation store theo backend đang dùng: Postgres
	// khi có DB (sống sót restart), RAM khi in-memory (chết theo tiến trình).
	authIssuer := mustAuthIssuer()
	var revoker deliveryhttp.RevocationStore = persistence.NewInMemRevocationStore()
	if pgUserRepo != nil && dbPool != nil {
		revoker = postgres.NewPgRevocationStore(dbPool)
	}
	authHandler := deliveryhttp.NewAuthHandler(permService, authIssuer, revoker, 8*time.Hour)

	// WS Gateway
	throttle := ws.NewReconnectThrottle()
	wsGateway := ws.NewGateway(wsMaxConns, throttle, subs)
	wsGateway.SetStreamInterval(time.Duration(streamIntervalMS) * time.Millisecond)
	// 07-12: cam nguon gia THAT cho price stream. Truoc day gateway tu goi
	// `defaultPriceTick` (gia bien 1040.5000) cho moi subscriber. Nay refresher doc
	// theo nguon MARKET_DATA_SOURCE moi 2 giay, gateway hoi theo tung symbol.
	// 07-22: chon nguon qua marketdata.NewSource (pg|mock; sact/fix fail-closed).
	// Quy tac: pg + khong DB thi GIU NGUYEN synthetic nhu hom nay; nguon nao nap
	// lan dau that bai cung chi phat synthetic KEM log CANH BAO to — khong im lang.
	var pgQuoteRepo port.MarketQuotePort
	if dbPool != nil {
		pgQuoteRepo = postgres.NewPgMarketDataRepository(dbPool)
	}
	quoteSrc, srcErr := marketdata.NewSource(marketCfg.Source, marketCfg, pgQuoteRepo)
	if srcErr != nil {
		log.Fatalf("marketdata source %q: %v", marketCfg.Source, srcErr)
	}
	var quotePort port.MarketQuotePort
	if marketCfg.Source == marketdata.SourcePG && dbPool == nil {
		log.Printf("ws: DB_HOST unset — price stream van dung gia bien defaultPriceTick")
	} else {
		var ok bool
		quotePort, ok = quoteSrc.(port.MarketQuotePort)
		if !ok {
			log.Fatalf("marketdata source %q khong phuc vu Refresher/REST (thieu port.MarketQuotePort)", marketCfg.Source)
		}
	}
	if quotePort != nil {
		marketQuotes := marketdata.New(quotePort)
		// Nap mot lan ngay: tick dau tien phai co gia chu khong phai chuoi rong.
		if err := marketQuotes.Refresh(context.Background()); err != nil {
			log.Printf("ws: CANH BAO nguon gia %q nap lan dau that bai — dang phat gia rong/synthetic, ly do: %v", marketCfg.Source, err)
		} else {
			wsGateway.SetProvider(marketQuotes.Tick)
			go marketQuotes.Run(context.Background(), 2*time.Second, func(err error) {
				log.Printf("ws: CANH BAO nguon gia %q nap that bai (van phuc vu cache cu): %v", marketCfg.Source, err)
			})
			log.Printf("ws: price stream doc tu nguon %q, nap moi 2s", marketCfg.Source)
			// 07-23: nguon co push (sact) tu chay overlay nen cap nhat cache
			// cua chinh no; poll van la authority. pg/mock khong implement
			// OverlayRunner nen dong nay la no-op voi chung.
			if runner, ok := quoteSrc.(marketdata.OverlayRunner); ok {
				go runner.RunOverlay(context.Background())
				log.Printf("ws: overlay push cua nguon %q da chay nen", marketCfg.Source)
			}
		}
	}

	mux := http.NewServeMux()
	mux.Handle("/ws", wsGateway)
	mux.Handle("/orders", &orderHandler{uc: orderUC})
	// Customer (09-22): CRUD + 6 route phụ, envelope §1.3, sau Bearer middleware.
	custHandler.Register(mux)
	// Loan dung envelope chuan cua fcom-api-endpoints-v2.md §1.3 — KHAC voi
	// `orderHandler`/`writeErr` o tren van dung `{success, data}`.
	loanHandler.Register(mux)
	// Orders/Operations (09-24) envelope §1.3: broker-orders + operations.
	// Duong nong `/orders` o tren giu nguyen `{success, data}`.
	ordersHandler.Register(mux)
	operationsHandler.Register(mux)
	// Admin/params (09-25 Task 4) envelope §1.3: chi nhanh, lich, template,
	// phien + 7 aggregate tham so. Qua Bearer middleware ben duoi.
	adminHandler.Register(mux)
	paramsHandler.Register(mux)
	securityHandler.Register(mux)
	// Risk (09-26 Task 2) envelope §1.3: trạng thái AF, vi phạm ký quỹ, lệnh
	// chờ hủy, vị thế buộc đóng. Qua Bearer middleware bên dưới.
	riskHandler.Register(mux)
	// Users (09-13) dung cùng envelope chuẩn.
	userHandler.Register(mux)
	// Groups (09-15) cùng prefix permission-groups, cùng envelope.
	groupsHandler.Register(mux)
	// Auth (09-18) login PUBLIC — middleware loại trừ prefix /auth/.
	authHandler.Register(mux)
	// Investor (07-14) login PUBLIC — `/api/v1/trading/*` không qua middleware
	// Bearer (chỉ prefix `/api/v1/backoffice/*` mới được bảo vệ). Chung
	// `authIssuer` với Backoffice — cùng định dạng token, phân biệt bằng `role`
	// trong token ("INVESTOR" vs ADMIN/CHECKER/MAKER). Xem cảnh báo ở Register.
	//
	// Chỉ đăng ký khi có PostgreSQL: bảng `users` không tồn tại ở chế độ
	// in-memory, nên để route 404 thay vì panic nil-pool — đúng hơn là trả 500 giả.
	if dbPool != nil {
		investorAuthHandler := deliveryhttp.NewInvestorAuthHandler(
			postgres.NewPgInvestorAuthRepository(dbPool),
			permission.NewBcryptPasswordHasher(0),
			authIssuer, 0)
		investorAuthHandler.Register(mux)
		// 07-35 "Login as SACT": verify credential SACT live rồi cấp token
		// INVESTOR như trên. Cần SACT_CLIENT_ID/SECRET — thiếu thì skip ồn ào,
		// không chặn login FCom (hai route độc lập).
		if sactCfg, err := sact.ConfigFromEnv(); err != nil {
			log.Printf("investor sact login: THIẾU SACT_CLIENT_ID/SECRET — /api/v1/trading/auth/login-sact không khả dụng (%v)", err)
		} else if sactAuth, err := sact.NewSACTAuth(sactCfg); err != nil {
			log.Printf("investor sact login: cấu hình SACT sai — /api/v1/trading/auth/login-sact không khả dụng (%v)", err)
		} else {
			deliveryhttp.NewSACTLoginHandler(
				sactAuth,
				postgres.NewPgInvestorAuthRepository(dbPool),
				authIssuer, 0).Register(mux)
			log.Printf("investor sact login: đăng ký /api/v1/trading/auth/login-sact — verify SACT live + upsert users + token INVESTOR")
		}
	} else {
		log.Printf("investor auth: DB_HOST unset — /api/v1/trading/auth/login không khả dụng (bảng `users` chỉ có trên PostgreSQL)")
	}
	// Market (07-13) giá investor PUBLIC-đọc nhưng vẫn kiểm Bearer — cùng posture
	// với WS handshake. 07-22: đăng ký khi có nguồn giá (pg + DB, hoặc mock
	// offline không cần PG); dùng chung `authIssuer` như login investor.
	if quotePort != nil {
		deliveryhttp.NewMarketHandler(
			quotePort,
			authIssuer).Register(mux)
		// 07-24: history cho chart khi nguồn có nến (sact proxy UDF, mock
		// deterministic). pg KHÔNG có bảng nến nên không implement
		// HistoryProvider — route vắng đúng hơn là 404 giả.
		if histProvider, ok := quotePort.(marketdata.HistoryProvider); ok {
			deliveryhttp.NewMarketHistoryHandler(
				histProvider,
				authIssuer).Register(mux)
			log.Printf("investor market history: đăng ký /api/v1/trading/market/history (nguồn %q)", marketCfg.Source)
		} else {
			log.Printf("investor market history: nguồn %q không có nến — /api/v1/trading/market/history không khả dụng", marketCfg.Source)
		}
		// 07-27: depth đa-level khi nguồn có DepthProvider (sact cache WS, mock
		// deterministic). pg KHÔNG có depth (contract_quotes 1 dòng/mã) — route
		// vắng đúng hơn là 404 giả, cùng posture history phía trên.
		if depthProvider, ok := quotePort.(marketdata.DepthProvider); ok {
			deliveryhttp.NewMarketDepthHandler(
				depthProvider,
				authIssuer).Register(mux)
			log.Printf("investor market depth: đăng ký /api/v1/trading/market/depth (nguồn %q)", marketCfg.Source)
		} else {
			log.Printf("investor market depth: nguồn %q không có depth — /api/v1/trading/market/depth không khả dụng", marketCfg.Source)
		}
		// 07-28: tape khớp lệnh khi nguồn có TranslogProvider (sact proxy
		// /datafeed/translog). pg KHÔNG có tape public — route vắng đúng hơn
		// là 404 giả, cùng posture history/depth phía trên.
		if translogProvider, ok := quotePort.(marketdata.TranslogProvider); ok {
			deliveryhttp.NewMarketTranslogHandler(
				translogProvider,
				authIssuer).Register(mux)
			log.Printf("investor market translog: đăng ký /api/v1/trading/market/translog (nguồn %q)", marketCfg.Source)
		} else {
			log.Printf("investor market translog: nguồn %q không có tape — /api/v1/trading/market/translog không khả dụng", marketCfg.Source)
		}
	} else {
		log.Printf("investor market: khong co nguon gia (pg thieu DB) — /api/v1/trading/market/quotes không khả dụng")
	}
	// Order API của nhà đầu tư (07-17). Endpoint **cố ý fail-closed**: guard sở
	// hữu tiểu khoản chạy thật, còn bước đặt lệnh trả 422 `ERR_TRADE_005` vì
	// `devRiskValidator` đang là no-op và `devFIXClient` chỉ trả mã giả — xem
	// `investor_order_handler.go` và checkpoint `decision:mức-thật-api-đặt-lệnh`
	// (option-b, 2026-10-06). KHÔNG đăng ký khi thiếu PG: guard cần đọc chuỗi
	// `sub_accounts → customers → users`.
	if dbPool != nil {
		deliveryhttp.NewInvestorOrderHandler(
			postgres.NewPgInvestorOwnershipRepository(dbPool),
			authIssuer).Register(mux)
		log.Printf("investor order: đăng ký /api/v1/trading/orders — guard sở hữu chạy thật, đặt lệnh trả 422 (chưa có risk thật / chưa nối MXV)")
		// 07-36: đặt lệnh thật qua SACT Gateway REST — route RIÊNG (không đè
		// route 07-17; trùng pattern là mux panic). Cần SACT_CLIENT_ID/SECRET
		// như login-sact — thiếu thì skip ồn ào.
		if sactCfg, err := sact.ConfigFromEnv(); err != nil {
			log.Printf("investor sact order: THIẾU SACT_CLIENT_ID/SECRET — /api/v1/trading/sact/orders không khả dụng (%v)", err)
		} else if sactAuth, err := sact.NewSACTAuth(sactCfg); err != nil {
			log.Printf("investor sact order: cấu hình SACT sai — /api/v1/trading/sact/orders không khả dụng (%v)", err)
		} else if sactOrder, err := sact.NewSACTOrderAdapter(sact.SACTOrderConfig{BaseURL: sactCfg.BaseURL}); err != nil {
			log.Printf("investor sact order: cấu hình SACT sai — /api/v1/trading/sact/orders không khả dụng (%v)", err)
		} else {
			authRepo := postgres.NewPgInvestorAuthRepository(dbPool)
			deliveryhttp.NewSACTOrderHandler(
				sactOrder,
				postgres.NewPgInvestorOwnershipRepository(dbPool),
				sactAuth,
				authIssuer,
				authRepo).Register(mux)
			log.Printf("investor sact order: đăng ký /api/v1/trading/sact/orders — LIMIT/MARKET DAY qua SACT Gateway (token từ login-sact)")
		}
	} else {
		log.Printf("investor order: DB_HOST unset — /api/v1/trading/orders không khả dụng (guard cần đọc chuỗi sở hữu trên PostgreSQL)")
	}
	// API đọc của nhà đầu tư (07-18): sao kê tiền, ngân hàng đã đăng ký, lịch sử đặt
	// lệnh, lịch sử khớp lệnh. Dùng CHUNG guard với API đặt lệnh (`authorizeInvestor`).
	// `PgOrderRepository`/`PgCustomerRepository` đã có sẵn 3 trong 4 phương thức đọc
	// (khảo sát 07-18 Fact 1) — chỉ truyền chung, KHÔNG viết lại.
	if dbPool != nil {
		// 07-19 (option-a): vị thế là **projection** của `order_matches`, nên phải
		// dựng lại lúc khởi động, sau khi seed. Không dựng thì bảng `positions` rỗng
		// và `/account` báo "chưa có vị thế" dù có khớp thật — đúng loại "màn trống
		// trong khi dữ liệu có".
		positionRepo := postgres.NewPgPositionRepository(dbPool)
		if n, err := positionRepo.RebuildFromMatches(context.Background()); err != nil {
			// Không chặn khởi động: đọc báo cáo khác vẫn dùng được. Nhưng phải nói
			// to, vì im lặng thì màn vị thế rỗng mà không ai biết vì sao.
			log.Printf("investor positions: KHONG dung duoc vi the tu order_matches: %v", err)
		} else {
			log.Printf("investor positions: da dung %d vi the tu order_matches "+
				"(nguon suy ra, khong phai du lieu nhap tay)", n)
		}

		deliveryhttp.NewTradingReadHandler(
			postgres.NewPgInvestorReportStore(
				postgres.NewPgTradingReadRepository(dbPool),
				orderBrokerRepo,
				custRepo,
				positionRepo),
			postgres.NewPgInvestorOwnershipRepository(dbPool),
			authIssuer).Register(mux)
		log.Printf("investor reports: đăng ký /api/v1/trading/reports/* — chỉ đọc, có guard sở hữu")
	} else {
		log.Printf("investor reports: DB_HOST unset — /api/v1/trading/reports/* không khả dụng")
	}
	// Bot + copy paper (Phase 16: 16-02 grid + 16-05 copy). Paper-only: dùng
	// chung orderUC dev (no-op risk) như load-test, ownership PG khi có DB
	// (guard sở hữu thật), RAM khi in-memory. Không chạm venue, không live.
	// Wiring từng defer từ 16-02 (quyết RAM-vs-PG chưa chốt) — nay chốt: PG
	// khi dbPool có, RAM khi không (cùng chính sách repo khác trong file).
	copyPlaceUC := order.NewPlaceOrderUseCase(
		subRepo,
		contractRepo,
		orderRepo,
		devRiskValidator{},
		&devFIXClient{},
		devEventPublisher{},
	)
	copyCancelUC := order.NewCancelOrderUseCase(orderRepo, &devFIXClient{}, devEventPublisher{})
	copyKill := bot.NewKillSwitch(orderRepo, copyCancelUC, nil)
	var copyOwnership port.InvestorOwnershipPort = &pgOwnershipFallback{subs: subs}
	if dbPool != nil {
		copyOwnership = postgres.NewPgInvestorOwnershipRepository(dbPool)
	}
	var copyMasters copy.MasterStore = copy.NewMemStores()
	var copySubs copy.SubStore
	var copyBroadcast copy.BroadcastStore
	var copyFills copy.FillStore
	if ms, ok := copyMasters.(*copy.MemStores); ok {
		copySubs, copyBroadcast, copyFills = ms, ms, ms
	}
	if dbPool != nil {
		pgCopy := copy.NewPgCopyStore(dbPool)
		copyMasters, copySubs, copyBroadcast, copyFills = pgCopy, pgCopy, pgCopy, pgCopy
		log.Printf("copy: PostgreSQL enabled; copy_masters/subscriptions/broadcasts persistent")
	} else {
		log.Printf("copy: DB_HOST unset — running IN-MEMORY (data not persisted)")
	}
	copySvc := copy.NewCopyService(copyMasters, copySubs, copyBroadcast, copyFills,
		copyPlaceUC, copyCancelUC, orderRepo, security.NewRBACGuard(nil), nil, 1, 1)
	deliveryhttp.NewBotHandler(copyPlaceUC, orderRepo, copyKill, copyOwnership, authIssuer).Register(mux)
	deliveryhttp.NewCopyHandler(copySvc, copyOwnership, authIssuer).Register(mux)

	// Trading-bots paper (16-21): instances + fills. PG khi dbPool có, RAM khi không
	// (cùng chính sách copy trong file — lệch PLAN fail-fast, giữ nhất quán runtime).
	var tbRepo port.TradingBotRepository = inmemory.NewInMemoryTradingBotRepository()
	if dbPool != nil {
		tbRepo = postgres.NewPgTradingBotRepository(dbPool)
		log.Printf("trading-bots: PostgreSQL enabled; trading_bot_instances/fills persistent")
	} else {
		log.Printf("trading-bots: DB_HOST unset — running IN-MEMORY (data not persisted)")
	}
	tbSvc := bot.NewTradingBotService(tbRepo, copyPlaceUC, orderRepo, copyKill)
	deliveryhttp.NewTradingBotHandler(tbSvc, copyOwnership, authIssuer).Register(mux)
	log.Printf("trading-bots: dang ky /api/v1/trading/trading-bots/* — paper-only")

	// Spread (EPC-11, 15-04): pair config maker-checker + dat cap paper + offset.
	var spreadPairs port.SpreadPairRepository = inmemory.NewInMemorySpreadPairRepository()
	var spreadAppr port.SpreadPairApprovalRepository = inmemory.NewInMemorySpreadPairApprovalRepository()
	spreadMgr := spread.NewSpreadManager(spreadPairs, copyPlaceUC, orderRepo)
	deliveryhttp.NewSpreadHandler(spreadPairs, spreadAppr, spreadMgr, copyOwnership, authIssuer).Register(mux)
	log.Printf("spread: dang ky /api/v1/trading/spread/* — pair config + dat cap paper + offset")

	log.Printf("bot/copy: đăng ký /api/v1/trading/bots/* + /api/v1/trading/copy/* — paper-only")

	// Health endpoints (Phase 17 / EPC-14, 17-01) cho K8s probes của 17-03.
	// Đi qua cùng middleware như mọi route — không bypass.
	mux.HandleFunc("GET /health/liveness", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	// 09-17: readiness kiểm tra Postgres thật khi DB_HOST được đặt.
	// Redis/Kafka vẫn chưa có adapter nên không đưa vào readiness.
	mux.HandleFunc("GET /health/readiness", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if readinessCheck != nil {
			checkCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := readinessCheck(checkCtx); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"status":"postgres_unavailable"}`))
				return
			}
		}
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	})

	addr := ":" + httpPort
	log.Printf("FCOM dev/load-test server listening on %s (ws://localhost%s/ws?sub=...&symbol=ZLEK25, POST %s/orders)", addr, addr, addr)
	log.Printf("WS: max_connections=%d stream_interval=%dms throttle=>10 reconnect/s -> 429 (TC-WS-THR-01)", wsMaxConns, streamIntervalMS)
	log.Printf("FRD-03: %d subs seeded; order spam guard 50/5s -> 429 + Risk alert (15m ban)", len(subs))
	log.Printf("Loan: POST/GET %s/api/v1/backoffice/loans[/{id}[/approve|/reject|/disburse|/repay|/settle-early]] | GET .../loans/risk/{exposure|portfolio}", addr)

	srv := &http.Server{Addr: addr, Handler: appsec.SecurityHeadersMiddleware(requireBackofficeAuth(authIssuer, revoker, mux))}

	// Graceful shutdown (Phase 17 / EPC-14, 17-01) cho chiến lược
	// zero-downtime: ngừng nhận mới, chờ in-flight xong (tối đa 20s).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		log.Printf("shutdown signal received: draining in-flight requests (timeout 20s)")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}()
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server error: %v", err)
	}
	log.Printf("server stopped cleanly")
}

// mustAuthIssuer dựng token issuer từ BACKOFFICE_AUTH_SECRET. Env unset thì
// sinh secret ngẫu nhiên theo tiến trình (phiên chết khi restart) để không
// phá vỡ dev flow/load-test — production PHẢI đặt env. Không bao giờ log secret.
func mustAuthIssuer() *security.TokenIssuer {
	if secret := strings.TrimSpace(os.Getenv("BACKOFFICE_AUTH_SECRET")); secret != "" {
		issuer, err := security.NewTokenIssuer(secret)
		if err != nil {
			log.Fatalf("auth: invalid BACKOFFICE_AUTH_SECRET: %v", err)
		}
		return issuer
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		log.Fatalf("auth: cannot generate ephemeral secret: %v", err)
	}
	log.Printf("auth: BACKOFFICE_AUTH_SECRET unset — using ephemeral random secret (sessions die on restart, dev-only)")
	issuer, err := security.NewTokenIssuer(base64.RawURLEncoding.EncodeToString(raw))
	if err != nil {
		log.Fatalf("auth: cannot init token issuer: %v", err)
	}
	return issuer
}

// requireBackofficeAuth xác minh Bearer token cho route Backoffice nhạy cảm.
// Route public (/auth/*, /health/*, và mọi route ngoài backoffice) đi thẳng.
// Identity đã verify được đưa vào context để actorFrom ưu tiên dùng — header
// X-User-ID thô không còn đáng tin trên route được bảo vệ. Token đã revoke
// (logout) bị chặn như token sai — fail closed cả khi store lỗi.
func requireBackofficeAuth(issuer *security.TokenIssuer, revoker deliveryhttp.RevocationStore, next http.Handler) http.Handler {
	deny := func(w http.ResponseWriter, msg string) {
		deliveryhttp.WriteError(w, http.StatusUnauthorized, deliveryhttp.ErrCodeAuthInvalidCredentials, msg)
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		// Prefix `/permissions` (matrix) và `/permission-groups` là hai chuỗi
		// khác nhau — "permission-" không khớp "permissions" — nên liệt kê
		// riêng. `careby-groups` (09-21) quản lý phân công cán bộ nên cũng phải
		// có token, không để mỏ vì là route mới.
		// 09-25 Task 4: `/admin` (chi nhánh/lịch/template/phiên — có cả
		// `kill-user` kết thúc phiên người khác) và `/params` (đọc-ghi tham số
		// tài chính) phải có token. Cố ý so khớp CHÍNH XÁC tiền tố kèm dấu
		// `/` để không vô tình bắt `/administrator` hay `/params-something`.
		// 09-26 Task 2: `/risk` cũng phải có token — đọc số dư + tỷ lệ ký quỹ
		// và ghi trạng thái hạng mục ký quỹ.
		// `/customers` (09-22): service Enforce (ActionCreate) ở mọi route ghi
		// nhưng list bảo vệ quên prefix này — request không qua xác thực nên
		// actor rỗng ⇒ 401 "missing user_id or role" kể cả khi frontend gửi Bearer.
		protected := strings.HasPrefix(path, "/api/v1/backoffice/users") ||
			strings.HasPrefix(path, "/api/v1/backoffice/permission-groups") ||
			strings.HasPrefix(path, "/api/v1/backoffice/permissions") ||
			strings.HasPrefix(path, "/api/v1/backoffice/careby-groups") ||
			strings.HasPrefix(path, "/api/v1/backoffice/admin/") ||
			strings.HasPrefix(path, "/api/v1/backoffice/params/") ||
			strings.HasPrefix(path, "/api/v1/backoffice/risk/") ||
			strings.HasPrefix(path, "/api/v1/backoffice/customers")
		if !protected {
			next.ServeHTTP(w, r)
			return
		}
		token, ok := deliveryhttp.BearerToken(r)
		if !ok {
			deny(w, "missing or malformed authorization header")
			return
		}
		userID, role, err := issuer.Verify(token)
		if err != nil {
			deny(w, "invalid or expired token")
			return
		}
		revoked, err := revoker.IsRevoked(r.Context(), security.HashToken(token))
		if err != nil {
			log.Printf("[auth-api] revocation check error: %v", err)
			deny(w, "invalid or expired token")
			return
		}
		if revoked {
			deny(w, "invalid or expired token")
			return
		}
		actor := security.Actor{UserID: userID, Role: role}
		next.ServeHTTP(w, r.WithContext(security.WithActor(r.Context(), actor)))
	})
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envIntOr(key string, def int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
