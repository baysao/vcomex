package postgres

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
	migrationfiles "fcom-trading-platform/migrations"
)

func dec25(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// ptrTime tra con tro toi moc thoi gian (09-41: `MarginRatioBasket.EffectiveDate`
// la con tro vi cot `effective_date` NULLable trong DB).
func ptrTime(t time.Time) *time.Time { return &t }

// TestPgProductConfig_ParityWithRAM chạy CÙNG fixture trên RAM oracle và PG,
// khẳng định 31 method (09-32) cho cùng kết quả. Bốn hành vi dễ sai được phủ riêng:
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

	// (09-33) DeleteFXRate trên PostgreSQL thật — RAM là oracle. Sai version ⇒
	// OptimisticLocking (dòng còn), đúng version ⇒ xoá thật, xoá lần 2 ⇒ NotFound.
	ramFx := persistence.NewInMemoryProductConfigRepository()
	fxDel := &entity.CurrencyExchangeRate{
		CurrencyCode: pfx + "DEL", ExchangeRate: dec25("25400.0000"),
		BuyRate: dec25("25350.0000"), SellRate: dec25("25450.0000"),
		EffectiveDate: time.Now(), Status: "ACTIVE", MakerID: "maker1",
	}
	if err := ramFx.SaveFXRate(ctx, fxDel); err != nil {
		t.Fatalf("ram SaveFXRate: %v", err)
	}
	if err := pg.SaveFXRate(ctx, fxDel); err != nil {
		t.Fatalf("pg SaveFXRate: %v", err)
	}
	// Sai version ⇒ OptimisticLocking trên CẢ HAI adapter, dòng còn nguyên.
	ramFxErr := ramFx.DeleteFXRate(ctx, fxDel.CurrencyCode, 99)
	pgFxErr := pg.DeleteFXRate(ctx, fxDel.CurrencyCode, 99)
	if !errors.Is(ramFxErr, persistence.ErrOptimisticLocking) || !errors.Is(pgFxErr, persistence.ErrOptimisticLocking) {
		t.Fatalf("xoá sai version: RAM = %v, PG = %v (want ErrOptimisticLocking)", ramFxErr, pgFxErr)
	}
	if _, err := pg.GetFXRate(ctx, fxDel.CurrencyCode); err != nil {
		t.Fatalf("dòng phải còn sau bản xoá lỗi: %v", err)
	}
	// Đúng version ⇒ xoá thật trên PG.
	if err := pg.DeleteFXRate(ctx, fxDel.CurrencyCode, 1); err != nil {
		t.Fatalf("pg DeleteFXRate: %v", err)
	}
	if _, err := pg.GetFXRate(ctx, fxDel.CurrencyCode); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá Get: err = %v, want ErrProductConfigNotFound", err)
	}
	// RAM cùng kịch bản ⇒ cùng kết quả.
	if err := ramFx.DeleteFXRate(ctx, fxDel.CurrencyCode, 1); err != nil {
		t.Fatalf("ram DeleteFXRate: %v", err)
	}
	// Xoá lần 2 ⇒ NotFound (không phải 500).
	if err := pg.DeleteFXRate(ctx, fxDel.CurrencyCode, 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("xoá lần 2: err = %v, want ErrProductConfigNotFound", err)
	}

	tm := &entity.TradingMember{
		// 09-36: khoá tự nhiên của thành viên là `member_code`; cột `id` mirror
		// (mẫu `commodities`: `comm.ID = comm.CommodityCode`).
		ID: pfx + "MC", MemberCode: pfx + "MC", MemberType: "TRADING_MEMBER",
		CompanyName: "Cty test", Address: "Hà Nội", Phone: "0987654321",
		Website: "https://example.test", Status: "ACTIVE", MakerID: "maker1",
	}
	if err := pg.SaveTradingMember(ctx, tm); err != nil {
		t.Fatalf("pg SaveTradingMember: %v", err)
	}
	gotTM, err := pg.GetTradingMember(ctx, tm.MemberCode)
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

	// ── 4. Commodity (gỡ chặn ở 09-27) ────────────────────────────────────────
	//
	// Trước 09-27: `errSchemaDrift`. Nay migration `09_27_product_config_
	// additive_columns` đã **thêm cột** bộ `09_09` vào bảng `000002` — adapter
	// đọc/ghi bộ `09_09`, còn core order engine vẫn đọc bộ `000002`.
	// Chú ý: **không** cấu hình `CommodityConfig` nào có trường cho
	// `min_price_step`/`initial_margin_orig`/`exchange_code`/`currency` — đó là
	// bộ cột của `000002`. Adapter tự ghi chúng từ cặp trường `09_09` tương
	// ứng (xem `SaveCommodity`). Bảng thật bắt buộc có chúng NOT NULL.
	comm := &entity.CommodityConfig{
		ID: pfx + "GOLD", CommodityCode: pfx + "GOLD", CommodityName: "Vàng",
		CommodityGroup: "METALS", Exchange: "SGT", CountryCode: "SG",
		MinTickStep: dec25("0.01000"),
		// `margin_original_currency` > 0: CHECK `chk_commodities_imr` của 000002
		// áp cho cột dùng chung ⇒ `margin_vnd` về 0 sẽ bị từ chối.
		MarginOriginalCurrency: dec25("1800.0000"),
		ContractSize:           "1000",
		ContractUnit:           "Gram",
		Lot:                    1,
		MinQty:                 1,
		PriceQuoteDesc:         "USD/gram",
		PriceQuoteUnit:         dec25("1.0000"),
		ExpirationMonths:       "M1,M3,M6",
		CurrencyCode:           "USD",
		CommodityFee:           dec25("1.5000"),
		Status:                 "ACTIVE",
		PriceLimitType:         "ABSOLUTE",
		PriceLimitValue:        dec25("2500.0000"),
		TradingHours:           "09:00-17:00",
		Notes:                  "test",
		MakerID:                "maker1",
	}
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("SaveCommodity: %v", err)
	}
	if comm.VersionID != 1 {
		t.Errorf("dòng mới phải có VersionID=1, got %d", comm.VersionID)
	}
	gotComm, err := pg.GetCommodity(ctx, pfx+"GOLD")
	if err != nil {
		t.Fatalf("GetCommodity: %v", err)
	}
	// Cột 09_09 phải sống sót; cột 000002 dùng chung (`contract_size`) cũng vậy.
	if gotComm.Exchange != "SGT" || gotComm.CommodityFee.String() != "1.5" {
		t.Errorf("đọc sai cột 09_09: %+v", gotComm)
	}
	if !gotComm.MinTickStep.Equal(dec25("0.01000")) || gotComm.ContractSize != "1000" {
		t.Errorf("đọc sai cột dùng chung: %+v", gotComm)
	}
	if list, err := pg.ListCommodities(ctx); err != nil || len(list) == 0 {
		t.Errorf("ListCommodities: %d dòng, err=%v", len(list), err)
	}
	if _, err := pg.GetCommodity(ctx, pfx+"KHONG-CO"); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Errorf("GetCommodity id không tồn tại = %v, cần ErrProductConfigNotFound", err)
	}

	// AC-3: optimistic lock cho commodity — version lệch phải bị chặn VÀ giá
	// trị cũ phải còn nguyên (không ghi đè âm thầm).
	comm.CommodityFee = dec25("9.9000")
	comm.VersionID = 99 // sai
	if err := pg.SaveCommodity(ctx, comm); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Errorf("commodity version lệch phải trả ErrOptimisticLocking, got %v", err)
	}
	stillComm, err := pg.GetCommodity(ctx, pfx+"GOLD")
	if err != nil || stillComm.CommodityFee.String() != "1.5" {
		t.Errorf("bản stale không được ghi đè: fee=%s err=%v (cần 1.5)", stillComm.CommodityFee, err)
	}
	// Version đúng ⇒ tăng đúng 1, biểu phí mới thắng.
	comm.VersionID = 1
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Errorf("commodity update hợp lệ: %v", err)
	}
	if comm.VersionID != 2 {
		t.Errorf("commodity version sau update = %d, cần 2", comm.VersionID)
	}
	if got, err := pg.GetCommodity(ctx, pfx+"GOLD"); err != nil || got.CommodityFee.String() != "9.9" {
		t.Errorf("biểu phí mới phải thắng: %s err=%v (cần 9.9)", got.CommodityFee, err)
	}

	// ── 5. Contract (gỡ chặn ở 09-27) ─────────────────────────────────────────
	//
	// FK `commodity_code` → `commodities`, nên phải tạo hàng cha trước (vừa xong).
	const contractCode = pfx + "GOLDH6"
	lastTrading := time.Date(2026, 5, 25, 0, 0, 0, 0, time.UTC)
	contract := &entity.ContractConfig{
		ID: pfx + "GOLDH6", CommodityCode: pfx + "GOLD", ContractCode: contractCode,
		ContractName: "Vàng tháng 6/2026",
		// Ngày là *time.Time — `first_notice_day` NULLable nên để nil (ngữ nghĩa
		// "chưa đăng ký" là hợp lệ). `last_trading_day` thì **bắt buộc** vì cột
		// `000002` tương ứng `last_trading_date` là NOT NULL ⇒ entity bắt buộc
		// có, adapter copy sang. Nếu nil thì Postgres từ chối.
		LastTradingDay: &lastTrading, FirstNoticeDay: nil,
		ExpiryMonth: 6, ExpiryYear: 2026,
		FloorPrice: dec25("2300.0000"), CeilingPrice: dec25("2700.0000"),
		ReferencePrice: dec25("2500.0000"), SettlementPrice: dec25("2490.0000"),
		Status: "TRADING", MakerID: "maker1",
	}
	if err := pg.SaveContract(ctx, contract); err != nil {
		t.Fatalf("SaveContract: %v", err)
	}
	if contract.VersionID != 1 {
		t.Errorf("VersionID dòng mới = %d, cần 1", contract.VersionID)
	}
	gotContract, err := pg.GetContract(ctx, contractCode)
	if err != nil {
		t.Fatalf("GetContract: %v", err)
	}
	// `first_notice_day` NULL (chưa đăng ký) phải đọc về nil, **không** phải
	// zero time — cột nullable đọc vào `*time.Time`.
	if gotContract.FirstNoticeDay != nil {
		t.Errorf("first_notice_day NULL phai doc ve nil, got %v", *gotContract.FirstNoticeDay)
	}
	if gotContract.LastTradingDay == nil || !gotContract.LastTradingDay.Equal(lastTrading) {
		t.Errorf("last_trading_day = %v, cần %v", gotContract.LastTradingDay, lastTrading)
	}
	// Cột lệch tên 09_09 (`reference_price`) khác cột 000002 (`ref_price`).
	if gotContract.ReferencePrice.String() != "2500" {
		t.Errorf("reference_price = %s, cần 2500", gotContract.ReferencePrice)
	}
	if list, err := pg.ListContracts(ctx, pfx+"GOLD"); err != nil || len(list) != 1 {
		t.Errorf("ListContracts lọc theo commodity: %d dòng, err=%v (cần 1)", len(list), err)
	}
	if list, err := pg.ListContracts(ctx, pfx+"HANG-KHAC"); err != nil || len(list) != 0 {
		t.Errorf("ListContracts lọc commodity khác: %d dòng, err=%v (cần 0)", len(list), err)
	}
	if _, err := pg.GetContract(ctx, pfx+"KHONG-CO"); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Errorf("GetContract id không tồn tại = %v", err)
	}

	// AC-3: optimistic lock cho contract.
	contract.CeilingPrice = dec25("9999.0000")
	contract.VersionID = 99
	if err := pg.SaveContract(ctx, contract); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Errorf("contract version lệch phải trả ErrOptimisticLocking, got %v", err)
	}
	stillC, err := pg.GetContract(ctx, contractCode)
	if err != nil || stillC.CeilingPrice.String() != "2700" {
		t.Errorf("bản stale không được ghi đè: ceiling=%s err=%v (cần 2700)", stillC.CeilingPrice, err)
	}
	contract.VersionID = 1
	if err := pg.SaveContract(ctx, contract); err != nil {
		t.Errorf("contract update hợp lệ: %v", err)
	}
	if contract.VersionID != 2 {
		t.Errorf("contract version sau update = %d, cần 2", contract.VersionID)
	}

	// ── 6. Margin ratio basket + ITEMS ───────────────────────────────────────

	mb := &entity.MarginRatioBasket{
		ID: pfx + "MB", BasketCode: pfx + "MBC", BasketName: "Rổ ký quỹ test",
		Nature: "NORMAL", EffectiveDate: ptrTime(time.Now()), Status: "ACTIVE",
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
		Nature: "NORMAL", EffectiveDate: ptrTime(time.Now()), Status: "ACTIVE",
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
		FeeValue: dec25("0.0300"), Status: "ACTIVE", EffectiveDate: ptrTime(time.Now()),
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

	// ── 9. AccountType (gỡ chặn ở 09-27) ─────────────────────────────────────
	//
	// Trước 09-27: `errSchemaDrift`. Nay migration thêm cột bộ `09_09` mà
	// **không đổi bộ `000001`** ⇒ seed 09-23 (`STD_MARGIN`) không phải sửa.
	//
	// Hàng do seed 09-23 tạo đã được backfill `id = account_type_id` nên đọc
	// được qua `GetAccountType` dù gọi bằng khoá nào.
	if _, err := pg.GetAccountType(ctx, "STD_MARGIN"); err != nil {
		t.Fatalf("GetAccountType phải đọc được hàng seed 09-23: %v", err)
	}
	if list, err := pg.ListAccountTypes(ctx); err != nil || len(list) == 0 {
		t.Fatalf("ListAccountTypes: %d dòng, err=%v", len(list), err)
	}
	accType := &entity.AccountTypeConfig{
		ID: pfx + "AT1", AccountTypeCode: pfx + "AT1", AccountTypeName: "Loại test",
		AccountCategory: "MARGIN_M", Nature: "NORMAL_N",
		MaintenanceMarginPct: dec25("80.00"), CallMarginPct: dec25("70.00"),
		ForceClosePct: dec25("50.00"), ApplicableSubtype: "STANDARD",
		Status: "ACTIVE", MakerID: "maker1",
	}
	if err := pg.SaveAccountType(ctx, accType); err != nil {
		t.Fatalf("SaveAccountType: %v", err)
	}
	if accType.VersionID != 1 {
		t.Errorf("VersionID dòng mới = %d, cần 1", accType.VersionID)
	}
	gotAT, err := pg.GetAccountType(ctx, pfx+"AT1")
	if err != nil {
		t.Fatalf("GetAccountType: %v", err)
	}
	// Ngưỡng ký quỹ là **số tài chính** → phải khớp tuyệt đối, không làm tròn.
	if !gotAT.MaintenanceMarginPct.Equal(dec25("80.00")) ||
		!gotAT.CallMarginPct.Equal(dec25("70.00")) ||
		!gotAT.ForceClosePct.Equal(dec25("50.00")) {
		t.Errorf("ngưỡng ký quỹ sai: %+v", gotAT)
	}
	if _, err := pg.GetAccountType(ctx, pfx+"KHONG-CO"); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Errorf("GetAccountType id không tồn tại = %v", err)
	}

	// AC-3: optimistic lock cho account type.
	accType.CallMarginPct = dec25("65.00")
	accType.VersionID = 99
	if err := pg.SaveAccountType(ctx, accType); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Errorf("account type version lệch phải trả ErrOptimisticLocking, got %v", err)
	}
	stillAT, err := pg.GetAccountType(ctx, pfx+"AT1")
	if err != nil || stillAT.CallMarginPct.String() != "70" {
		t.Errorf("bản stale không được ghi đè: call=%s err=%v (cần 70)", stillAT.CallMarginPct, err)
	}
	accType.VersionID = 1
	if err := pg.SaveAccountType(ctx, accType); err != nil {
		t.Errorf("account type update hợp lệ: %v", err)
	}
	if accType.VersionID != 2 {
		t.Errorf("account type version sau update = %d, cần 2", accType.VersionID)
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
// Cảm biến đảo chiều của blocker 09-27 nằm ở
// `product_config_schema_reconciled_test.go` (`..._AdditiveColumnsReconciled`).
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

// 09-32: DeleteSystemParam trên PG thật đối chiếu RAM oracle, và CHECK 09_29
// chấp nhận ghi PENDING_DELETE (không còn nổ CHECK 2 giá trị của 09_28).
func TestPgProductConfig_DeleteSystemParamParity(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const key = "ZTST_DELPG"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM system_parameters WHERE param_key = '`+key+`'`)
	})

	ram := persistence.NewInMemoryProductConfigRepository()
	pg := NewPgProductConfigRepository(pool)
	p := &entity.SystemParameter{
		ParamKey: key, ParamValue: "1", DataType: "NUMBER",
		Category: "SYSTEM", MakerID: "m1",
	}
	if err := ram.SaveSystemParam(ctx, p); err != nil {
		t.Fatalf("ram save: %v", err)
	}
	if err := pg.SaveSystemParam(ctx, p); err != nil {
		t.Fatalf("pg save: %v", err)
	}

	// Sai version ⇒ cả hai sentinel, dòng còn trên cả hai nơi.
	if err := ram.DeleteSystemParam(ctx, key, 99); err != persistence.ErrOptimisticLocking {
		t.Fatalf("ram sai version: %v, want ErrOptimisticLocking", err)
	}
	if err := pg.DeleteSystemParam(ctx, key, 99); err != persistence.ErrOptimisticLocking {
		t.Fatalf("pg sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := ram.GetSystemParam(ctx, key); err != nil {
		t.Fatalf("ram dòng phải còn: %v", err)
	}
	if _, err := pg.GetSystemParam(ctx, key); err != nil {
		t.Fatalf("pg dòng phải còn: %v", err)
	}

	// Đúng version ⇒ xoá thật trên cả hai.
	if err := ram.DeleteSystemParam(ctx, key, 1); err != nil {
		t.Fatalf("ram xoá: %v", err)
	}
	if err := pg.DeleteSystemParam(ctx, key, 1); err != nil {
		t.Fatalf("pg xoá: %v", err)
	}
	if _, err := ram.GetSystemParam(ctx, key); err != persistence.ErrProductConfigNotFound {
		t.Fatalf("ram sau xoá: %v, want ErrProductConfigNotFound", err)
	}
	if _, err := pg.GetSystemParam(ctx, key); err != persistence.ErrProductConfigNotFound {
		t.Fatalf("pg sau xoá: %v, want ErrProductConfigNotFound", err)
	}
	// Xoá lần 2 ⇒ NotFound trên cả hai.
	if err := pg.DeleteSystemParam(ctx, key, 1); err != persistence.ErrProductConfigNotFound {
		t.Fatalf("pg xoá lần 2: %v, want ErrProductConfigNotFound", err)
	}

}

// 09-30: migration DROP COLUMN `status` của `system_parameters`. Test theo mẫu
// bot_principal: tự exec down.sql (khôi phục cột + CHECK 2 giá trị), xoá ledger
// rồi Migrate lại (runner bỏ qua file đã apply) ⇒ up chạy thật, cột biến mất,
// và dòng dữ liệu KHÔNG bị mất (Shared Dev Seed Rule).
func TestPgSystemParamStatus_DropColumnMigrationDownUp(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const key = "ZTST_DROPMIG"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM system_parameters WHERE param_key = '`+key+`'`)
	})

	columnExists := func() bool {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM information_schema.columns
			WHERE table_name = 'system_parameters' AND column_name = 'status'`).Scan(&n); err != nil {
			t.Fatalf("đọc information_schema.columns: %v", err)
		}
		return n > 0
	}

	// Sau Migrate (09_30 đã apply) ⇒ cột `status` KHÔNG còn.
	if columnExists() {
		t.Fatalf("sau Migrate, cột `status` phải biến mất (09_30)")
	}

	// down ⇒ cột còn lại + CHECK 2 giá trị (PENDING, APPROVED).
	down, err := migrationfiles.FS.ReadFile("09_30_system_param_drop_status.down.sql")
	if err != nil {
		t.Fatalf("đọc down.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("down error: %v", err)
	}
	if !columnExists() {
		t.Fatalf("down phải khôi phục cột `status`")
	}
	var def string
	if err := pool.QueryRow(ctx, `SELECT pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conname = 'system_parameters_status_check'
		  AND conrelid = 'system_parameters'::regclass`).Scan(&def); err != nil {
		t.Fatalf("đọc constraint: %v", err)
	}
	if !strings.Contains(def, "PENDING") || strings.Contains(def, "PENDING_DELETE") {
		t.Fatalf("CHECK sau down phải có PENDING + APPROVED, KHÔNG PENDING_DELETE: %s", def)
	}
	// Dòng tham số dùng được khi cột còn (chèn trực tiếp như seed).
	if _, err := pool.Exec(ctx, `
		INSERT INTO system_parameters (param_key, param_value, description, data_type, category, status, version_id)
		VALUES ($1, '1', 'migration test', 'STRING', 'SYSTEM', 'APPROVED', 1)`, key); err != nil {
		t.Fatalf("chèn dòng test: %v", err)
	}

	// Xóa ledger rồi Migrate lại ⇒ up chạy thật.
	if _, err := pool.Exec(ctx, `DELETE FROM schema_migrations WHERE version = '09_30_system_param_drop_status.up.sql'`); err != nil {
		t.Fatalf("xóa ledger error: %v", err)
	}
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("up lại error: %v", err)
	}
	if columnExists() {
		t.Fatalf("sau up lại, cột `status` phải biến mất")
	}
	// Dòng vẫn còn sau khi cột bị drop ⇒ dữ liệu không mất.
	var v string
	if err := pool.QueryRow(ctx, `SELECT param_value FROM system_parameters WHERE param_key = $1`, key).Scan(&v); err != nil {
		t.Fatalf("dòng test phải còn sau khi DROP COLUMN: %v", err)
	}
	if v != "1" {
		t.Fatalf("param_value sau DROP COLUMN = %q, want 1", v)
	}
	// Up lần 2 phải idempotent (`DROP COLUMN IF EXISTS`).
	up, err := migrationfiles.FS.ReadFile("09_30_system_param_drop_status.up.sql")
	if err != nil {
		t.Fatalf("đọc up.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("up lần 2 phải idempotent: %v", err)
	}
}

// 09-36: dòng thành viên có cột NULLable bị NULL phải ĐỌC ĐƯỢC (không 500).
//
// Hồi quy bẫy NULL-scan (09-25 §3.5 / 09-26 §3.4 / 09-35 `scanSystemParam`):
// `scanMember` trước đây quét 5 cột NULLable vào `string` ⇒ lỗi
// `cannot scan NULL into *string` ⇒ `GET /params/members` trả 500.
// Fixture phản ánh dữ liệu THẬT (NULL), không phải "mọi cột đều có giá trị".
func TestPgTradingMember_NullableColumnsRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "990050"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM trading_members WHERE member_code = '`+code+`'`)
	})

	if _, err := pool.Exec(ctx, `
		INSERT INTO trading_members
			(id, member_code, member_type, company_name, address, phone, website, status, maker_id, checker_id, approved_at, version_id)
		VALUES ($1, $1, 'TRADING_MEMBER', 'Cty NULL', NULL, NULL, NULL, 'ACTIVE', NULL, NULL, NULL, 1)`, code); err != nil {
		t.Fatalf("chèn dòng có cột NULL: %v", err)
	}

	pg := NewPgProductConfigRepository(pool)
	got, err := pg.GetTradingMember(ctx, code)
	if err != nil {
		t.Fatalf("đọc dòng có cột NULL: %v", err)
	}
	if got.Address != "" || got.Phone != "" || got.Website != "" || got.MakerID != "" || got.CheckerID != "" {
		t.Fatalf("cột NULL phải rút về chuỗi rỗng, got %+v", got)
	}
	if got.CompanyName != "Cty NULL" || got.Status != "ACTIVE" || got.MemberCode != code {
		t.Fatalf("dữ liệu đọc sai: %+v", got)
	}
	// List cũng phải đọc được (cùng đường scan).
	list, err := pg.ListTradingMembers(ctx)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	found := false
	for _, m := range list {
		if m.MemberCode == code {
			found = true
		}
	}
	if !found {
		t.Fatalf("list không thấy dòng %s", code)
	}
}

