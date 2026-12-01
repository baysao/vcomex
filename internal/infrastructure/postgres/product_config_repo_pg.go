package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// PgProductConfigRepository: 31 method cua
// `persistence.ProductConfigRepository` tren 10 bang (09-25 Task 3).
//
// YEU CAU CUNG (Fact 7 / AC-1 / AC-4): adapter la **delegate thang**, KHONG
// fallback ve RAM. 8/10 aggregate nay quyet dinh chinh sach tai chinh (bieu phi,
// ty le ky quy, gioi han vi the, loai tai khoan). Neu PG va RAM cung ton tai,
// mot thay doi tren UI co the co hieu luc luc khong — vo chinh sach tai chinh.
// Neu PG khong tra duoc => tra loi, KHONG am thanh tra gia tri seed.
//
// Ngữ nghĩa bám oracle RAM (`persistence/product_config_repo.go`):
//
//   - `Get*` khong co dong => `persistence.ErrProductConfigNotFound`.
//
//   - `Save*` (9 aggregate co version_id) là **optimistic lock**: so version
//     client mang vao voi version trong DB; lech => `ErrOptimisticLocking`.
//     Insert moi => version_id = 1. RAM **ghi lai** version (va updated_at o
//     2 aggregate) vao struct cua caller nen adapter cung phai.
//
//   - Version client CHỈ là điều kiện so sánh, **không bao giờ** là giá trị
//     ghi vào dòng mới: nhánh INSERT luôn đặt version_id = 1 (đúng RAM). Vì
//     `COALESCE(x,1)` không thay 0 — `COALESCE(0,1)` vẫn là 0 — nên phải
//     viết thẳng hằng `1` chứ không dựa vào COALESCE. Test bắt được lỗi này.
//
//   - `SaveApprovalTransaction` **khong** co version (RAM ghi de thang).
//
//   - `ListContracts(commodityCode)`: rong = khong loc.
//
//   - `ListPendingApprovalTransactions`: loc `status = 'PENDING'`.
//
// DEVIATION (co chu dich): RAM **khong luu** `Items` / `Details` cua basket &
// fee schedule (chi nam trong struct, chet khi doc lai). PG **co luu** vao bang
// con trong migration 09_09. Ly do: bo qua 3 bang con tao bao loi im lang —
// header doc duoc rong ma khong bao gio co dong. 31 method (09-32 them
// DeleteSystemParam) cap aggregate giu nguyen parit voi RAM.
type PgProductConfigRepository struct {
	pool *pgxpool.Pool
}

// NewPgProductConfigRepository khoi tao adapter Postgres cho ProductConfigRepository.
func NewPgProductConfigRepository(pool *pgxpool.Pool) *PgProductConfigRepository {
	return &PgProductConfigRepository{pool: pool}
}

// Compile-time check: adapter thoa day du 31 method cua interface.
var _ persistence.ProductConfigRepository = (*PgProductConfigRepository)(nil)

// queryer la phan giao tiep dung chung cho `*pgxpool.Pool` va `pgx.Tx` — de
// 3 aggregate co bang con (margin/limit basket, fee schedule) ghi header + dong
// con trong **cung mot transaction**.
type queryer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// upsertVersioned chay 1 cau `INSERT ... ON CONFLICT DO UPDATE ... WHERE
// version_id = $expected ... RETURNING version_id`.
//
// Tra ve version_id moi (RAM ghi lai vao struct cua caller). Khong co dong
// trả về (pgx.ErrNoRows) **chi** xay ra khi dong da ton tai nhung version lech
// => day chinh la `ErrOptimisticLocking` cua RAM. SQL co loi thi tra loi do.
func upsertVersioned(ctx context.Context, q queryer, sql string, args ...any) (int64, error) {
	var newVer int64
	err := q.QueryRow(ctx, sql, args...).Scan(&newVer)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, persistence.ErrOptimisticLocking
	}
	if err != nil {
		return 0, err
	}
	return newVer, nil
}

// inTx chay fn trong transaction: commit khi fn tra nil, rollback khi co loi.
// Khong de lai trang thai dang do (AC-1 — mot lan save hoac tat ca).
func inTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

