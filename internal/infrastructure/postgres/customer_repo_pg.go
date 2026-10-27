package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

var _ port.CustomerRepository = (*PgCustomerRepository)(nil)

// ErrCustomerNotFound được trả về khi không có hàng khớp.
//
// Service layer không so sánh sentinel này (customer_service.go:206-208 đổi mọi
// lỗi GetByID thành ErrCustomerNotFound của riêng nó), nên adapter tự chọn
// sentinel mà không cần import package inmemory.
var ErrCustomerNotFound = errors.New("không tìm thấy khách hàng")

// customerQuerier là phần pgx mà adapter dùng. *pgxpool.Pool thỏa mãn.
type customerQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// PgCustomerRepository thực thi port.CustomerRepository trên PostgreSQL.
//
// Ngữ nghĩa cố ý bám theo oracle RAM
// (internal/adapter/repository/inmemory/inmemory_customer_repo.go) để test
// tương đương PG-vs-RAM có ý nghĩa. Ba chỗ RAM hỏng hơn DB thật, và ở đây
// chọn hành vi DB:
//
//  1. RAM Create() ghi đè im lặng khi trùng khoá. Ở đây trùng customer_id,
//     email hoặc id_number sẽ sinh lỗi unique (23505). Service đã chặn trùng
//     bằng GetByIdNumber trước khi gọi Create nên đường này không xảy ra.
//  2. RAM AddDocument() cho phép trùng (doc_type, doc_number). Ở đây index
//     uq_customer_documents_type_num chặn.
//  3. RAM Add*/Register* không kiểm tra khách hàng có tồn tại. Ở đây khóa ngoại
//     REFERENCES customers(customer_id) chặn.
type PgCustomerRepository struct {
	pool customerQuerier
}

// NewPgCustomerRepository khởi tạo adapter Postgres cho miền Customer.
func NewPgCustomerRepository(pool customerQuerier) *PgCustomerRepository {
	return &PgCustomerRepository{pool: pool}
}

// customerColumns là danh sách cột đọc ra entity.
//
// Không có call_pin: đó là bí mật và entity đã đánh dấu json:"-". Write path vẫn
// ghi nó (xem customerWriteColumns), nhưng read path không lấy về để không có
// đường nào đưa nó ra ngoài. Test verify cột này bằng SQL trực tiếp.
const customerColumns = `customer_id,
	COALESCE(customer_code, ''),
	user_id,
	full_name,
	customer_type,
	resident_status,
	id_type,
	id_number,
	id_issue_date,
	COALESCE(id_issue_place, ''),
	dob,
	gender,
	email,
	phone_number,
	COALESCE(phone_number2, ''),
	COALESCE(intl_name, ''),
	COALESCE(address, ''),
	COALESCE(province, ''),
	COALESCE(mailing_address, ''),
	COALESCE(nationality, ''),
	COALESCE(marital_status, ''),
	COALESCE(tax_code, ''),
	tax_withholding,
	careby_group_id,
	COALESCE(description, ''),
	COALESCE(custody_account, ''),
	status,
	is_online_trading,
	is_call_trading,
	COALESCE(maker_id, 0),
	COALESCE(checker_id, 0),
	approved_at,
	rejected_at,
	COALESCE(reject_reason, ''),
	created_at,
	updated_at,
	version_id`

// customerWriteColumns gồm cả call_pin — chỉ dùng khi ghi.
const customerWriteColumns = `customer_id, customer_code, user_id, full_name, customer_type,
	resident_status, id_type, id_number, id_issue_date, id_issue_place, dob,
	gender, email, phone_number, phone_number2, intl_name, address, province,
	mailing_address, nationality, marital_status, tax_code, tax_withholding,
	careby_group_id, description, custody_account, call_pin, status,
	is_online_trading, is_call_trading, maker_id, checker_id, approved_at,
	rejected_at, reject_reason`

// dateArg biến zero-time thành SQL NULL.
//
// Các cột DATE (dob, id_issue_date, issue_date, expiry_date) đều nullable. Ghi
// zero-time vào DATE tạo ra ngày năm 1 vô nghĩa, nên phải chuyển thành NULL.
func dateArg(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return t
}

// derefTime chuyển *time.Time thành time.Time, nil thành zero-time.
func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

// dateFromNull đọc DATE nullable về time.Time không con trỏ (KYCDocument).
//
// issue_date và expiry_date của KYCDocument là time.Time không pointer dù cột
// nullable. NULL đọc ra zero-time; đây là quyết định đã chốt và
// customer_repo_pg_test.go khoá lại bằng assert cụ thể.
func dateFromNull(t *time.Time) time.Time {
	return derefTime(t)
}

func nullIfZeroInt64(v int64) any {
	if v == 0 {
		return nil
	}
	return v
}

// nullTimePtr biến *time.Time thành SQL NULL khi nil — dùng cho cột DATE
// nullable của authorized_persons (09-54). Khác nullTime (system_admin_repo)
// vốn nhận time.Time không pointer.
func nullTimePtr(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t
}

