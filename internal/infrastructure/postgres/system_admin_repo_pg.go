package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgSystemAdminRepository: 15 method cua `port.SystemAdminRepository` tren
// PostgreSQL (09-25 Task 2) tren 4 bang: `branches`, `trading_calendar`,
// `message_templates`, `system_sessions`.
//
// Ngữ nghĩa bám oracle RAM (`inmemory_system_admin_repo.go`) — đây là điểm mấu
// chốt để test parity bắt được hành vi:
//   - CreateBranch = **upsert theo `id`** (RAM gán đè vào map), không lỗi khi trùng.
//   - UpdateBranch = lỗi "branch not found" nếu không có; nếu có thì thay toàn bộ.
//   - SaveCalendarDate / SaveTemplate / SaveSession = **upsert theo khoá tự nhiên**
//     (`calendar_date`, `template_code`, `session_id`).
//   - Chuỗi ngày `YYYY-MM-DD` so sánh/soát theo thứ tự từ vực cũng đúng thứ tự
//     thời gian, nên điều kiện range của RAM ánh xạ 1-1 sang SQL.
//   - Rỗng (`""`) ở `startDate`/`endDate`/`status` nghĩa là **không lọc**.
//
// LƯU Ý SoD/khóa lạc quan: RAM không dùng `version_id` khi update (chỉ thay thế),
// nên adapter này cũng **không** thêm điều kiện `version_id` — thêm vào sẽ phá vỡ
// parity và là thay đổi ngữ nghĩa nghiệp vụ ngoài phạm vi plan.
//
// LƯU Ý Fact 8 (đã đính chính): `KillUserSessions` theo port chỉ trả `error`.
// Xem ghi chú AC-5 trong `09-25-PLAN.md`.
type PgSystemAdminRepository struct {
	pool *pgxpool.Pool
}

// NewPgSystemAdminRepository khởi tạo adapter Postgres cho SystemAdminRepository.
func NewPgSystemAdminRepository(pool *pgxpool.Pool) *PgSystemAdminRepository {
	return &PgSystemAdminRepository{pool: pool}
}

// Lỗi không-tìm-thấy: **cùng chữ** với RAM để tầng trên và test parity
// so sánh được, không tạo thêm biến trùng tên trong package `postgres`.
var (
	errBranchNotFound   = errors.New("branch not found")
	errCalendarNotFound = errors.New("calendar date not found")
	errTemplateNotFound = errors.New("template not found")
	errSessionNotFound  = errors.New("session not found")
)

const branchColumns = `id, branch_code, branch_name, address, phone, email,
	status, maker_id, checker_id, approved_at, rejected_at,
	created_at, updated_at, version_id`

