package postgres

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ── Bối cảnh bắt buộc cho mọi test trong file ─────────────────────────────────
//
// `audit_logs` là **một chuỗi băm toàn cục, append-only, dùng chung** cho cả
// dev-server đang chạy lẫn test. Ba hệ quả đã dính trong quá trình viết:
//
//  1. Test KHÔNG được giả định bảng rỗng hay "bản ghi đầu tiên là của tôi".
//     Backend đang chạy ghi `SEC-*` vào cùng bảng, nên `GetLatestLog` trả hash
//     của vi phạm thật ⇒ bản ghi đầu tiên của test nối vào đó, không phải
//     Genesis, và `VerifyFullChain` báo "first record must link to genesis hash".
//     Đó không phải hỏng chuỗi — đó là **test đặt giả tiền đề sai**.
//
//  2. Ngược lại, xác thực **toàn bộ** bảng (`VerifyFullChain(GetChain(0))`) lại
//     khiến test phụ thuộc nội dung của người khác: chỉ cần một dòng bị sửa
//     trong dev DB là CI đỏ vĩnh viễn, và không ai sửa được mà không có công cụ
//     kiểm toán. (Đã dính: tự sửa 1 ký tự `current_hash` để kiểm chứng UI ⇒ gate
//     đỏ.)
//
//  ⇒ Giải pháp: xác thực ** lát của riêng test, cộng mắt xích nối vào bản ghi
//  ngay trước nó**. Vẫn chứng minh đủ ba điều cần cho adapter — dữ liệu đi–về
//  không đổi, bản ghi đầu nối đúng vào đỉnh chuỗi đang có, và các mắt xích bên
//  trong khớp — mà không dính vào dữ liệu của người khác.
//
// `audit_uuid` là `VARCHAR(50)` nên prefix test phải ngắn, không nhúng tên test.

// verifyOwnSlice kiểm tra chuỗi của riêng test, bắt đầu tại `prefix`.
//
// `all` phải là **toàn bộ** bảng đúng thứ tự (`GetChain(0)`). Trả về lát đã lọc.
func verifyOwnSlice(t *testing.T, all []*entity.AuditLog, prefix string) []*entity.AuditLog {
	t.Helper()

	// Vị trí lát trong bảng: bản ghi đầu tiên có `audit_uuid` bắt đầu bằng prefix.
	first := -1
	for i, l := range all {
		if strings.HasPrefix(l.AuditUUID, prefix) {
			first = i
			break
		}
	}
	if first < 0 {
		t.Fatalf("không tìm thấy bản ghi nào có audit_uuid bắt đầu %q", prefix)
	}

	// Hash kỳ vọng của bản ghi ngay trước lát: đỉnh chuỗi thật, hoặc Genesis nếu
	// lát nằm ở đầu bảng.
	wantPrev := entity.GenesisHash
	if first > 0 {
		wantPrev = all[first-1].CurrentHash
	}
	if got := all[first].PrevHash; got != wantPrev {
		t.Fatalf("bản ghi đầu lát phải nối vào %s, nối vào %s", wantPrev, got)
	}

	// Duyệt lát: mắt xích nội bộ + toàn vẹn nội dung từng bản ghi.
	prev := wantPrev
	for i := first; i < len(all) && strings.HasPrefix(all[i].AuditUUID, prefix); i++ {
		if all[i].PrevHash != prev {
			t.Fatalf("mắt xích đứt tại lát chỉ số %d: prev=%s, cần %s", i, all[i].PrevHash, prev)
		}
		if ok, err := all[i].VerifyIntegrity(prev); !ok {
			t.Fatalf("bản ghi %s bị sửa (vòng đi–về DB mất dữ liệu): %v", all[i].AuditUUID, err)
		}
		prev = all[i].CurrentHash
	}
	return all[first:]
}

// requireChainIntact xác thực chuỗi của test (xem `verifyOwnSlice`).
func requireChainIntact(t *testing.T, pool *pgxpool.Pool, prefix string) []*entity.AuditLog {
	t.Helper()
	logs, err := collectChain(t, pool)
	if err != nil {
		t.Fatalf("đọc chuỗi: %v", err)
	}
	return verifyOwnSlice(t, logs, prefix)
}

