package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// 07-16 — dev seed chuỗi FK cho phía investor.
//
// PLAN: `.paul/phases/07-web-trading-frontend/07-16-PLAN.md`.
//
// TẠI SAO CẦN: mọi bảng phía investor đều RỖNG trên PostgreSQL dev —
// `customers=0`, `trading_accounts=0`, `sub_accounts=0`, `cash_balances=0`,
// `cash_transactions=0`, `customer_bank_accounts=0`. `seedSubs` (main.go) tạo 1000
// sub nhưng ghi vào RAM, KHÔNG gọi PG. Không có seed thì mọi API đọc của `07-18`
// trả về rỗng — đúng hình nhưng không kiểm chứng được gì.
//
// ĐÂY KHÔNG PHẢI DỮ LIỆU THẬT. Toàn bộ số tiền/số dư ở đây là **hằng dev** để màn
// hình có gì hiển thị. Không được dùng để kết luận ký quỹ thật.
//
// THỨ TỰ FK là bắt buộc — `sub_accounts` có HAI cha:
//   customers ─┬─> trading_accounts ─(account_number)─┐
//              └──────────────────────────────────────┴─> sub_accounts ─> cash_balances
//                                                                       └> cash_transactions
//   customers ─> customer_bank_accounts
// (`sub_accounts` còn FK `account_type_id -> account_types`; dòng `STD_MARGIN` đã
// có sẵn từ 09-23 nên chỉ THAM CHIẾU, không seed — xem boundaries của plan.)
// ---------------------------------------------------------------------------

const (
	// devChainAccountNumber là khoá FK mà sub_accounts trỏ tới (không phải id).
	devChainAccountNumber = "045C100001"
	// devChainAccountTypeID tham chiếu dòng ĐÃ TỒN TẠI (seed 09-23).
	devChainAccountTypeID = "STD_MARGIN"
	// devChainSubPrefix phải khớp `devSubPrefix` trong main.go:91 — WS gateway
	// chỉ mở cho sub nằm trong `knownSubs`, số khác là 403.
	devChainSubPrefix = "045C10000"
	// Số dư dev: đúng bằng `seedSubs` để hai đường không lệch nhau.
	devChainBalanceTVKD = "5000000000.0000"
	devChainBalanceMXV  = "3000000000.0000"
)

// devChainIDNumber sinh `customers.id_number` từ username.
//
// KHÔNG dùng hằng: `uq_customers_id_number` là UNIQUE theo `upper(id_number)`,
// nên một hằng chỉ tạo được ĐÚNG MỘT khách — khách thứ hai (và chính test của
// plan này) sẽ dính SQLSTATE 23505. Suy ra từ username thì vừa idempotent vừa
// không đụng hàng của khách khác. Chỉ là dữ liệu dev, không phải giấy tờ thật.
func devChainIDNumber(username string) string {
	digits := make([]byte, 0, len(username))
	for i := 0; i < len(username); i++ {
		if username[i] >= '0' && username[i] <= '9' {
			digits = append(digits, username[i])
		}
	}
	if len(digits) == 0 {
		digits = append(digits, '0')
	}
	s := string(digits)
	if len(s) > 12 {
		s = s[len(s)-12:]
	}
	for len(s) < 12 {
		s = "0" + s
	}
	return s
}

type devChainCfg struct {
	Username     string
	CustomerCode string
	FullName     string
	Email        string
	Phone        string
}

// devChainConfigFromEnv fail-closed: thiếu INVESTOR_DEV_USERNAME thì KHÔNG seed gì.
// Theo đúng khuôn `investorSeedConfigFromEnv` (main.go:383). Không bao giờ log mật khẩu.
func devChainConfigFromEnv(dbMode bool) (cfg devChainCfg, skip bool) {
	if !dbMode {
		return devChainCfg{}, true
	}
	username := strings.TrimSpace(os.Getenv("INVESTOR_DEV_USERNAME"))
	if username == "" {
		log.Printf("dev chain seed: thieu INVESTOR_DEV_USERNAME — bo qua (khong lap day du lieu mau)")
		return devChainCfg{}, true
	}
	return devChainCfg{
		Username:     username,
		CustomerCode: "C" + strings.ToUpper(username),
		FullName:     "Nha dau tuu dev (" + username + ")",
		Email:        strings.TrimSpace(os.Getenv("INVESTOR_DEV_EMAIL")),
		Phone:        "0900000000",
	}, false
}