// maxInt64 trả v nếu > 0, ngược lại fallback (default version_id = 1).
func maxInt64(v, fallback int64) int64 {
	if v > 0 {
		return v
	}
	return fallback
}

// escapeLike trung hoà ký tự đặc biệt của LIKE để nếm tìm theo nghĩa đen.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func scanCustomer(row pgx.Row) (*entity.Customer, error) {
	c := &entity.Customer{}
	err := row.Scan(
		&c.CustomerID,
		&c.CustomerCode,
		&c.UserID,
		&c.FullName,
		&c.CustomerType,
		&c.ResidentStatus,
		&c.IDType,
		&c.IDNumber,
		&c.IDIssueDate,
		&c.IDIssuePlace,
		&c.DOB,
		&c.Gender,
		&c.Email,
		&c.PhoneNumber,
		&c.PhoneNumber2,
		&c.IntlName,
		&c.Address,
		&c.Province,
		&c.MailingAddress,
		&c.Nationality,
		&c.MaritalStatus,
		&c.TaxCode,
		&c.TaxWithholding,
		&c.CarebyGroupID,
		&c.Description,
		&c.CustodyAccount,
		&c.Status,
		&c.IsOnlineTrading,
		&c.IsCallTrading,
		&c.MakerID,
		&c.CheckerID,
		&c.ApprovedAt,
		&c.RejectedAt,
		&c.RejectReason,
		&c.CreatedAt,
		&c.UpdatedAt,
		&c.VersionID,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Create chèn một hồ sơ khách hàng mới.
//
// Write-back created_at/updated_at/version_id vào chính entity được truyền vào:
// RAM giữ bản copy nên struct của caller vẫn zero, còn ở đây caller nhận
// timestamp và version do server sinh. Test so sánh qua Get* sau Create nên
// khác biệt con trỏ này không phải hợp đồng.
func (r *PgCustomerRepository) Create(ctx context.Context, customer *entity.Customer) error {
	if strings.TrimSpace(customer.CustomerID) == "" {
		return errors.New("customer_id is required")
	}

	const query = `INSERT INTO customers (` + customerWriteColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35)
		RETURNING created_at, updated_at, version_id`

	return r.pool.QueryRow(ctx, query,
		customer.CustomerID,
		nullIfEmpty(customer.CustomerCode),
		customer.UserID,
		customer.FullName,
		string(customer.CustomerType),
		customer.ResidentStatus,
		customer.IDType,
		customer.IDNumber,
		dateArg(derefTime(customer.IDIssueDate)),
		nullIfEmpty(customer.IDIssuePlace),
		dateArg(derefTime(customer.DOB)),
		customer.Gender,
		customer.Email,
		customer.PhoneNumber,
		nullIfEmpty(customer.PhoneNumber2),
		nullIfEmpty(customer.IntlName),
		nullIfEmpty(customer.Address),
		nullIfEmpty(customer.Province),
		nullIfEmpty(customer.MailingAddress),
		nullIfEmpty(customer.Nationality),
		nullIfEmpty(customer.MaritalStatus),
		nullIfEmpty(customer.TaxCode),
		customer.TaxWithholding,
		customer.CarebyGroupID,
		nullIfEmpty(customer.Description),
		nullIfEmpty(customer.CustodyAccount),
		nullIfEmpty(customer.CallPIN),
		customer.Status,
		customer.IsOnlineTrading,
		customer.IsCallTrading,
		nullIfZeroInt64(customer.MakerID),
		nullIfZeroInt64(customer.CheckerID),
		customer.ApprovedAt,
		customer.RejectedAt,
		nullIfEmpty(customer.RejectReason),
	).Scan(&customer.CreatedAt, &customer.UpdatedAt, &customer.VersionID)
}

func (r *PgCustomerRepository) GetByID(ctx context.Context, id string) (*entity.Customer, error) {
	return r.getOne(ctx, `customer_id = $1`, id)
}

// GetByByCode so khớp không phân biệt hoa/thường, giống RAM và dùng được index
// uq_customers_customer_code trên UPPER(customer_code).
func (r *PgCustomerRepository) GetByCode(ctx context.Context, code string) (*entity.Customer, error) {
	return r.getOne(ctx, `upper(customer_code) = upper($1)`, strings.TrimSpace(code))
}

// GetByIdNumber so khớp không phân biệt hoa/thường, dùng được index
// uq_customers_id_number trên UPPER(id_number).
func (r *PgCustomerRepository) GetByIdNumber(ctx context.Context, idNumber string) (*entity.Customer, error) {
	return r.getOne(ctx, `upper(id_number) = upper($1)`, strings.TrimSpace(idNumber))
}

// GetByCustodyAccount so khớp không phân biệt hoa/thường, dùng được index
// uq_customers_custody_account trên UPPER(custody_account).
func (r *PgCustomerRepository) GetByCustodyAccount(ctx context.Context, custody string) (*entity.Customer, error) {
	return r.getOne(ctx, `upper(custody_account) = upper($1)`, strings.TrimSpace(custody))
}

// NextCustomerCode trả về mã KH kế tiếp dạng KH%06d chưa tồn tại trong DB.
func (r *PgCustomerRepository) NextCustomerCode(ctx context.Context) (string, error) {
	var max int
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(SUBSTRING(customer_code FROM 3)::bigint), 0) FROM customers WHERE customer_code ~ '^KH[0-9]{6}$'`).Scan(&max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("KH%06d", max+1), nil
}

