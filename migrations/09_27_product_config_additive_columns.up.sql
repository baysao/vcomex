-- Migration 09_27 delta: bổ sung cột shape `09_09` cho 3 aggregate bị chặn
-- (commodities / contracts / account_types) — **CHỈ THÊM CỘT, KHÔNG ĐỔI TÊN CỘT**.
--
-- VÌ SAO CẦN (xem 09-27-PLAN.md Facts 2-9):
-- `09_09_system_parameters_product_config.sql` khai lại 3 bảng này bằng
-- `CREATE TABLE IF NOT EXISTS`, nên Postgres **bỏ qua âm thầm**: chúng đã
-- được migration đi trước tạo với tên cột khác. Hệ quả `PgProductConfigRepository`
-- phải trả `errSchemaDrift` cho 9 method — trong khi 21 method kia đã chạy
-- thật trên PostgreSQL, tức là **hai nguồn sự thật** cho cùng một chính sách
-- tài chính (đúng thứ 09-25 Fact 7 cấm).
--
-- NGUỒN TẠO BẢNG THẬT (đính chính so với bản gốc của plan):
--   `commodities`, `contracts`  → `000002_commodities_and_cash.up.sql`
--   `account_types`             → `000001_core_and_accounts.up.sql:102`
--
-- VÌ SAO CHỈ THÊM CỘT (quyết định `option-a`, duyệt 2026-10-05):
-- Có **hai entity** mô tả cùng một bảng bằng hai bộ tên cột:
--   - `entity/contract.go`        `Commodity`/`Contract`      → bộ cột `000002`,
--     dùng bởi core order engine (position, order, margin).
--   - `entity/product_config.go`  `CommodityConfig`/`ContractConfig` → bộ cột
--     `09_09`, dùng bởi phân hệ tham số Backoffice.
-- Nếu `ALTER ... RENAME` để "cho khớp", mọi reader của bộ `000002` sẽ hỏng.
-- Nên bảng sẽ mang **cả hai bộ tên cột**; phân miền đọc được ghi rõ trong
-- comment của entity và của adapter. Đây là cái giá đã chấp nhận.
--
-- BACKFILL: 3 cột `*_id`/`exchange`/`min_tick_step`/... được backfill từ cột
-- `000002`/`000001` tương ứng để dữ liệu đang có nhìn thấy qua cả hai bộ cột.
-- `commodities`/`contracts` đang rỗng nên UPDATE không tốn gì; `account_types`
-- có 1 dòng (seed 09-23) nên dòng đó sẽ nhận giá trị hợp lệ ngay.
--
-- IDEMPOTENT: mọi lệnh `ADD COLUMN IF NOT EXISTS` / `CREATE ... IF NOT EXISTS`.
-- Rollback: `09_27_product_config_additive_columns.down.sql` xoá đúng các cột
-- thêm ở đây, đưa 3 bảng về shape gốc.

-- =============================================================================
-- 1. commodities — bổ sung 13 cột của shape 09_09
-- =============================================================================
-- Bảng thật (000002) đã có và ĐƯỢC GIỮ NGUYÊN:
--   commodity_code (PK), commodity_name, commodity_group, exchange_code,
--   contract_size, contract_unit, price_quotation_unit, currency,
--   min_price_step, initial_margin_orig, trading_hours, status, created_at
-- Lệch tên, cột mới thêm song song (không rename):
--   exchange_code             ↔ exchange
--   min_price_step            ↔ min_tick_step
--   initial_margin_orig       ↔ margin_original_currency
--   currency                  ↔ currency_code
--   price_quotation_unit(VARCHAR) ↔ price_quote_unit(NUMERIC) — kiểu khác nhau,
--     nên cột mới để trống cho tới khi có người nhập; KHÔNG suy diễn từ VARCHAR.

ALTER TABLE commodities
    ADD COLUMN IF NOT EXISTS id                    VARCHAR(50),
    ADD COLUMN IF NOT EXISTS exchange             VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS country_code         VARCHAR(10)  DEFAULT 'US',
    ADD COLUMN IF NOT EXISTS min_tick_step        NUMERIC(18,5) NOT NULL DEFAULT 0.00001,
    ADD COLUMN IF NOT EXISTS lot                  INT          NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS min_qty              INT          NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS price_quote_desc     TEXT,
    ADD COLUMN IF NOT EXISTS price_quote_unit     NUMERIC(18,4) NOT NULL DEFAULT 1.0000,
    ADD COLUMN IF NOT EXISTS expiration_months    TEXT,
    ADD COLUMN IF NOT EXISTS margin_original_currency NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    ADD COLUMN IF NOT EXISTS margin_vnd           NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    ADD COLUMN IF NOT EXISTS currency_code        VARCHAR(10)  NOT NULL DEFAULT 'USD',
    ADD COLUMN IF NOT EXISTS commodity_fee        NUMERIC(18,4) NOT NULL DEFAULT 0.0000,
    ADD COLUMN IF NOT EXISTS price_limit_type     VARCHAR(20)           DEFAULT 'ABSOLUTE',
    ADD COLUMN IF NOT EXISTS price_limit_value    NUMERIC(18,4)        DEFAULT 0.0000,
    ADD COLUMN IF NOT EXISTS notes                TEXT,
    ADD COLUMN IF NOT EXISTS maker_id             VARCHAR(50),
    ADD COLUMN IF NOT EXISTS checker_id           VARCHAR(50),
    ADD COLUMN IF NOT EXISTS version_id           BIGINT       NOT NULL DEFAULT 1;