// seedDevChain chạy đúng thứ tự FK. Idempotent: mỗi bước check-trước-rồi-insert,
// và TUYỆT ĐỐI không UPDATE dữ liệu đã có (giống `seedMarketReference`).
func seedDevChain(ctx context.Context, pool *pgxpool.Pool, cfg devChainCfg) {
	if pool == nil {
		return
	}

	// --- 0. Tra user (do seedInvestorDev của 07-14 tạo; không tự tạo ở đây).
	var userID int64
	if err := pool.QueryRow(ctx,
		`SELECT user_id FROM users WHERE username = $1`, cfg.Username).Scan(&userID); err != nil {
		log.Printf("dev chain seed: khong tim thay user %q — hay chay seedInvestorDev truoc; bo qua", cfg.Username)
		return
	}

	// --- 1. customers -----------------------------------------------------
	var customerID string
	if err := pool.QueryRow(ctx,
		`SELECT customer_id FROM customers WHERE user_id = $1`, userID).Scan(&customerID); err != nil {
		email := cfg.Email
		if email == "" {
			email = cfg.Username + "@fcom.local"
		}
		customerID = "CUST-" + strings.ToUpper(cfg.Username)
		// PHẢI có RETURNING: `QueryRow(...).Scan()` trên INSERT không RETURNING
		// luôn trả "no rows in result set" ⇒ coi như thất bại và abort cả chuỗi
		// dù dòng đã vào DB thật. Bẫy cùng loại với IDENTITY 428C9 của 07-14.
		err = pool.QueryRow(ctx,
			`INSERT INTO customers
			   (customer_id, user_id, full_name, customer_type, id_type, id_number,
			    email, phone_number, status, is_online_trading, is_call_trading)
			 VALUES ($1,$2,$3,'INDIVIDUAL','CMND',$4,$5,$6,'ACTIVE',TRUE,FALSE)
			 RETURNING customer_id`,
			customerID, userID, cfg.FullName, devChainIDNumber(cfg.Username), email, cfg.Phone).Scan(&customerID)
		if err != nil {
			log.Printf("dev chain seed: tao customers that bai: %v", err)
			return
		}
		log.Printf("dev chain seed: customers %q created (user_id=%d)", customerID, userID)
	} else {
		log.Printf("dev chain seed: customers %q da co — bo qua", customerID)
	}

	// --- 2. trading_accounts (khoa FK account_number cho sub_accounts) ----
	var accountNumber string
	if err := pool.QueryRow(ctx,
		`SELECT account_number FROM trading_accounts WHERE customer_id = $1`, customerID).
		Scan(&accountNumber); err != nil {
		accountNumber = devChainAccountNumber
		if _, err := pool.Exec(ctx,
			`INSERT INTO trading_accounts
			   (account_number, customer_id, account_status, mxv_account_status)
			 VALUES ($1,$2,'ACTIVE','ACTIVE')`,
			accountNumber, customerID); err != nil {
			log.Printf("dev chain seed: tao trading_accounts that bai: %v", err)
			return
		}
		log.Printf("dev chain seed: trading_accounts %q created", accountNumber)
	} else {
		log.Printf("dev chain seed: trading_accounts %q da co — bo qua", accountNumber)
	}

	// --- 3. account_types: THAM CHIẾU, KHÔNG SEED -------------------------
	var atExists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM account_types WHERE account_type_id = $1)`,
		devChainAccountTypeID).Scan(&atExists); err != nil || !atExists {
		log.Printf("dev chain seed: account_types khong co %q — bo qua (khong tao bang tham chieu cua Phase 9)",
			devChainAccountTypeID)
		return
	}

	// --- 4. sub_accounts (12 cot NOT NULL) -------------------------------
	seededSubs := []string{}
	for i, acct := range []string{"MARGIN", "NORMAL"} {
		no := fmt.Sprintf("%s%d-1", devChainSubPrefix, i+1)
		if err := seedDevSubAccount(ctx, pool, no, accountNumber, customerID, acct); err != nil {
			log.Printf("dev chain seed: tao sub_accounts %q that bai: %v", no, err)
			continue
		}
		seededSubs = append(seededSubs, no)
	}

	// --- 5. cash_balances: CUNG con so voi sub_accounts (xem Q-A) -------
	for _, no := range seededSubs {
		if err := seedDevCashBalance(ctx, pool, no); err != nil {
			log.Printf("dev chain seed: tao cash_balances %q that bai: %v", no, err)
		}
	}

	// --- 6. cash_transactions (trans_id la IDENTITY -> RETURNING) --------
	if len(seededSubs) > 0 {
		seedDevCashTransactions(ctx, pool, seededSubs[0])
	}

	// --- 7. customer_bank_accounts (id la IDENTITY -> RETURNING) ---------
	seedDevBankAccounts(ctx, pool, customerID, cfg)

	// --- 8. lệnh + khớp lệnh MẪU (07-18) ------------------------------
	if len(seededSubs) > 0 {
		seedDevSampleOrders(ctx, pool, seededSubs[0], customerID)
	}
}

// seedDevSubAccount tạo 1 tiểu khoản. `cash_balance_*` là NOT NULL nên bắt buộc
// có giá trị — không được để NULL (23502).
func seedDevSubAccount(ctx context.Context, pool *pgxpool.Pool, no, accountNumber, customerID, accountType string) error {
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM sub_accounts WHERE sub_account_no = $1)`, no).Scan(&exists); err != nil {
		return err
	}
	if exists {
		log.Printf("dev chain seed: sub_accounts %q da co — bo qua", no)
		return nil
	}
	_, err := pool.Exec(ctx,
		`INSERT INTO sub_accounts
		   (sub_account_no, account_number, customer_id, account_type_id,
		    account_type, sub_account_type, status, version_id,
		    cash_balance_tvkd, cash_balance_mxv,
		    pending_deposit_mxv, pending_withdraw_mxv, pending_withdraw_bank)
		 VALUES ($1,$2,$3,$4,$5,'STANDARD','ACTIVE',1,$6,$7,0,0,0)`,
		no, accountNumber, customerID, devChainAccountTypeID, accountType,
		decimal.RequireFromString(devChainBalanceTVKD),
		decimal.RequireFromString(devChainBalanceMXV))
	if err != nil {
		return err
	}
	log.Printf("dev chain seed: sub_accounts %q created (%s)", no, accountType)
	return nil
}