// NextCustodyAccount trả về số lưu ký kế tiếp dạng TK%06d chưa tồn tại trong DB.
func (r *PgCustomerRepository) NextCustodyAccount(ctx context.Context) (string, error) {
	var max int
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(MAX(SUBSTRING(custody_account FROM 3)::bigint), 0) FROM customers WHERE custody_account ~ '^TK[0-9]{6}$'`).Scan(&max)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("TK%06d", max+1), nil
}

func (r *PgCustomerRepository) getOne(ctx context.Context, where, arg string) (*entity.Customer, error) {
	c, err := scanCustomer(r.pool.QueryRow(ctx, `SELECT `+customerColumns+` FROM customers WHERE `+where, arg))
	if isNotFound(err) {
		return nil, ErrCustomerNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// List lọc và phân trang, trả về tổng số hàng khớp bộ lọc (trước khi phân trang).
//
// Thứ tự là created_at DESC, customer_id — xác định trên PG, trong khi RAM trả
// theo thứ tự duyệt map nên ngẫu nhiên. Test sắp xếp hai bên trước khi so.
func (r *PgCustomerRepository) List(ctx context.Context, filter port.CustomerFilter) ([]*entity.Customer, int, error) {
	var conditions []string
	var args []any

	if filter.Status != nil {
		args = append(args, string(*filter.Status))
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.CustomerType != nil {
		args = append(args, string(*filter.CustomerType))
		conditions = append(conditions, fmt.Sprintf("customer_type = $%d", len(args)))
	}
	if q := strings.ToLower(strings.TrimSpace(filter.SearchQuery)); q != "" {
		args = append(args, "%"+escapeLike(q)+"%")
		i := len(args)
		conditions = append(conditions, fmt.Sprintf(
			`(customer_code ILIKE $%d ESCAPE '\' OR full_name ILIKE $%d ESCAPE '\'
			  OR id_number ILIKE $%d ESCAPE '\' OR email ILIKE $%d ESCAPE '\')`,
			i, i, i, i))
	}

	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM customers`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// RAM trả slice rỗng (không nil) khi không có hàng nào khớp.
	results := []*entity.Customer{}
	if total == 0 {
		return results, 0, nil
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = total
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)

	query := `SELECT ` + customerColumns + ` FROM customers` + where +
		fmt.Sprintf(` ORDER BY created_at DESC, customer_id LIMIT $%d OFFSET $%d`, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, 0, err
		}
		results = append(results, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return results, total, nil
}

// Update ghi đè toàn bộ field sửa được và tăng version_id.
//
// version_id = version_id + 1 chứ không dùng giá trị caller truyền vào, đúng
// như RAM (RAM đọc version hiện có rồi cộng 1). created_at không nằm trong SET:
// đây là trường audit bất biến — RAM có thể vô tình ghi đè theo giá trị caller,
// còn DB giữ timestamp gốc. Luồng thực tế là đọc-rồi-sửa nên hai bên khớp.
func (r *PgCustomerRepository) Update(ctx context.Context, customer *entity.Customer) error {
	const query = `UPDATE customers SET
		customer_code = $2,
		user_id = $3,
		full_name = $4,
		customer_type = $5,
		resident_status = $6,
		id_type = $7,
		id_number = $8,
		id_issue_date = $9,
		id_issue_place = $10,
		dob = $11,
		gender = $12,
		email = $13,
		phone_number = $14,
		phone_number2 = $15,
		intl_name = $16,
		address = $17,
		province = $18,
		mailing_address = $19,
		nationality = $20,
		marital_status = $21,
		tax_code = $22,
		tax_withholding = $23,
		careby_group_id = $24,
		description = $25,
		custody_account = $26,
		-- call_pin là bí mật, read path không trả về (customerColumns): caller
		-- luôn mang CallPIN rỗng. Giữ pin cũ khi caller không truyền — không có
		-- đường nào "xóa pin" qua Update (chưa ai cần).
		call_pin = COALESCE($27, call_pin),
		status = $28,
		is_online_trading = $29,
		is_call_trading = $30,
		maker_id = $31,
		checker_id = $32,
		approved_at = $33,
		rejected_at = $34,
		reject_reason = $35,
		updated_at = clock_timestamp(),
		version_id = version_id + 1
	WHERE customer_id = $1`

	tag, err := r.pool.Exec(ctx, query,
		customer.CustomerID,
		nullIfEmpty(customer.CustomerCode),
		customer.UserID,
		customer.FullName,
		string(customer.CustomerType),
		customer.ResidentStatus,
		customer.IDType,
		customer.IDNumber,
		dateArg(derefTime(customer.IDIssueDate)),
		nullIfEmpty(customer.IDIssuePlace),
		dateArg(derefTime(customer.DOB)),
		customer.Gender,
		customer.Email,
		customer.PhoneNumber,
		nullIfEmpty(customer.PhoneNumber2),
		nullIfEmpty(customer.IntlName),
		nullIfEmpty(customer.Address),
		nullIfEmpty(customer.Province),
		nullIfEmpty(customer.MailingAddress),
		nullIfEmpty(customer.Nationality),
		nullIfEmpty(customer.MaritalStatus),
		nullIfEmpty(customer.TaxCode),
		customer.TaxWithholding,
		customer.CarebyGroupID,
		nullIfEmpty(customer.Description),
		nullIfEmpty(customer.CustodyAccount),
		nullIfEmpty(customer.CallPIN),
		customer.Status,
		customer.IsOnlineTrading,
		customer.IsCallTrading,
		nullIfZeroInt64(customer.MakerID),
		nullIfZeroInt64(customer.CheckerID),
		customer.ApprovedAt,
		customer.RejectedAt,
		nullIfEmpty(customer.RejectReason),
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// UpdateStatus đổi trạng thái và ghi vết maker-checker.
//
// Ba nhánh dịch thẳng từ RAM oracle, dùng CASE để chỉ một round-trip:
// ACTIVE -> approved_at; REJECTED -> rejected_at + reject_reason;
// CLOSED có reason -> reject_reason. Nhánh không khớp giữ nguyên cột cũ, y hệt
// RAM (RAM chỉ gán ở nhánh tương ứng, không xoá).
func (r *PgCustomerRepository) UpdateStatus(ctx context.Context, id string, status entity.CustomerStatus, checkerID int64, reason string) error {
	// $2 và $4 được ép kiểu tường minh ở mọi chỗ dùng: cùng một tham số vừa là
	// đích gán vừa là vế so sánh sẽ khiến Postgres báo "inconsistent types
	// deduced for parameter".
	const query = `UPDATE customers SET
		status = $2::varchar,
		checker_id = $3,
		updated_at = clock_timestamp(),
		version_id = version_id + 1,
		approved_at = CASE WHEN $2::varchar = 'ACTIVE' THEN clock_timestamp() ELSE approved_at END,
		rejected_at = CASE WHEN $2::varchar = 'REJECTED' THEN clock_timestamp() ELSE rejected_at END,
		reject_reason = CASE
			WHEN $2::varchar = 'REJECTED' THEN $4::text
			WHEN $2::varchar = 'CLOSED' AND $4::text <> '' THEN $4::text
			ELSE reject_reason
		END
	WHERE customer_id = $1`

	tag, err := r.pool.Exec(ctx, query, id, string(status), checkerID, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// GetPendingKYCOlderThanDays lấy hồ sơ KYC tồn đọng quá số ngày cho auto-close.
//
// Chấp nhận cả PENDING và PENDING_KYC vì cột status có DEFAULT 'PENDING' trong
// khi entity/comment nói PENDING_KYC — RAM oracle cũng chấp nhận cả hai.
func (r *PgCustomerRepository) GetPendingKYCOlderThanDays(ctx context.Context, days int) ([]*entity.Customer, error) {
	const query = `SELECT ` + customerColumns + ` FROM customers
		WHERE status IN ('PENDING_KYC', 'PENDING')
		  AND created_at < clock_timestamp() - make_interval(days => $1)
		ORDER BY customer_id`

	rows, err := r.pool.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.Customer
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- Giấy tờ chứng thực ---------------------------------------------------

const documentColumns = `id, customer_id, doc_type, doc_number, issue_date,
	COALESCE(issue_place, ''), expiry_date, COALESCE(file_path, ''), verified, created_at`

func scanDocument(row pgx.Row) (*entity.KYCDocument, error) {
	d := &entity.KYCDocument{}
	var issueDate, expiryDate *time.Time
	err := row.Scan(
		&d.ID,
		&d.CustomerID,
		&d.DocType,
		&d.DocNumber,
		&issueDate,
		&d.IssuePlace,
		&expiryDate,
		&d.FilePath,
		&d.Verified,
		&d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	d.IssueDate = dateFromNull(issueDate)
	d.ExpiryDate = dateFromNull(expiryDate)
	return d, nil
}

func (r *PgCustomerRepository) AddDocument(ctx context.Context, doc *entity.KYCDocument) error {
	const query = `INSERT INTO customer_documents
		(customer_id, doc_type, doc_number, issue_date, issue_place, expiry_date, file_path, verified)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		doc.CustomerID,
		string(doc.DocType),
		doc.DocNumber,
		dateArg(doc.IssueDate),
		nullIfEmpty(doc.IssuePlace),
		dateArg(doc.ExpiryDate),
		nullIfEmpty(doc.FilePath),
		doc.Verified,
	).Scan(&doc.ID, &doc.CreatedAt)
}