func scanBranch(row pgx.Row) (*entity.Branch, error) {
	b := &entity.Branch{}
	err := row.Scan(
		&b.ID, &b.BranchCode, &b.BranchName, &b.Address, &b.Phone, &b.Email,
		&b.Status, &b.MakerID, &b.CheckerID, &b.ApprovedAt, &b.RejectedAt,
		&b.CreatedAt, &b.UpdatedAt, &b.VersionID,
	)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// CreateBranch upsert theo `id` — khớp RAM (gán đè map, không lỗi khi trùng).
func (r *PgSystemAdminRepository) CreateBranch(ctx context.Context, b *entity.Branch) error {
	const q = `
INSERT INTO branches (` + branchColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,COALESCE($12, now()),COALESCE($13, now()),COALESCE($14, 1))
ON CONFLICT (id) DO UPDATE SET
	branch_code = EXCLUDED.branch_code, branch_name = EXCLUDED.branch_name,
	address = EXCLUDED.address, phone = EXCLUDED.phone, email = EXCLUDED.email,
	status = EXCLUDED.status, maker_id = EXCLUDED.maker_id,
	checker_id = EXCLUDED.checker_id, approved_at = EXCLUDED.approved_at,
	rejected_at = EXCLUDED.rejected_at, updated_at = EXCLUDED.updated_at,
	version_id = EXCLUDED.version_id`
	_, err := r.pool.Exec(ctx, q,
		b.ID, b.BranchCode, b.BranchName, b.Address, b.Phone, b.Email,
		b.Status, b.MakerID, b.CheckerID, b.ApprovedAt, b.RejectedAt,
		nullTime(b.CreatedAt), nullTime(b.UpdatedAt), b.VersionID)
	return err
}

// UpdateBranch thay toàn bộ dòng; không có dòng thì trả "branch not found" như RAM.
func (r *PgSystemAdminRepository) UpdateBranch(ctx context.Context, b *entity.Branch) error {
	const q = `
UPDATE branches SET
	branch_code = $2, branch_name = $3, address = $4, phone = $5, email = $6,
	status = $7, maker_id = $8, checker_id = $9, approved_at = $10,
	rejected_at = $11, updated_at = $12, version_id = $13
WHERE id = $1`
	tag, err := r.pool.Exec(ctx, q,
		b.ID, b.BranchCode, b.BranchName, b.Address, b.Phone, b.Email,
		b.Status, b.MakerID, b.CheckerID, b.ApprovedAt, b.RejectedAt,
		nullTime(b.UpdatedAt), b.VersionID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errBranchNotFound
	}
	return nil
}

func (r *PgSystemAdminRepository) GetBranchByID(ctx context.Context, id string) (*entity.Branch, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+branchColumns+` FROM branches WHERE id = $1`, id)
	b, err := scanBranch(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errBranchNotFound
	}
	return b, err
}

func (r *PgSystemAdminRepository) GetBranchByCode(ctx context.Context, code string) (*entity.Branch, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+branchColumns+` FROM branches WHERE branch_code = $1`, code)
	b, err := scanBranch(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errBranchNotFound
	}
	return b, err
}

func (r *PgSystemAdminRepository) ListBranches(ctx context.Context) ([]*entity.Branch, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+branchColumns+` FROM branches ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.Branch, 0)
	for rows.Next() {
		b, err := scanBranch(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, b)
	}
	return list, rows.Err()
}

// nullTime trả *time.Time để truyền NULL cho cột nullable; zero time → NULL.
func nullTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

// ── Trading calendar (3 method) ───────────────────────────────────────────────

const calendarColumns = `id, calendar_date, is_holiday, holiday_name, market_hours,
	maker_id, checker_id, created_at, updated_at`

