package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgAuditTrailRepository — adapter PostgreSQL cho `port.AuditTrailRepository`.
//
// **Vì sao tồn tại:** bảng `audit_logs` đã có từ `000003_security_and_audit_trail`
// (19 cột, chuỗi băm, WORM retention 5 năm) nhưng **chưa từng có adapter nào** —
// chỉ có `InMemoryAuditTrailRepository`. `main.go` cũng chưa từng dựng audit repo,
// và truyền `nil` cho cả 3 chỗ `NewRBACGuard(...)` ⇒ mọi bản ghi SEV-1 của
// `RBACGuard.logViolation` bị vứt đi, bảng luôn rỗng.
//
// **Ranh giới trách nhiệm — KHÔNG tính băm ở đây.** `HashChainService.AppendLog`
// gọi `entity.NewAuditLog(...)` (tự tính SHA-256 từ `canonicalPayload`) rồi mới
// gọi `Append`. Adapter chỉ **lưu trữ** bản ghi đã có hash. Tính băm thuộc
// `HashChainService` — đặt vào đây sẽ tạo hai nơi sinh hash.
//
// **Cảnh báo đồng thời (đọc trước khi scale):** `HashChainService` giữ `latestHash`
// trong bộ nhớ và chỉ đồng bộ lúc khởi động qua `GetLatestLog`. Với **một** tiến
// trình thì đúng; với **nhiều** tiến trình ghi đồng thời thì hai chuỗi sẽ fork và
// `VerifyFullChain` báo "broken chain link". Sửa đúng là khoá theo DB (SELECT …
// FOR UPDATE trên đỉnh chuỗi) hoặc một bảng khoá riêng — nằm ngoài phạm vi
// adapter này, đã ghi vào backlog 09-28.
type PgAuditTrailRepository struct {
	pool *pgxpool.Pool
}

// NewPgAuditTrailRepository khởi tạo adapter Postgres cho AuditTrailRepository.
func NewPgAuditTrailRepository(pool *pgxpool.Pool) *PgAuditTrailRepository {
	return &PgAuditTrailRepository{pool: pool}
}

// Compile-time check: adapter thỏa đủ 5 method của interface.
var _ port.AuditTrailRepository = (*PgAuditTrailRepository)(nil)

const auditColumns = `log_id, audit_uuid, timestamp, actor_user_id, actor_username,
	actor_role, client_ip, user_agent, operation, resource, resource_id,
	before_state, after_state, prev_hash, current_hash, worm_status, worm_s3_uri,
	worm_retention_until, created_at`

// auditInsertColumns = auditColumns **không** có `log_id` (identity do DB cấp).
const auditInsertColumns = `audit_uuid, timestamp, actor_user_id, actor_username,
	actor_role, client_ip, user_agent, operation, resource, resource_id,
	before_state, after_state, prev_hash, current_hash, worm_status, worm_s3_uri,
	worm_retention_until, created_at`