// collectRows gom het dong cua rows vao func scan (dung chung cho 9 List*).
func collectRows(rows pgx.Rows, scan func(pgx.Rows) error) error {
	defer rows.Close()
	for rows.Next() {
		if err := scan(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// ── 1. System parameters (3) ──────────────────────────────────────────────────

// 09-34: bỏ cột `status` (gỡ luồng maker-checker của tham số hệ thống) ⇒
// `sysParamColumns` còn 9 cột ⇒ **placeholder của INSERT phải đánh số lại**
// ($1..$7, COALESCE($8,now()),1) và version là $9. Quên đánh số lại ⇒ upsert
// luôn so version với 0 ⇒ mọi lần sửa trả 409.
const sysParamColumns = `param_key, param_value, description, data_type, category,
	maker_id, checker_id, updated_at, version_id`

func scanSystemParam(row pgx.Row) (*entity.SystemParameter, error) {
	p := &entity.SystemParameter{}
	// `description`/`maker_id`/`checker_id`/`updated_at` là cột NULLable trong
	// schema (`09_09`) nhưng entity khai `string`/`time.Time` ⇒ quét thẳng vào
	// `string` lỗi `cannot scan NULL into *string` ⇒ **mọi** dòng có
	// `checker_id` NULL (mặc định của bảng, và mọi dòng tạo từ màn Backoffice)
	// làm `GET /params/system` trả 500. Bẫy NULL-scan 09-25 §3.5 / 09-26 §3.4,
	// đã dính lần thứ ba ở aggregate `system_parameters` (09-29-FIX).
	// Quét qua `*string`/`*time.Time` rồi rút về zero value — cùng cách
	// `scanCfgCommodity` đã làm cho `commodities`.
	var description, maker, checker *string
	var updatedAt *time.Time
	err := row.Scan(&p.ParamKey, &p.ParamValue, &description, &p.DataType, &p.Category,
		&maker, &checker, &updatedAt, &p.VersionID)
	if err != nil {
		return nil, err
	}
	p.Description = derefString(description)
	p.MakerID = derefString(maker)
	p.CheckerID = derefString(checker)
	if updatedAt != nil {
		p.UpdatedAt = *updatedAt
	}
	return p, nil
}

func (r *PgProductConfigRepository) GetSystemParam(ctx context.Context, key string) (*entity.SystemParameter, error) {
	p, err := scanSystemParam(r.pool.QueryRow(ctx,
		`SELECT `+sysParamColumns+` FROM system_parameters WHERE param_key = $1`, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return p, err
}

func (r *PgProductConfigRepository) ListSystemParams(ctx context.Context) ([]entity.SystemParameter, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+sysParamColumns+` FROM system_parameters ORDER BY param_key`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.SystemParameter, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		p, err := scanSystemParam(row)
		if err != nil {
			return err
		}
		out = append(out, *p)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) SaveSystemParam(ctx context.Context, param *entity.SystemParameter) error {
	// 09-34: không còn cột `status` ⇒ không còn giá trị mặc định bắt buộc ở
	// tầng này. 9 cột ⇒ placeholder $1..$7 + COALESCE($8,now()) + version $9.
	const q = `
INSERT INTO system_parameters (` + sysParamColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE($8,now()),1)
ON CONFLICT (param_key) DO UPDATE SET
	param_value=EXCLUDED.param_value, description=EXCLUDED.description,
	data_type=EXCLUDED.data_type, category=EXCLUDED.category,
	maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	updated_at=now(), version_id=system_parameters.version_id+1
WHERE system_parameters.version_id = $9
RETURNING version_id`
	next, err := upsertVersioned(ctx, r.pool, q, param.ParamKey, param.ParamValue, param.Description,
		param.DataType, param.Category, param.MakerID, param.CheckerID,
		nullTime(param.UpdatedAt), param.VersionID)
	if err != nil {
		return err
	}
	// RAM gan `UpdatedAt = time.Now()` o SaveSystemParam.
	param.VersionID = next
	param.UpdatedAt = time.Now()
	return nil
}

// DeleteSystemParam xoá dòng theo khoá lạc quan (09-32). `RowsAffected()==0`
// không phân biệt "không còn dòng" với "version lệch" — Get lại để tách đúng
// hai nhánh như oracle RAM (NotFound vs OptimisticLocking).
func (r *PgProductConfigRepository) DeleteSystemParam(ctx context.Context, key string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM system_parameters WHERE param_key = $1 AND version_id = $2`,
		key, versionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetSystemParam(ctx, key); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 2. Currency exchange rates (3) ────────────────────────────────────────────

const fxRateColumns = `currency_code, exchange_rate, buy_rate, sell_rate, effective_date,
	status, maker_id, checker_id, updated_at, version_id`

func scanFXRate(row pgx.Row) (*entity.CurrencyExchangeRate, error) {
	f := &entity.CurrencyExchangeRate{}
	err := row.Scan(&f.CurrencyCode, &f.ExchangeRate, &f.BuyRate, &f.SellRate, &f.EffectiveDate,
		&f.Status, &f.MakerID, &f.CheckerID, &f.UpdatedAt, &f.VersionID)
	if err != nil {
		return nil, err
	}
	return f, nil
}

func (r *PgProductConfigRepository) GetFXRate(ctx context.Context, currencyCode string) (*entity.CurrencyExchangeRate, error) {
	f, err := scanFXRate(r.pool.QueryRow(ctx,
		`SELECT `+fxRateColumns+` FROM currency_exchange_rates WHERE currency_code = $1`, currencyCode))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return f, err
}

func (r *PgProductConfigRepository) ListFXRates(ctx context.Context) ([]entity.CurrencyExchangeRate, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+fxRateColumns+` FROM currency_exchange_rates ORDER BY currency_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.CurrencyExchangeRate, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		f, err := scanFXRate(row)
		if err != nil {
			return err
		}
		out = append(out, *f)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) SaveFXRate(ctx context.Context, rate *entity.CurrencyExchangeRate) error {
	const q = `
INSERT INTO currency_exchange_rates (` + fxRateColumns + `)
VALUES ($1,$2,$3,$4,COALESCE($5,now()),$6,$7,$8,COALESCE($9,now()),1)
ON CONFLICT (currency_code) DO UPDATE SET
	exchange_rate=EXCLUDED.exchange_rate, buy_rate=EXCLUDED.buy_rate,
	sell_rate=EXCLUDED.sell_rate, effective_date=EXCLUDED.effective_date,
	status=EXCLUDED.status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, updated_at=now(),
	version_id=currency_exchange_rates.version_id+1
WHERE currency_exchange_rates.version_id = $10
RETURNING version_id`
	next, err := upsertVersioned(ctx, r.pool, q, rate.CurrencyCode, rate.ExchangeRate, rate.BuyRate,
		rate.SellRate, nullTime(rate.EffectiveDate), rate.Status, rate.MakerID, rate.CheckerID,
		nullTime(rate.UpdatedAt), rate.VersionID)
	if err != nil {
		return err
	}
	// RAM gan `UpdatedAt = time.Now()` o SaveFXRate.
	rate.VersionID = next
	rate.UpdatedAt = time.Now()
	return nil
}

// DeleteFXRate xoá dòng theo khoá lạc quan (09-33). `RowsAffected()==0` không
// phân biệt "không còn dòng" với "version lệch" — Get lại để tách đúng hai
// nhánh như oracle RAM (NotFound vs OptimisticLocking).
func (r *PgProductConfigRepository) DeleteFXRate(ctx context.Context, currencyCode string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM currency_exchange_rates WHERE currency_code = $1 AND version_id = $2`,
		currencyCode, versionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetFXRate(ctx, currencyCode); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 3. Trading members (3) ────────────────────────────────────────────────────

const memberColumns = `id, member_code, member_type, company_name, address, phone, website,
	status, maker_id, checker_id, approved_at, created_at, updated_at, version_id`

func scanMember(row pgx.Row) (*entity.TradingMember, error) {
	m := &entity.TradingMember{}
	// 09-36: `address`/`phone`/`website`/`maker_id`/`checker_id` đều NULLable
	// trong schema (`09_09`) nhưng entity khai `string` ⇒ quét thẳng vào
	// `string` lỗi `cannot scan NULL into *string` ⇒ **mọi** dòng có NULL
	// làm `GET /params/members` trả **500**. Bẫy NULL lặp lần thứ 5 (09-25 §3.5
	// / 09-26 §3.4 / 09-35 `scanSystemParam` / 09-27 `scanCfgCommodity`).
	// Quét qua `*string` rồi rút về zero value — cùng cách `scanSystemParam`.
	var address, phone, website, maker, checker *string
	err := row.Scan(&m.ID, &m.MemberCode, &m.MemberType, &m.CompanyName, &address, &phone,
		&website, &m.Status, &maker, &checker, &m.ApprovedAt, &m.CreatedAt,
		&m.UpdatedAt, &m.VersionID)
	if err != nil {
		return nil, err
	}
	m.Address = derefString(address)
	m.Phone = derefString(phone)
	m.Website = derefString(website)
	m.MakerID = derefString(maker)
	m.CheckerID = derefString(checker)
	return m, nil
}

// GetTradingMember đọc theo **khoá tự nhiên** `member_code` (09-36) — cột
// `id` chỉ mirror `member_code` (mẫu `commodities`).
func (r *PgProductConfigRepository) GetTradingMember(ctx context.Context, code string) (*entity.TradingMember, error) {
	m, err := scanMember(r.pool.QueryRow(ctx,
		`SELECT `+memberColumns+` FROM trading_members WHERE member_code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return m, err
}

func (r *PgProductConfigRepository) ListTradingMembers(ctx context.Context) ([]entity.TradingMember, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+memberColumns+` FROM trading_members ORDER BY member_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.TradingMember, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		m, err := scanMember(row)
		if err != nil {
			return err
		}
		out = append(out, *m)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) SaveTradingMember(ctx context.Context, member *entity.TradingMember) error {
	const q = `
INSERT INTO trading_members (` + memberColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,COALESCE($12,now()),COALESCE($13,now()),1)
ON CONFLICT (member_code) DO UPDATE SET
	member_code=EXCLUDED.member_code, member_type=EXCLUDED.member_type,
	company_name=EXCLUDED.company_name, address=EXCLUDED.address, phone=EXCLUDED.phone,
	website=EXCLUDED.website, status=EXCLUDED.status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, approved_at=EXCLUDED.approved_at, updated_at=now(),
	version_id=trading_members.version_id+1
WHERE trading_members.version_id = $14
RETURNING version_id`
	next, err := upsertVersioned(ctx, r.pool, q, member.ID, member.MemberCode, member.MemberType,
		member.CompanyName, member.Address, member.Phone, member.Website, member.Status,
		member.MakerID, member.CheckerID, member.ApprovedAt,
		nullTime(member.CreatedAt), nullTime(member.UpdatedAt), member.VersionID)
	if err != nil {
		// 23505: trùng `member_code` (UNIQUE) HOẶC trùng `id` (PK) — khoá tự nhiên
		// là `member_code` nên `ON CONFLICT (member_code)` không bắt được case PK.
		// Trả sentinel chung ⇒ HTTP 409 thay vì 500 (09-36 reflect).
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return persistence.ErrDuplicateKey
		}
		return err
	}
	// RAM gan `UpdatedAt = time.Now()` o SaveTradingMember.
	member.VersionID = next
	member.UpdatedAt = time.Now()
	return nil
}

// DeleteTradingMember xoá vật lý dòng thành viên (09-36) — mirror DeleteFXRate.
func (r *PgProductConfigRepository) DeleteTradingMember(ctx context.Context, code string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM trading_members WHERE member_code = $1 AND version_id = $2`,
		code, versionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetTradingMember(ctx, code); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 4. Commodities (3) ────────────────────────────────────────────────────────
//
// Bảng `commodities` mang **hai bộ tên cột** (xem `09_27_…up.sql`): bộ `000002`
// cho `entity/commodity.go` (`Commodity`, dùng bởi core order engine) và bộ
// `09_09` cho `CommodityConfig` ở đây. Migration chỉ **thêm cột**, không đổi
// tên, nên adapter này **chỉ đọc/ghi bộ `09_09`** và không đụng cột nào của miền
// order engine.
//
// `contract_size`/`contract_unit`/`trading_hours` trùng tên ở cả hai bộ và cùng
// ý nghĩa (HDSD 2.2) nên dùng chung một cột — không thêm bản sao.

const cfgCommodityColumns = `id, commodity_code, commodity_name, commodity_group, exchange,
	country_code, min_tick_step, contract_size, contract_unit, lot, min_qty,
	price_quote_desc, price_quote_unit, expiration_months, margin_original_currency,
	margin_vnd, currency_code, commodity_fee, status, price_limit_type,
	price_limit_value, trading_hours, notes, maker_id, checker_id, version_id`

func scanCfgCommodity(row pgx.Row) (*entity.CommodityConfig, error) {
	c := &entity.CommodityConfig{}
	// `maker_id`/`checker_id` là **NULLable** (hàng mới chưa qua duyệt) nhưng
	// `CommodityConfig` khai `string` không phải `*string`. Quét thẳng vào
	// `string` ⇒ mọi dòng chưa duyệt đều **không đọc được**
	// (`cannot scan NULL into *string`) — đúng bẫy đã dính ở 09-25 §3.5 và
	// 09-26 §3.4. Phải quét qua `*string` rồi rút về zero value.
	// Bảy cột NULLable quét vào `*string`: `country_code`/`price_quote_desc`/
	// `expiration_months`/`price_limit_type`/`price_limit_value`/`notes`/
	// `maker_id`/`checker_id`. `CommodityConfig` khai tất cả là `string`, nên quét
	// thẳng sẽ làm **mọi dòng có NULL ở bất kỳ cột nào** không đọc được.
	// Đây là bẫy đã dính 3 lần trong phase này (09-25 §3.5, 09-26 §3.4, và chính
	// lần này) — cột nullable trong schema + `string` ở entity = dòng không đọc
	// được. Test `..._ParityWithRAM` chỉ truyền cột có giá trị nên không bắt được;
	// bắt được là test HTTP thật ở Task 5.
	// Bảy cột NULLable quét vào `*string`: `country_code`/`price_quote_desc`/
	// `expiration_months`/`price_limit_type`/`notes`/`trading_hours`/`maker_id`/
	// `checker_id`. `CommodityConfig` khai tất cả là `string`, nên quét thẳng sẽ
	// làm **mọi dòng có NULL ở bất kỳ cột nào** không đọc được.
	//
	// Đây là bẫy đã dính **4 lần** trong phase này (09-25 §3.5, 09-26 §3.4, và
	// 2 lần trong chính 09-27) — lần này tôi bỏ sót `trading_hours` vì test
	// `..._ParityWithRAM` truyền đầy đủ mọi trường, còn hàng tạo từ form UI thì
	// để trống ⇒ NULL ⇒ 500. Bài học thật: **validate NULL bằng dữ liệu thật, không
	// bằng fixture đầy đủ.** `TestPgProductConfig_CommodityToleratesNullOptional
	// Columns` giờ dựng hàng với MỌI cột nullable đều NULL.
	var countryCode, quoteDesc, expiration, priceLimitType, notes *string
	var tradingHours, maker, checker *string
	var idCol *string
	var priceLimitValue *decimal.Decimal
	err := row.Scan(&idCol, &c.CommodityCode, &c.CommodityName, &c.CommodityGroup, &c.Exchange,
		&countryCode, &c.MinTickStep, &c.ContractSize, &c.ContractUnit, &c.Lot, &c.MinQty,
		&quoteDesc, &c.PriceQuoteUnit, &expiration, &c.MarginOriginalCurrency,
		&c.MarginVND, &c.CurrencyCode, &c.CommodityFee, &c.Status, &priceLimitType,
		&priceLimitValue, &tradingHours, &notes, &maker, &checker, &c.VersionID)
	if err != nil {
		return nil, err
	}
	c.CountryCode = derefString(countryCode)
	c.PriceQuoteDesc = derefString(quoteDesc)
	c.ExpirationMonths = derefString(expiration)
	c.PriceLimitType = derefString(priceLimitType)
	c.Notes = derefString(notes)
	c.TradingHours = derefString(tradingHours)
	c.MakerID = derefString(maker)
	c.CheckerID = derefString(checker)
	// `id` NULLable + UNIQUE: hàng do migration nạp (hoặc ghi thẳng bằng SQL) có
	// thể để trống. Quét vào `string` sẽ làm **mọi** lần `List` hỏng, nên rút về
	// `commodity_code` — đúng quy ước `SaveCommodity` đang dùng.
	c.ID = derefString(idCol)
	if c.ID == "" {
		c.ID = c.CommodityCode
	}
	if priceLimitValue != nil {
		c.PriceLimitValue = *priceLimitValue
	}
	return c, nil
}

// derefString rút *string về string, nil => zero value "".
func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (r *PgProductConfigRepository) GetCommodity(ctx context.Context, code string) (*entity.CommodityConfig, error) {
	c, err := scanCfgCommodity(r.pool.QueryRow(ctx,
		`SELECT `+cfgCommodityColumns+` FROM commodities WHERE commodity_code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return c, err
}

// ListCommodities trả về mảng rỗng (không phải nil) khi không có dòng — khớp RAM
// (`make([]entity.CommodityConfig, 0, …)`) để handler không trả `data: null`.
func (r *PgProductConfigRepository) ListCommodities(ctx context.Context) ([]entity.CommodityConfig, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+cfgCommodityColumns+` FROM commodities ORDER BY commodity_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.CommodityConfig, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		c, err := scanCfgCommodity(row)
		if err != nil {
			return err
		}
		out = append(out, *c)
		return nil
	})
	return out, err
}

// SaveCommodity upsert theo khoá nghiệp vụ `commodity_code` — RAM khoá map theo
// `comm.CommodityCode`, và `commodity_code` cũng là PK thật trong Postgres.
// Nhánh INSERT đặt `version_id` = hằng `1` (RAM gán 1 cho dòng mới); **không**
// dùng `COALESCE($n,1)` vì `COALESCE(0,1)` vẫn là 0 (đã dính ở 09-25).
//
// `id` mặc định lấy theo `commodity_code` khi trống — cột NOT NULL DEFAULT ” và
// có UNIQUE index, nên hai hàng cùng `id` rỗng sẽ đụng unique.
func (r *PgProductConfigRepository) SaveCommodity(ctx context.Context, comm *entity.CommodityConfig) error {
	if strings.TrimSpace(comm.ID) == "" {
		comm.ID = comm.CommodityCode
	}
	// Bộ cột `000002` **không có** trường tương ứng trong `CommodityConfig` nhưng
	// là NOT NULL + có CHECK, nên phải ghi kèm để Postgres không từ chối:
	//   min_price_step      <- min_tick_step              (CHECK > 0)
	//   initial_margin_orig <- margin_original_currency   (CHECK > 0)
	//   exchange_code       <- exchange
	//   currency            <- currency_code
	//   price_quotation_unit<- price_quote_desc
	//     (`price_quotation_unit` là VARCHAR còn `price_quote_unit` là NUMERIC —
	//      khác kiểu nên **không** quy đổi được; migration đã ghi rõ đây là cột
	//      để trống cho tới khi có người nhập. Vì NOT NULL nên adapter vẫn phải
	//      ghi một giá trị: lấy `price_quote_desc` vì đó là cột mô tả đơn vị.)
	// 6 cột này **không có trường trong `CommodityConfig`** vì thuộc bộ `000002`.
	// `margin_vnd` là số tiền VND quy đổi — entity có thể đã tính sẵn qua
	// `CalculateVNDMargin`; nếu chưa thì dùng `margin_original_currency` làm
	// cùng đơn vị để không vi phạm CHECK (giá trị đúng sẽ được tính lại khi có
	// tỷ giá trong nghiệp vụ margin).
	marginOrig := comm.MarginOriginalCurrency
	if marginOrig.IsZero() {
		marginOrig = comm.MinTickStep
	}
	marginVND := comm.MarginVND
	if marginVND.IsZero() {
		marginVND = marginOrig
	}
	exchange := comm.Exchange
	if exchange == "" {
		exchange = "UNKNOWN"
	}
	currency := comm.CurrencyCode
	if currency == "" {
		currency = "USD"
	}

	quoteUnit := comm.PriceQuoteDesc
	if quoteUnit == "" {
		quoteUnit = comm.ContractUnit
	}

	const q = `
INSERT INTO commodities (` + cfgCommodityColumns + `,
	min_price_step, initial_margin_orig, exchange_code, currency, price_quotation_unit)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,1,
	$26,$27,$28,$29,$30)
ON CONFLICT (commodity_code) DO UPDATE SET
	commodity_name=EXCLUDED.commodity_name, commodity_group=EXCLUDED.commodity_group,
	exchange=EXCLUDED.exchange, country_code=EXCLUDED.country_code,
	min_tick_step=EXCLUDED.min_tick_step, contract_size=EXCLUDED.contract_size,
	contract_unit=EXCLUDED.contract_unit, lot=EXCLUDED.lot, min_qty=EXCLUDED.min_qty,
	price_quote_desc=EXCLUDED.price_quote_desc, price_quote_unit=EXCLUDED.price_quote_unit,
	expiration_months=EXCLUDED.expiration_months,
	margin_original_currency=EXCLUDED.margin_original_currency, margin_vnd=EXCLUDED.margin_vnd,
	currency_code=EXCLUDED.currency_code, commodity_fee=EXCLUDED.commodity_fee,
	status=EXCLUDED.status, price_limit_type=EXCLUDED.price_limit_type,
	price_limit_value=EXCLUDED.price_limit_value, trading_hours=EXCLUDED.trading_hours,
	notes=EXCLUDED.notes, maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	version_id=commodities.version_id+1,
	min_price_step=EXCLUDED.min_price_step, initial_margin_orig=EXCLUDED.initial_margin_orig,
	exchange_code=EXCLUDED.exchange_code, currency=EXCLUDED.currency,
	price_quotation_unit=EXCLUDED.price_quotation_unit
WHERE commodities.version_id = $31
RETURNING version_id`
	// Thứ tự tham số theo đúng câu VALUES: 25 cột đầu, rồi 5 cột bộ `000002`
	// ($26..$30), cuối cùng là version_id cho điều kiện optimistic lock ($31).
	// `version_id` trong VALUES là **hằng `1`**, không phải tham số — dòng mới
	// luôn bắt đầu ở 1 (RAM cũng vậy).
	next, err := upsertVersioned(ctx, r.pool, q, comm.ID, comm.CommodityCode, comm.CommodityName,
		comm.CommodityGroup, comm.Exchange, comm.CountryCode, comm.MinTickStep,
		comm.ContractSize, comm.ContractUnit, comm.Lot, comm.MinQty, comm.PriceQuoteDesc,
		comm.PriceQuoteUnit, comm.ExpirationMonths, marginOrig, marginVND,
		comm.CurrencyCode, comm.CommodityFee, comm.Status, comm.PriceLimitType,
		comm.PriceLimitValue, nullString(comm.TradingHours), nullString(comm.Notes),
		nullString(comm.MakerID), nullString(comm.CheckerID),
		comm.MinTickStep, marginOrig, exchange, currency, quoteUnit, comm.VersionID)
	if err != nil {
		return err
	}
	comm.VersionID = next
	return nil
}

// DeleteCommodity xoá vật lý dòng hàng hóa (09-38) — mirror DeleteFXRate.
func (r *PgProductConfigRepository) DeleteCommodity(ctx context.Context, code string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM commodities WHERE commodity_code = $1 AND version_id = $2`, code, versionID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return persistence.ErrReferenced
		}
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetCommodity(ctx, code); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 5. Contracts (3) ──────────────────────────────────────────────────────────
//
// Cùng hai bộ cột như `commodities`: adapter đọc bộ `09_09`
// (`last_trading_day`, `first_notice_day`, `reference_price`), còn
// `entity/contract.go` đọc bộ `000002` (`last_trading_date`, …).

const contractColumns = `id, commodity_code, contract_code, contract_name, last_trading_day,
	first_notice_day, expiry_month, expiry_year, floor_price, ceiling_price,
	reference_price, settlement_price, status, maker_id, checker_id, version_id`

func scanContract(row pgx.Row) (*entity.ContractConfig, error) {
	c := &entity.ContractConfig{}
	// `maker_id`/`checker_id` NULLable — xem `scanCfgCommodity`.
	var maker, checker *string
	err := row.Scan(&c.ID, &c.CommodityCode, &c.ContractCode, &c.ContractName, &c.LastTradingDay,
		&c.FirstNoticeDay, &c.ExpiryMonth, &c.ExpiryYear, &c.FloorPrice, &c.CeilingPrice,
		&c.ReferencePrice, &c.SettlementPrice, &c.Status, &maker, &checker, &c.VersionID)
	if err != nil {
		return nil, err
	}
	if maker != nil {
		c.MakerID = *maker
	}
	if checker != nil {
		c.CheckerID = *checker
	}
	return c, nil
}

func (r *PgProductConfigRepository) GetContract(ctx context.Context, code string) (*entity.ContractConfig, error) {
	c, err := scanContract(r.pool.QueryRow(ctx,
		`SELECT `+contractColumns+` FROM contracts WHERE contract_code = $1`, code))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return c, err
}

// ListContracts lọc theo `commodity_code`; chuỗi rỗng = không lọc (khớp RAM).
func (r *PgProductConfigRepository) ListContracts(ctx context.Context, commodityCode string) ([]entity.ContractConfig, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+contractColumns+` FROM contracts
		 WHERE ($1 = '' OR commodity_code = $1) ORDER BY contract_code`, commodityCode)
	if err != nil {
		return nil, err
	}
	out := make([]entity.ContractConfig, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		c, err := scanContract(row)
		if err != nil {
			return err
		}
		out = append(out, *c)
		return nil
	})
	return out, err
}

// SaveContract upsert theo `contract_code` — RAM khoá map theo `ContractCode`.
func (r *PgProductConfigRepository) SaveContract(ctx context.Context, contract *entity.ContractConfig) error {
	if strings.TrimSpace(contract.ID) == "" {
		contract.ID = contract.ContractCode
	}
	// Cột bộ `000002` phải ghi kèm (không có trường trong `ContractConfig`):
	//   last_trading_date <- last_trading_day  (**NOT NULL**)
	//   first_notice_date <- first_notice_day  (nullable)
	//   ref_price         <- reference_price
	// `last_trading_date` NOT NULL ⇒ `last_trading_day` nil sẽ bị Postgres từ
	// chối. Không tự bịa ngày thay khách hàng: để lỗi NOT NULL nổi lên, vì ngày
	// đáo hạn là dữ liệu nghiệp vụ bắt buộc và bỏ trống là sai.
	lastTrading := nullTime2(contract.LastTradingDay)
	const q = `
INSERT INTO contracts (` + contractColumns + `, last_trading_date, first_notice_date, ref_price)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,1,$16,$17,$18)
ON CONFLICT (contract_code) DO UPDATE SET
	commodity_code=EXCLUDED.commodity_code, contract_name=EXCLUDED.contract_name,
	last_trading_day=EXCLUDED.last_trading_day, first_notice_day=EXCLUDED.first_notice_day,
	expiry_month=EXCLUDED.expiry_month, expiry_year=EXCLUDED.expiry_year,
	floor_price=EXCLUDED.floor_price, ceiling_price=EXCLUDED.ceiling_price,
	reference_price=EXCLUDED.reference_price, settlement_price=EXCLUDED.settlement_price,
	status=EXCLUDED.status, maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	version_id=contracts.version_id+1,
	last_trading_date=EXCLUDED.last_trading_date, first_notice_date=EXCLUDED.first_notice_date,
	ref_price=EXCLUDED.ref_price
WHERE contracts.version_id = $19
RETURNING version_id`
	next, err := upsertVersioned(ctx, r.pool, q, contract.ID, contract.CommodityCode,
		contract.ContractCode, contract.ContractName, lastTrading,
		nullTime2(contract.FirstNoticeDay), contract.ExpiryMonth, contract.ExpiryYear,
		contract.FloorPrice, contract.CeilingPrice, contract.ReferencePrice,
		contract.SettlementPrice, contract.Status, nullString(contract.MakerID),
		nullString(contract.CheckerID),
		lastTrading, nullTime2(contract.FirstNoticeDay), contract.ReferencePrice,
		contract.VersionID)
	if err != nil {
		return err
	}
	contract.VersionID = next
	return nil
}

// DeleteContract xoá vật lý dòng hợp đồng (09-39) — mirror DeleteCommodity.
func (r *PgProductConfigRepository) DeleteContract(ctx context.Context, code string, versionID int64) error {
	// Xoá hợp đồng có 2 bảng con mà FK **CASCADE** ⇒ xoá luôn dữ liệu con mà
	// KHÔNG báo lỗi:
	//   - `contract_quotes` (báo giá — nguồn giá cho market data): CASCADE từ
	//     `16_21_fix_customer_quote_cascade.up.sql`.
	//   - `positions` (vị thế): CASCADE theo `migrations/07_19_positions.up.sql`.
	// Lưu ý: dev DB đã bị hand-patch thành NO ACTION cho `positions` ⇒ đọc
	// delete-action từ DDL migration, không chỉ từ dev DB. Guard ở đây độc lập
	// FK action ⇒ an toàn trên cả DB lẫn DB dựng lại từ migration.
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM contracts
		  WHERE contract_code = $1 AND version_id = $2
		    AND NOT EXISTS (SELECT 1 FROM contract_quotes WHERE contract_code = $1)
		    AND NOT EXISTS (SELECT 1 FROM positions WHERE contract_code = $1)`, code, versionID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return persistence.ErrReferenced
		}
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetContract(ctx, code); err != nil {
		return err
	}
	// Hợp đồng vẫn còn ⇒ chặn xoá (báo giá / vị thế tham chiếu) thay vì để FK
	// CASCADE âm thầm.
	referenced, rerr := r.contractHasReferences(ctx, code)
	if rerr != nil {
		return rerr
	}
	if referenced {
		return persistence.ErrReferenced
	}
	return persistence.ErrOptimisticLocking
}

// contractHasReferences báo hợp đồng còn dữ liệu con tham chiếu (báo giá, vị thế).
func (r *PgProductConfigRepository) contractHasReferences(ctx context.Context, code string) (bool, error) {
	var n int
	if err := r.pool.QueryRow(ctx,
		`SELECT (SELECT count(*) FROM contract_quotes WHERE contract_code = $1)
		      + (SELECT count(*) FROM positions WHERE contract_code = $1)`, code).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// ── 9. AccountTypes (3) ───────────────────────────────────────────────────────
//
// `account_types` cũng mang hai bộ cột: `000001` (`account_type_id`, `category`,
// `margin_maintenance_ratio`, …) cho seed 09-23 + `entity/account.go`, và `09_09`
// (`account_type_code`, `account_category`, `maintenance_margin_pct`, …) cho
// `AccountTypeConfig`. Migration chỉ thêm cột ⇒ seed 09-23 **không phải sửa**.
//
// Khoá nghiệp vụ là `account_type_code` (RAM khoá map theo `accType.ID`, mà
// migration backfill `id = account_type_id` ⇒ hai khoá trùng nhau trên dữ liệu
// seed; xem `SaveAccountType`).

const accountTypeColumns = `id, account_type_code, account_type_name, account_category, nature,
	margin_basket_id, limit_basket_id, maintenance_margin_pct, call_margin_pct,
	force_close_pct, applicable_subtype, status, maker_id, checker_id, version_id`

func scanAccountType(row pgx.Row) (*entity.AccountTypeConfig, error) {
	a := &entity.AccountTypeConfig{}
	// Cột NULLable quét vào `string` làm dòng không đọc được (bẫy 09-25 §3.5):
	// `margin_basket_id`/`limit_basket_id`/`maker_id`/`checker_id` đều có thể
	// NULL — hàng seed 09-23 không gán 2 cột basket, hàng mới chưa qua duyệt
	// không có checker.
	var basket, limitBasket, maker, checker *string
	err := row.Scan(&a.ID, &a.AccountTypeCode, &a.AccountTypeName, &a.AccountCategory, &a.Nature,
		&basket, &limitBasket, &a.MaintenanceMarginPct, &a.CallMarginPct,
		&a.ForceClosePct, &a.ApplicableSubtype, &a.Status, &maker, &checker, &a.VersionID)
	if err != nil {
		return nil, err
	}
	if basket != nil {
		a.MarginBasketID = *basket
	}
	if limitBasket != nil {
		a.LimitBasketID = *limitBasket
	}
	if maker != nil {
		a.MakerID = *maker
	}
	if checker != nil {
		a.CheckerID = *checker
	}
	return a, nil
}

// GetAccountType nhận **khoá nghiệp vụ** (`id` hoặc `account_type_code`) vì dữ
// liệu seed 09-23 có `id == account_type_code`; tra cả hai truy vấn để không
// phụ thuộc vào việc ai đã gán khoá nào.
func (r *PgProductConfigRepository) GetAccountType(ctx context.Context, key string) (*entity.AccountTypeConfig, error) {
	a, err := scanAccountType(r.pool.QueryRow(ctx,
		`SELECT `+accountTypeColumns+` FROM account_types
		 WHERE account_type_code = $1 OR id = $1 LIMIT 1`, key))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return a, err
}

func (r *PgProductConfigRepository) ListAccountTypes(ctx context.Context) ([]entity.AccountTypeConfig, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+accountTypeColumns+` FROM account_types ORDER BY account_type_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.AccountTypeConfig, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		a, err := scanAccountType(row)
		if err != nil {
			return err
		}
		out = append(out, *a)
		return nil
	})
	return out, err
}

// SaveAccountType upsert theo `account_type_code`.
//
// Lệch khoá so với RAM: RAM khoá map theo `accType.ID`. Migration backfill
// `id = account_type_id` cho dữ liệu seed nên `id` và `account_type_code` trùng
// nhau ở đó; nhưng hàng **mới** tạo từ UI có thể `id` khác `account_type_code`.
// Vì vậy conflict target là `account_type_code` (khoá nghiệp vụ có UNIQUE) và
// `id` được backfill từ chính nó khi trống — hai khoá lúc đó bằng nhau, nên
// hành vi khớp RAM cho mọi dữ liệu đã tồn tại.
func (r *PgProductConfigRepository) SaveAccountType(ctx context.Context, accType *entity.AccountTypeConfig) error {
	if strings.TrimSpace(accType.AccountTypeCode) == "" {
		accType.AccountTypeCode = accType.ID
	}
	if strings.TrimSpace(accType.ID) == "" {
		accType.ID = accType.AccountTypeCode
	}
	// Cột bộ `000001` phải ghi kèm (không có trường trong `AccountTypeConfig`):
	//   margin_maintenance_ratio <- maintenance_margin_pct   (NOT NULL)
	//   margin_call_pending_ratio <- call_margin_pct        (NOT NULL)
	//   force_close_ratio        <- force_close_pct        (NOT NULL)
	//   category                 <- account_category       (NOT NULL)
	//   target_sub_account_type  <- applicable_subtype     (NOT NULL)
	// Cả hai bộ cột mô tả **cùng một ngưỡng** ⇒ ghi kèm bảo đảm miền ký quỹ
	// (đọc `000001`) và phân hệ tham số (đọc `09_09`) không lệch nhau.
	//
	// `account_type_id` cũng phải ghi kèm: đó là **PK thật** của bảng, không có
	// trường tương ứng trong `AccountTypeConfig`. Migration backfill
	// `id = account_type_id` cho dữ liệu seed nên dùng `account_type_code`.
	//
	// KHÔNG liệt kê lại `account_type_name`/`nature`/`status` trong phần ghi kèm:
	// chúng đã nằm trong `accountTypeColumns` (cùng tên, cùng ý nghĩa ở cả hai bộ)
	// ⇒ khai lại sẽ ra `specified more than once`.
	accountTypeName := accType.AccountTypeName
	if accountTypeName == "" {
		accountTypeName = accType.AccountTypeCode
	}
	nature := accType.Nature
	if nature == "" {
		nature = "NORMAL_N"
	}
	status := accType.Status
	if status == "" {
		status = "ACTIVE"
	}
	category := accType.AccountCategory
	if category == "" {
		category = "MARGIN_M"
	}
	subtype := accType.ApplicableSubtype
	if subtype == "" {
		subtype = "STANDARD"
	}

	const q = `
INSERT INTO account_types (` + accountTypeColumns + `, account_type_id, category,
	target_sub_account_type, margin_maintenance_ratio, margin_call_pending_ratio,
	force_close_ratio)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,1,
	$15,$16,$17,$18,$19,$20)
ON CONFLICT (account_type_code) DO UPDATE SET
	account_type_name=EXCLUDED.account_type_name, account_category=EXCLUDED.account_category,
	nature=EXCLUDED.nature, margin_basket_id=EXCLUDED.margin_basket_id,
	limit_basket_id=EXCLUDED.limit_basket_id, maintenance_margin_pct=EXCLUDED.maintenance_margin_pct,
	call_margin_pct=EXCLUDED.call_margin_pct, force_close_pct=EXCLUDED.force_close_pct,
	applicable_subtype=EXCLUDED.applicable_subtype, status=EXCLUDED.status,
	maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	version_id=account_types.version_id+1,
	account_type_id=EXCLUDED.account_type_id, category=EXCLUDED.category,
	target_sub_account_type=EXCLUDED.target_sub_account_type,
	margin_maintenance_ratio=EXCLUDED.margin_maintenance_ratio,
	margin_call_pending_ratio=EXCLUDED.margin_call_pending_ratio,
	force_close_ratio=EXCLUDED.force_close_ratio
WHERE account_types.version_id = $21
RETURNING version_id`
	// Thứ tự: 14 cột đầu của `accountTypeColumns`, `version_id` là hằng 1,
	// rồi 6 cột bộ `000001` ($15..$20), cuối cùng `version_id` cho optimistic
	// lock ($21).
	next, err := upsertVersioned(ctx, r.pool, q, accType.ID, accType.AccountTypeCode,
		accountTypeName, category, nature,
		nullString(accType.MarginBasketID), nullString(accType.LimitBasketID),
		accType.MaintenanceMarginPct, accType.CallMarginPct, accType.ForceClosePct,
		subtype, status, nullString(accType.MakerID), nullString(accType.CheckerID),
		accType.AccountTypeCode, category, subtype,
		accType.MaintenanceMarginPct, accType.CallMarginPct, accType.ForceClosePct,
		accType.VersionID)
	if err != nil {
		return err
	}
	accType.VersionID = next
	return nil
}

// ── 6. Margin ratio baskets (3) + items ───────────────────────────────────────

const marginBasketColumns = `id, basket_code, basket_name, description, nature, effective_date, expiry_date,
	status, approval_status, maker_id, checker_id, version_id`

func scanMarginBasket(row pgx.Row) (*entity.MarginRatioBasket, error) {
	b := &entity.MarginRatioBasket{}
	// 09-41: `effective_date`/`expiry_date`/`maker_id`/`checker_id` la cot
	// **NULLable** trong DB, ma entity khai `time.Time`/`string` (khong con tro)
	// => quet NULL vao la loi ("cannot scan NULL into *string") => 500. Bang nay
	// co **0 dong** nen duong doc chua bao gio duoc kiem chung => phai quet qua
	// con tro roi deref ve zero value (lesson 09-25/09-26, LRN-2026-0016).
	// `description` (migration 09_34) cung NULLABLE => quet qua con tro.
	var effective, expiry *time.Time
	var maker, checker, description *string
	err := row.Scan(&b.ID, &b.BasketCode, &b.BasketName, &description, &b.Nature,
		&effective, &expiry, &b.Status, &b.ApprovalStatus, &maker, &checker, &b.VersionID)
	if err != nil {
		return nil, err
	}
	b.Description = derefString(description)
	b.EffectiveDate = effective
	b.ExpiryDate = expiry
	b.MakerID = derefString(maker)
	b.CheckerID = derefString(checker)
	return b, nil
}

func (r *PgProductConfigRepository) loadMarginItems(ctx context.Context, q queryer, basketID string) ([]entity.MarginRatioBasketItem, error) {
	rows, err := q.Query(ctx, `SELECT id, basket_id, contract_code,
		individual_margin_ratio_pct, corporate_margin_ratio_pct
		FROM margin_ratio_basket_items WHERE basket_id = $1 ORDER BY contract_code`, basketID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.MarginRatioBasketItem, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		var it entity.MarginRatioBasketItem
		if err := row.Scan(&it.ID, &it.BasketID, &it.ContractCode,
			&it.IndividualMarginRatioPct, &it.CorporateMarginRatioPct); err != nil {
			return err
		}
		out = append(out, it)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) GetMarginBasket(ctx context.Context, id string) (*entity.MarginRatioBasket, error) {
	b, err := scanMarginBasket(r.pool.QueryRow(ctx,
		`SELECT `+marginBasketColumns+` FROM margin_ratio_baskets WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	if err != nil {
		return nil, err
	}
	b.Items, err = r.loadMarginItems(ctx, r.pool, b.ID)
	return b, err
}

func (r *PgProductConfigRepository) ListMarginBaskets(ctx context.Context) ([]entity.MarginRatioBasket, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+marginBasketColumns+` FROM margin_ratio_baskets ORDER BY basket_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.MarginRatioBasket, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		b, err := scanMarginBasket(row)
		if err != nil {
			return err
		}
		out = append(out, *b)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Items, err = r.loadMarginItems(ctx, r.pool, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *PgProductConfigRepository) SaveMarginBasket(ctx context.Context, basket *entity.MarginRatioBasket) error {
	const q = `
INSERT INTO margin_ratio_baskets (` + marginBasketColumns + `)
VALUES ($1,$2,$3,$4,$5,COALESCE($6,now()),$7,$8,$9,$10,$11,1)
ON CONFLICT (id) DO UPDATE SET
	basket_code=EXCLUDED.basket_code, basket_name=EXCLUDED.basket_name,
	description=EXCLUDED.description,
	nature=EXCLUDED.nature, effective_date=EXCLUDED.effective_date,
	expiry_date=EXCLUDED.expiry_date, status=EXCLUDED.status,
	approval_status=EXCLUDED.approval_status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, version_id=margin_ratio_baskets.version_id+1
WHERE margin_ratio_baskets.version_id = $12
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, basket.ID, basket.BasketCode, basket.BasketName,
			basket.Description, basket.Nature, nullTime2(basket.EffectiveDate), basket.ExpiryDate,
			basket.Status, basket.ApprovalStatus, basket.MakerID, basket.CheckerID, basket.VersionID)
		if err != nil {
			return err
		}
		basket.VersionID = next
		// Item la con cua header: thay toan bo - **chi khi `Items != nil`**.
		// 09-41: `nil` = "khong dung items" (client khong gui key `items`), con
		// mang rong = "xoá het items". Nếu khong phan biet nay, nhanh duyet
		// (`internal/usecase/param/product_config_service.go:197` goi
		// `SaveMarginBasket` voi Items=nil) se **XOÁ SACH items** cua moi ro.
		if basket.Items == nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `DELETE FROM margin_ratio_basket_items WHERE basket_id = $1`, basket.ID); err != nil {
			return err
		}
		for _, it := range basket.Items {
			if _, err := tx.Exec(ctx, `INSERT INTO margin_ratio_basket_items
				(id, basket_id, contract_code, individual_margin_ratio_pct, corporate_margin_ratio_pct)
				VALUES ($1,$2,$3,$4,$5)`,
				it.ID, basket.ID, it.ContractCode,
				it.IndividualMarginRatioPct, it.CorporateMarginRatioPct); err != nil {
				return err
			}
		}
		return nil
	})
	// 09-41: `basket_code` UNIQUE (DDL 09_09) ⇒ trùng mã rổ khác ⇒ 23505.
	// Trả sentinel chung ⇒ HTTP 409 ERR_PARAMS_003 (không phải 500).
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return persistence.ErrDuplicateKey
	}
	return err
}

// DeleteMarginBasket xoá vật lý một rổ hệ số ký quỹ (09-41).
//
// `margin_ratio_basket_items.basket_id` là FK NO ACTION ⇒ xoá rổ còn dòng con
// sẽ lỗi FK (23503) ⇒ map sang `ErrReferenced` ⇒ **409** (không phải 500).
func (r *PgProductConfigRepository) DeleteMarginBasket(ctx context.Context, id string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM margin_ratio_baskets WHERE id = $1 AND version_id = $2`, id, versionID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return persistence.ErrReferenced
		}
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetMarginBasket(ctx, id); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 7. Position limit baskets (3) + items ─────────────────────────────────────

const limitBasketColumns = `id, basket_code, basket_name, description, nature, effective_date, expiry_date,
	status, approval_status, maker_id, checker_id, version_id`

func scanLimitBasket(row pgx.Row) (*entity.PositionLimitBasket, error) {
	b := &entity.PositionLimitBasket{}
	// 09-42: `effective_date`/`expiry_date`/`maker_id`/`checker_id`/
	// `description` la cot **NULLable** trong DB, ma entity khai `time.Time`/
	// `string` (khong con tro) => quet NULL vao la loi ("cannot scan NULL into
	// *string") => 500. Bang nay co **0 dong** nen duong doc chua bao gio duoc
	// kiem chung => phai quet qua con tro roi deref ve zero value (lesson
	// 09-25/09-26/09-41, LRN-2026-0016).
	var effective, expiry *time.Time
	var maker, checker, description *string
	err := row.Scan(&b.ID, &b.BasketCode, &b.BasketName, &description, &b.Nature,
		&effective, &expiry, &b.Status, &b.ApprovalStatus, &maker, &checker, &b.VersionID)
	if err != nil {
		return nil, err
	}
	b.Description = derefString(description)
	b.EffectiveDate = effective
	b.ExpiryDate = expiry
	b.MakerID = derefString(maker)
	b.CheckerID = derefString(checker)
	return b, nil
}

func (r *PgProductConfigRepository) loadLimitItems(ctx context.Context, q queryer, basketID string) ([]entity.PositionLimitBasketItem, error) {
	rows, err := q.Query(ctx, `SELECT id, basket_id, ref_type, ref_code, individual_limit, corporate_limit
		FROM position_limit_basket_items WHERE basket_id = $1 ORDER BY ref_code`, basketID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.PositionLimitBasketItem, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		var it entity.PositionLimitBasketItem
		if err := row.Scan(&it.ID, &it.BasketID, &it.RefType, &it.RefCode,
			&it.IndividualLimit, &it.CorporateLimit); err != nil {
			return err
		}
		out = append(out, it)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) GetLimitBasket(ctx context.Context, id string) (*entity.PositionLimitBasket, error) {
	b, err := scanLimitBasket(r.pool.QueryRow(ctx,
		`SELECT `+limitBasketColumns+` FROM position_limit_baskets WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	if err != nil {
		return nil, err
	}
	b.Items, err = r.loadLimitItems(ctx, r.pool, b.ID)
	return b, err
}

func (r *PgProductConfigRepository) ListLimitBaskets(ctx context.Context) ([]entity.PositionLimitBasket, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+limitBasketColumns+` FROM position_limit_baskets ORDER BY basket_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.PositionLimitBasket, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		b, err := scanLimitBasket(row)
		if err != nil {
			return err
		}
		out = append(out, *b)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Items, err = r.loadLimitItems(ctx, r.pool, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *PgProductConfigRepository) SaveLimitBasket(ctx context.Context, basket *entity.PositionLimitBasket) error {
	const q = `
INSERT INTO position_limit_baskets (` + limitBasketColumns + `)
VALUES ($1,$2,$3,$4,$5,COALESCE($6,now()),$7,$8,$9,$10,$11,1)
ON CONFLICT (id) DO UPDATE SET
	basket_code=EXCLUDED.basket_code, basket_name=EXCLUDED.basket_name,
	description=EXCLUDED.description,
	nature=EXCLUDED.nature, effective_date=EXCLUDED.effective_date,
	expiry_date=EXCLUDED.expiry_date, status=EXCLUDED.status,
	approval_status=EXCLUDED.approval_status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, version_id=position_limit_baskets.version_id+1
WHERE position_limit_baskets.version_id = $12
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, basket.ID, basket.BasketCode, basket.BasketName,
			basket.Description, basket.Nature, nullTime2(basket.EffectiveDate), basket.ExpiryDate,
			basket.Status, basket.ApprovalStatus, basket.MakerID, basket.CheckerID, basket.VersionID)
		if err != nil {
			return err
		}
		basket.VersionID = next
		// Item la con cua header: thay toan bo - **chi khi `Items != nil`**.
		// 09-42: `nil` = "khong dung items" (client khong gui key `items`), con
		// mang rong = "xoá het items". Nếu khong phan biet nay, nhanh duyet
		// (`internal/usecase/param/product_config_service.go:208` goi
		// `SaveLimitBasket` voi Items=nil) se **XOÁ SACH items** cua moi ro.
		if basket.Items == nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `DELETE FROM position_limit_basket_items WHERE basket_id = $1`, basket.ID); err != nil {
			return err
		}
		for _, it := range basket.Items {
			if _, err := tx.Exec(ctx, `INSERT INTO position_limit_basket_items
				(id, basket_id, ref_type, ref_code, individual_limit, corporate_limit)
				VALUES ($1,$2,$3,$4,$5,$6)`,
				it.ID, basket.ID, it.RefType, it.RefCode,
				it.IndividualLimit, it.CorporateLimit); err != nil {
				return err
			}
		}
		return nil
	})
	// 09-42: `basket_code` UNIQUE (DDL 09_09) => trùng mã rổ khác => 23505.
	// Trả sentinel chung => HTTP 409 ERR_PARAMS_003 (không phải 500).
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return persistence.ErrDuplicateKey
	}
	return err
}

