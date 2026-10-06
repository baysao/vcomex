-- 07-19 — bảng `positions`: sổ vị thế của nhà đầu tư theo (tiểu khoản, hợp đồng).
--
-- VÌ SAO CẦN (checkpoint `nguon-vi-the-cho-nav-va-pl-thuc-hien` → option-a):
-- NAV và báo cáo cần biết vị thế, nhưng PG **không có** bảng nào giữ nó.
-- `positions_for_force_close` là vi phạm ký quỹ và dùng cột `sub_account_id`;
-- `position_closures` là *yêu cầu* tất toàn; `position_cost_basis` có sẵn nhưng do
-- Backoffice nhập tay và đang 0 dòng. Đã chốt suy vị thế tự động từ chuỗi
-- `order_matches` (mỗi dòng khớp đã có đủ sub/contract/side/qty/price/fee).
--
-- KHÔNG CÓ CỘT LÃI/LỖ — CỐ Ý (checkpoint `pnl-thieu-he-so-nhan` → chỉ vị thế):
-- `entity.Position.CalculateUnrealizedPnL` = `(giá − giá vốn) × SL × Multiplier`, mà
-- `commodities.contract_size` của hàng hóa thật hiện là **chuỗi rỗng** (`lot = 0`) ⇒
-- không có hệ số nhân. Bỏ cột `realized_pnl_usd` khỏi đây để không chừa một cột bắt
-- buộc phải bằng 0 — đọc bằng 0 là "khẳng định sai" (một lỗi đã bắt được ở 07-18).
-- Hai bảng lãi/lỗ vì thế giữ `NoSourcePanel` cho tới khi có hệ số nhân.
--
-- DÙNG `CREATE TABLE` TRẦN, KHÔNG `IF NOT EXISTS` (nợ schema-drift `09_09`: `IF NOT
-- EXISTS` khiến Postgres **bỏ qua âm thầm** khi bảng đã tồn tại với shape khác, và
-- migration "thành công" trong khi schema sai). Drift ở đây phải nổ lên.
--
-- Đây là bảng **trạng thái hiện tại**, được projection từ `order_matches` dựng lại (xem
-- `position_repo_pg.go`), không phải dữ liệu nhập tay. Xoá bảng rồi chạy lại projection
-- là dựng lại được nguyên trạng, nên `down` không mất dữ liệu nghiệp vụ gốc.

CREATE TABLE positions (
    sub_account_no    character varying(30) NOT NULL,
    contract_code     character varying(30) NOT NULL,
    long_qty          integer             NOT NULL DEFAULT 0,
    short_qty         integer             NOT NULL DEFAULT 0,
    avg_long_cost     numeric(18, 4)      NOT NULL DEFAULT 0.0000,
    avg_short_cost    numeric(18, 4)      NOT NULL DEFAULT 0.0000,
    total_fee_vnd     numeric(18, 4)      NOT NULL DEFAULT 0.0000,
    version_id        bigint              NOT NULL DEFAULT 1,
    updated_at        timestamp with time zone NOT NULL DEFAULT now(),

    CONSTRAINT pk_positions PRIMARY KEY (sub_account_no, contract_code),
    CONSTRAINT chk_positions_long_qty CHECK (long_qty >= 0),
    CONSTRAINT chk_positions_short_qty CHECK (short_qty >= 0),
    CONSTRAINT chk_positions_avg_long_cost CHECK (avg_long_cost >= 0),
    CONSTRAINT chk_positions_avg_short_cost CHECK (avg_short_cost >= 0),

    -- Có FK tới `sub_accounts`: vị thế PHẢI thuộc một tiểu khoản có thật. Đây là
    -- thứ chặn vị thế ma — thứ mà `broker_orders` thiếu (nợ `07-16 §3.6`) và đã
    -- để lọt 5 lệnh + 1 khớp mồ côi vào DB dev.
    CONSTRAINT fk_positions_sub_account
        FOREIGN KEY (sub_account_no) REFERENCES sub_accounts (sub_account_no) ON DELETE CASCADE,

    -- `contract_code` FK cho nhất quán với `contract_quotes`.
    CONSTRAINT fk_positions_contract
        FOREIGN KEY (contract_code) REFERENCES contracts (contract_code) ON DELETE CASCADE
);

COMMENT ON TABLE positions IS
    '07-19: so vi the cua nha dau tu, duoc projection tu order_matches (option-a). '
    'Khong phai du lieu nhap tay. Khong luu lai/lot do thieu he so nhan.';
COMMENT ON COLUMN positions.avg_long_cost IS
    'Binh quan gia quyen cua phia long, tinh bang decimal khi projection tu order_matches.';
COMMENT ON COLUMN positions.total_fee_vnd IS
    'Tong phi da ghi tren order_matches cho cap (tieu khoan, hop dong).';