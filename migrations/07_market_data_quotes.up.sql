-- Migration 07: bảng `contract_quotes` — **chỗ lưu giá hiện tại** theo hợp đồng.
--
-- VÌ SAO CẦN (bằng chứng đo trên PostgreSQL thật `sact`, 2026-10-05):
--   SELECT table_name FROM information_schema.tables
--    WHERE table_schema='public' AND table_name ~* 'price|quote|tick|market';
--   → **0 dòng**. Toàn schema KHÔNG có bảng giá nào.
--
-- Hệ quả trước đây:
--   1. `web/src/hooks/useTradingState.ts` phát giá bằng `setInterval` +
--      `Math.random()` ngay trong trình duyệt (UAT-001).
--   2. `internal/delivery/ws/ws_gateway.go:85` set `provider: defaultPriceTick`,
--      tức server cũng **phát giá giả** (`ws.Tick` chỉ có Ts/Sym/Prc, giá gốc
--      cứng `"1040.5000"`).
-- Không có chỗ lưu giá thì không có gì để đọc — đây là wave 1 của track backend
-- Phase 07 (xem `.paul/phases/07-web-trading-frontend/07-BACKEND-DISCUSS.md`).
--
-- PHẠM VI CỦA BẢNG NÀY (nói rõ để không ai hiểu nhầm):
--   Đây là **giá hiện tại**, 1 dòng mỗi hợp đồng — KHÔNG phải lịch sử tick.
--   Lịch sử tick / nến (candle) là nhu cầu khác, chưa nằm trong 6 plan của
--   track này. Thêm bây giờ là đoán trước nhu cầu (YAGNI).
--
--   Quyết định D2 của người dùng (2026-10-05): nguồn giá là **PostgreSQL** qua
--   port + adapter, **không** dựng QuickFIX Initiator thật (cần counterparty
--   ID/secret + endpoint, không có trong `.env`). Giá hiển thị vì thế là
--   **giá lưu trong DB**, KHÔNG phải giá khớp lệnh trực tiếp từ MXV. Khi có MXV
--   thật, chỉ thay adapter ở 07-12 — bảng này không đổi.
--
-- THỨ TỰ CHẠY: `postgres.Migrate` sắp xếp bằng `sort.Strings` trên tên file nên
-- `07_market_data_quotes` chạy **sau** `000010_margin_lending` và **trước** các
-- delta `09_*`. Ràng buộc FK tới `contracts.contract_code` vì vậy luôn thoả.
--
-- IDEMPOTENT: `CREATE TABLE IF NOT EXISTS` + `CREATE INDEX IF NOT EXISTS`.
-- Rollback: `07_market_data_quotes.down.sql` chỉ xoá đúng bảng này.

CREATE TABLE IF NOT EXISTS contract_quotes (
    contract_code VARCHAR(50)      NOT NULL,
    -- NUMERIC(18,4): khớp mọi cột tiền/giá còn lại trong schema (Rule #1 —
    -- cấm float/double). CHECK > 0 vì giá 0 là dữ liệu hỏng, không phải giá hợp lệ.
    last_price    NUMERIC(18,4)     NOT NULL CHECK (last_price > 0),
    bid_price     NUMERIC(18,4)     NOT NULL CHECK (bid_price > 0),
    ask_price     NUMERIC(18,4)     NOT NULL CHECK (ask_price > 0),
    volume        NUMERIC(18,4)     NOT NULL DEFAULT 0 CHECK (volume >= 0),
    updated_at    TIMESTAMPTZ       NOT NULL DEFAULT now(),
    CONSTRAINT pk_contract_quotes PRIMARY KEY (contract_code),
    CONSTRAINT fk_contract_quotes_contract
        FOREIGN KEY (contract_code) REFERENCES contracts (contract_code)
        ON DELETE CASCADE
);

-- Đọc giá theo danh sách mã (watchlist của khách hàng). PK trên `contract_code`
-- đã phục vụ đúng truy vấn đó, nên KHÔNG thêm index trùng — chỉ tạo khi thật sự
-- có nhu cầu đo bằng EXPLAIN.