// DeleteLimitBasket xoá vật lý một rổ hạn mức (09-42).
//
// `position_limit_basket_items.basket_id` là FK NO ACTION ở dev DB nhưng DDL
// 09_09 khai `ON DELETE CASCADE` ⇒ không dựa vào FK (app chặn trước 409);
// map 23503 => `ErrReferenced` làm backstop.
func (r *PgProductConfigRepository) DeleteLimitBasket(ctx context.Context, id string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM position_limit_baskets WHERE id = $1 AND version_id = $2`, id, versionID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return persistence.ErrReferenced
		}
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetLimitBasket(ctx, id); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 8. Fee schedules (3) + details ────────────────────────────────────────────

const feeColumns = `id, fee_code, fee_name, fee_type, nature, scope, min_fee, max_fee,
	calc_type, calc_mode, calc_basis, fee_value, status, effective_date, expiry_date, channel,
	order_side, maker_id, checker_id, version_id`

func scanFeeSchedule(row pgx.Row) (*entity.FeeScheduleConfig, error) {
	f := &entity.FeeScheduleConfig{}
	// 09-44: `min_fee`/`max_fee`/`effective_date`/`expiry_date`/`maker_id`/
	// `checker_id` la cot **NULLable** trong DB, ma entity khai `decimal.Decimal`/
	// `time.Time`/`string` (khong con tro) => quet NULL vao la loi ("cannot scan
	// NULL into Decimal") => 500. Bang nay co **0 dong** nen duong doc chua bao
	// gio duoc kiem chung => phai quet qua con tro/gia tri NULL-safe roi deref ve
	// zero value (lesson 09-25/09-26/09-41/09-42, LRN-2026-0016).
	//
	// pgx v5 KHONG biet `shopspring/decimal` (khong implement
	// `pgtype.NumericScanner`) => quet NUMERIC vao `decimal.Decimal` chay qua
	// `sql.Scanner` => NULL = ERROR. Vay 2 cot NUMERIC nullable quet qua
	// `pgtype.Numeric` (co `Valid`) roi chuyen sang decimal.
	var effective, expiry *time.Time
	var maker, checker *string
	var minFee, maxFee pgtype.Numeric
	err := row.Scan(&f.ID, &f.FeeCode, &f.FeeName, &f.FeeType, &f.Nature, &f.Scope, &minFee,
		&maxFee, &f.CalcType, &f.CalcMode, &f.CalcBasis, &f.FeeValue, &f.Status, &effective,
		&expiry, &f.Channel, &f.OrderSide, &maker, &checker, &f.VersionID)
	if err != nil {
		return nil, err
	}
	f.MinFee = pgNumericToDecimal(minFee)
	f.MaxFee = pgNumericToDecimal(maxFee)
	f.EffectiveDate = effective
	f.ExpiryDate = expiry
	f.MakerID = derefString(maker)
	f.CheckerID = derefString(checker)
	return f, nil
}

// pgNumericToDecimal chuyen NUMERIC (pgx) sang decimal; NULL => zero value.
func pgNumericToDecimal(n pgtype.Numeric) decimal.Decimal {
	if !n.Valid {
		return decimal.Zero
	}
	v, verr := n.Value()
	if verr != nil {
		return decimal.Zero
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return decimal.Zero
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero
	}
	return d
}

func (r *PgProductConfigRepository) loadFeeDetails(ctx context.Context, q queryer, feeID string) ([]entity.FeeScheduleItem, error) {
	rows, err := q.Query(ctx, `SELECT id, fee_schedule_id, ref_type, ref_code, fee_value
		FROM fee_schedule_details WHERE fee_schedule_id = $1 ORDER BY ref_code`, feeID)
	if err != nil {
		return nil, err
	}
	out := make([]entity.FeeScheduleItem, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		var it entity.FeeScheduleItem
		if err := row.Scan(&it.ID, &it.FeeScheduleID, &it.RefType, &it.RefCode, &it.FeeValue); err != nil {
			return err
		}
		out = append(out, it)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) GetFeeSchedule(ctx context.Context, id string) (*entity.FeeScheduleConfig, error) {
	f, err := scanFeeSchedule(r.pool.QueryRow(ctx,
		`SELECT `+feeColumns+` FROM fee_schedules WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	if err != nil {
		return nil, err
	}
	f.Details, err = r.loadFeeDetails(ctx, r.pool, f.ID)
	return f, err
}