// 09-36: DeleteTradingMember trên PG thật — sai version => OptimisticLocking,
// đúng version => xoá thật, xoá lần 2 => NotFound.
func TestPgTradingMember_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "990051"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM trading_members WHERE member_code = '`+code+`'`)
	})

	pg := NewPgProductConfigRepository(pool)
	m := &entity.TradingMember{
		ID: code, MemberCode: code, MemberType: "TRADING_MEMBER",
		CompanyName: "Cty X", Status: "ACTIVE", MakerID: "m1",
	}
	if err := pg.SaveTradingMember(ctx, m); err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := pg.DeleteTradingMember(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetTradingMember(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	if err := pg.DeleteTradingMember(ctx, code, 1); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetTradingMember(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
	if err := pg.DeleteTradingMember(ctx, code, 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("xoá lần 2: %v, want ErrProductConfigNotFound", err)
	}
}

// 09-33: migration nới `trading_members.company_name` 255 => 4000.
// Test theo mẫu `TestPgSystemParamStatus_DropColumnMigrationDownUp`: tự exec
// down.sql, xoá ledger rồi Migrate lại ⇒ up chạy thật, và up lần 2 idempotent.
func TestPgTradingMember_CompanyNameWidenedMigration(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	charLen := func() int {
		t.Helper()
		var n int
		if err := pool.QueryRow(ctx, `SELECT character_maximum_length FROM information_schema.columns
			WHERE table_name = 'trading_members' AND column_name = 'company_name'`).Scan(&n); err != nil {
			t.Fatalf("đọc information_schema.columns: %v", err)
		}
		return n
	}

	if got := charLen(); got != 4000 {
		t.Fatalf("sau Migrate, company_name phải VARCHAR(4000), got %d", got)
	}

	down, err := migrationfiles.FS.ReadFile("09_33_members_company_name_widen.down.sql")
	if err != nil {
		t.Fatalf("đọc down.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(down)); err != nil {
		t.Fatalf("down error: %v", err)
	}
	if got := charLen(); got != 255 {
		t.Fatalf("down phải đưa về VARCHAR(255), got %d", got)
	}

	// Xoá ledger rồi Migrate lại ⇒ up chạy thật.
	if _, err := pool.Exec(ctx, `DELETE FROM schema_migrations WHERE version = '09_33_members_company_name_widen.up.sql'`); err != nil {
		t.Fatalf("xóa ledger error: %v", err)
	}
	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("up lại error: %v", err)
	}
	if got := charLen(); got != 4000 {
		t.Fatalf("sau up lại, company_name phải VARCHAR(4000), got %d", got)
	}

	// Up lần 2 phải idempotent.
	up, err := migrationfiles.FS.ReadFile("09_33_members_company_name_widen.up.sql")
	if err != nil {
		t.Fatalf("đọc up.sql: %v", err)
	}
	if _, err := pool.Exec(ctx, string(up)); err != nil {
		t.Fatalf("up lần 2 phải idempotent: %v", err)
	}
}

// 09-36 reflect: trùng khoá UNIQUE ở DB phải thành sentinel `ErrDuplicateKey`
// (handler map sang 409), KHÔNG phải lỗi pgx thô ⇒ 500.
//
// Khoá tự nhiên là `member_code` (ON CONFLICT member_code) nhưng `id` là PK ⇒
// dòng "legacy" (id ≠ member_code) vẫn có thể va PK khi tạo mới ⇒ phải bắt
// 23505 và trả sentinel chung.
func TestPgTradingMember_DuplicateKeyReturnsConflict(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const id = "990099"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM trading_members WHERE id = '`+id+`' OR member_code = '`+id+`' OR member_code = '770099'`)
	})
	if _, err := pool.Exec(ctx, `INSERT INTO trading_members
		(id, member_code, member_type, company_name, status, version_id)
		VALUES ($1, '770099', 'TRADING_MEMBER', 'Cty legacy', 'ACTIVE', 1)`, id); err != nil {
		t.Fatalf("insert dòng legacy: %v", err)
	}
	pg := NewPgProductConfigRepository(pool)
	m := &entity.TradingMember{
		ID: id, MemberCode: id, MemberType: "TRADING_MEMBER",
		CompanyName: "Cty moi", Status: "ACTIVE", MakerID: "m1",
	}
	if err := pg.SaveTradingMember(ctx, m); !errors.Is(err, persistence.ErrDuplicateKey) {
		t.Fatalf("trùng PK id phải trả ErrDuplicateKey, got %v", err)
	}
}