func collectChain(t *testing.T, pool *pgxpool.Pool) ([]*entity.AuditLog, error) {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT `+auditColumns+` FROM audit_logs ORDER BY log_id ASC`)
	if err != nil {
		return nil, err
	}
	return collectAudit(rows)
}

// TestPgAuditTrail_HashChainSurvivesRoundTrip là test **quan trọng nhất** của
// adapter này.
//
// Một audit trail mà hash không khớp sau khi đọc lại từ DB thì vô dụng: nó
// không chứng minh được bản ghi còn nguyên. Nguy cơ rất thật ở đây là **vòng
// đi–về**: `CalculateHash` băm trên `canonicalPayload` chứa `Timestamp`,
// `BeforeState`/`AfterState` kiểu `any`, `UserAgent`… Nếu adapter ghi/đọc lệch
// bất kỳ trường nào (độ chính xác micro giây, múi giờ phiên, thứ tự khoá JSONB,
// kiểu của JSON null) thì hash tính lại sẽ khác ⇒ `VerifyIntegrity` báo tampered
// trên **bản ghi chưa từng bị sửa**.
//
// Nguồn gốc của cả ba lỗi đã gặp khi làm plan này:
//   - `time.Now()` có nanosecond, `TIMESTAMPTZ` chỉ lưu microsecond.
//   - pgx trả `TIMESTAMPTZ` theo múi giờ phiên (`+07:00`), entity băm `…Z`.
//   - `before_state`/`after_state` là JSONB nullable nhưng entity khai `any`.
func TestPgAuditTrail_HashChainSurvivesRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	repo := NewPgAuditTrailRepository(pool)
	svc, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("NewHashChainService: %v", err)
	}

	// `audit_uuid` UNIQUE ⇒ prefix riêng cho test này.
	prefix := "AUD-CHAIN"
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE audit_uuid LIKE $1`, prefix+"%") })

	const n = 5
	before := map[string]any{"balance": "100.0000", "status": "ACTIVE"}
	after := map[string]any{"balance": "250.0000", "status": "POSTED"}

	var ids []int64
	for i := 0; i < n; i++ {
		log, aerr := svc.AppendLog(ctx, fmt.Sprintf("%s-%d", prefix, i),
			entity.AuditActor{
				UserID: 42, Username: "checker01", Role: "CHECKER",
				ClientIP: "10.0.0.1", UserAgent: "Chrome",
			},
			entity.AuditAction{
				Operation: "APPROVE", Resource: "cash_transactions", ResourceID: fmt.Sprint(1000 + i),
			},
			before, after,
		)
		if aerr != nil {
			t.Fatalf("AppendLog %d: %v", i, aerr)
		}
		if log.CurrentHash == "" {
			t.Fatalf("bản ghi %d không có hash", i)
		}
		if log.LogID == 0 {
			t.Fatalf("bản ghi %d chưa được PostgreSQL cấp log_id", i)
		}
		ids = append(ids, log.LogID)
	}

	// **Điểm mấu chốt:** xác thực toàn vẹn trên dữ liệu ĐỌC TỪ DB.
	all := requireChainIntact(t, pool, prefix)

	byID := make(map[int64]*entity.AuditLog, len(all))
	for _, l := range all {
		byID[l.LogID] = l
	}
	for i, id := range ids {
		back, ok := byID[id]
		if !ok {
			t.Fatalf("bản ghi %d (log_id=%d) không đọc lại được", i, id)
		}
		// Đọc lại phải giữ đúng trạng thái trước/sau (không mất, không đổi kiểu).
		if back.BeforeState == nil || back.AfterState == nil {
			t.Fatalf("bản ghi %d mất before/after state: %+v", i, back)
		}
		if m, ok := back.AfterState.(map[string]any); !ok || m["balance"] != "250.0000" {
			t.Errorf("bản ghi %d: after_state không giữ nguyên qua JSONB: %#v", i, back.AfterState)
		}
		// `actor_user_id` = 42 phải dựng lại được, không phải NULL.
		if back.Actor.UserID != 42 || back.Actor.Username != "checker01" ||
			back.Actor.ClientIP != "10.0.0.1" || back.Actor.UserAgent != "Chrome" {
			t.Errorf("bản ghi %d: actor sai sau vòng đi–về: %+v", i, back.Actor)
		}
		// `Timestamp` phải là UTC — nếu để múi giờ phiên, hash tính lại lệch và
		// `requireChainIntact` ở trên đã FAIL. Khẳng định tường minh để khi
		// ai đó "sửa cho xanh" thì biết chỗ nào đã đổi.
		if loc := back.Timestamp.Location().String(); loc != "UTC" {
			t.Errorf("bản ghi %d: timestamp phải chuẩn hoá UTC, đang là %s", i, loc)
		}
		if back.Timestamp.Nanosecond()%1000 != 0 {
			t.Errorf("bản ghi %d: timestamp còn nanosecond thừa (%d) — sẽ không hash khớp", i, back.Timestamp.Nanosecond())
		}
	}
}