// seedDevCashBalance ghi CÙNG con số với sub_accounts.cash_balance_*. Hai bảng là
// bản sao của nhau; lệch nhau là sai số ký quỹ hiển thị. Đồng bộ khi có giao dịch
// thật là việc ngoài phạm vi 07-16 (ghi trong SUMMARY).
func seedDevCashBalance(ctx context.Context, pool *pgxpool.Pool, subNo string) error {
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM cash_balances WHERE sub_account_no = $1)`, subNo).Scan(&exists); err != nil {
		return err
	}
	if exists {
		log.Printf("dev chain seed: cash_balances %q da co — bo qua", subNo)
		return nil
	}
	tvkd := decimal.RequireFromString(devChainBalanceTVKD)
	mxv := decimal.RequireFromString(devChainBalanceMXV)
	_, err := pool.Exec(ctx,
		`INSERT INTO cash_balances
		   (sub_account_no, tvkd_balance, mxv_balance, usable_balance_tvkd, usable_balance_mxv,
		    pending_deposit_margin, pending_withdrawal_tvkd, pending_withdrawal_mxv,
		    pending_withdrawal_nh, version_id)
		 VALUES ($1,$2,$3,$2,$3,0,0,0,0,1)`,
		subNo, tvkd, mxv)
	return err
}

// seedDevCashTransactions tạo 2 dòng sao kê (nộp + rút) cho sub đầu.
// `trans_code` bị CHECK `^[D][TC][0-9]{2}$` ⇒ phải là DT01/DT31 (không phải
// "DEPOSIT"/"WITHDRAW"). `amount > 0` cũng bị CHECK.
// `trans_id` là IDENTITY ⇒ KHÔNG truyền, lấy bằng RETURNING (bẫy 428C9 của 07-14).
func seedDevCashTransactions(ctx context.Context, pool *pgxpool.Pool, subNo string) {
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM cash_transactions WHERE sub_account_no = $1`, subNo).Scan(&n); err != nil {
		log.Printf("dev chain seed: dem cash_transactions that bai: %v", err)
		return
	}
	if n > 0 {
		log.Printf("dev chain seed: cash_transactions %q da co %d dong — bo qua", subNo, n)
		return
	}
	rows := []struct {
		code, desc string
		amt, aft   string
	}{
		{"DT01", "Nop tien TVKD (dev)", "500000000.0000", "500000000.0000"},
		{"DT31", "Rut tien MXV (dev)", "200000000.0000", "300000000.0000"},
	}
	before := decimal.Zero
	for _, r := range rows {
		var transID int64
		err := pool.QueryRow(ctx,
			`INSERT INTO cash_transactions
			   (amount, before_balance, after_balance, sub_account_no, trans_code,
			    status, maker_id, description)
			 VALUES ($1,$2,$3,$4,$5,'COMPLETED','seed-dev',$6)
			 RETURNING trans_id`,
			decimal.RequireFromString(r.amt), before, decimal.RequireFromString(r.aft),
			subNo, r.code, r.desc).Scan(&transID)
		if err != nil {
			log.Printf("dev chain seed: tao cash_transactions %s that bai: %v", r.code, err)
			continue
		}
		log.Printf("dev chain seed: cash_transactions %s created (trans_id=%d)", r.code, transID)
		before = decimal.RequireFromString(r.aft)
	}
}