// TestPgCommodity_DeleteVersionGuard — DELETE hàng hóa trên PostgreSQL thật
// (09-38): sai version ⇒ ErrOptimisticLocking; đúng version ⇒ dòng mất; dòng dev
// seed `ZLE` **không** bị đụng (fixture mã riêng theo Shared Dev Seed Rule).
func TestPgCommodity_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTCOM38"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = '`+code+`'`)
	})

	pg := NewPgProductConfigRepository(pool)
	comm := &entity.CommodityConfig{
		CommodityCode: code, CommodityName: "Cty test", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.0001"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("100.0000"), Status: "ACTIVE",
		PriceLimitType: "ABSOLUTE", PriceLimitValue: decimal.RequireFromString("500"),
		Lot: 1, MinQty: 1,
	}
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Sai version ⇒ ErrOptimisticLocking, dòng còn.
	if err := pg.DeleteCommodity(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetCommodity(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	// Mã không có ⇒ NotFound.
	if err := pg.DeleteCommodity(ctx, "ZTSTNOPE38", 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("mã lạ: %v, want ErrProductConfigNotFound", err)
	}
	// Đúng version ⇒ xoá thật.
	if err := pg.DeleteCommodity(ctx, code, comm.VersionID); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetCommodity(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
	// Dòng dev seed `ZLE` còn nguyên.
	if _, err := pg.GetCommodity(ctx, "ZLE"); err != nil {
		t.Fatalf("dòng dev seed ZLE phải còn: %v", err)
	}
}

// TestPgContract_DeleteVersionGuard — DELETE hợp đồng trên PostgreSQL thật
// (09-39): sai version ⇒ ErrOptimisticLocking; đúng version ⇒ dòng mất; dòng
// dev seed `ZLEK25` **không** bị đụng (fixture mã riêng theo Shared Dev Seed Rule).
func TestPgContract_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTHD39"
	const commCode = "ZTSTHH39"

	pg := NewPgProductConfigRepository(pool)

	// Fixture hàng hóa: FK `contracts_commodity_code_fkey` ⇒ hợp đồng cần HH tồn tại.
	comm := &entity.CommodityConfig{
		CommodityCode: commCode, CommodityName: "HH test", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.0001"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("100.0000"), Status: "ACTIVE",
		PriceLimitType: "ABSOLUTE", PriceLimitValue: decimal.RequireFromString("500"),
		Lot: 1, MinQty: 1,
	}
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("seed hàng hóa: %v", err)
	}
	// Cleanup chạy LIFO ⇒ đăng ký HH TRƯỚC để HĐ bị xoá trước (FK).
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = '`+commCode+`'`)
	})
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = '`+code+`'`)
	})
	// `last_trading_day` BẮT BUỘC: cột `000002.last_trading_date` NOT NULL
	// được ghi kèm từ `last_trading_day` ⇒ nil ⇒ Postgres từ chối.
	ltd := time.Date(2025, 5, 20, 0, 0, 0, 0, time.UTC)
	contract := &entity.ContractConfig{
		ContractCode: code, CommodityCode: commCode, ContractName: "HD test",
		LastTradingDay: &ltd,
		Status:         "PENDING_TRADING", ExpiryMonth: 5, ExpiryYear: 2025,
		FloorPrice:      decimal.RequireFromString("650.0000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
	}
	if err := pg.SaveContract(ctx, contract); err != nil {
		t.Fatalf("save: %v", err)
	}

	// Sai version ⇒ ErrOptimisticLocking, dòng còn.
	if err := pg.DeleteContract(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetContract(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	// Mã không có ⇒ NotFound.
	if err := pg.DeleteContract(ctx, "ZTSTNOPE39", 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("mã lạ: %v, want ErrProductConfigNotFound", err)
	}
	// Đúng version ⇒ xoá thật.
	if err := pg.DeleteContract(ctx, code, contract.VersionID); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetContract(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
	// Dòng dev seed `ZLEK25` còn nguyên.
	if _, err := pg.GetContract(ctx, "ZLEK25"); err != nil {
		t.Fatalf("dòng dev seed ZLEK25 phải còn: %v", err)
	}
}

// TestPgContract_DeleteChoHienTaiBaoGia — hợp đồng **còn báo giá** thì KHÔNG
// được xoá (09-39 UNIFY follow-up).
//
// `contract_quotes.contract_code` là FK **ON DELETE CASCADE** ⇒ `DELETE FROM contracts`
// sẽ xoá luôn dòng báo giá (nguồn giá cho market data) mà KHÔNG báo lỗi ⇒ mất dữ liệu
// im lặng. Guard: chỉ xoá khi hợp đồng không còn báo giá nào tham chiếu.
func TestPgContract_DeleteChoHienTaiBaoGia(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTQT39"
	const commCode = "ZTSTHQ39"

	pg := NewPgProductConfigRepository(pool)
	comm := &entity.CommodityConfig{
		CommodityCode: commCode, CommodityName: "HH test", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.0001"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("100.0000"), Status: "ACTIVE",
		PriceLimitType: "ABSOLUTE", PriceLimitValue: decimal.RequireFromString("500"),
		Lot: 1, MinQty: 1,
	}
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("seed hang hoa: %v", err)
	}
	ltd := time.Date(2025, 5, 20, 0, 0, 0, 0, time.UTC)
	contract := &entity.ContractConfig{
		ContractCode: code, CommodityCode: commCode, ContractName: "HD co bao gia",
		LastTradingDay: &ltd,
		Status:         "PENDING_TRADING", ExpiryMonth: 5, ExpiryYear: 2025,
		FloorPrice:      decimal.RequireFromString("650.0000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
	}
	if err := pg.SaveContract(ctx, contract); err != nil {
		t.Fatalf("save hop dong: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO contract_quotes (contract_code, last_price, bid_price, ask_price, volume)
		 VALUES ($1, 1040.5000, 1040.0000, 1041.0000, 10.0000)`, code); err != nil {
		t.Fatalf("seed bao gia: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM contract_quotes WHERE contract_code = '`+code+`'`)
		_, _ = pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = '`+code+`'`)
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = '`+commCode+`'`)
	})

	// Xoá khi còn báo giá ⇒ ErrReferenced (409 ở handler), KHÔNG xoá im lặng.
	if err := pg.DeleteContract(ctx, code, contract.VersionID); !errors.Is(err, persistence.ErrReferenced) {
		t.Fatalf("xoá hop dong con bao gia: %v, want ErrReferenced", err)
	}
	if _, err := pg.GetContract(ctx, code); err != nil {
		t.Fatalf("hop dong phai con: %v", err)
	}
	var quotes int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM contract_quotes WHERE contract_code = $1`, code).Scan(&quotes); err != nil {
		t.Fatalf("dem bao gia: %v", err)
	}
	if quotes != 1 {
		t.Fatalf("du lieu bao gia bi xoa (%d dong) — FK CASCADE khong duoc chay", quotes)
	}
}

// TestPgContract_DeleteChoHienTaiViThe — hợp đồng **còn vị thế** thì KHÔNG được
// xoá (09-39 UNIFY follow-up 2).
//
// `migrations/07_19_positions.up.sql:50` khai `positions.contract_code` là FK
// **ON DELETE CASCADE** ⇒ xoá hợp đồng sẽ xoá luôn vị thế mà KHÔNG báo lỗi.
// Dev DB đã bị hand-patch thành NO ACTION ⇒ không thể tin dev DB, phải đọc DDL
// migration. Guard trong `DeleteContract` độc lập FK action.
func TestPgContract_DeleteChoHienTaiViThe(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTVT39"
	const commCode = "ZTSTHV39"

	// Cần một `sub_account_no` hợp lệ (FK positions -> sub_accounts).
	var subAccount string
	if err := pool.QueryRow(ctx,
		`SELECT sub_account_no FROM sub_accounts ORDER BY sub_account_no LIMIT 1`).Scan(&subAccount); err != nil {
		t.Skipf("khong co sub_account de tao vi the: %v", err)
	}

	pg := NewPgProductConfigRepository(pool)
	comm := &entity.CommodityConfig{
		CommodityCode: commCode, CommodityName: "HH test", CommodityGroup: "AGRICULTURE",
		Exchange: "CBOT", MinTickStep: decimal.RequireFromString("0.0001"),
		PriceQuoteUnit: decimal.RequireFromString("1.0000"), CurrencyCode: "USD",
		MarginOriginalCurrency: decimal.RequireFromString("100.0000"), Status: "ACTIVE",
		PriceLimitType: "ABSOLUTE", PriceLimitValue: decimal.RequireFromString("500"),
		Lot: 1, MinQty: 1,
	}
	if err := pg.SaveCommodity(ctx, comm); err != nil {
		t.Fatalf("seed hang hoa: %v", err)
	}
	ltd := time.Date(2025, 5, 20, 0, 0, 0, 0, time.UTC)
	contract := &entity.ContractConfig{
		ContractCode: code, CommodityCode: commCode, ContractName: "HD co vi the",
		LastTradingDay: &ltd,
		Status:         "PENDING_TRADING", ExpiryMonth: 5, ExpiryYear: 2025,
		FloorPrice:      decimal.RequireFromString("650.0000"),
		CeilingPrice:    decimal.RequireFromString("1450.0000"),
		SettlementPrice: decimal.RequireFromString("1040.5000"),
		ReferencePrice:  decimal.RequireFromString("1040.5000"),
	}
	if err := pg.SaveContract(ctx, contract); err != nil {
		t.Fatalf("save hop dong: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO positions (sub_account_no, contract_code, long_qty) VALUES ($1, $2, 1)`,
		subAccount, code); err != nil {
		t.Fatalf("seed vi the: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM positions WHERE contract_code = '`+code+`'`)
		_, _ = pool.Exec(ctx, `DELETE FROM contracts WHERE contract_code = '`+code+`'`)
		_, _ = pool.Exec(ctx, `DELETE FROM commodities WHERE commodity_code = '`+commCode+`'`)
	})

	if err := pg.DeleteContract(ctx, code, contract.VersionID); !errors.Is(err, persistence.ErrReferenced) {
		t.Fatalf("xoá hop dong con vi the: %v, want ErrReferenced", err)
	}
	if _, err := pg.GetContract(ctx, code); err != nil {
		t.Fatalf("hop dong phai con: %v", err)
	}
	var pos int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM positions WHERE contract_code = $1`, code).Scan(&pos); err != nil {
		t.Fatalf("dem vi the: %v", err)
	}
	if pos != 1 {
		t.Fatalf("vi the bi xoa (%d dong) — FK CASCADE khong duoc chay", pos)
	}
}

// TestPgMarginBasket_ToleratesNullOptionalColumns — dòng đại diện với NULL ở MỌI
// cột nullable (09-41).
//
// `margin_ratio_baskets` có **0 dòng** ⇒ chưa có đường đọc nào được kiểm chứng.
// `effective_date`/`expiry_date`/`maker_id`/`checker_id` đều NULLABLE, còn entity
// khai `time.Time`/`string` ⇒ quét NULL vào là lỗi ⇒ 500. Test này chèn bằng
// **RAW SQL** (không đi qua code đang test) để dòng thật có NULL ở mọi cột
// nullable, rồi assert đường đọc chạy được.
func TestPgMarginBasket_ToleratesNullOptionalColumns(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTMB41"

	_, err := pool.Exec(ctx,
		`INSERT INTO margin_ratio_baskets
			(id, basket_code, basket_name, nature, effective_date, expiry_date,
			 status, approval_status, maker_id, checker_id, version_id)
		 VALUES ($1,$2,$3,'NORMAL',NULL,NULL,'ACTIVE','PENDING',NULL,NULL,1)`,
		code, code, "Ro NULL test")
	if err != nil {
		t.Fatalf("chen raw SQL: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM margin_ratio_basket_items WHERE basket_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM margin_ratio_baskets WHERE id = $1`, code)
	})

	pg := NewPgProductConfigRepository(pool)
	b, err := pg.GetMarginBasket(ctx, code)
	if err != nil {
		t.Fatalf("dòng NULL phải đọc được (không lỗi scan): %v", err)
	}
	if b.BasketCode != code {
		t.Fatalf("basket_code = %q, want %q", b.BasketCode, code)
	}
	if b.EffectiveDate != nil {
		t.Fatalf("effective_date NULL phải đọc thành nil, got %v", b.EffectiveDate)
	}
	if b.ExpiryDate != nil {
		t.Fatalf("expiry_date NULL phải đọc thành nil, got %v", b.ExpiryDate)
	}
	if b.MakerID != "" || b.CheckerID != "" {
		t.Fatalf("maker/checker NULL phải đọc thành rỗng, got %q/%q", b.MakerID, b.CheckerID)
	}
	// List cũng phải đọc được (đường đọc khác với Get).
	list, err := pg.ListMarginBaskets(ctx)
	if err != nil {
		t.Fatalf("list rổ có dòng NULL: %v", err)
	}
	found := false
	for _, item := range list {
		if item.ID == code {
			found = true
		}
	}
	if !found {
		t.Fatalf("list phải trả về dòng NULL (id=%s)", code)
	}
}