func (r *PgProductConfigRepository) ListFeeSchedules(ctx context.Context) ([]entity.FeeScheduleConfig, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+feeColumns+` FROM fee_schedules ORDER BY fee_code`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.FeeScheduleConfig, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		f, err := scanFeeSchedule(row)
		if err != nil {
			return err
		}
		out = append(out, *f)
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Details, err = r.loadFeeDetails(ctx, r.pool, out[i].ID)
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (r *PgProductConfigRepository) SaveFeeSchedule(ctx context.Context, fee *entity.FeeScheduleConfig) error {
	const q = `
INSERT INTO fee_schedules (` + feeColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,COALESCE($14,now()),$15,$16,$17,$18,$19,1)
ON CONFLICT (id) DO UPDATE SET
	fee_code=EXCLUDED.fee_code, fee_name=EXCLUDED.fee_name, fee_type=EXCLUDED.fee_type,
	nature=EXCLUDED.nature, scope=EXCLUDED.scope, min_fee=EXCLUDED.min_fee,
	max_fee=EXCLUDED.max_fee, calc_type=EXCLUDED.calc_type, calc_mode=EXCLUDED.calc_mode,
	calc_basis=EXCLUDED.calc_basis,
	fee_value=EXCLUDED.fee_value, status=EXCLUDED.status,
	effective_date=EXCLUDED.effective_date, expiry_date=EXCLUDED.expiry_date,
	channel=EXCLUDED.channel, order_side=EXCLUDED.order_side,
	maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	version_id=fee_schedules.version_id+1
WHERE fee_schedules.version_id = $20
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, fee.ID, fee.FeeCode, fee.FeeName, fee.FeeType,
			fee.Nature, fee.Scope, fee.MinFee, fee.MaxFee, fee.CalcType, fee.CalcMode, fee.CalcBasis,
			fee.FeeValue, fee.Status, nullTime2(fee.EffectiveDate), fee.ExpiryDate,
			fee.Channel, fee.OrderSide, fee.MakerID, fee.CheckerID, fee.VersionID)
		if err != nil {
			return err
		}
		fee.VersionID = next
		// Chi tiet la con cua header: thay toan bo - **chi khi `Details != nil`**.
		// 09-44: `nil` = "khong dung details" (client khong gui key `details`), con
		// mang rong = "xoá het details". Neu khong phan biet nay, nhanh duyet
		// (`internal/usecase/param/product_config_service.go:219` goi
		// `SaveFeeSchedule` voi Details=nil) se **XOÁ SACH details** cua moi
		// bieu phi dang duyet.
		if fee.Details == nil {
			return nil
		}
		if _, err := tx.Exec(ctx, `DELETE FROM fee_schedule_details WHERE fee_schedule_id = $1`, fee.ID); err != nil {
			return err
		}
		for _, d := range fee.Details {
			if _, err := tx.Exec(ctx, `INSERT INTO fee_schedule_details
				(id, fee_schedule_id, ref_type, ref_code, fee_value)
				VALUES ($1,$2,$3,$4,$5)`,
				d.ID, fee.ID, d.RefType, d.RefCode, d.FeeValue); err != nil {
				return err
			}
		}
		return nil
	})
	// 09-44: `fee_code` UNIQUE (DDL 09_09) => trùng mã biểu phí khác => 23505.
	// Trả sentinel chung => HTTP 409 ERR_PARAMS_003 (không phải 500).
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return persistence.ErrDuplicateKey
	}
	return err
}

