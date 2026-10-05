package db_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findMigrationsDir(t *testing.T) string {
	// Locate migrations directory relative to test directory
	candidates := []string{
		filepath.Join("..", "..", "..", "migrations"),
		filepath.Join("migrations"),
		filepath.Join("..", "migrations"),
	}

	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err == nil {
			if info, err := os.Stat(abs); err == nil && info.IsDir() {
				return abs
			}
		}
	}
	t.Fatalf("migrations directory not found in candidates: %v", candidates)
	return ""
}

func TestMigrations_FileIntegrity(t *testing.T) {
	migrationsDir := findMigrationsDir(t)

	requiredFiles := []string{
		"000001_core_and_accounts.up.sql",
		"000001_core_and_accounts.down.sql",
		"000002_commodities_and_cash.up.sql",
		"000002_commodities_and_cash.down.sql",
		"000003_security_and_audit_trail.up.sql",
		"000003_security_and_audit_trail.down.sql",
		"000004_customer_management.up.sql",
		"000004_customer_management.down.sql",
		"000005_money_operations.up.sql",
		"000005_money_operations.down.sql",
		"000006_broker_order_management.up.sql",
		"000006_broker_order_management.down.sql",
		"000007_operations_eod.up.sql",
		"000007_operations_eod.down.sql",
		"000008_system_admin.up.sql",
		"000008_system_admin.down.sql",
		"000009_risk_management.up.sql",
		"000009_risk_management.down.sql",
	}

	for _, file := range requiredFiles {
		filePath := filepath.Join(migrationsDir, file)
		content, err := os.ReadFile(filePath)
		require.NoError(t, err, "Migration file %s must exist", file)
		assert.NotEmpty(t, content, "Migration file %s must not be empty", file)
	}
}