func scanCalendar(row pgx.Row) (*entity.TradingCalendar, error) {
	c := &entity.TradingCalendar{}
	var date time.Time
	var hoursRaw []byte
	err := row.Scan(
		&c.ID, &date, &c.IsHoliday, &c.HolidayName, &hoursRaw,
		&c.MakerID, &c.CheckerID, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.CalendarDate = date.Format("2006-01-02")
	c.MarketHours = decodeMarketHours(hoursRaw)
	return c, nil
}

// decodeMarketHours đọc JSONB. LƯU Ý schema mặc định `'{}'::jsonb` (object)
// trong khi entity là slice ⇒ `{}` hoặc `null` phải cho về slice rỗng chứ không
// phải lỗi. Ghi (marshal) luôn dùng **array** cho nhất quán với entity.
func decodeMarketHours(raw []byte) []entity.MarketHours {
	if len(raw) == 0 {
		return nil
	}
	var out []entity.MarketHours
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

// SaveCalendarDate upsert theo `calendar_date` (khoá tự nhiên, UNIQUE trong schema).
func (r *PgSystemAdminRepository) SaveCalendarDate(ctx context.Context, c *entity.TradingCalendar) error {
	date, err := time.Parse("2006-01-02", c.CalendarDate)
	if err != nil {
		return fmt.Errorf("calendar_date %q phai dang YYYY-MM-DD", c.CalendarDate)
	}
	hours, err := json.Marshal(c.MarketHours)
	if err != nil {
		return err
	}
	const q = `
INSERT INTO trading_calendar (` + calendarColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,COALESCE($8, now()),COALESCE($9, now()))
ON CONFLICT (calendar_date) DO UPDATE SET
	is_holiday = EXCLUDED.is_holiday, holiday_name = EXCLUDED.holiday_name,
	market_hours = EXCLUDED.market_hours, maker_id = EXCLUDED.maker_id,
	checker_id = EXCLUDED.checker_id, updated_at = EXCLUDED.updated_at`
	_, err = r.pool.Exec(ctx, q,
		c.ID, date, c.IsHoliday, c.HolidayName, hours,
		c.MakerID, c.CheckerID, nullTime(c.CreatedAt), nullTime(c.UpdatedAt))
	return err
}

func (r *PgSystemAdminRepository) GetCalendarDate(ctx context.Context, dateStr string) (*entity.TradingCalendar, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+calendarColumns+` FROM trading_calendar WHERE calendar_date = $1::date`, dateStr)
	c, err := scanCalendar(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errCalendarNotFound
	}
	return c, err
}

// ListCalendarDates lọc theo khoảng ngày; chuỗi rỗng = không lọc (khớp RAM).
func (r *PgSystemAdminRepository) ListCalendarDates(ctx context.Context, startDate, endDate string) ([]*entity.TradingCalendar, error) {
	const q = `
SELECT ` + calendarColumns + ` FROM trading_calendar
WHERE ($1 = '' OR calendar_date >= $1::date)
  AND ($2 = '' OR calendar_date <= $2::date)
ORDER BY calendar_date`
	rows, err := r.pool.Query(ctx, q, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.TradingCalendar, 0)
	for rows.Next() {
		c, err := scanCalendar(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// ── Message templates (3 method) ──────────────────────────────────────────────

const templateColumns = `id, template_code, template_name, channel, subject, content,
	variables, status, maker_id, checker_id, created_at, updated_at`

func scanTemplate(row pgx.Row) (*entity.MessageTemplate, error) {
	t := &entity.MessageTemplate{}
	var varsRaw []byte
	// subject NULLable in schema (09_38 seeds SMS template without subject);
	// entity.Subject is string ⇒ scan via *string, NULL → "" (RAM zero value).
	var subject *string
	err := row.Scan(
		&t.ID, &t.TemplateCode, &t.TemplateName, &t.Channel, &subject, &t.Content,
		&varsRaw, &t.Status, &t.MakerID, &t.CheckerID, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if subject != nil {
		t.Subject = *subject
	}
	t.Variables = decodeTemplateVars(varsRaw)
	return t, nil
}

func decodeTemplateVars(raw []byte) []entity.TemplateVariable {
	if len(raw) == 0 {
		return nil
	}
	var out []entity.TemplateVariable
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil
	}
	return out
}

// SaveTemplate upsert theo `template_code` (khoá tự nhiên, UNIQUE).
func (r *PgSystemAdminRepository) SaveTemplate(ctx context.Context, t *entity.MessageTemplate) error {
	vars, err := json.Marshal(t.Variables)
	if err != nil {
		return err
	}
	const q = `
INSERT INTO message_templates (` + templateColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,COALESCE($11, now()),COALESCE($12, now()))
ON CONFLICT (template_code) DO UPDATE SET
	template_name = EXCLUDED.template_name, channel = EXCLUDED.channel,
	subject = EXCLUDED.subject, content = EXCLUDED.content,
	variables = EXCLUDED.variables, status = EXCLUDED.status,
	maker_id = EXCLUDED.maker_id, checker_id = EXCLUDED.checker_id,
	updated_at = EXCLUDED.updated_at`
	_, err = r.pool.Exec(ctx, q,
		t.ID, t.TemplateCode, t.TemplateName, t.Channel, t.Subject, t.Content,
		vars, t.Status, t.MakerID, t.CheckerID, nullTime(t.CreatedAt), nullTime(t.UpdatedAt))
	return err
}

func (r *PgSystemAdminRepository) GetTemplateByCode(ctx context.Context, code string) (*entity.MessageTemplate, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+templateColumns+` FROM message_templates WHERE template_code = $1`, code)
	t, err := scanTemplate(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errTemplateNotFound
	}
	return t, err
}

// ── System sessions (4 method) ────────────────────────────────────────────────

const sessionColumns = `id, session_id, user_id, user_role, ip_address, user_agent,
	login_at, last_activity_at, status, killed_by, killed_at`

func scanSession(row pgx.Row) (*entity.SystemSession, error) {
	s := &entity.SystemSession{}
	err := row.Scan(
		&s.ID, &s.SessionID, &s.UserID, &s.UserRole, &s.IPAddress, &s.UserAgent,
		&s.LoginAt, &s.LastActivityAt, &s.Status, &s.KilledBy, &s.KilledAt,
	)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// SaveSession upsert theo `session_id` (khoá tự nhiên, UNIQUE) — như RAM.
func (r *PgSystemAdminRepository) SaveSession(ctx context.Context, s *entity.SystemSession) error {
	const q = `
INSERT INTO system_sessions (` + sessionColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
ON CONFLICT (session_id) DO UPDATE SET
	user_id = EXCLUDED.user_id, user_role = EXCLUDED.user_role,
	ip_address = EXCLUDED.ip_address, user_agent = EXCLUDED.user_agent,
	login_at = EXCLUDED.login_at, last_activity_at = EXCLUDED.last_activity_at,
	status = EXCLUDED.status, killed_by = EXCLUDED.killed_by,
	killed_at = EXCLUDED.killed_at`
	_, err := r.pool.Exec(ctx, q,
		s.ID, s.SessionID, s.UserID, s.UserRole, s.IPAddress, s.UserAgent,
		nullTime(s.LoginAt), nullTime(s.LastActivityAt), s.Status, s.KilledBy, s.KilledAt)
	return err
}

func (r *PgSystemAdminRepository) GetSessionByID(ctx context.Context, sessionID string) (*entity.SystemSession, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+sessionColumns+` FROM system_sessions WHERE session_id = $1`, sessionID)
	s, err := scanSession(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errSessionNotFound
	}
	return s, err
}

// ListSessions lọc theo trạng thái; chuỗi rỗng = không lọc (khớp RAM).
func (r *PgSystemAdminRepository) ListSessions(ctx context.Context, status string) ([]*entity.SystemSession, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+sessionColumns+` FROM system_sessions
		 WHERE ($1 = '' OR status = $1)
		 ORDER BY login_at DESC`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.SystemSession, 0)
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// KillSession chuyển 1 phiên sang KILLED trong **transaction** (kèm killed_by/at).
// Không có phiên thì trả "session not found" như RAM.
func (r *PgSystemAdminRepository) KillSession(ctx context.Context, sessionID string, killedBy string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE system_sessions
		    SET status = 'KILLED', killed_by = $2, killed_at = now()
		  WHERE session_id = $1`, sessionID, killedBy)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errSessionNotFound
	}
	return nil
}