// seedDevBankAccounts tạo 1 tài khoản ngân hàng mặc định cho khách (UAT-004:
// chuyển tiền phải hiển thị người thụ hưởng theo tài khoản đã đăng ký).
// `id` là IDENTITY ⇒ dùng RETURNING.
func seedDevBankAccounts(ctx context.Context, pool *pgxpool.Pool, customerID string, cfg devChainCfg) {
	var exists bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM customer_bank_accounts WHERE customer_id = $1)`, customerID).
		Scan(&exists); err != nil {
		log.Printf("dev chain seed: kiem tra customer_bank_accounts that bai: %v", err)
		return
	}
	if exists {
		log.Printf("dev chain seed: customer_bank_accounts da co — bo qua")
		return
	}
	var id int64
	err := pool.QueryRow(ctx,
		`INSERT INTO customer_bank_accounts
		   (customer_id, account_number, account_holder, bank_code, bank_name, is_default)
		 VALUES ($1,'0041000123456',$2,'970436','Ngân hàng TMCP Ngoại thương VN',TRUE)
		 RETURNING id`,
		customerID, cfg.FullName).Scan(&id)
	if err != nil {
		log.Printf("dev chain seed: tao customer_bank_accounts that bai: %v", err)
		return
	}
	log.Printf("dev chain seed: customer_bank_accounts created (id=%d)", id)
}

// ---------------------------------------------------------------------------
// seedDevSampleOrders (07-18) — lệnh và khớp lệnh MẪU cho tiểu khoản dev.
//
// ⚠ ĐÂY KHÔNG PHẢI LỊCH SỬ THẬT. Toàn bộ là số liệu mẫu để màn hình có gì hiển
// thị và để test có dữ liệu. Đừng dùng để kết luận khách hàng đã giao dịch gì.
//
// VÌ SAO ĐỌC TỪ `broker_orders`: `entity.Order` (đi qua PlaceOrderUseCase + FIX
// 35=D) **chưa có bảng riêng** — không có bảng `orders`, chỉ có `broker_orders`.
// `PgOrderRepository` cũng chỉ ghi `broker_orders` xuống PostgreSQL, phần
// `entity.Order` nằm trong RAM. Đây là nguồn TẠM, đã ghi ở 07-17 §4 và SUMMARY
// 07-18. Khi có bảng `orders`, đổi nguồn ở `TradingReadPort`, không đổi API.
//
// `maker_id`/`checker_id` khác nhau để không vi phạm SoD (SoD được kiểm ở tầng
// service, không có CHECK ở DB — nhưng dữ liệu mẫu cũng phải sạch).
// devSampleOrder là một lệnh mẫu. `matchedQty == 0` ⇒ không tạo dòng `order_matches`.
type devSampleOrder struct {
	id, contract, side, status string
	quantity                   int64
	price                      string
	matchedQty                 int64
}

func seedDevSampleOrders(ctx context.Context, pool *pgxpool.Pool, subNo, customerID string) {
	samples := []devSampleOrder{
		// FILLED + khớp đủ: dòng khớp lệnh có dữ liệu đầy đủ.
		{"DEV-ORD-0001", "ZLEK26", "BUY", "FILLED", 3, "1040.5000", 3},
		// PARTIAL_FILLED + khớp một phần: lịch sử khớp phải hiện số lượng < lệnh.
		{"DEV-ORD-0002", "ZLEK26", "SELL", "PARTIAL_FILLED", 5, "1038.0000", 2},
		// SENT, chưa khớp: lịch sử đặt lệnh có dòng, lịch sử khớp thì không.
		{"DEV-ORD-0003", "ZLEK26", "BUY", "SENT", 1, "1042.0000", 0},
		// CANCELED: để UI không chỉ toàn trạng thái "thành công".
		{"DEV-ORD-0004", "ZCEU26", "SELL", "CANCELED", 2, "650.0000", 0},
	}

	created := 0
	for _, s := range samples {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM broker_orders WHERE order_id = $1)`, s.id).Scan(&exists); err != nil {
			log.Printf("dev sample orders: kiem tra %q that bai: %v", s.id, err)
			return
		}
		if exists {
			continue
		}
		_, err := pool.Exec(ctx,
			`INSERT INTO broker_orders
			   (order_id, sub_account_no, customer_id, side, order_type, contract_code,
			    quantity, price, status, maker_id, checker_id, version_id)
			 VALUES ($1,$2,$3,$4,'LO',$5,$6,$7,$8,'dev-seed-maker','dev-seed-checker',1)`,
			s.id, subNo, customerID, s.side, s.contract, s.quantity,
			decimal.RequireFromString(s.price), s.status)
		if err != nil {
			log.Printf("dev sample orders: tao %s that bai: %v", s.id, err)
			continue
		}
		created++

		if s.matchedQty <= 0 {
			continue
		}
		matchID := "DEV-MTCH-" + s.id[len("DEV-ORD-"):]
		var mExists bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM order_matches WHERE match_id = $1)`, matchID).Scan(&mExists); err != nil || mExists {
			continue
		}
		if _, err := pool.Exec(ctx,
			`INSERT INTO order_matches
			   (match_id, order_id, sub_account_no, contract_code, side, quantity, price, fee)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			matchID, s.id, subNo, s.contract, s.side, s.matchedQty,
			decimal.RequireFromString(s.price), decimal.RequireFromString("12.5000")); err != nil {
			log.Printf("dev sample orders: tao khop %s that bai: %v", matchID, err)
		}
	}
	if created > 0 {
		log.Printf("dev sample orders: %d lenh MAU + %d dong khop lenh da tao cho %s (so lieu mau, khong phai lich su that)",
			created, countMatched(samples), subNo)
	}
}

func countMatched(samples []devSampleOrder) int {
	n := 0
	for _, s := range samples {
		if s.matchedQty > 0 {
			n++
		}
	}
	return n
}