// DeleteFeeSchedule xoá vật lý một biểu phí (09-44).
//
// `fee_schedule_details.fee_schedule_id` là FK: DDL 09_09 khai `ON DELETE CASCADE`
// còn dev DB là NO ACTION ⇒ không dựa vào FK (app chặn 409 trước); map 23503 =>
// `ErrReferenced` làm backstop.
func (r *PgProductConfigRepository) DeleteFeeSchedule(ctx context.Context, id string, versionID int64) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM fee_schedules WHERE id = $1 AND version_id = $2`, id, versionID)
	if err != nil {
		if isForeignKeyViolation(err) {
			return persistence.ErrReferenced
		}
		return err
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := r.GetFeeSchedule(ctx, id); err != nil {
		return err
	}
	return persistence.ErrOptimisticLocking
}

// ── 10. Approval transactions (3) — KHONG co version_id (RAM ghi de thang) ──────

const approvalColumns = `id, trans_code, entity_type, entity_id, old_data, new_data,
	status, maker_id, checker_id, reject_reason, created_at, approved_at`

func scanApproval(row pgx.Row) (*entity.ApprovalTransaction, error) {
	t := &entity.ApprovalTransaction{}
	// `checker_id`/`reject_reason` NULLable trong schema nhưng entity khai báo là
	// `string` (không phải con trỏ). Quét NULL thẳng vào `string` sẽ lỗi và làm
	// dòng không đọc được — phải quét vào `*string` rồi rút về zero value,
	// đúng bằng zero value của RAM.
	var checkerID, rejectReason *string
	var oldData, newData []byte
	err := row.Scan(&t.ID, &t.TransCode, &t.EntityType, &t.EntityID, &oldData, &newData,
		&t.Status, &t.MakerID, &checkerID, &rejectReason, &t.CreatedAt, &t.ApprovedAt)
	if err != nil {
		return nil, err
	}
	t.OldData = string(oldData)
	t.NewData = string(newData)
	if checkerID != nil {
		t.CheckerID = *checkerID
	}
	if rejectReason != nil {
		t.RejectReason = *rejectReason
	}
	return t, nil
}

func (r *PgProductConfigRepository) GetApprovalTransaction(ctx context.Context, id string) (*entity.ApprovalTransaction, error) {
	t, err := scanApproval(r.pool.QueryRow(ctx,
		`SELECT `+approvalColumns+` FROM approval_transactions WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return t, err
}