// KillUserSessions chuyển **mọi phiên ACTIVE** của user sang KILLED trong một
// transaction: hoặc kết thúc hết, hoặc rollback hết — không để lại trạng thái
// dở dang (AC-5).
//
// LƯU Ý Fact 8: theo `port.SystemAdminRepository`, hàm này **chỉ trả `error`**.
// Nếu cần số phiên đã kết thúc thì phải đổi contract port — xem ghi chú AC-5.
func (r *PgSystemAdminRepository) KillUserSessions(ctx context.Context, userID string, killedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx,
		`UPDATE system_sessions
		    SET status = 'KILLED', killed_by = $2, killed_at = now()
		  WHERE user_id = $1 AND status = 'ACTIVE'`, userID, killedBy); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Bảo đảm adapter thỏa interface đầy đủ 15 method — compile-time check.
// ListTemplates trả toàn bộ, sắp theo `template_code` (khớp thứ tự RAM).
func (r *PgSystemAdminRepository) ListTemplates(ctx context.Context) ([]*entity.MessageTemplate, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+templateColumns+` FROM message_templates ORDER BY template_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*entity.MessageTemplate, 0)
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, t)
	}
	return list, rows.Err()
}

// Bảo đảm adapter thỏa interface đầy đủ 15 method — compile-time check.
var _ port.SystemAdminRepository = (*PgSystemAdminRepository)(nil)