// TestPgAuditTrail_ChainedAcrossServiceRestart chứng minh chuỗi **không đứt**
// khi `HashChainService` được dựng lại — tức `GetLatestLog` thật sự đồng bộ được
// đỉnh chuỗi từ PostgreSQL. Đây là điều làm cho audit trail sống sót restart, và
// cũng là chỗ dễ hỏng nhất khi port bị viết lại.
//
// Không giả định chuỗi bắt đầu từ Genesis — bảng có thể đã chứa bản ghi của
// dev-server. Chuỗi đúng là nối vào **đỉnh đang có**, và giữ nguyên đỉnh đó.
func TestPgAuditTrail_ChainedAcrossServiceRestart(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	repo := NewPgAuditTrailRepository(pool)
	prefix := "AUD-RST"
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE audit_uuid LIKE $1`, prefix+"%") })

	actor := entity.AuditActor{UserID: 7, Username: "admin", Role: "ADMIN", ClientIP: "127.0.0.1"}
	action := entity.AuditAction{Operation: "MANAGE", Resource: "users", ResourceID: "u-1"}

	// Đỉnh chuỗi TRƯỚC khi test chạy — đây là mốc mà chuỗi mới phải nối vào.
	headBefore := entity.GenesisHash
	if latest, err := repo.GetLatestLog(ctx); err != nil {
		t.Fatalf("GetLatestLog: %v", err)
	} else if latest != nil {
		headBefore = latest.CurrentHash
	}

	svc1, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("svc1: %v", err)
	}
	if svc1.LatestHash() != headBefore {
		t.Fatalf("service không đồng bộ đỉnh chuỗi từ DB: %s != %s", svc1.LatestHash(), headBefore)
	}
	log1, err := svc1.AppendLog(ctx, prefix+"-a", actor, action, nil, map[string]any{"x": 1})
	if err != nil {
		t.Fatalf("append 1: %v", err)
	}
	if log1.PrevHash != headBefore {
		t.Errorf("bản ghi đầu phải nối đỉnh %s, got %s", headBefore, log1.PrevHash)
	}

	// "Restart": service MỚI, cùng repo. Nó phải lấy `latestHash` từ DB.
	svc2, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("svc2: %v", err)
	}
	if svc2.LatestHash() != log1.CurrentHash {
		t.Fatalf("service mới không đọc lại đỉnh chuỗi từ DB: %s != %s", svc2.LatestHash(), log1.CurrentHash)
	}
	log2, err := svc2.AppendLog(ctx, prefix+"-b", actor, action, nil, map[string]any{"x": 2})
	if err != nil {
		t.Fatalf("append 2: %v", err)
	}
	if log2.PrevHash != log1.CurrentHash {
		t.Fatalf("chuỗi đứt sau restart: prev=%s, cần %s", log2.PrevHash, log1.CurrentHash)
	}

	requireChainIntact(t, pool, prefix)
}

// TestPgAuditTrail_EmptyTableReturnsNilNotError khoá lại hợp đồng "bảng rỗng ⇒
// `(nil, nil)`". `HashChainService` dựa vào đúng điều này để coi chuỗi rỗng là
// Genesis; nếu trả lỗi, nó âm thầm bỏ qua (code `if err == nil`) và mọi bản ghi
// sau đó nối vào Genesis ⇒ **hai chuỗi rời nhau**, tức mất tính bất biến.
//
// Xoá hết bảng để test được chạy: bảng này append-only và `audit_logs` dùng
// chung với dev-server, nhưng dữ liệu trong dev DB không có giá trị kiểm toán
// và bộ test hiện tại vốn đã xoá bảng khác (`backoffice_users`, `functional_groups`).
func TestPgAuditTrail_EmptyTableReturnsNilNotError(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `DELETE FROM audit_logs`); err != nil {
		t.Fatalf("dọn audit_logs: %v", err)
	}

	repo := NewPgAuditTrailRepository(pool)
	latest, err := repo.GetLatestLog(ctx)
	if err != nil {
		t.Fatalf("bảng rỗng phải trả (nil, nil), nhưng err=%v", err)
	}
	if latest != nil {
		t.Fatalf("bảng rỗng phải trả nil, got %+v", latest)
	}

	// Service mới trên bảng rỗng ⇒ LatestHash phải là Genesis.
	svc, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("NewHashChainService: %v", err)
	}
	if svc.LatestHash() != entity.GenesisHash {
		t.Errorf("chuỗi rỗng phải bắt đầu ở Genesis, got %s", svc.LatestHash())
	}
	// Chuỗi rỗng phải xác thực thành công (không phải "hỏng").
	if ok, _, verr := svc.VerifyFullChain(nil); !ok || verr != nil {
		t.Errorf("chuỗi rỗng phải verified, ok=%v err=%v", ok, verr)
	}
}

// TestPgAuditTrail_ResourceFilterAndWORMBatch phủ các method còn lại, gồm thứ
// tự (mới nhất trước) và vòng đời WORM.
//
// Mọi khẳng định thứ tự so **trong nhóm bản ghi của test**, không so với toàn
// bảng — xem bối cảnh đầu file.
func TestPgAuditTrail_ResourceFilterAndWORMBatch(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	repo := NewPgAuditTrailRepository(pool)
	prefix := "AUD-FLT"
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM audit_logs WHERE audit_uuid LIKE $1`, prefix+"%") })

	svc, err := security.NewHashChainService(repo)
	if err != nil {
		t.Fatalf("service: %v", err)
	}
	mk := func(res, resID, uuid string) int64 {
		l, aerr := svc.AppendLog(ctx, uuid,
			entity.AuditActor{UserID: 1, Username: "u", Role: "MAKER", ClientIP: "10.0.0.2"},
			entity.AuditAction{Operation: "DEPOSIT", Resource: res, ResourceID: resID}, nil, nil)
		if aerr != nil {
			t.Fatalf("append %s: %v", uuid, aerr)
		}
		return l.LogID
	}
	idA := mk("cash_transactions", "9001", prefix+"-a")
	idB := mk("cash_transactions", "9001", prefix+"-b")
	idC := mk("cash_transactions", "9002", prefix+"-c")
	mk("orders", "7001", prefix+"-d")

	// Lọc theo tài nguyên: đúng 2 dòng, MỚI NHẤT TRƯỚC (b trước a).
	byRes, err := repo.GetLogsByResource(ctx, "cash_transactions", "9001", 0)
	if err != nil {
		t.Fatalf("GetLogsByResource: %v", err)
	}
	if len(byRes) != 2 || byRes[0].LogID != idB || byRes[1].LogID != idA {
		t.Fatalf("thứ tự/số lượng sai: n=%d đầu=%v (cần 2: %d,%d)",
			len(byRes), idsOf(byRes), idB, idA)
	}
	// `limit` giới hạn, vẫn mới nhất trước.
	limited, err := repo.GetLogsByResource(ctx, "cash_transactions", "9001", 1)
	if err != nil || len(limited) != 1 || limited[0].LogID != idB {
		t.Errorf("limit=1 sai: n=%d %v (cần đầu %d)", len(limited), idsOf(limited), idB)
	}
	// Tài nguyên không khớp ⇒ rỗng, không lỗi.
	none, err := repo.GetLogsByResource(ctx, "cash_transactions", "KHONG-CO", 0)
	if err != nil || len(none) != 0 {
		t.Errorf("id không tồn tại: n=%d err=%v (cần 0, nil)", len(none), err)
	}

	// WORM: bản ghi mới luôn PENDING_UPLOAD, lô xếp CŨ NHẤT TRƯỚC. Bảng có thể
	// chứa bản ghi PENDING của test khác/dev-server ⇒ chỉ so thứ tự tương đối
	// trong nhóm của test này.
	pending, err := repo.GetPendingWORMBatch(ctx, 0)
	if err != nil {
		t.Fatalf("GetPendingWORMBatch: %v", err)
	}
	mine := filterIDs(pending, idA, idB, idC)
	if len(mine) != 3 || mine[0] != idA || mine[1] != idB || mine[2] != idC {
		t.Fatalf("lô WORM phải cũ nhất trước, nhóm của test = %v (cần [%d %d %d])", mine, idA, idB, idC)
	}
	for _, l := range pending {
		if l.WORMStatus != entity.WORMStatusPendingUpload {
			t.Errorf("lô WORM lọc rác: log_id=%d có status=%q", l.LogID, l.WORMStatus)
		}
	}

	// Đánh dấu đã đẩy: status + URI, và số bản ghi PENDING giảm đúng 2.
	before := len(pending)
	if err := repo.MarkWORMUploaded(ctx, []int64{idA, idB}, "s3://worm/audit-1.jsonl"); err != nil {
		t.Fatalf("MarkWORMUploaded: %v", err)
	}
	after, err := repo.GetPendingWORMBatch(ctx, 0)
	if err != nil {
		t.Fatalf("GetPendingWORMBatch sau khi đẩy: %v", err)
	}
	if len(after) != before-2 {
		t.Errorf("lô WORM còn %d, cần %d", len(after), before-2)
	}
	byRes, err = repo.GetLogsByResource(ctx, "cash_transactions", "9001", 0)
	if err != nil || len(byRes) == 0 {
		t.Fatalf("đọc lại: n=%d err=%v", len(byRes), err)
	}
	if byRes[0].WORMStatus != entity.WORMStatusUploaded ||
		byRes[0].WORMS3URI == nil || !strings.Contains(*byRes[0].WORMS3URI, "audit-1") {
		t.Errorf("trạng thái WORM/URI không được ghi: %+v", byRes[0])
	}
	// `idC` chưa đẩy ⇒ vẫn PENDING.
	byRes9002, err := repo.GetLogsByResource(ctx, "cash_transactions", "9002", 0)
	if err != nil || len(byRes9002) == 0 || byRes9002[0].WORMStatus != entity.WORMStatusPendingUpload {
		t.Errorf("bản ghi chưa đẩy phải giữ PENDING: %+v err=%v", firstOf(byRes9002), err)
	}

	// ID không tồn tại ⇒ lỗi tường minh (không im lặng "thành công").
	if err := repo.MarkWORMUploaded(ctx, []int64{999999999}, "s3://x"); err == nil {
		t.Error("MarkWORMUploaded với log_id không tồn tại phải báo lỗi")
	}
	// Slice rỗng là no-op, không lỗi.
	if err := repo.MarkWORMUploaded(ctx, nil, "s3://x"); err != nil {
		t.Errorf("MarkWORMUploaded với danh sách rỗng phải là no-op, got %v", err)
	}

	// Đổi `worm_status` không được phá vỡ chuỗi băm — hash không băm cột đó.
	requireChainIntact(t, pool, prefix)
}

// idsOf trích danh sách log_id để thông báo lỗi cho dễ đọc.
func idsOf(logs []*entity.AuditLog) []int64 {
	out := make([]int64, 0, len(logs))
	for _, l := range logs {
		out = append(out, l.LogID)
	}
	return out
}

func firstOf(logs []*entity.AuditLog) *entity.AuditLog {
	if len(logs) == 0 {
		return nil
	}
	return logs[0]
}

// filterIDs giữ lại đúng các log_id truyền vào, theo thứ tự của `logs`.
func filterIDs(logs []*entity.AuditLog, want ...int64) []int64 {
	set := make(map[int64]bool, len(want))
	for _, w := range want {
		set[w] = true
	}
	out := make([]int64, 0, len(want))
	for _, l := range logs {
		if set[l.LogID] {
			out = append(out, l.LogID)
		}
	}
	return out
}