func (r *PgCustomerRepository) GetDocumentsByCustomerID(ctx context.Context, customerID string) ([]*entity.KYCDocument, error) {
	const query = `SELECT ` + documentColumns + ` FROM customer_documents WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// RAM trả nil (không phải slice rỗng) khi không có bản ghi.
	var results []*entity.KYCDocument
	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- Tài khoản ngân hàng --------------------------------------------------

const bankAccountColumns = `id, customer_id, account_number, account_holder,
	bank_code, bank_name, is_default, created_at`

func scanBankAccount(row pgx.Row) (*entity.CustomerBankAccount, error) {
	b := &entity.CustomerBankAccount{}
	err := row.Scan(
		&b.ID,
		&b.CustomerID,
		&b.AccountNumber,
		&b.AccountHolder,
		&b.BankCode,
		&b.BankName,
		&b.IsDefault,
		&b.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (r *PgCustomerRepository) AddBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error {
	const query = `INSERT INTO customer_bank_accounts
		(customer_id, account_number, account_holder, bank_code, bank_name, is_default)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		bank.CustomerID,
		bank.AccountNumber,
		bank.AccountHolder,
		bank.BankCode,
		bank.BankName,
		bank.IsDefault,
	).Scan(&bank.ID, &bank.CreatedAt)
}

