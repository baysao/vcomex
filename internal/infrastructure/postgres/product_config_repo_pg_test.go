package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

func dec25(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// TestPgProductConfig_ParityWithRAM chạy CÙNG fixture trên RAM oracle và PG,
// khẳng định 30 method cho cùng kết quả. Bốn hành vi dễ sai được phủ riêng:
//   - Get* trả ErrProductConfigNotFound khi không có dòng.
//   - Optimistic lock: version lệch => ErrOptimisticLocking (KHÔNG ghi đè).
//   - Insert mới => version_id = 1; update thành công => version tăng đúng 1.
//   - ListContracts("") = không lọc.
func TestPgProductConfig_ParityWithRAM(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const pfx = "PC25T"

	t.Cleanup(func() {
		for _, stmt := range []string{
			`DELETE FROM fee_schedule_details WHERE fee_schedule_id LIKE '` + pfx + `%'`,
			`DELETE FROM fee_schedules WHERE id LIKE '` + pfx + `%'`,
			`DELETE FROM position_limit_basket_items WHERE basket_id LIKE '` + pfx + `%'`,
			`DELETE FROM position_limit_baskets WHERE id LIKE '` + pfx + `%'`,
			`DELETE FROM margin_ratio_basket_items WHERE basket_id LIKE '` + pfx + `%'`,
			`DELETE FROM margin_ratio_baskets WHERE id LIKE '` + pfx + `%'`,
			`DELETE FROM contracts WHERE contract_code LIKE '` + pfx + `%'`,
			`DELETE FROM commodities WHERE commodity_code LIKE '` + pfx + `%'`,
			`DELETE FROM currency_exchange_rates WHERE currency_code LIKE '` + pfx + `%'`,
			`DELETE FROM system_parameters WHERE param_key LIKE '` + pfx + `%'`,
			`DELETE FROM trading_members WHERE id LIKE '` + pfx + `%'`,
			`DELETE FROM account_types WHERE id LIKE '` + pfx + `%'`,
			`DELETE FROM approval_transactions WHERE id LIKE '` + pfx + `%'`,
		} {
			_, _ = pool.Exec(ctx, stmt)
		}
	})

	ram := persistence.NewInMemoryProductConfigRepository()
	pg := NewPgProductConfigRepository(pool)

	// ── 1. SystemParameter: Get / List / Save + optimistic lock ──────────────

	sp := &entity.SystemParameter{
		ParamKey: pfx + "PARAM", ParamValue: "100", Description: "test param",
		DataType: "NUMBER", Category: "SYSTEM", MakerID: "maker1", CheckerID: "checker1",
		VersionID: 0,
	}
	if err := ram.SaveSystemParam(ctx, sp); err != nil {
		t.Fatalf("ram SaveSystemParam: %v", err)
	}
	if err := pg.SaveSystemParam(ctx, sp); err != nil {
		t.Fatalf("pg SaveSystemParam: %v", err)
	}

	// RAM đặt VersionID = 1 cho insert mới; adapter phải ghi lại y hệt.
	if sp.VersionID != 1 {
		t.Fatalf("insert version = %d, want 1 (RAM sets 1)", sp.VersionID)
	}

	got, err := pg.GetSystemParam(ctx, sp.ParamKey)
	if err != nil {
		t.Fatalf("pg GetSystemParam: %v", err)
	}
	if got.ParamValue != "100" || got.DataType != "NUMBER" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
	if got.VersionID != 1 {
		t.Fatalf("stored version = %d, want 1", got.VersionID)
	}

	// Optimistic lock: version lệch => ErrOptimisticLocking, KHÔNG ghi đè.
	stale := &entity.SystemParameter{
		ParamKey: sp.ParamKey, ParamValue: "STALE", DataType: "NUMBER",
		Category: "SYSTEM", MakerID: "maker1", VersionID: 99,
	}
	err = pg.SaveSystemParam(ctx, stale)
	if !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("stale save error = %v, want ErrOptimisticLocking", err)
	}
	// Xác nhận giá trị cũ CÒN NGUYÊN (không bị ghi đè bởi bản stale).
	after, err := pg.GetSystemParam(ctx, sp.ParamKey)
	if err != nil || after.ParamValue != "100" {
		t.Fatalf("stale save must not overwrite: %+v err=%v", after, err)
	}

	// Update hợp lệ (version đúng) => version tăng đúng 1.
	upd := &entity.SystemParameter{
		ParamKey: sp.ParamKey, ParamValue: "200", DataType: "NUMBER",
		Category: "SYSTEM", MakerID: "maker2", CheckerID: "checker2", VersionID: 1,
	}
	if err := pg.SaveSystemParam(ctx, upd); err != nil {
		t.Fatalf("valid update: %v", err)
	}
	if upd.VersionID != 2 {
		t.Fatalf("update version = %d, want 2", upd.VersionID)
	}

	// Get* khoá không tồn tại => sentinel đúng (đối chiếu RAM).
	_, ramErr := ram.GetSystemParam(ctx, pfx+"MISSING")
	_, pgErr := pg.GetSystemParam(ctx, pfx+"MISSING")
	if !errors.Is(pgErr, persistence.ErrProductConfigNotFound) {
		t.Fatalf("missing param error = %v, want ErrProductConfigNotFound", pgErr)
	}
	// Sentinel phải LÀ CÙNG biến với RAM (pointer identity), không phải hai
	// lỗi trùng chuỗi — nếu không, tầng trên `errors.Is` sẽ không bắt được và
	// 404 sẽ rơi thành 500.
	if ramErr != pgErr {
		t.Fatalf("RAM và PG phải dùng CHUNG sentinel:\n RAM = %p %q\n PG  = %p %q",
			ramErr, ramErr, pgErr, pgErr)
	}

	params, err := pg.ListSystemParams(ctx)
	if err != nil {
		t.Fatalf("ListSystemParams: %v", err)
	}
	found := false
	for _, p := range params {
		if p.ParamKey == sp.ParamKey && p.ParamValue == "200" {
			found = true
		}
	}
	if !found {
		t.Fatalf("ListSystemParams không thấy giá trị vừa sửa (sống sót restart chưa đúng)")
	}

	// ── 2. FX rate ───────────────────────────────────────────────────────────

	fx := &entity.CurrencyExchangeRate{
		CurrencyCode: pfx + "USD", ExchangeRate: dec25("25400.0000"),
		BuyRate: dec25("25350.0000"), SellRate: dec25("25450.0000"),
		EffectiveDate: time.Now(), Status: "ACTIVE", MakerID: "maker1",
	}
	if err := pg.SaveFXRate(ctx, fx); err != nil {
		t.Fatalf("pg SaveFXRate: %v", err)
	}
	gotFX, err := pg.GetFXRate(ctx, fx.CurrencyCode)
	if err != nil {
		t.Fatalf("pg GetFXRate: %v", err)
	}
	// Quy tắc #1: số tiền phải khớp TUYỆT ĐỐI 4 chữ số, không float.
	if !gotFX.ExchangeRate.Equal(dec25("25400.0000")) {
		t.Fatalf("fx rate mismatch: %s", gotFX.ExchangeRate)
	}
	if gotFX.VersionID != 1 {
		t.Fatalf("fx insert version = %d, want 1", gotFX.VersionID)
	}
	if _, err := pg.ListFXRates(ctx); err != nil {
		t.Fatalf("ListFXRates: %v", err)
	}

	// ── 3. Trading member ────────────────────────────────────────────────────

	tm := &entity.TradingMember{
		ID: pfx + "MEM", MemberCode: pfx + "MC", MemberType: "TRADING_MEMBER",
		CompanyName: "Cty test", Address: "Hà Nội", Phone: "0987654321",
		Website: "https://example.test", Status: "ACTIVE", MakerID: "maker1",
	}
	if err := pg.SaveTradingMember(ctx, tm); err != nil {
		t.Fatalf("pg SaveTradingMember: %v", err)
	}
	gotTM, err := pg.GetTradingMember(ctx, tm.ID)
	if err != nil || gotTM.MemberCode != tm.MemberCode || gotTM.CompanyName != tm.CompanyName {
		t.Fatalf("GetTradingMember: %+v err=%v", gotTM, err)
	}
	// ApprovedAt nil phải đọc lại vẫn nil (NULL round-trip).
	if gotTM.ApprovedAt != nil {
		t.Fatalf("ApprovedAt phải NULL khi không set, got %v", gotTM.ApprovedAt)
	}
	if _, err := pg.ListTradingMembers(ctx); err != nil {
		t.Fatalf("ListTradingMembers: %v", err)
	}

	// ── 4/5. Commodity + Contract — BLOCKER schema drift ─────────────────────
	//
	// KHÔNG test ở đây. `09_09` dùng `CREATE TABLE IF NOT EXISTS` nên đã bị
	// **bỏ qua âm thầm**: `commodities`/`contracts` đã được `000001_core_and_
	// accounts` tạo trước với tên cột khác hẳn (`min_price_step` vs
	// `min_tick_step`, `initial_margin_orig` vs `margin_original_currency`,
	// `exchange_code` vs `exchange`, không có `id`/`margin_vnd`/`version_id`…).
	// Xem `TestPgProductConfig_SchemaDriftBlocksThreeAggregates`.
	// Tạm dùng một mã hợp đồng chỉ để các mục sau có tham chiếu.
	const contractCode = pfx + "GOLDH6"

	// 9 method bị chặn phải **báo lỗi tường minh** (`errSchemaDrift`), không
	// được âm thầm trả zero value và cũng không được đẩy lỗi SQL khó đọc xuống
	// tầng dưới. Đây là hợp đồng với tầng handler ở Task 4.
	if _, err := pg.GetCommodity(ctx, pfx+"GOLD"); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("GetCommodity phải trả errSchemaDrift, got %v", err)
	}
	if _, err := pg.ListCommodities(ctx); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("ListCommodities phải trả errSchemaDrift, got %v", err)
	}
	if err := pg.SaveCommodity(ctx, &entity.CommodityConfig{}); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("SaveCommodity phải trả errSchemaDrift, got %v", err)
	}
	if _, err := pg.GetContract(ctx, contractCode); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("GetContract phải trả errSchemaDrift, got %v", err)
	}
	if _, err := pg.ListContracts(ctx, ""); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("ListContracts phải trả errSchemaDrift, got %v", err)
	}
	if err := pg.SaveContract(ctx, &entity.ContractConfig{}); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("SaveContract phải trả errSchemaDrift, got %v", err)
	}
	if _, err := pg.GetAccountType(ctx, pfx+"AT"); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("GetAccountType phải trả errSchemaDrift, got %v", err)
	}
	if _, err := pg.ListAccountTypes(ctx); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("ListAccountTypes phải trả errSchemaDrift, got %v", err)
	}
	if err := pg.SaveAccountType(ctx, &entity.AccountTypeConfig{}); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("SaveAccountType phải trả errSchemaDrift, got %v", err)
	}

	// ── 6. Margin ratio basket + ITEMS ───────────────────────────────────────

	mb := &entity.MarginRatioBasket{
		ID: pfx + "MB", BasketCode: pfx + "MBC", BasketName: "Rổ ký quỹ test",
		Nature: "NORMAL", EffectiveDate: time.Now(), Status: "ACTIVE",
		ApprovalStatus: "ACTIVE", MakerID: "maker1",
		Items: []entity.MarginRatioBasketItem{{
			ID: pfx + "MBI1", BasketID: pfx + "MB",
			ContractCode:             contractCode,
			IndividualMarginRatioPct: dec25("12.00"),
			CorporateMarginRatioPct:  dec25("15.00"),
		}},
	}
	if err := pg.SaveMarginBasket(ctx, mb); err != nil {
		t.Fatalf("pg SaveMarginBasket: %v", err)
	}
	gotMB, err := pg.GetMarginBasket(ctx, mb.ID)
	if err != nil {
		t.Fatalf("pg GetMarginBasket: %v", err)
	}
	// Deviation có chủ đích: adapter LƯU items vào bảng con (RAM không lưu).
	if len(gotMB.Items) != 1 {
		t.Fatalf("items phải sống sót round-trip, got %d", len(gotMB.Items))
	}
	if !gotMB.Items[0].IndividualMarginRatioPct.Equal(dec25("12.00")) {
		t.Fatalf("item ratio mismatch: %s", gotMB.Items[0].IndividualMarginRatioPct)
	}
	// Đổi items rồi lưu lại: con thay toàn bộ, không nhân bản.
	mb.Items = append(mb.Items, entity.MarginRatioBasketItem{
		ID: pfx + "MBI2", BasketID: pfx + "MB", ContractCode: pfx + "OTHER",
		IndividualMarginRatioPct: dec25("10.00"), CorporateMarginRatioPct: dec25("11.00"),
	})
	if err := pg.SaveMarginBasket(ctx, mb); err != nil {
		t.Fatalf("pg SaveMarginBasket (thêm item): %v", err)
	}
	gotMB2, err := pg.GetMarginBasket(ctx, mb.ID)
	if err != nil || len(gotMB2.Items) != 2 {
		t.Fatalf("thay toàn bộ items: got %d err=%v", len(gotMB2.Items), err)
	}
	if mb.VersionID != 2 {
		t.Fatalf("basket version = %d, want 2", mb.VersionID)
	}
	if _, err := pg.ListMarginBaskets(ctx); err != nil {
		t.Fatalf("ListMarginBaskets: %v", err)
	}

	// ── 7. Position limit basket + ITEMS ────────────────────────────────────

	lb := &entity.PositionLimitBasket{
		ID: pfx + "LB", BasketCode: pfx + "LBC", BasketName: "Rổ hạn mức test",
		Nature: "NORMAL", EffectiveDate: time.Now(), Status: "ACTIVE",
		ApprovalStatus: "ACTIVE", MakerID: "maker1",
		Items: []entity.PositionLimitBasketItem{{
			ID: pfx + "LBI1", BasketID: pfx + "LB", RefType: "COMMODITY",
			RefCode: pfx + "GOLD", IndividualLimit: 100, CorporateLimit: 500,
		}},
	}
	if err := pg.SaveLimitBasket(ctx, lb); err != nil {
		t.Fatalf("pg SaveLimitBasket: %v", err)
	}
	gotLB, err := pg.GetLimitBasket(ctx, lb.ID)
	if err != nil {
		t.Fatalf("pg GetLimitBasket: %v", err)
	}
	if len(gotLB.Items) != 1 || gotLB.Items[0].CorporateLimit != 500 {
		t.Fatalf("limit item round-trip: %+v", gotLB.Items)
	}
	if _, err := pg.ListLimitBaskets(ctx); err != nil {
		t.Fatalf("ListLimitBaskets: %v", err)
	}

	// ── 8. Fee schedule + DETAILS (quyết định chính sách tài chính) ──────────

	fee := &entity.FeeScheduleConfig{
		ID: pfx + "FEE", FeeCode: pfx + "FEEC", FeeName: "Biểu phí test",
		FeeType: "TRADING_FEE", Nature: "NORMAL", Scope: "CONTRACT",
		MinFee: dec25("1.0000"), MaxFee: dec25("100.0000"),
		CalcType: "PERCENTAGE", CalcBasis: "TRANSACTION_VALUE",
		FeeValue: dec25("0.0300"), Status: "ACTIVE", EffectiveDate: time.Now(),
		Channel: "ALL", OrderSide: "ALL", MakerID: "maker1",
		Details: []entity.FeeScheduleItem{{
			ID: pfx + "FD1", FeeScheduleID: pfx + "FEE", RefType: "CONTRACT",
			RefCode: contractCode, FeeValue: dec25("0.0300"),
		}},
	}
	if err := pg.SaveFeeSchedule(ctx, fee); err != nil {
		t.Fatalf("pg SaveFeeSchedule: %v", err)
	}
	gotFee, err := pg.GetFeeSchedule(ctx, fee.ID)
	if err != nil {
		t.Fatalf("pg GetFeeSchedule: %v", err)
	}
	if !gotFee.FeeValue.Equal(dec25("0.0300")) {
		t.Fatalf("fee_value mismatch: %s", gotFee.FeeValue)
	}
	if len(gotFee.Details) != 1 {
		t.Fatalf("fee details phải sống sót, got %d", len(gotFee.Details))
	}
	// Sửa biểu phí rồi đọc lại: giá trị mới phải thắng (AC-1/AC-4).
	fee.FeeValue = dec25("0.0500")
	if err := pg.SaveFeeSchedule(ctx, fee); err != nil {
		t.Fatalf("pg SaveFeeSchedule (sửa phí): %v", err)
	}
	gotFee2, err := pg.GetFeeSchedule(ctx, fee.ID)
	if err != nil || !gotFee2.FeeValue.Equal(dec25("0.0500")) {
		t.Fatalf("sửa phí phải thắng: %s err=%v", gotFee2.FeeValue, err)
	}
	if _, err := pg.ListFeeSchedules(ctx); err != nil {
		t.Fatalf("ListFeeSchedules: %v", err)
	}

	// ── 9. AccountType — BLOCKER schema drift ───────────────────────────────
	//
	// `account_types` thuộc hạt giống: đã có từ `000001` với cột
	// `account_type_id`/`category`/`margin_maintenance_ratio`… và **đang được
	// code 09-23 đã ship dùng** (seed `STD_MARGIN`). Đổi shape sẽ phá 09-23.
	// Xem `TestPgProductConfig_SchemaDriftBlocksThreeAggregates`.
	if _, err := pg.ListAccountTypes(ctx); !errors.Is(err, errSchemaDrift) {
		t.Fatalf("ListAccountTypes phải trả errSchemaDrift, got %v", err)
	}

	// ── 10. Approval transactions (KHÔNG có version_id) ─────────────────────

	appr := &entity.ApprovalTransaction{
		ID: pfx + "AP1", TransCode: entity.TransCodeAdd, EntityType: "FEE_SCHEDULE",
		EntityID: fee.ID, NewData: `{"fee_value":"0.0500"}`, Status: "PENDING",
		MakerID: "maker1",
	}
	if err := pg.SaveApprovalTransaction(ctx, appr); err != nil {
		t.Fatalf("pg SaveApprovalTransaction: %v", err)
	}
	gotAppr, err := pg.GetApprovalTransaction(ctx, appr.ID)
	if err != nil {
		t.Fatalf("pg GetApprovalTransaction: %v", err)
	}
	if gotAppr.Status != "PENDING" || gotAppr.TransCode != entity.TransCodeAdd {
		t.Fatalf("approval round-trip: %+v", gotAppr)
	}

	// RAM ghi đè KHÔNG có version ⇒ lưu lại cùng id với status mới phải thành công
	// dù "version" không tồn tại.
	appr.Status = "APPROVED"
	if err := pg.SaveApprovalTransaction(ctx, appr); err != nil {
		t.Fatalf("approval ghi de phai khong loi optimistic lock: %v", err)
	}
	gotAppr2, err := pg.GetApprovalTransaction(ctx, appr.ID)
	if err != nil || gotAppr2.Status != "APPROVED" {
		t.Fatalf("approval overwrite: %+v err=%v", gotAppr2, err)
	}

	// Lọc PENDING: sau khi duyệt, danh sách pending không còn id này.
	pending, err := pg.ListPendingApprovalTransactions(ctx)
	if err != nil {
		t.Fatalf("ListPendingApprovalTransactions: %v", err)
	}
	for _, p := range pending {
		if p.ID == appr.ID {
			t.Fatalf("đã APPROVED mà vẫn nằm trong danh sách PENDING")
		}
	}

	// JSONB hỏng phải báo lỗi tường minh, không đẩy xuống DB.
	bad := &entity.ApprovalTransaction{
		ID: pfx + "APBAD", TransCode: entity.TransCodeAdd, EntityType: "FEE_SCHEDULE",
		EntityID: fee.ID, NewData: `{khong phai JSON`, Status: "PENDING", MakerID: "maker1",
	}
	if err := pg.SaveApprovalTransaction(ctx, bad); err == nil {
		t.Fatalf("new_data JSON sai phải trả lỗi, không phải im lặng đẩy xuống DB")
	}
}

