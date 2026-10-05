-- Rollback của `09_27_product_config_additive_columns.up.sql`.
--
-- Xoá **đúng** các cột mà migration up đã thêm, đưa 3 bảng về shape
-- `000002_commodities_and_cash` / `000001_core_and_accounts` — để seed 09-23
-- và core order engine chạy lại được sau rollback.
--
-- CẢNH BÁO: rollback **xoá dữ liệu** trong các cột chỉ tồn tại ở shape `09_09`
-- (biểu phí hàng hóa `commodity_fee`, giới hạn giá `price_limit_*`, ký quỹ VND
-- `margin_vnd`, ngưỡng ký quỹ theo loại tài khoản, `maker_id`/`checker_id`).
-- Đó là hệ quả không tránh được của việc bảng mang hai bộ cột song song; nếu
-- đã có phiếu duyệt 9999/9998/9997 cho COMMODITY/CONTRACT/ACCOUNT_TYPE thì
-- phải export trước khi rollback.

DROP INDEX IF EXISTS idx_account_types_config_code;
DROP INDEX IF EXISTS idx_account_types_config_id;
DROP INDEX IF EXISTS idx_contracts_config_id;
DROP INDEX IF EXISTS idx_commodities_config_id;

-- Thứ tự: bỏ FK trước (đã nằm trong ALTER ADD COLUMN, DROP COLUMN tự gỡ
-- constraint theo) — nhưng `account_type_code` phải bỏ trước `version_id`
-- vì không có phụ thuộc nào giữa chúng; giữ thứ tự ngược với up cho dễ đối chiếu.

ALTER TABLE account_types
    DROP COLUMN IF EXISTS maker_id,
    DROP COLUMN IF EXISTS checker_id,
    DROP COLUMN IF EXISTS version_id,
    DROP COLUMN IF EXISTS applicable_subtype,
    DROP COLUMN IF EXISTS force_close_pct,
    DROP COLUMN IF EXISTS call_margin_pct,
    DROP COLUMN IF EXISTS maintenance_margin_pct,
    DROP COLUMN IF EXISTS limit_basket_id,
    DROP COLUMN IF EXISTS margin_basket_id,
    DROP COLUMN IF EXISTS account_category,
    DROP COLUMN IF EXISTS account_type_code,
    DROP COLUMN IF EXISTS id;

ALTER TABLE contracts
    DROP COLUMN IF EXISTS maker_id,
    DROP COLUMN IF EXISTS checker_id,
    DROP COLUMN IF EXISTS version_id,
    DROP COLUMN IF EXISTS reference_price,
    DROP COLUMN IF EXISTS first_notice_day,
    DROP COLUMN IF EXISTS last_trading_day,
    DROP COLUMN IF EXISTS id;

ALTER TABLE commodities
    DROP COLUMN IF EXISTS maker_id,
    DROP COLUMN IF EXISTS checker_id,
    DROP COLUMN IF EXISTS version_id,
    DROP COLUMN IF EXISTS notes,
    DROP COLUMN IF EXISTS price_limit_value,
    DROP COLUMN IF EXISTS price_limit_type,
    DROP COLUMN IF EXISTS commodity_fee,
    DROP COLUMN IF EXISTS currency_code,
    DROP COLUMN IF EXISTS margin_vnd,
    DROP COLUMN IF EXISTS margin_original_currency,
    DROP COLUMN IF EXISTS expiration_months,
    DROP COLUMN IF EXISTS price_quote_unit,
    DROP COLUMN IF EXISTS price_quote_desc,
    DROP COLUMN IF EXISTS min_qty,
    DROP COLUMN IF EXISTS lot,
    DROP COLUMN IF EXISTS min_tick_step,
    DROP COLUMN IF EXISTS country_code,
    DROP COLUMN IF EXISTS exchange,
    DROP COLUMN IF EXISTS id;