func (r *PgProductConfigRepository) ListPendingApprovalTransactions(ctx context.Context) ([]entity.ApprovalTransaction, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+approvalColumns+` FROM approval_transactions WHERE status = 'PENDING' ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	out := make([]entity.ApprovalTransaction, 0)
	err = collectRows(rows, func(row pgx.Rows) error {
		t, err := scanApproval(row)
		if err != nil {
			return err
		}
		out = append(out, *t)
		return nil
	})
	return out, err
}

func (r *PgProductConfigRepository) SaveApprovalTransaction(ctx context.Context, tx *entity.ApprovalTransaction) error {
	// `old_data`/`new_data` la JSONB. Ton tai JSON sai se bi DB tu choi bang loi
	// SQL khong doc duoc — bao loi ro rang o day thay vi im lang.
	newData := []byte(tx.NewData)
	if !json.Valid(newData) {
		return fmt.Errorf("approval transaction %s: new_data khong phai JSON hop le", tx.ID)
	}
	var oldData []byte
	if tx.OldData != "" {
		if !json.Valid([]byte(tx.OldData)) {
			return fmt.Errorf("approval transaction %s: old_data khong phai JSON hop le", tx.ID)
		}
		oldData = []byte(tx.OldData)
	}
	const q = `
INSERT INTO approval_transactions (` + approvalColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,COALESCE($11,now()),$12)
ON CONFLICT (id) DO UPDATE SET
	trans_code=EXCLUDED.trans_code, entity_type=EXCLUDED.entity_type,
	entity_id=EXCLUDED.entity_id, old_data=EXCLUDED.old_data, new_data=EXCLUDED.new_data,
	status=EXCLUDED.status, maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	reject_reason=EXCLUDED.reject_reason, approved_at=EXCLUDED.approved_at`
	_, err := r.pool.Exec(ctx, q, tx.ID, tx.TransCode, tx.EntityType, tx.EntityID, oldData, newData,
		tx.Status, tx.MakerID, nullString(tx.CheckerID), tx.RejectReason,
		nullTime(tx.CreatedAt), tx.ApprovedAt)
	return err
}

// nullString tra *string cho cot nullable; rong => NULL.
func nullString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// nullTime2 tra *time.Time cho cot nullable; con tro nil => NULL.
//
// Tách khỏi `nullTime` (system_admin_repo_pg.go) vì cái đó nhận `time.Time`
// (non-pointer) cho cột NOT NULL DEFAULT now(). Ở đây entity khai
// `LastTradingDay *time.Time` — cột nullable, nên cần con trỏ nil để phân biệt
// "không đặt ngày" với "đặt ngày 0001-01-01".
func nullTime2(t *time.Time) *time.Time {
	if t == nil || t.IsZero() {
		return nil
	}
	return t
}

// isForeignKeyViolation - lỗi FK (SQLSTATE 23503): dòng đang được
// tham chiếu (`contracts.commodity_code` → `commodities`, `positions.contract_code`
// → `contracts`) ⇒ map sang `persistence.ErrReferenced` » handler trả 409 thay vì 500.
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}