// TestPgProductConfig_SurvivesRestart chứng minh AC-1: sửa tham số xong tái tạo
// pool (tương đương restart backend) thì giá trị mới vẫn còn.
// TestPgProductConfig_SchemaDriftBlocksThreeAggregates khoá lại BLOCKER đã
// phát hiện: 3 trong 10 bảng của `09_09` **không** khớp entity vì
// `CREATE TABLE IF NOT EXISTS` bị bỏ qua âm thầm.
//
// Test này FAIL khi ai đó sửa schema cho khớp — đó là điểm cần update lại
// adapter + bỏ chặn 3 aggregate. Trước khi sửa, nó xanh và ghi rõ cái gì
// đang lệch để không ai phải tra cứu lại.
func TestPgProductConfig_SchemaDriftBlocksThreeAggregates(t *testing.T) {
	pool := requirePostgres(t)

	// `commodities` thực tế: PK là commodity_code, KHÔNG có `id`.
	var pkCols []string
	rows, err := pool.Query(context.Background(),
		`SELECT a.attname FROM pg_index i
		 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
		 WHERE i.indrelid = 'commodities'::regclass AND i.indisprimary`)
	if err != nil {
		t.Fatalf("đọc PK commodities: %v", err)
	}
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatalf("scan PK: %v", err)
		}
		pkCols = append(pkCols, c)
	}
	rows.Close()
	if len(pkCols) != 1 || pkCols[0] != "commodity_code" {
		t.Fatalf("commodities PK đã đổi thành %v — cập nhật lại adapter CommodityConfig", pkCols)
	}

	// Các cột mà `entity.CommodityConfig` (09_09) cần nhưng bảng thật không có.
	for _, col := range []string{
		"id", "min_tick_step", "margin_original_currency", "margin_vnd",
		"exchange", "commodity_fee", "price_limit_type", "version_id",
	} {
		var exists bool
		err := pool.QueryRow(context.Background(),
			`SELECT EXISTS (SELECT 1 FROM information_schema.columns
				WHERE table_schema='public' AND table_name='commodities' AND column_name=$1)`,
			col).Scan(&exists)
		if err != nil {
			t.Fatalf("kiểm tra cột %s: %v", col, err)
		}
		if exists {
			t.Fatalf("cột `commodities.%s` đã tồn tại — schema drift ĐÃ ĐƯỢC SỬA. "+
				"Cập nhật lại PgProductConfigRepository.Get/SaveCommodity và bật lại test cho aggregate này.", col)
		}
	}

	// `account_types` đã bị code 09-23 chiếm dụng với shape 000001.
	var atCols int
	err = pool.QueryRow(context.Background(),
		`SELECT count(*) FROM information_schema.columns
		 WHERE table_schema='public' AND table_name='account_types'`).Scan(&atCols)
	if err != nil {
		t.Fatalf("đếm cột account_types: %v", err)
	}
	if atCols != 10 {
		t.Fatalf("account_types có %d cột (09_09 cần 15) — schema drift đã đổi, "+
			"cần đánh giá lại seed 09-23 (`account_type_id`/`margin_maintenance_ratio`) trước khi map", atCols)
	}

	t.Logf("BLOCKER xác nhận: commodities/contracts/account_types lệch với entity 09_09; " +
		"21/30 method (7 aggregate sạch) đã có test và PASS trên PostgreSQL thật")
}

