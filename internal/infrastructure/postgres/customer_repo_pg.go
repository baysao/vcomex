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
	COALESCE(address, ''),
	COALESCE(mailing_address, ''),
	COALESCE(nationality, ''),
	COALESCE(marital_status, ''),
	COALESCE(tax_code, ''),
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
	gender, email, phone_number, address, mailing_address, nationality,
	marital_status, tax_code, call_pin, status, is_online_trading,
	is_call_trading, maker_id, checker_id, approved_at, rejected_at,
	reject_reason`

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
		&c.Address,
		&c.MailingAddress,
		&c.Nationality,
		&c.MaritalStatus,
		&c.TaxCode,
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
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28)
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
		nullIfEmpty(customer.Address),
		nullIfEmpty(customer.MailingAddress),
		nullIfEmpty(customer.Nationality),
		nullIfEmpty(customer.MaritalStatus),
		nullIfEmpty(customer.TaxCode),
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
		address = $15,
		mailing_address = $16,
		nationality = $17,
		marital_status = $18,
		tax_code = $19,
		-- call_pin là bí mật, read path không trả về (customerColumns): caller
		-- luôn mang CallPIN rỗng. Giữ pin cũ khi caller không truyền — không có
		-- đường nào "xóa pin" qua Update (chưa ai cần).
		call_pin = COALESCE($20, call_pin),
		status = $21,
		is_online_trading = $22,
		is_call_trading = $23,
		maker_id = $24,
		checker_id = $25,
		approved_at = $26,
		rejected_at = $27,
		reject_reason = $28,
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
		nullIfEmpty(customer.Address),
		nullIfEmpty(customer.MailingAddress),
		nullIfEmpty(customer.Nationality),
		nullIfEmpty(customer.MaritalStatus),
		nullIfEmpty(customer.TaxCode),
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

const authorizedPersonColumns = `id, customer_id, id_number,
	COALESCE(customer_code_ref, ''), full_name, COALESCE(relationship, ''), created_at`

func scanAuthorizedPerson(row pgx.Row) (*entity.AuthorizedPerson, error) {
	a := &entity.AuthorizedPerson{}
	err := row.Scan(
		&a.ID,
		&a.CustomerID,
		&a.IDNumber,
		&a.CustomerCodeRef,
		&a.FullName,
		&a.Relationship,
		&a.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *PgCustomerRepository) AddAuthorizedPerson(ctx context.Context, auth *entity.AuthorizedPerson) error {
	const query = `INSERT INTO customer_authorized_persons
		(customer_id, id_number, customer_code_ref, full_name, relationship)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, created_at`
	return r.pool.QueryRow(ctx, query,
		auth.CustomerID,
		auth.IDNumber,
		nullIfEmpty(auth.CustomerCodeRef),
		auth.FullName,
		nullIfEmpty(auth.Relationship),
	).Scan(&auth.ID, &auth.CreatedAt)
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
