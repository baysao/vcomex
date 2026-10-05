package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// PgProductConfigRepository: 30 method cua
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
// header doc duoc rong ma khong bao gio co dong. 30 method cap aggregate giu
// nguyen parit voi RAM.
type PgProductConfigRepository struct {
	pool *pgxpool.Pool
}

// NewPgProductConfigRepository khoi tao adapter Postgres cho ProductConfigRepository.
func NewPgProductConfigRepository(pool *pgxpool.Pool) *PgProductConfigRepository {
	return &PgProductConfigRepository{pool: pool}
}

// Compile-time check: adapter thoa day du 30 method cua interface.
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

const sysParamColumns = `param_key, param_value, description, data_type, category,
	maker_id, checker_id, updated_at, version_id`

func scanSystemParam(row pgx.Row) (*entity.SystemParameter, error) {
	p := &entity.SystemParameter{}
	err := row.Scan(&p.ParamKey, &p.ParamValue, &p.Description, &p.DataType, &p.Category,
		&p.MakerID, &p.CheckerID, &p.UpdatedAt, &p.VersionID)
	if err != nil {
		return nil, err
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

// ── 3. Trading members (3) ────────────────────────────────────────────────────

const memberColumns = `id, member_code, member_type, company_name, address, phone, website,
	status, maker_id, checker_id, approved_at, created_at, updated_at, version_id`

func scanMember(row pgx.Row) (*entity.TradingMember, error) {
	m := &entity.TradingMember{}
	err := row.Scan(&m.ID, &m.MemberCode, &m.MemberType, &m.CompanyName, &m.Address, &m.Phone,
		&m.Website, &m.Status, &m.MakerID, &m.CheckerID, &m.ApprovedAt, &m.CreatedAt,
		&m.UpdatedAt, &m.VersionID)
	if err != nil {
		return nil, err
	}
	return m, nil
}

func (r *PgProductConfigRepository) GetTradingMember(ctx context.Context, id string) (*entity.TradingMember, error) {
	m, err := scanMember(r.pool.QueryRow(ctx,
		`SELECT `+memberColumns+` FROM trading_members WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, persistence.ErrProductConfigNotFound
	}
	return m, err
}

func (r *PgProductConfigRepository) ListTradingMembers(ctx context.Context) ([]entity.TradingMember, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+memberColumns+` FROM trading_members ORDER BY id`)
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
ON CONFLICT (id) DO UPDATE SET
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
		return err
	}
	// RAM gan `UpdatedAt = time.Now()` o SaveTradingMember.
	member.VersionID = next
	member.UpdatedAt = time.Now()
	return nil
}

// ── 4. Commodities (3) — BLOCKED by schema drift ─────────────────────────────

// errSchemaDrift: `09_09` dùng `CREATE TABLE IF NOT EXISTS` nên đã bị bỏ qua
// âm thầm cho `commodities`/`contracts`/`account_types` — bảng thật do
// `000001_core_and_accounts` tạo trước, với tên cột khác hẳn (xem
// TestPgProductConfig_SchemaDriftBlocksThreeAggregates). 9 method dưới đây
// **cố tình** trả lỗi này thay vì chạy SQL chắc chắn hỏng: một thông báo rõ
// còn hơn lỗi SQL khó đọc lúc chạy thật, và không ai vô tình wire chúng vào
// handler rồi nhận 500. Gỡ chặn khi sửa schema — xem 09-27-PLAN.md.
var errSchemaDrift = fmt.Errorf("product-config: commodities/contracts/account_types " +
	"chưa khớp entity (09_09 bị bỏ qua bởi CREATE TABLE IF NOT EXISTS); xem 09-27-PLAN.md")

func (r *PgProductConfigRepository) GetCommodity(context.Context, string) (*entity.CommodityConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) ListCommodities(context.Context) ([]entity.CommodityConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) SaveCommodity(context.Context, *entity.CommodityConfig) error {
	return errSchemaDrift
}

// ── 5. Contracts (3) — BLOCKED by schema drift ───────────────────────────────

func (r *PgProductConfigRepository) GetContract(context.Context, string) (*entity.ContractConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) ListContracts(context.Context, string) ([]entity.ContractConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) SaveContract(context.Context, *entity.ContractConfig) error {
	return errSchemaDrift
}

// ── 9. AccountTypes (3) — BLOCKED by schema drift ─────────────────────────────
//
// `account_types` còn bị code 09-23 đã ship chiếm dụng theo shape 000001
// (`account_type_id`, `category`, `margin_maintenance_ratio`, ...). Đổi shape
// sẽ phá seed của 09-23 ⇒ cần quyết định schema trước, không tự map.

func (r *PgProductConfigRepository) GetAccountType(context.Context, string) (*entity.AccountTypeConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) ListAccountTypes(context.Context) ([]entity.AccountTypeConfig, error) {
	return nil, errSchemaDrift
}

func (r *PgProductConfigRepository) SaveAccountType(context.Context, *entity.AccountTypeConfig) error {
	return errSchemaDrift
}

// ── 6. Margin ratio baskets (3) + items ───────────────────────────────────────

const marginBasketColumns = `id, basket_code, basket_name, nature, effective_date, expiry_date,
	status, approval_status, maker_id, checker_id, version_id`

func scanMarginBasket(row pgx.Row) (*entity.MarginRatioBasket, error) {
	b := &entity.MarginRatioBasket{}
	err := row.Scan(&b.ID, &b.BasketCode, &b.BasketName, &b.Nature, &b.EffectiveDate, &b.ExpiryDate,
		&b.Status, &b.ApprovalStatus, &b.MakerID, &b.CheckerID, &b.VersionID)
	if err != nil {
		return nil, err
	}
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
VALUES ($1,$2,$3,$4,COALESCE($5,now()),$6,$7,$8,$9,$10,1)
ON CONFLICT (id) DO UPDATE SET
	basket_code=EXCLUDED.basket_code, basket_name=EXCLUDED.basket_name,
	nature=EXCLUDED.nature, effective_date=EXCLUDED.effective_date,
	expiry_date=EXCLUDED.expiry_date, status=EXCLUDED.status,
	approval_status=EXCLUDED.approval_status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, version_id=margin_ratio_baskets.version_id+1
WHERE margin_ratio_baskets.version_id = $11
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, basket.ID, basket.BasketCode, basket.BasketName,
			basket.Nature, nullTime(basket.EffectiveDate), basket.ExpiryDate,
			basket.Status, basket.ApprovalStatus, basket.MakerID, basket.CheckerID, basket.VersionID)
		if err != nil {
			return err
		}
		basket.VersionID = next
		// Item la con cua header: thay toan bo (RAM khong co hanh vi nay).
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
	return err
}

// ── 7. Position limit baskets (3) + items ─────────────────────────────────────

const limitBasketColumns = `id, basket_code, basket_name, nature, effective_date, expiry_date,
	status, approval_status, maker_id, checker_id, version_id`

func scanLimitBasket(row pgx.Row) (*entity.PositionLimitBasket, error) {
	b := &entity.PositionLimitBasket{}
	err := row.Scan(&b.ID, &b.BasketCode, &b.BasketName, &b.Nature, &b.EffectiveDate, &b.ExpiryDate,
		&b.Status, &b.ApprovalStatus, &b.MakerID, &b.CheckerID, &b.VersionID)
	if err != nil {
		return nil, err
	}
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
VALUES ($1,$2,$3,$4,COALESCE($5,now()),$6,$7,$8,$9,$10,1)
ON CONFLICT (id) DO UPDATE SET
	basket_code=EXCLUDED.basket_code, basket_name=EXCLUDED.basket_name,
	nature=EXCLUDED.nature, effective_date=EXCLUDED.effective_date,
	expiry_date=EXCLUDED.expiry_date, status=EXCLUDED.status,
	approval_status=EXCLUDED.approval_status, maker_id=EXCLUDED.maker_id,
	checker_id=EXCLUDED.checker_id, version_id=position_limit_baskets.version_id+1
WHERE position_limit_baskets.version_id = $11
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, basket.ID, basket.BasketCode, basket.BasketName,
			basket.Nature, nullTime(basket.EffectiveDate), basket.ExpiryDate,
			basket.Status, basket.ApprovalStatus, basket.MakerID, basket.CheckerID, basket.VersionID)
		if err != nil {
			return err
		}
		basket.VersionID = next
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
	return err
}

// ── 8. Fee schedules (3) + details ────────────────────────────────────────────

const feeColumns = `id, fee_code, fee_name, fee_type, nature, scope, min_fee, max_fee,
	calc_type, calc_basis, fee_value, status, effective_date, expiry_date, channel,
	order_side, maker_id, checker_id, version_id`

func scanFeeSchedule(row pgx.Row) (*entity.FeeScheduleConfig, error) {
	f := &entity.FeeScheduleConfig{}
	err := row.Scan(&f.ID, &f.FeeCode, &f.FeeName, &f.FeeType, &f.Nature, &f.Scope, &f.MinFee,
		&f.MaxFee, &f.CalcType, &f.CalcBasis, &f.FeeValue, &f.Status, &f.EffectiveDate,
		&f.ExpiryDate, &f.Channel, &f.OrderSide, &f.MakerID, &f.CheckerID, &f.VersionID)
	if err != nil {
		return nil, err
	}
	return f, nil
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
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,COALESCE($13,now()),$14,$15,$16,$17,$18,1)
ON CONFLICT (id) DO UPDATE SET
	fee_code=EXCLUDED.fee_code, fee_name=EXCLUDED.fee_name, fee_type=EXCLUDED.fee_type,
	nature=EXCLUDED.nature, scope=EXCLUDED.scope, min_fee=EXCLUDED.min_fee,
	max_fee=EXCLUDED.max_fee, calc_type=EXCLUDED.calc_type, calc_basis=EXCLUDED.calc_basis,
	fee_value=EXCLUDED.fee_value, status=EXCLUDED.status,
	effective_date=EXCLUDED.effective_date, expiry_date=EXCLUDED.expiry_date,
	channel=EXCLUDED.channel, order_side=EXCLUDED.order_side,
	maker_id=EXCLUDED.maker_id, checker_id=EXCLUDED.checker_id,
	version_id=fee_schedules.version_id+1
WHERE fee_schedules.version_id = $19
RETURNING version_id`
	err := inTx(ctx, r.pool, func(tx pgx.Tx) error {
		next, err := upsertVersioned(ctx, tx, q, fee.ID, fee.FeeCode, fee.FeeName, fee.FeeType,
			fee.Nature, fee.Scope, fee.MinFee, fee.MaxFee, fee.CalcType, fee.CalcBasis,
			fee.FeeValue, fee.Status, nullTime(fee.EffectiveDate), fee.ExpiryDate,
			fee.Channel, fee.OrderSide, fee.MakerID, fee.CheckerID, fee.VersionID)
		if err != nil {
			return err
		}
		fee.VersionID = next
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
	return err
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