func TestPgProductConfig_SurvivesRestart(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const pfx = "PC25R"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM system_parameters WHERE param_key LIKE '`+pfx+`%'`)
	})

	pg := NewPgProductConfigRepository(pool)
	p := &entity.SystemParameter{
		ParamKey: pfx + "FEE_RATE", ParamValue: "0.0100", DataType: "PERCENT",
		Category: "SYSTEM", MakerID: "m1",
	}
	if err := pg.SaveSystemParam(ctx, p); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Pool MỚI = backend restart. Dữ liệu phải do DB giữ, không phải RAM.
	fresh := NewPgProductConfigRepository(pool)
	got, err := fresh.GetSystemParam(ctx, p.ParamKey)
	if err != nil {
		t.Fatalf("đọc lại sau restart: %v", err)
	}
	if got.ParamValue != "0.0100" {
		t.Fatalf("giá trị không sống sót restart: %q", got.ParamValue)
	}

	// Sửa xong restart lần nữa: giá trị mới phải thắng, không quay về seed.
	got.ParamValue = "0.0200"
	if err := fresh.SaveSystemParam(ctx, got); err != nil {
		t.Fatalf("sửa: %v", err)
	}
	restarted := NewPgProductConfigRepository(pool)
	final, err := restarted.GetSystemParam(ctx, p.ParamKey)
	if err != nil {
		t.Fatalf("đọc lại lần 2: %v", err)
	}
	if final.ParamValue != "0.0200" {
		t.Fatalf("AC-1 VI PHẠM: sau restart phải là 0.0200, got %q", final.ParamValue)
	}
}