// scanAudit dựng lại entity từ một hàng.
//
// `before_state`/`after_state` là **JSONB nullable** nhưng entity khai `any`.
// Quét thẳng vào `*json.RawMessage` rồi `json.Unmarshal` — không quét vào `any`
// vì pgx trả về `[]byte` và type assertion kiểu `map[string]any` sẽ hỏng.
//
// Hàm nhận `pgx.Row` để dùng chung cho `QueryRow` và `pgx.Rows`.
func scanAudit(row pgx.Row) (*entity.AuditLog, error) {
	var (
		l           entity.AuditLog
		userAgent   *string
		beforeRaw   *json.RawMessage
		afterRaw    *json.RawMessage
		wormURI     *string
		actorUserID *int64
	)
	err := row.Scan(&l.LogID, &l.AuditUUID, &l.Timestamp, &actorUserID, &l.Actor.Username,
		&l.Actor.Role, &l.Actor.ClientIP, &userAgent, &l.Action.Operation,
		&l.Action.Resource, &l.Action.ResourceID, &beforeRaw, &afterRaw,
		&l.PrevHash, &l.CurrentHash, &l.WORMStatus, &wormURI,
		&l.WORMRetentionUntil, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	if actorUserID != nil {
		l.Actor.UserID = *actorUserID
	}
	if userAgent != nil {
		l.Actor.UserAgent = *userAgent
	}
	l.WORMS3URI = wormURI

	// `TIMESTAMPTZ` về từ pgx theo **múi giờ phiên**, còn `entity.NewAuditLog`
	// băm trên `time.Now().UTC()` (chuỗi `…Z`). Cùng một thời điểm nhưng
	// `Format(RFC3339Nano)` ra hai chuỗi khác nhau (`…Z` vs `…+07:00`) ⇒ hash
	// tính lại lệch ⇒ **mọi** bản ghi đọc từ DB đều bị báo "tampered".
	// Vì vậy bắt buộc chuẩn hoá về UTC khi đọc — đây là nửa còn lại của cùng lỗi
	// độ chính xác, xem ghi chú ở `entity.NewAuditLog`.
	l.Timestamp = l.Timestamp.UTC()
	l.CreatedAt = l.CreatedAt.UTC()
	l.WORMRetentionUntil = l.WORMRetentionUntil.UTC()

	// Trạng thái trước/sau: JSONB → `any`. Giữ nguyên `[]byte` thô khi không
	// phải JSON object (chỉ để trung thực với dữ liệu đã lưu).
	l.BeforeState = decodeJSONState(beforeRaw)
	l.AfterState = decodeJSONState(afterRaw)
	return &l, nil
}

// decodeJSONState chuyển JSONB thô thành `any` để tái dựng canonical payload.
func decodeJSONState(raw *json.RawMessage) any {
	if raw == nil || len(*raw) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(*raw, &v); err != nil {
		// JSON hỏng trong DB không nên làm hỏng cả lần đọc — trả thô để
		// `VerifyIntegrity` báo đúng chỗ sai thay vì lỗi parse mơ hồ.
		return string(*raw)
	}
	return v
}

// Append lưu bản ghi đã có hash và trả lại `LogID` do PostgreSQL cấp
// (`GENERATED ALWAYS AS IDENTITY` — không tự sinh trong Go để tránh trùng).
func (r *PgAuditTrailRepository) Append(ctx context.Context, log *entity.AuditLog) error {
	if log == nil {
		return errors.New("audit log nil")
	}
	// `actor_user_id` nullable nhưng `AuditActor.UserID` là int64: 0 nghĩa là
	// "không có user id" (RBACGuard gọi với actor suy ra từ token, có thể 0).
	var actorUserID *int64
	if log.Actor.UserID != 0 {
		id := log.Actor.UserID
		actorUserID = &id
	}
	// `log_id` KHÔNG có trong danh sách cột: nó là `GENERATED ALWAYS AS IDENTITY`
	// nên PostgreSQL tự cấp khi vắng mặt. Liệt kê cả nó lẫn `DEFAULT` sẽ thành
	// 19 cột nhưng 20 biểu thức (SQLSTATE 42601) — đã dính.
	const q = `
INSERT INTO audit_logs (` + auditInsertColumns + `)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
RETURNING log_id`
	return r.pool.QueryRow(ctx, q,
		log.AuditUUID, log.Timestamp, actorUserID, log.Actor.Username,
		log.Actor.Role, log.Actor.ClientIP, nullString(log.Actor.UserAgent),
		log.Action.Operation, log.Action.Resource, log.Action.ResourceID,
		marshalState(log.BeforeState), marshalState(log.AfterState),
		log.PrevHash, log.CurrentHash, log.WORMStatus, log.WORMS3URI,
		log.WORMRetentionUntil, log.CreatedAt,
	).Scan(&log.LogID)
}

// marshalState chuẩn bị `BeforeState`/`AfterState` cho cột JSONB. `nil` → NULL.
// Giá trị đã là `[]byte`/`string` thì giữ nguyên để không bỏ lớp JSON kép.
func marshalState(v any) any {
	switch s := v.(type) {
	case nil:
		return nil
	case []byte:
		return s
	case string:
		return []byte(s)
	default:
		raw, err := json.Marshal(s)
		if err != nil {
			// Không nuốt lỗi âm thầm: trả NULL khiến hash lưu khác hash tính
			// được — `VerifyIntegrity` sẽ bắt. Vẫn tốt hơn ghi chuỗi sai.
			return nil
		}
		return raw
	}
}

// GetLatestLog trả bản ghi mới nhất. **Bảng rỗng ⇒ `(nil, nil)`**, không phải lỗi
// — khớp oracle RAM (`if len(r.logs) == 0 { return nil, nil }`) và khớp cách
// `HashChainService` dùng khi khởi tạo (coi `nil` là "chưa có chuỗi" ⇒ Genesis).
func (r *PgAuditTrailRepository) GetLatestLog(ctx context.Context) (*entity.AuditLog, error) {
	l, err := scanAudit(r.pool.QueryRow(ctx,
		`SELECT `+auditColumns+` FROM audit_logs ORDER BY log_id DESC LIMIT 1`))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}

// GetLogsByResource lọc theo tài nguyên, **mới nhất trước** (khớp RAM: duyệt
// ngược danh sách). `limit <= 0` ⇒ không giới hạn.
func (r *PgAuditTrailRepository) GetLogsByResource(ctx context.Context, resource, resourceID string, limit int) ([]*entity.AuditLog, error) {
	q := `SELECT ` + auditColumns + ` FROM audit_logs WHERE resource = $1 AND resource_id = $2 ORDER BY log_id DESC`
	if limit > 0 {
		q += ` LIMIT ` + itoa(limit)
	}
	rows, err := r.pool.Query(ctx, q, resource, resourceID)
	if err != nil {
		return nil, err
	}
	return collectAudit(rows)
}

// GetPendingWORMBatch lấy bản ghi chờ đẩy S3, **cũ nhất trước** (khớp RAM: duyệt
// theo thứ tự append) để lô upload giữ nguyên thứ tự chuỗi.
func (r *PgAuditTrailRepository) GetPendingWORMBatch(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	q := `SELECT ` + auditColumns + ` FROM audit_logs WHERE worm_status = $1 ORDER BY log_id ASC`
	if limit > 0 {
		q += ` LIMIT ` + itoa(limit)
	}
	rows, err := r.pool.Query(ctx, q, entity.WORMStatusPendingUpload)
	if err != nil {
		return nil, err
	}
	return collectAudit(rows)
}

// MarkWORMUploaded đánh dấu đã đẩy lên S3 và lưu URI. Trả lỗi nếu không khớp
// ID nào (thay vì im lặng thành công) — caller cần biết lô đã đẩy hay chưa.
// GetChain trả toàn chuỗi theo thứ tự mắt xích (cũ → mới).
//
// `ORDER BY log_id ASC` — `log_id` là identity nên tăng đơn điệu, tức đúng thứ
// tự ghi. Xem `port.AuditTrailRepository.GetChain` vì sao cần đúng thứ tự này.
func (r *PgAuditTrailRepository) GetChain(ctx context.Context, limit int) ([]*entity.AuditLog, error) {
	q := `SELECT ` + auditColumns + ` FROM audit_logs ORDER BY log_id ASC`
	if limit > 0 {
		q += ` LIMIT ` + itoa(limit)
	}
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	return collectAudit(rows)
}

func (r *PgAuditTrailRepository) MarkWORMUploaded(ctx context.Context, logIDs []int64, s3URI string) error {
	if len(logIDs) == 0 {
		return nil
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE audit_logs SET worm_status = $1, worm_s3_uri = $2 WHERE log_id = ANY($3)`,
		entity.WORMStatusUploaded, s3URI, logIDs)
	if err != nil {
		return err
	}
	if int(tag.RowsAffected()) != len(logIDs) {
		return errors.New("mark worm uploaded: không khớp đủ số log_id đã cho")
	}
	return nil
}

// collectAudit đọc hết `rows` thành slice (luôn khác nil, kể cả rỗng).
func collectAudit(rows pgx.Rows) ([]*entity.AuditLog, error) {
	defer rows.Close()
	out := make([]*entity.AuditLog, 0)
	for rows.Next() {
		l, err := scanAudit(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// itoa tránh kéo thêm `strconv` cho một chỗ duy nhất: chỉ dùng với số nguyên đã
// kiểm soát (`limit > 0`), không phải input người dùng ⇒ chèn trực tiếp an toàn.
func itoa(n int) string {
	if n <= 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