func TestMigrations_000006_BrokerOrderManagement(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000006_broker_order_management.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	expectedTables := []string{
		"broker_orders",
		"order_modifications",
		"position_closures",
		"order_matches",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	assert.Contains(t, content, "order_id VARCHAR(64) PRIMARY KEY")
	assert.Contains(t, content, "price NUMERIC(18, 4)")
	assert.Contains(t, content, "version_id INT NOT NULL DEFAULT 1")
}

func TestMigrations_000005_MoneyOperations(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000005_money_operations.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	expectedTables := []string{
		"cash_balances",
		"position_cost_basis",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	assert.Contains(t, content, "fee_amount NUMERIC(18, 4)")
	assert.Contains(t, content, "fee_type VARCHAR(10)")
	assert.Contains(t, content, "beneficiary_account VARCHAR(50)")
	assert.Contains(t, content, "version_id INT DEFAULT 1 NOT NULL")
}

func TestMigrations_000001_CoreAndAccounts(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000001_core_and_accounts.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	// AC-1: Bảng cốt lõi
	expectedTables := []string{
		"users",
		"roles",
		"permissions",
		"user_roles",
		"customers",
		"trading_accounts",
		"sub_accounts",
		"account_bank_accounts",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	// AC-2: Optimistic Locking version_id
	assert.Contains(t, content, "version_id BIGINT NOT NULL DEFAULT 1", "sub_accounts must have version_id")

	// AC-4: Financial precision NUMERIC(18,4)
	financialColumns := []string{
		"cash_balance_tvkd NUMERIC(18,4)",
		"cash_balance_mxv NUMERIC(18,4)",
		"pending_deposit_mxv NUMERIC(18,4)",
		"pending_withdraw_mxv NUMERIC(18,4)",
		"pending_withdraw_bank NUMERIC(18,4)",
	}
	for _, col := range financialColumns {
		assert.Contains(t, content, col, "Missing financial column: %s", col)
	}

	// AC-5: Case-insensitive unique indexes
	assert.Contains(t, content, "uq_users_username_lower ON users (LOWER(username))")
	assert.Contains(t, content, "uq_users_email_lower ON users (LOWER(email))")
	assert.Contains(t, content, "uq_customers_email_lower ON customers (LOWER(email))")
	assert.Contains(t, content, "uq_customers_id_number ON customers (UPPER(id_number))")

	// Verify HOT updates configuration
	assert.Contains(t, content, "fillfactor = 85")
	assert.Contains(t, content, "autovacuum_vacuum_scale_factor = 0.05")
}

func TestMigrations_000002_CommoditiesAndCash(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000002_commodities_and_cash.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	// AC-3: Bảng hàng hóa và tiền mặt
	expectedTables := []string{
		"commodities",
		"contracts",
		"exchange_rates",
		"margin_baskets",
		"fee_schemes",
		"cash_transactions",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	// AC-4: Financial precision NUMERIC(18,4)
	financialColumns := []string{
		"initial_margin_orig NUMERIC(18,4)",
		"ref_price NUMERIC(18,4)",
		"ceiling_price NUMERIC(18,4)",
		"floor_price NUMERIC(18,4)",
		"settlement_price NUMERIC(18,4)",
		"amount NUMERIC(18,4)",
		"fee_amount NUMERIC(18,4)",
		"before_balance NUMERIC(18,4)",
		"after_balance NUMERIC(18,4)",
	}
	for _, col := range financialColumns {
		assert.Contains(t, content, col, "Missing financial column: %s", col)
	}

	// AC-6: Partial Index cho Backoffice Maker-Checker
	assert.Contains(t, content, "idx_cash_transactions_pending_approval")
	assert.Contains(t, content, "WHERE status IN ('PENDING', 'PENDING_APPROVAL')")

	// AC-7: Covering Index cho Lịch sử giao dịch
	assert.Contains(t, content, "idx_cash_transactions_sub_account_created")
	assert.Contains(t, content, "INCLUDE (amount, trans_code, status)")

	// Check constraints
	assert.Contains(t, content, "CONSTRAINT chk_cash_amount_positive CHECK (amount > 0)")
	assert.Contains(t, content, "CONSTRAINT chk_cash_trans_code CHECK (trans_code ~ '^[D][TC][0-9]{2}$')")
}

func TestMigrations_000003_SecurityAndAuditTrail(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000003_security_and_audit_trail.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	// AC-1: Bảng audit_logs và các trường bắt buộc
	assert.Contains(t, content, "CREATE TABLE IF NOT EXISTS audit_logs")
	assert.Contains(t, content, "audit_uuid VARCHAR(50) NOT NULL")
	assert.Contains(t, content, "prev_hash VARCHAR(64) NOT NULL")
	assert.Contains(t, content, "current_hash VARCHAR(64) NOT NULL")
	assert.Contains(t, content, "before_state JSONB")
	assert.Contains(t, content, "after_state JSONB")
	assert.Contains(t, content, "worm_status VARCHAR(20) NOT NULL DEFAULT 'PENDING_UPLOAD'")
	assert.Contains(t, content, "worm_retention_until TIMESTAMPTZ NOT NULL DEFAULT (clock_timestamp() + INTERVAL '5 years')")

	// Index verification
	assert.Contains(t, content, "uq_audit_logs_uuid ON audit_logs (audit_uuid)")
	assert.Contains(t, content, "idx_audit_logs_resource ON audit_logs (resource, resource_id)")
	assert.Contains(t, content, "idx_audit_logs_worm_pending")
	assert.Contains(t, content, "WHERE worm_status = 'PENDING_UPLOAD'")
}

func TestMigrations_DownScripts_Completeness(t *testing.T) {
	migrationsDir := findMigrationsDir(t)

	// Down 000001
	down1Bytes, err := os.ReadFile(filepath.Join(migrationsDir, "000001_core_and_accounts.down.sql"))
	require.NoError(t, err)
	down1 := string(down1Bytes)
	assert.Contains(t, down1, "DROP TABLE IF EXISTS account_bank_accounts CASCADE;")
	assert.Contains(t, down1, "DROP TABLE IF EXISTS sub_accounts CASCADE;")
	assert.Contains(t, down1, "DROP TABLE IF EXISTS trading_accounts CASCADE;")
	assert.Contains(t, down1, "DROP TABLE IF EXISTS customers CASCADE;")
	assert.Contains(t, down1, "DROP TABLE IF EXISTS users CASCADE;")

	// Down 000002
	down2Bytes, err := os.ReadFile(filepath.Join(migrationsDir, "000002_commodities_and_cash.down.sql"))
	require.NoError(t, err)
	down2 := string(down2Bytes)
	assert.Contains(t, down2, "DROP TABLE IF EXISTS cash_transactions CASCADE;")
	assert.Contains(t, down2, "DROP TABLE IF EXISTS contracts CASCADE;")
	assert.Contains(t, down2, "DROP TABLE IF EXISTS commodities CASCADE;")

	// Down 000003
	down3Bytes, err := os.ReadFile(filepath.Join(migrationsDir, "000003_security_and_audit_trail.down.sql"))
	require.NoError(t, err)
	down3 := string(down3Bytes)
	assert.Contains(t, down3, "DROP TABLE IF EXISTS audit_logs CASCADE;")

	// Down 000004
	down4Bytes, err := os.ReadFile(filepath.Join(migrationsDir, "000004_customer_management.down.sql"))
	require.NoError(t, err)
	down4 := string(down4Bytes)
	assert.Contains(t, down4, "DROP TABLE IF EXISTS customer_commodity_registrations CASCADE;")
	assert.Contains(t, down4, "DROP TABLE IF EXISTS customer_online_services CASCADE;")
}

func TestMigrations_000004_CustomerManagement(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000004_customer_management.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	// Bảng mới cho Customer Management
	expectedTables := []string{
		"customer_documents",
		"customer_bank_accounts",
		"customer_authorized_persons",
		"customer_online_services",
		"customer_commodity_registrations",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	// Columns alter
	assert.Contains(t, content, "customer_code VARCHAR(50)")
	assert.Contains(t, content, "maker_id BIGINT")
	assert.Contains(t, content, "checker_id BIGINT")
	assert.Contains(t, content, "version_id BIGINT NOT NULL DEFAULT 1")
}

func TestMigrations_000007_OperationsEOD(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000007_operations_eod.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	expectedTables := []string{
		"system_status",
		"after_hours_orders",
		"eod_batch_log",
		"mxv_query_log",
		"mxv_requests",
		"reconciliation_results",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	assert.Contains(t, content, "status VARCHAR(20)")
	assert.Contains(t, content, "version_id BIGINT NOT NULL DEFAULT 1")
}

func TestMigrations_000008_SystemAdmin(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000008_system_admin.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	expectedTables := []string{
		"branches",
		"trading_calendar",
		"message_templates",
		"system_sessions",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	assert.Contains(t, content, "branch_code VARCHAR(32) NOT NULL UNIQUE")
	assert.Contains(t, content, "calendar_date DATE NOT NULL UNIQUE")
	assert.Contains(t, content, "template_code VARCHAR(64) NOT NULL UNIQUE")
	assert.Contains(t, content, "session_id VARCHAR(128) NOT NULL UNIQUE")
}

func TestMigrations_000009_RiskManagement(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "000009_risk_management.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	expectedTables := []string{
		"account_risk_status",
		"margin_violations",
		"pending_orders_for_cancel",
		"positions_for_force_close",
	}
	for _, tbl := range expectedTables {
		assert.True(t, strings.Contains(content, "CREATE TABLE IF NOT EXISTS "+tbl), "Missing table %s", tbl)
	}

	assert.Contains(t, content, "af_ratio NUMERIC(7, 2) NOT NULL DEFAULT 100.00")
	assert.Contains(t, content, "violation_type VARCHAR(64) NOT NULL")
}

// 07-11 Task 1: bảng `contract_quotes` là chỗ lưu giá hiện tại theo hợp đồng.
// Trước migration này toàn schema KHÔNG có bảng giá nào, nên mọi giá đều phải
// mô phỏng (useTradingState Math.random + ws defaultPriceTick). Test khoá lại
// shape bảng vì adapter 07-12 sẽ đọc đúng những tên cột này.
func TestMigrations_07_ContractQuotes(t *testing.T) {
	migrationsDir := findMigrationsDir(t)
	contentBytes, err := os.ReadFile(filepath.Join(migrationsDir, "07_market_data_quotes.up.sql"))
	require.NoError(t, err)
	content := string(contentBytes)

	assert.Contains(t, content, "CREATE TABLE IF NOT EXISTS contract_quotes")

	// NUMERIC chứ không phải float/double (Rule #1), và giá phải > 0.
	assert.Contains(t, content, "last_price    NUMERIC(18,4)     NOT NULL CHECK (last_price > 0)")
	assert.Contains(t, content, "bid_price     NUMERIC(18,4)     NOT NULL CHECK (bid_price > 0)")
	assert.Contains(t, content, "ask_price     NUMERIC(18,4)     NOT NULL CHECK (ask_price > 0)")
	assert.Contains(t, content, "volume        NUMERIC(18,4)     NOT NULL DEFAULT 0 CHECK (volume >= 0)")

	// Một hợp đồng chỉ có một dòng giá hiện tại; xoá hợp đồng thì giá đi theo.
	assert.Contains(t, content, "CONSTRAINT pk_contract_quotes PRIMARY KEY (contract_code)")
	assert.Contains(t, content, "FOREIGN KEY (contract_code) REFERENCES contracts (contract_code)")
	assert.Contains(t, content, "ON DELETE CASCADE")

	// Cấm float/double — ràng buộc kỹ thuật của cả repo. Bỏ dòng comment (`--`)
	// trước khi kiểm: comment giải thích *tại sao* cấm float thì chứa chính từ
	// "float", và khẳng định thô sẽ bắt nhầm phần văn xuôi. (Đã dính lần đầu.)
	var sqlBody strings.Builder
	for _, line := range strings.Split(content, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		sqlBody.WriteString(line + "\n")
	}
	body := sqlBody.String()
	for _, banned := range []string{"float", "double", "real", "REAL", "DOUBLE", "FLOAT"} {
		assert.NotContains(t, body, banned, "contract_quotes must not use %s", banned)
	}

	// `down` chỉ xoá đúng bảng này, không đụng commodities/contracts.
	downBytes, err := os.ReadFile(filepath.Join(migrationsDir, "07_market_data_quotes.down.sql"))
	require.NoError(t, err)
	down := string(downBytes)
	assert.Contains(t, down, "DROP TABLE IF EXISTS contract_quotes;")
	assert.NotContains(t, down, "ALTER TABLE commodities")
	assert.NotContains(t, down, "ALTER TABLE contracts")
}