-- `id` là khoá nghiệp vụ trong entity nhưng `commodity_code` mới là PK thật
-- (core order engine tham chiếu nó). Cho `id` UNIQUE + backfill từ PK để mỗi
-- dòng luôn có `id` khác NULL — entity khai `ID string` (không phải `*string`),
-- nên NULL ở đây sẽ biến thành chuỗi rỗng khi quét.
CREATE UNIQUE INDEX IF NOT EXISTS idx_commodities_config_id ON commodities (id);

UPDATE commodities SET
    id                      = commodity_code,
    exchange                = exchange_code,
    min_tick_step           = min_price_step,
    margin_original_currency = initial_margin_orig,
    currency_code           = currency
WHERE id IS NULL;

-- =============================================================================
-- 2. contracts — bổ sung 7 cột của shape 09_09
-- =============================================================================
-- Bảng thật (000002) giữ nguyên: contract_code (PK), commodity_code (FK),
-- contract_name, first_notice_date, last_trading_date, expiry_month,
-- expiry_year, floor_price, ceiling_price, ref_price, settlement_price,
-- status, created_at
-- Lệch tên: last_trading_date ↔ last_trading_day,
--            first_notice_date ↔ first_notice_day,
--            ref_price         ↔ reference_price

ALTER TABLE contracts
    ADD COLUMN IF NOT EXISTS id             VARCHAR(50),
    ADD COLUMN IF NOT EXISTS last_trading_day DATE,
    ADD COLUMN IF NOT EXISTS first_notice_day DATE,
    ADD COLUMN IF NOT EXISTS reference_price NUMERIC(18,4) DEFAULT 0.0000,
    ADD COLUMN IF NOT EXISTS maker_id       VARCHAR(50),
    ADD COLUMN IF NOT EXISTS checker_id     VARCHAR(50),
    ADD COLUMN IF NOT EXISTS version_id     BIGINT NOT NULL DEFAULT 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_contracts_config_id ON contracts (id);

UPDATE contracts SET
    id               = contract_code,
    last_trading_day = last_trading_date,
    first_notice_day = first_notice_date,
    reference_price  = ref_price
WHERE id IS NULL;

-- =============================================================================
-- 3. account_types — bổ sung 11 cột của shape 09_09
-- =============================================================================
-- Bảng thật (000001) giữ nguyên: account_type_id (PK), account_type_name,
-- category, nature, target_sub_account_type, margin_maintenance_ratio,
-- margin_call_pending_ratio, force_close_ratio, status, created_at
-- ⇒ seed 09-23 (đã ship) insert đúng bộ này, nên **không sửa seed**.
-- Cột FK trỏ `margin_ratio_baskets`/`position_limit_baskets` — cả hai đã tồn
-- tại (09_09 tạo được vì không trùng tên bảng trước đó).

ALTER TABLE account_types
    ADD COLUMN IF NOT EXISTS id                    VARCHAR(50),
    ADD COLUMN IF NOT EXISTS account_type_code     VARCHAR(50) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS account_category      VARCHAR(20) NOT NULL DEFAULT 'MARGIN_M',
    ADD COLUMN IF NOT EXISTS margin_basket_id      VARCHAR(50) REFERENCES margin_ratio_baskets(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS limit_basket_id       VARCHAR(50) REFERENCES position_limit_baskets(id)  ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS maintenance_margin_pct NUMERIC(5,2) NOT NULL DEFAULT 80.00,
    ADD COLUMN IF NOT EXISTS call_margin_pct        NUMERIC(5,2) NOT NULL DEFAULT 70.00,
    ADD COLUMN IF NOT EXISTS force_close_pct        NUMERIC(5,2) NOT NULL DEFAULT 50.00,
    ADD COLUMN IF NOT EXISTS applicable_subtype    VARCHAR(30) NOT NULL DEFAULT 'STANDARD',
    ADD COLUMN IF NOT EXISTS maker_id              VARCHAR(50),
    ADD COLUMN IF NOT EXISTS checker_id            VARCHAR(50),
    ADD COLUMN IF NOT EXISTS version_id            BIGINT NOT NULL DEFAULT 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_account_types_config_id ON account_types (id);

-- Backfill: `account_type_code` NOT NULL DEFAULT '' cho dòng đã có ⇒ phải gán
-- giá trị thật, nếu không mọi dòng cũ sẽ có code rỗng (sẽ đụng UNIQUE của
-- `account_type_code` khi có thêm dòng thứ hai).
-- `*_pct` lấy từ cột `*_ratio` của 000001 — cùng một ý nghĩa, chỉ khác tên.
UPDATE account_types SET
    id                   = account_type_id,
    account_type_code    = account_type_id,
    account_category     = category,
    maintenance_margin_pct = margin_maintenance_ratio,
    call_margin_pct        = margin_call_pending_ratio,
    force_close_pct        = force_close_ratio,
    applicable_subtype     = target_sub_account_type
WHERE account_type_code = '';

-- UNIQUE cho `account_type_code` (entity coi đây là khoá nghiệp vụ, giống
-- `commodity_code`/`contract_code` ở 2 bảng trên). Thêm SAU backfill để không
-- đụng dữ liệu tồn tại.
CREATE UNIQUE INDEX IF NOT EXISTS idx_account_types_config_code ON account_types (account_type_code);