// TestPgMarginBasket_DeleteVersionGuard — DELETE rổ: sai version ⇒
// ErrOptimisticLocking; đúng version ⇒ xoá thật; rổ còn items ⇒ ErrReferenced
// (FK NO ACTION ở dev DB nhưng DDL 09_09 khai CASCADE ⇒ chặn ở tầng app).
func TestPgMarginBasket_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTMBD41"

	pg := NewPgProductConfigRepository(pool)
	basket := &entity.MarginRatioBasket{
		ID: code, BasketCode: code, BasketName: "Ro delete test", Nature: "NORMAL",
		Status: "ACTIVE", ApprovalStatus: "ACTIVE",
		EffectiveDate: ptrTime(time.Now()),
	}
	if err := pg.SaveMarginBasket(ctx, basket); err != nil {
		t.Fatalf("save ro: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM margin_ratio_basket_items WHERE basket_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM margin_ratio_baskets WHERE id = $1`, code)
	})

	// Sai version ⇒ ErrOptimisticLocking, dòng còn.
	if err := pg.DeleteMarginBasket(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetMarginBasket(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	// Mã không có ⇒ NotFound.
	if err := pg.DeleteMarginBasket(ctx, "ZTSTNOPE41", 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("mã lạ: %v, want ErrProductConfigNotFound", err)
	}
	// Đúng version ⇒ xoá thật.
	if err := pg.DeleteMarginBasket(ctx, code, basket.VersionID); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetMarginBasket(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
}

// TestPgLimitBasket_ToleratesNullOptionalColumns — dòng đại diện với NULL ở MỌI
// cột nullable (09-42).
//
// `position_limit_baskets` có **0 dòng** ⇒ chưa có đường đọc nào được kiểm chứng.
// `effective_date`/`expiry_date`/`maker_id`/`checker_id` đều NULLABLE, còn entity
// khai `time.Time`/`string` ⇒ quét NULL vào là lỗi ⇒ 500. Test này chèn bằng
// **RAW SQL** (không đi qua code đang test) để dòng thật có NULL ở mọi cột
// nullable, rồi assert đường đọc chạy được.
func TestPgLimitBasket_ToleratesNullOptionalColumns(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTLB42"

	_, err := pool.Exec(ctx,
		`INSERT INTO position_limit_baskets
			(id, basket_code, basket_name, nature, effective_date, expiry_date,
			 status, approval_status, maker_id, checker_id, version_id)
		 VALUES ($1,$2,$3,'NORMAL',NULL,NULL,'ACTIVE','PENDING',NULL,NULL,1)`,
		code, code, "Ro NULL test")
	if err != nil {
		t.Fatalf("chen raw SQL: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_basket_items WHERE basket_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_baskets WHERE id = $1`, code)
	})

	pg := NewPgProductConfigRepository(pool)
	b, err := pg.GetLimitBasket(ctx, code)
	if err != nil {
		t.Fatalf("dòng NULL phải đọc được (không lỗi scan): %v", err)
	}
	if b.BasketCode != code {
		t.Fatalf("basket_code = %q, want %q", b.BasketCode, code)
	}
	if b.EffectiveDate != nil {
		t.Fatalf("effective_date NULL phải đọc thành nil, got %v", b.EffectiveDate)
	}
	if b.ExpiryDate != nil {
		t.Fatalf("expiry_date NULL phải đọc thành nil, got %v", b.ExpiryDate)
	}
	if b.MakerID != "" || b.CheckerID != "" {
		t.Fatalf("maker/checker NULL phải đọc thành rỗng, got %q/%q", b.MakerID, b.CheckerID)
	}
	list, err := pg.ListLimitBaskets(ctx)
	if err != nil {
		t.Fatalf("list rổ có dòng NULL: %v", err)
	}
	found := false
	for _, item := range list {
		if item.ID == code {
			found = true
		}
	}
	if !found {
		t.Fatalf("list phải trả về dòng NULL (id=%s)", code)
	}
}

// TestPgLimitBasket_DeleteVersionGuard — DELETE rổ: sai version ⇒
// ErrOptimisticLocking; mã lạ ⇒ NotFound; đúng version ⇒ xoá thật.
func TestPgLimitBasket_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTLBD42"

	pg := NewPgProductConfigRepository(pool)
	basket := &entity.PositionLimitBasket{
		ID: code, BasketCode: code, BasketName: "Ro delete test", Nature: "NORMAL",
		Status: "ACTIVE", ApprovalStatus: "ACTIVE",
		EffectiveDate: ptrTime(time.Now()),
	}
	if err := pg.SaveLimitBasket(ctx, basket); err != nil {
		t.Fatalf("save ro: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_basket_items WHERE basket_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_baskets WHERE id = $1`, code)
	})

	if err := pg.DeleteLimitBasket(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetLimitBasket(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	if err := pg.DeleteLimitBasket(ctx, "ZTSTNOPE42", 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("mã lạ: %v, want ErrProductConfigNotFound", err)
	}
	if err := pg.DeleteLimitBasket(ctx, code, basket.VersionID); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetLimitBasket(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
}

// TestPgLimitBasket_ItemsSurviveNilSave — lưu rổ với `Items = nil` ⇒ **KHÔNG**
// xoá dòng hạn mức đang có (defect nhánh duyệt `product_config_service.go:208`).
func TestPgLimitBasket_ItemsSurviveNilSave(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTLBW42"

	pg := NewPgProductConfigRepository(pool)
	basket := &entity.PositionLimitBasket{
		ID: code, BasketCode: code, BasketName: "Ro items test", Nature: "NORMAL",
		Status: "ACTIVE", ApprovalStatus: "ACTIVE",
		EffectiveDate: ptrTime(time.Now()),
		Items: []entity.PositionLimitBasketItem{{
			ID: code + "-COMMODITY-ZLE", BasketID: code, RefType: "COMMODITY", RefCode: "ZLE",
			IndividualLimit: 100, CorporateLimit: 500,
		}},
	}
	if err := pg.SaveLimitBasket(ctx, basket); err != nil {
		t.Fatalf("save ro co items: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_basket_items WHERE basket_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM position_limit_baskets WHERE id = $1`, code)
	})

	// Lưu lại với Items = nil (đúng shape của nhánh duyệt) ⇒ items phải còn.
	basket.Items = nil
	if err := pg.SaveLimitBasket(ctx, basket); err != nil {
		t.Fatalf("save ro Items=nil: %v", err)
	}
	got, err := pg.GetLimitBasket(ctx, code)
	if err != nil {
		t.Fatalf("get ro: %v", err)
	}
	if len(got.Items) != 1 {
		t.Fatalf("items sau khi lưu Items=nil = %d, want 1 (KHÔNG được xoá sạch)", len(got.Items))
	}
}

// TestPgFeeSchedule_ToleratesNullOptionalColumns — dòng đại diện với NULL ở MỌI
// cột nullable (09-44).
//
// `fee_schedules` có **0 dòng** ⇒ chưa có đường đọc nào được kiểm chứng.
// `min_fee`/`max_fee`/`effective_date`/`expiry_date`/`maker_id`/`checker_id` đều
// NULLABLE ⇒ quét NULL vào kiểu non-pointer = lỗi ⇒ 500. Test này chèn bằng
// **RAW SQL** (không đi qua code đang test) rồi assert đường đọc chạy được.
func TestPgFeeSchedule_ToleratesNullOptionalColumns(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTFE44"

	_, err := pool.Exec(ctx,
		`INSERT INTO fee_schedules
			(id, fee_code, fee_name, fee_type, nature, scope, min_fee, max_fee,
			 calc_type, calc_mode, calc_basis, fee_value, status, effective_date,
			 expiry_date, channel, order_side, maker_id, checker_id, version_id)
		 VALUES ($1,$2,$3,'TRADING_FEE','SYSTEM','ALL',NULL,NULL,
			 'FIXED','FIXED_VALUE','TRANSACTION_QTY',0,'ACTIVE',NULL,
			 NULL,'ALL','ALL',NULL,NULL,1)`,
		code, code, "Phi NULL test")
	if err != nil {
		t.Fatalf("chen raw SQL: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedule_details WHERE fee_schedule_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedules WHERE id = $1`, code)
	})

	pg := NewPgProductConfigRepository(pool)
	f, err := pg.GetFeeSchedule(ctx, code)
	if err != nil {
		t.Fatalf("dòng NULL phải đọc được (không lỗi scan): %v", err)
	}
	if f.FeeCode != code {
		t.Fatalf("fee_code = %q, want %q", f.FeeCode, code)
	}
	if f.EffectiveDate != nil {
		t.Fatalf("effective_date NULL phải đọc thành nil, got %v", f.EffectiveDate)
	}
	if f.ExpiryDate != nil {
		t.Fatalf("expiry_date NULL phải đọc thành nil, got %v", f.ExpiryDate)
	}
	if f.MakerID != "" || f.CheckerID != "" {
		t.Fatalf("maker/checker NULL phải đọc thành rỗng, got %q/%q", f.MakerID, f.CheckerID)
	}
	if !f.MinFee.IsZero() || !f.MaxFee.IsZero() {
		t.Fatalf("min/max NULL phải đọc thành 0, got %v/%v", f.MinFee, f.MaxFee)
	}
	list, err := pg.ListFeeSchedules(ctx)
	if err != nil {
		t.Fatalf("list biểu phí có dòng NULL: %v", err)
	}
	found := false
	for _, item := range list {
		if item.ID == code {
			found = true
		}
	}
	if !found {
		t.Fatalf("list phải trả về dòng NULL (id=%s)", code)
	}
}

// TestPgFeeSchedule_DeleteVersionGuard — DELETE biểu phí: sai version ⇒
// ErrOptimisticLocking; mã lạ ⇒ NotFound; đúng version ⇒ xoá thật.
func TestPgFeeSchedule_DeleteVersionGuard(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTFED44"

	pg := NewPgProductConfigRepository(pool)
	fee := &entity.FeeScheduleConfig{
		ID: code, FeeCode: code, FeeName: "Phi delete test", FeeType: "TRADING_FEE",
		Nature: "SYSTEM", Scope: "ALL", CalcType: "FIXED", CalcMode: "FIXED_VALUE",
		CalcBasis: "TRANSACTION_QTY", Status: "ACTIVE", Channel: "ALL", OrderSide: "ALL",
		EffectiveDate: ptrTime(time.Now()),
	}
	if err := pg.SaveFeeSchedule(ctx, fee); err != nil {
		t.Fatalf("save bieu phi: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedule_details WHERE fee_schedule_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedules WHERE id = $1`, code)
	})

	if err := pg.DeleteFeeSchedule(ctx, code, 99); !errors.Is(err, persistence.ErrOptimisticLocking) {
		t.Fatalf("sai version: %v, want ErrOptimisticLocking", err)
	}
	if _, err := pg.GetFeeSchedule(ctx, code); err != nil {
		t.Fatalf("dòng phải còn: %v", err)
	}
	if err := pg.DeleteFeeSchedule(ctx, "ZTSTNOPE44", 1); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("mã lạ: %v, want ErrProductConfigNotFound", err)
	}
	if err := pg.DeleteFeeSchedule(ctx, code, fee.VersionID); err != nil {
		t.Fatalf("xoá: %v", err)
	}
	if _, err := pg.GetFeeSchedule(ctx, code); !errors.Is(err, persistence.ErrProductConfigNotFound) {
		t.Fatalf("sau xoá: %v, want ErrProductConfigNotFound", err)
	}
}

// TestPgFeeSchedule_DetailsSurviveNilSave — lưu biểu phí với `Details = nil` ⇒
// **KHÔNG** xoá dòng chi tiết đang có (defect nhánh duyệt
// `product_config_service.go:219`).
func TestPgFeeSchedule_DetailsSurviveNilSave(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	const code = "ZTSTFEW44"

	pg := NewPgProductConfigRepository(pool)
	fee := &entity.FeeScheduleConfig{
		ID: code, FeeCode: code, FeeName: "Phi details test", FeeType: "TRADING_FEE",
		Nature: "SYSTEM", Scope: "ALL", CalcType: "FIXED", CalcMode: "FIXED_VALUE",
		CalcBasis: "TRANSACTION_QTY", Status: "ACTIVE", Channel: "ALL", OrderSide: "ALL",
		EffectiveDate: ptrTime(time.Now()),
		Details: []entity.FeeScheduleItem{{
			ID: "ZTSTFEW44-detail-1", FeeScheduleID: code, RefType: "COMMODITY",
			RefCode: "ZLE", FeeValue: decimal.RequireFromString("350.0000"),
		}},
	}
	if err := pg.SaveFeeSchedule(ctx, fee); err != nil {
		t.Fatalf("save bieu phi co details: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedule_details WHERE fee_schedule_id = $1`, code)
		_, _ = pool.Exec(ctx, `DELETE FROM fee_schedules WHERE id = $1`, code)
	})

	// Lưu lại với Details = nil (đúng shape của nhánh duyệt) ⇒ details phải còn.
	fee.Details = nil
	if err := pg.SaveFeeSchedule(ctx, fee); err != nil {
		t.Fatalf("save bieu phi Details=nil: %v", err)
	}
	got, err := pg.GetFeeSchedule(ctx, code)
	if err != nil {
		t.Fatalf("get bieu phi: %v", err)
	}
	if len(got.Details) != 1 {
		t.Fatalf("details sau khi lưu Details=nil = %d, want 1 (KHÔNG được xoá sạch)", len(got.Details))
	}
}