func (r *PgCustomerRepository) GetBankAccountsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerBankAccount, error) {
	const query = `SELECT ` + bankAccountColumns + ` FROM customer_bank_accounts WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.CustomerBankAccount
	for rows.Next() {
		b, err := scanBankAccount(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, b)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- Người được uỷ quyền --------------------------------------------------

// 09-54: +6 cột nullable + version_id (09_38). COALESCE strings về ” cho
// scan NULL-safe; dates giữ pointer (JSON null an toàn — bài học lặp 4 lần).
const authorizedPersonColumns = `id, customer_id, id_number,
	COALESCE(customer_code_ref, ''), full_name, COALESCE(relationship, ''),
	COALESCE(phone_number, ''), COALESCE(address, ''),
	COALESCE(id_issue_place, ''), id_issue_date, effective_date, expiry_date,
	version_id, created_at`

func scanAuthorizedPerson(row pgx.Row) (*entity.AuthorizedPerson, error) {
	a := &entity.AuthorizedPerson{}
	var idIssueDate, effectiveDate, expiryDate *time.Time
	err := row.Scan(
		&a.ID,
		&a.CustomerID,
		&a.IDNumber,
		&a.CustomerCodeRef,
		&a.FullName,
		&a.Relationship,
		&a.PhoneNumber,
		&a.Address,
		&a.IDIssuePlace,
		&idIssueDate,
		&effectiveDate,
		&expiryDate,
		&a.VersionID,
		&a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.IDIssueDate = idIssueDate
	a.EffectiveDate = effectiveDate
	a.ExpiryDate = expiryDate
	return a, nil
}

func (r *PgCustomerRepository) AddAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error {
	const query = `INSERT INTO customer_authorized_persons
		(customer_id, id_number, customer_code_ref, full_name, relationship,
		 phone_number, address, id_issue_place, id_issue_date,
		 effective_date, expiry_date, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING id, created_at, version_id`
	return r.pool.QueryRow(ctx, query,
		auth.CustomerID,
		auth.IDNumber,
		nullIfEmpty(auth.CustomerCodeRef),
		auth.FullName,
		nullIfEmpty(auth.Relationship),
		nullIfEmpty(auth.PhoneNumber),
		nullIfEmpty(auth.Address),
		nullIfEmpty(auth.IDIssuePlace),
		nullTimePtr(auth.IDIssueDate),
		nullTimePtr(auth.EffectiveDate),
		nullTimePtr(auth.ExpiryDate),
		maxInt64(auth.VersionID, 1),
	).Scan(&auth.ID, &auth.CreatedAt, &auth.VersionID)
}

func (r *PgCustomerRepository) GetAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) ([]*entity.AuthorizedPerson, error) {
	const query = `SELECT ` + authorizedPersonColumns + ` FROM customer_authorized_persons WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.AuthorizedPerson
	for rows.Next() {
		a, err := scanAuthorizedPerson(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PgCustomerRepository) UpdateAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error {
	const query = `UPDATE customer_authorized_persons SET
		id_number=$3, customer_code_ref=$4, full_name=$5, relationship=$6,
		phone_number=$7, address=$8, id_issue_place=$9, id_issue_date=$10,
		effective_date=$11, expiry_date=$12, version_id=version_id+1
		WHERE id=$1 AND customer_id=$2
		RETURNING version_id`
	err := r.pool.QueryRow(ctx, query,
		auth.ID, auth.CustomerID, auth.IDNumber,
		nullIfEmpty(auth.CustomerCodeRef), auth.FullName, nullIfEmpty(auth.Relationship),
		nullIfEmpty(auth.PhoneNumber), nullIfEmpty(auth.Address), nullIfEmpty(auth.IDIssuePlace),
		nullTimePtr(auth.IDIssueDate), nullTimePtr(auth.EffectiveDate), nullTimePtr(auth.ExpiryDate),
	).Scan(&auth.VersionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCustomerNotFound
		}
		return err
	}
	return nil
}

func (r *PgCustomerRepository) DeleteAuthorizedPerson(ctx context.Context, customerID string, authID int64) error {
	const query = `DELETE FROM customer_authorized_persons WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, authID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// --- Dịch vụ trực tuyến ----------------------------------------------------

const onlineServiceColumns = `id, customer_id, service_type, auth_method, status, registered_at`

func scanOnlineService(row pgx.Row) (*entity.OnlineService, error) {
	s := &entity.OnlineService{}
	err := row.Scan(
		&s.ID,
		&s.CustomerID,
		&s.ServiceType,
		&s.AuthMethod,
		&s.Status,
		&s.RegisteredAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *PgCustomerRepository) RegisterOnlineService(ctx context.Context, svc *entity.OnlineService) error {
	const query = `INSERT INTO customer_online_services
		(customer_id, service_type, auth_method, status)
		VALUES ($1,$2,$3,$4)
		RETURNING id, registered_at`
	return r.pool.QueryRow(ctx, query,
		svc.CustomerID,
		svc.ServiceType,
		svc.AuthMethod,
		svc.Status,
	).Scan(&svc.ID, &svc.RegisteredAt)
}

func (r *PgCustomerRepository) GetOnlineServicesByCustomerID(ctx context.Context, customerID string) ([]*entity.OnlineService, error) {
	const query = `SELECT ` + onlineServiceColumns + ` FROM customer_online_services WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.OnlineService
	for rows.Next() {
		s, err := scanOnlineService(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- Đăng ký rổ hàng hóa --------------------------------------------------

const commodityColumns = `id, customer_id, commodity_group, commodity_code, registered_at`

func scanCommodity(row pgx.Row) (*entity.CommodityRegistration, error) {
	c := &entity.CommodityRegistration{}
	err := row.Scan(
		&c.ID,
		&c.CustomerID,
		&c.CommodityGroup,
		&c.CommodityCode,
		&c.RegisteredAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *PgCustomerRepository) RegisterCommodity(ctx context.Context, reg *entity.CommodityRegistration) error {
	const query = `INSERT INTO customer_commodity_registrations
		(customer_id, commodity_group, commodity_code)
		VALUES ($1,$2,$3)
		RETURNING id, registered_at`
	return r.pool.QueryRow(ctx, query,
		reg.CustomerID,
		reg.CommodityGroup,
		reg.CommodityCode,
	).Scan(&reg.ID, &reg.RegisteredAt)
}

func (r *PgCustomerRepository) GetCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) ([]*entity.CommodityRegistration, error) {
	const query = `SELECT ` + commodityColumns + ` FROM customer_commodity_registrations WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.CommodityRegistration
	for rows.Next() {
		c, err := scanCommodity(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- 09-54: PUT/DELETE mở rộng sub-resource cũ (D1: direct write) ------------

func (r *PgCustomerRepository) UpdateBankAccount(ctx context.Context, bank *entity.CustomerBankAccount) error {
	const query = `UPDATE customer_bank_accounts SET
		account_number=$3, account_holder=$4, bank_code=$5, bank_name=$6, is_default=$7
		WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query,
		bank.ID, bank.CustomerID, bank.AccountNumber, bank.AccountHolder,
		bank.BankCode, bank.BankName, bank.IsDefault)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *PgCustomerRepository) DeleteBankAccount(ctx context.Context, customerID string, bankID int64) error {
	const query = `DELETE FROM customer_bank_accounts WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, bankID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *PgCustomerRepository) UpdateOnlineService(ctx context.Context, svc *entity.OnlineService) error {
	const query = `UPDATE customer_online_services SET
		service_type=$3, auth_method=$4, status=$5
		WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query,
		svc.ID, svc.CustomerID, svc.ServiceType, svc.AuthMethod, svc.Status)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *PgCustomerRepository) DeleteOnlineService(ctx context.Context, customerID string, svcID int64) error {
	const query = `DELETE FROM customer_online_services WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, svcID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *PgCustomerRepository) UpdateCommodityRegistration(ctx context.Context, reg *entity.CommodityRegistration) error {
	const query = `UPDATE customer_commodity_registrations SET
		commodity_group=$3, commodity_code=$4
		WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query,
		reg.ID, reg.CustomerID, reg.CommodityGroup, reg.CommodityCode)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

func (r *PgCustomerRepository) DeleteCommodityRegistration(ctx context.Context, customerID string, regID int64) error {
	const query = `DELETE FROM customer_commodity_registrations WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, regID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// --- 09-54: Chữ ký (customer_signatures) ------------------------------------

const signatureColumns = `id, customer_id, image_url, status, version_id, created_at, updated_at`

func scanSignature(row pgx.Row) (*entity.CustomerSignature, error) {
	s := &entity.CustomerSignature{}
	err := row.Scan(&s.ID, &s.CustomerID, &s.ImageURL, &s.Status, &s.VersionID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *PgCustomerRepository) AddSignature(ctx context.Context, sig *entity.CustomerSignature) error {
	const query = `INSERT INTO customer_signatures (customer_id, image_url, status, version_id)
		VALUES ($1,$2,COALESCE(NULLIF($3,''),'ACTIVE'),COALESCE(NULLIF($4,0),1))
		RETURNING id, status, version_id, created_at, updated_at`
	return r.pool.QueryRow(ctx, query,
		sig.CustomerID, sig.ImageURL, sig.Status, sig.VersionID,
	).Scan(&sig.ID, &sig.Status, &sig.VersionID, &sig.CreatedAt, &sig.UpdatedAt)
}

func (r *PgCustomerRepository) GetSignaturesByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSignature, error) {
	// Soft-delete D3: ẩn status='DELETED' khỏi list.
	const query = `SELECT ` + signatureColumns + ` FROM customer_signatures WHERE customer_id=$1 AND status <> 'DELETED' ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []*entity.CustomerSignature
	for rows.Next() {
		s, err := scanSignature(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PgCustomerRepository) UpdateSignature(ctx context.Context, sig *entity.CustomerSignature) error {
	// Version-guard theo D2: chỉ bump khi version_id khớp (khách gửi version
	// hiện tại). NULLIF để chấp nhận version_id=0 (bỏ guard).
	const query = `UPDATE customer_signatures SET image_url=$3, updated_at=now(),
		version_id=version_id+1
		WHERE id=$1 AND customer_id=$2
		  AND ($4::bigint IS NULL OR version_id=$4)
		RETURNING version_id`
	err := r.pool.QueryRow(ctx, query,
		sig.ID, sig.CustomerID, sig.ImageURL, nullIfZeroInt64(sig.VersionID),
	).Scan(&sig.VersionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Phân biệt 404 (dòng chưa có) vs 409 (version lệch) cho handler map đúng.
			var exists bool
			if e := r.pool.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM customer_signatures WHERE id=$1 AND customer_id=$2)`,
				sig.ID, sig.CustomerID,
			).Scan(&exists); e == nil && exists {
				return errors.New("version conflict")
			}
			return ErrCustomerNotFound
		}
		return err
	}
	return nil
}

func (r *PgCustomerRepository) DeleteSignature(ctx context.Context, customerID string, sigID int64) error {
	// Soft-delete theo D3: status='DELETED'.
	const query = `UPDATE customer_signatures SET status='DELETED', updated_at=now(),
		version_id=version_id+1
		WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, sigID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// --- 09-54: SMS/Email (customer_sms_email_regs) ------------------------------

const smsEmailRegColumns = `id, customer_id, template_code, template_name, channel,
	period, has_fee, status, version_id, created_at, updated_at`

func scanSMSEmailReg(row pgx.Row) (*entity.CustomerSMSEmailReg, error) {
	s := &entity.CustomerSMSEmailReg{}
	err := row.Scan(&s.ID, &s.CustomerID, &s.TemplateCode, &s.TemplateName, &s.Channel,
		&s.Period, &s.HasFee, &s.Status, &s.VersionID, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *PgCustomerRepository) AddSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error {
	const query = `INSERT INTO customer_sms_email_regs
		(customer_id, template_code, template_name, channel, period, has_fee, status, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,COALESCE(NULLIF($7,''),'ACTIVE'),COALESCE(NULLIF($8,0),1))
		RETURNING id, status, version_id, created_at, updated_at`
	return r.pool.QueryRow(ctx, query,
		reg.CustomerID, reg.TemplateCode, reg.TemplateName, reg.Channel,
		reg.Period, reg.HasFee, reg.Status, reg.VersionID,
	).Scan(&reg.ID, &reg.Status, &reg.VersionID, &reg.CreatedAt, &reg.UpdatedAt)
}

func (r *PgCustomerRepository) GetSMSEmailRegsByCustomerID(ctx context.Context, customerID string) ([]*entity.CustomerSMSEmailReg, error) {
	// Soft-delete D3: ẩn status='DELETED' khỏi list.
	const query = `SELECT ` + smsEmailRegColumns + ` FROM customer_sms_email_regs WHERE customer_id=$1 AND status <> 'DELETED' ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []*entity.CustomerSMSEmailReg
	for rows.Next() {
		s, err := scanSMSEmailReg(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PgCustomerRepository) UpdateSMSEmailReg(ctx context.Context, reg *entity.CustomerSMSEmailReg) error {
	const query = `UPDATE customer_sms_email_regs SET
		template_code=$3, template_name=$4, channel=$5, period=$6, has_fee=$7,
		updated_at=now(), version_id=version_id+1
		WHERE id=$1 AND customer_id=$2
		  AND ($8::bigint IS NULL OR version_id=$8)
		RETURNING version_id`
	err := r.pool.QueryRow(ctx, query,
		reg.ID, reg.CustomerID, reg.TemplateCode, reg.TemplateName, reg.Channel,
		reg.Period, reg.HasFee, nullIfZeroInt64(reg.VersionID),
	).Scan(&reg.VersionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Phân biệt 404 vs 409 (version lệch) như UpdateSignature.
			var exists bool
			if e := r.pool.QueryRow(ctx,
				`SELECT EXISTS(SELECT 1 FROM customer_sms_email_regs WHERE id=$1 AND customer_id=$2)`,
				reg.ID, reg.CustomerID,
			).Scan(&exists); e == nil && exists {
				return errors.New("version conflict")
			}
			return ErrCustomerNotFound
		}
		return err
	}
	return nil
}

func (r *PgCustomerRepository) DeleteSMSEmailReg(ctx context.Context, customerID string, regID int64) error {
	const query = `UPDATE customer_sms_email_regs SET status='DELETED', updated_at=now(),
		version_id=version_id+1
		WHERE id=$1 AND customer_id=$2`
	tag, err := r.pool.Exec(ctx, query, regID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrCustomerNotFound
	}
	return nil
}

// GetTradingTermsByCustomerID lấy danh sách điều khoản giao dịch (mới - 17_01).
func (r *PgCustomerRepository) GetTradingTermsByCustomerID(ctx context.Context, customerID string) ([]*entity.TradingTerm, error) {
	const query = `SELECT id, customer_id, agreed_terms, agreed_privacy, agreed_mxv_sharing, effective_date, expiry_date, version_id, created_at, updated_at FROM customer_trading_terms WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.TradingTerm
	for rows.Next() {
		t, err := scanTradingTerm(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// GetSmsEmailsByCustomerID lấy danh sách đăng ký SMS/Email (mới - 17_03).
func (r *PgCustomerRepository) GetSmsEmailsByCustomerID(ctx context.Context, customerID string) ([]*entity.SmsEmail, error) {
	const query = `SELECT id, customer_id, channel, template_code, recipient, content, is_active, version_id, created_at, updated_at FROM customer_sms_email WHERE customer_id = $1 ORDER BY id`
	rows, err := r.pool.Query(ctx, query, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*entity.SmsEmail
	for rows.Next() {
		s, err := scanSmsEmail(rows) // reuse existing scanner from sms_email_repo_pg.go
		if err != nil {
			return nil, err
		}
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

// --- 09-61: ghi chi tiết tab — Create + delete-all (PUT full-replace) ---------

func (r *PgCustomerRepository) AddTradingTerm(ctx context.Context, term *entity.TradingTerm) error {
	if strings.TrimSpace(term.ID) == "" {
		term.ID = fmt.Sprintf("TT-%d", time.Now().UnixNano())
	}
	const query = `INSERT INTO customer_trading_terms
		(id, customer_id, agreed_terms, agreed_privacy, agreed_mxv_sharing,
		 effective_date, expiry_date, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE(NULLIF($8,0),1))
		RETURNING created_at, updated_at, version_id`
	return r.pool.QueryRow(ctx, query,
		term.ID, term.CustomerID,
		term.AgreedTerms, term.AgreedPrivacy, term.AgreedMxvSharing,
		dateArg(derefTime(term.EffectiveDate)),
		dateArg(derefTime(term.ExpiryDate)),
		term.VersionID,
	).Scan(&term.CreatedAt, &term.UpdatedAt, &term.VersionID)
}

func (r *PgCustomerRepository) AddSmsEmail(ctx context.Context, sms *entity.SmsEmail) error {
	if strings.TrimSpace(sms.ID) == "" {
		sms.ID = fmt.Sprintf("SE-%d", time.Now().UnixNano())
	}
	const query = `INSERT INTO customer_sms_email
		(id, customer_id, channel, template_code, recipient, content, is_active, version_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE(NULLIF($8,0),1))
		RETURNING created_at, updated_at, version_id`
	return r.pool.QueryRow(ctx, query,
		sms.ID, sms.CustomerID, sms.Channel, sms.TemplateCode,
		nullIfEmpty(sms.Recipient), nullIfEmpty(sms.Content),
		sms.IsActive, sms.VersionID,
	).Scan(&sms.CreatedAt, &sms.UpdatedAt, &sms.VersionID)
}

func (r *PgCustomerRepository) DeleteDocumentsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_documents WHERE customer_id = $1`, customerID)
	return err
}

func (r *PgCustomerRepository) DeleteBankAccountsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_bank_accounts WHERE customer_id = $1`, customerID)
	return err
}

func (r *PgCustomerRepository) DeleteAuthorizedPersonsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_authorized_persons WHERE customer_id = $1`, customerID)
	return err
}

func (r *PgCustomerRepository) DeleteCommodityRegistrationsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_commodity_registrations WHERE customer_id = $1`, customerID)
	return err
}

func (r *PgCustomerRepository) DeleteTradingTermsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_trading_terms WHERE customer_id = $1`, customerID)
	return err
}

func (r *PgCustomerRepository) DeleteSmsEmailsByCustomerID(ctx context.Context, customerID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM customer_sms_email WHERE customer_id = $1`, customerID)
	return err
}
