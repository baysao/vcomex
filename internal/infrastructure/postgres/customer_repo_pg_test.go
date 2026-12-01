package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// cust0922Prefix đánh dấu row thuộc test này. Cleanup chỉ xoá đúng prefix này
// để không đụng dữ liệu thật: khóa ngoại sub_accounts.customer_id là
// ON DELETE RESTRICT nên xoá toàn bảng customers là không an toàn.
const cust0922Prefix = "C0922"

// cust0922Scope là chuỗi CHỈ xuất hiện trong fixture của test này (xuất hiện ở
// customer_code `HDSD-0922-*`, email `0922*@example.com`, id_number `0922…`).
//
// VÌ SAO phải khoanh vùng: DB dev dùng chung, và seed 07-16 (`cmd/server/
// dev_seed_chain.go`) để lại hàng `customers` thật (`CUST-045C000123`). Trước
// 07-16 bảng gần như rỗng nên `List` không filter trả đúng bằng tập fixture; giờ
// thì không còn đúng. Test so RAM (chỉ có fixture) với PG (có cả hàng của seed) là
// so hai tập dữ liệu KHÁC NHAU — đỏ vô lý. Đây là cùng dạng bài học 09-28 với
// `audit_logs`: dev-server ghi vào cùng bảng nên test không được giả định bảng rỗng.
//
// `SearchQuery` khớp `customer_code ILIKE … OR full_name … OR id_number … OR
// email …`; hàng của seed có customer_code NULL, full_name/id_number/email không
// chứa "0922" ⇒ khoanh vùng đúng tập fixture trên cả hai adapter.
const cust0922Scope = "0922"

func requireCustomerPostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := requirePostgres(t)
	cleanCustomerScope(t, pool)
	return pool
}

func cleanCustomerScope(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	// 5 bảng phụ đều ON DELETE CASCADE nên xoá customers là đủ.
	if _, err := pool.Exec(context.Background(),
		`DELETE FROM customers WHERE customer_id LIKE $1`, cust0922Prefix+"%"); err != nil {
		t.Fatalf("cleanup customers scope error: %v", err)
	}
}

// cust0922Snap là ảnh chụp có thể so sánh bằng DeepEqual của một hồ sơ.
//
// Cố ý KHÔNG chứa created_at/updated_at: RAM dùng time.Now(), Postgres dùng
// clock_timestamp(), nên wall-clock không thể bằng nhau. Thay vào đó kiểm
// presence của các cột nullable cùng version_id — đó mới là hành vi quan sát
// được và mang ý nghĩa nghiệp vụ.
type cust0922Snap struct {
	ID           string
	Code         string
	FullName     string
	Type         string
	Resident     string
	IDType       string
	IDNumber     string
	IDIssuePlace string
	Gender       string
	Email        string
	Phone        string
	Address      string
	Mailing      string
	Nationality  string
	Marital      string
	TaxCode      string
	Status       string
	Online       bool
	CallTrading  bool
	Maker        int64
	Checker      int64
	RejectReason string
	Version      int64

	HasDOB         bool
	HasIDIssueDate bool
	HasUserID      bool
	ApprovedSet    bool
	RejectedSet    bool
}

func snapCustomer(c *entity.Customer) cust0922Snap {
	if c == nil {
		return cust0922Snap{}
	}
	return cust0922Snap{
		ID:             c.CustomerID,
		Code:           c.CustomerCode,
		FullName:       c.FullName,
		Type:           string(c.CustomerType),
		Resident:       c.ResidentStatus,
		IDType:         c.IDType,
		IDNumber:       c.IDNumber,
		IDIssuePlace:   c.IDIssuePlace,
		Gender:         c.Gender,
		Email:          c.Email,
		Phone:          c.PhoneNumber,
		Address:        c.Address,
		Mailing:        c.MailingAddress,
		Nationality:    c.Nationality,
		Marital:        c.MaritalStatus,
		TaxCode:        c.TaxCode,
		Status:         c.Status,
		Online:         c.IsOnlineTrading,
		CallTrading:    c.IsCallTrading,
		Maker:          c.MakerID,
		Checker:        c.CheckerID,
		RejectReason:   c.RejectReason,
		Version:        c.VersionID,
		HasDOB:         c.DOB != nil && !c.DOB.IsZero(),
		HasIDIssueDate: c.IDIssueDate != nil && !c.IDIssueDate.IsZero(),
		HasUserID:      c.UserID != nil,
		ApprovedSet:    c.ApprovedAt != nil,
		RejectedSet:    c.RejectedAt != nil,
	}
}

func new0922Customer(id, code, name, idNumber, email, status string) *entity.Customer {
	dob := time.Date(1990, 5, 20, 0, 0, 0, 0, time.UTC)
	issue := time.Date(2020, 3, 4, 0, 0, 0, 0, time.UTC)
	return &entity.Customer{
		CustomerID:     id,
		CustomerCode:   code,
		FullName:       name,
		CustomerType:   entity.CustomerTypeIndividual,
		ResidentStatus: "DOMESTIC",
		IDType:         "CCCD",
		IDNumber:       idNumber,
		IDIssueDate:    &issue,
		IDIssuePlace:   "Hà Nội",
		DOB:            &dob,
		Gender:         "MALE",
		Email:          email,
		PhoneNumber:    "0900000000",
		Address:        "1 Đường A",
		MailingAddress: "2 Đường B",
		Nationality:    "VN",
		MaritalStatus:  "SINGLE",
		CallPIN:        "123456",
		Status:         status,
		// Ghi false tường minh để không lệch với DEFAULT TRUE của cột.
		IsOnlineTrading: false,
		IsCallTrading:   false,
	}
}

// cust0922Obs là toàn bộ quan sát từ một lần chạy kịch bản.
type cust0922Obs struct {
	ByID       cust0922Snap
	ByCode     cust0922Snap
	ByIdNumber cust0922Snap

	MissingIDErr     string
	MissingCodeErr   string
	MissingIdNumErr  string
	UpdateMissingErr string
	StatusMissingErr string
	EmptyIDErr       string

	AllTotal     int
	AllIDs       []string
	ActiveTotal  int
	ActiveIDs    []string
	CorpTotal    int
	SearchTotal  int
	SearchIDs    []string
	NoMatchTotal int
	Page1Total   int
	PageSizes    []int
	EscapeTotal  int
	EscapeIDs    []string

	UpdatedSnap cust0922Snap
	ActiveSnap  cust0922Snap
	RejectSnap  cust0922Snap
	ClosedSnap  cust0922Snap
	ClosedNoRsn cust0922Snap

	// PendingOver1DayIDs phải rỗng trên cả hai adapter.
	PendingOver1DayIDs []string

	DocNumbers []string
	BankAccts  []string
	AuthNames  []string
	SvcTypes   []string
	CommGroups []string

	EmptyDocListIsNil  bool
	EmptyBankListIsNil bool
}

// run0922Scenario chạy cùng một kịch bản trên bất kỳ port.CustomerRepository.
//
// Mọi assert nằm ở test bên ngoài, không nằm trong scenario, để RAM và PG cùng
// đi một đường code rồi so kết quả thay vì so lời gọi.
//
// Về phân trang: RAM duyệt map nên thứ tự là ngẫu nhiên, còn PG có ORDER BY.
// Vì vậy scenario chỉ ghi nhận *số phần tử mỗi trang* và *hợp của các trang*, không
// ghi nhận danh sách ID từng trang — nếu so ID từng trang thì test sẽ đỏ vô lý.
// Tính xác định của thứ tự PG được kiểm riêng bằng assert giá trị thật.
func run0922Scenario(t *testing.T, repo port.CustomerRepository) cust0922Obs {
	t.Helper()
	ctx := context.Background()
	var obs cust0922Obs

	alice := new0922Customer(cust0922Prefix+"A1", "HDSD-0922-A1", "Nguyễn An", "0922000001", "0922a1@example.com", "ACTIVE")
	bob := new0922Customer(cust0922Prefix+"B2", "HDSD-0922-B2", "Trần Bình", "0922000002", "0922b2@example.com", "PENDING_KYC")
	carol := new0922Customer(cust0922Prefix+"C3", "HDSD-0922-C3", "Lê Chi", "0922000003", "0922c3@example.com", "PENDING")
	carol.CustomerType = entity.CustomerTypeCorporate
	carol.TaxCode = "0999888877"

	for _, c := range []*entity.Customer{alice, bob, carol} {
		if err := repo.Create(ctx, c); err != nil {
			t.Fatalf("Create %s: %v", c.CustomerID, err)
		}
	}

	// --- Đọc một hồ sơ theo cả ba khóa ---
	got, err := repo.GetByID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	obs.ByID = snapCustomer(got)

	// lowercase + khác hoa/thường phải vẫn ra kết quả
	got, err = repo.GetByCode(ctx, "hdsd-0922-a1")
	if err != nil {
		t.Fatalf("GetByCode: %v", err)
	}
	obs.ByCode = snapCustomer(got)

	got, err = repo.GetByIdNumber(ctx, "0922000001")
	if err != nil {
		t.Fatalf("GetByIdNumber: %v", err)
	}
	obs.ByIdNumber = snapCustomer(got)

	// --- Không tìm thấy ---
	_, err = repo.GetByID(ctx, cust0922Prefix+"ZZ")
	obs.MissingIDErr = errText(err)
	_, err = repo.GetByCode(ctx, "NO-SUCH-CODE")
	obs.MissingCodeErr = errText(err)
	_, err = repo.GetByIdNumber(ctx, "0000000000")
	obs.MissingIdNumErr = errText(err)
	obs.UpdateMissingErr = errText(repo.Update(ctx, new0922Customer(cust0922Prefix+"ZZ", "X", "Y", "Z", "z@example.com", "PENDING")))
	obs.StatusMissingErr = errText(repo.UpdateStatus(ctx, cust0922Prefix+"ZZ", entity.CustomerStatusActive, 1, ""))
	obs.EmptyIDErr = errText(repo.Create(ctx, &entity.Customer{}))

	// --- List: lọc, tìm kiếm, phân trang ---
	// Mọi List ở đây khoanh vùng theo `cust0922Scope` — xem lý do ở hằng đó.
	all, total, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope})
	if err != nil {
		t.Fatalf("List all: %v", err)
	}
	obs.AllTotal, obs.AllIDs = total, sortedIDs0922(all)

	active := entity.CustomerStatusActive
	rows, total, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, Status: &active})
	if err != nil {
		t.Fatalf("List by status: %v", err)
	}
	obs.ActiveTotal, obs.ActiveIDs = total, sortedIDs0922(rows)

	corp := entity.CustomerTypeCorporate
	rows, total, err = repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, CustomerType: &corp})
	if err != nil {
		t.Fatalf("List by type: %v", err)
	}
	obs.CorpTotal = total

	rows, total, err = repo.List(ctx, port.CustomerFilter{SearchQuery: "Bình"})
	if err != nil {
		t.Fatalf("List search: %v", err)
	}
	obs.SearchTotal, obs.SearchIDs = total, sortedIDs0922(rows)

	// Offset vượt tổng: trả tổng 0 và slice rỗng (không phải nil).
	rows, total, err = repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, Offset: 99})
	if err != nil {
		t.Fatalf("List offset overflow: %v", err)
	}
	obs.NoMatchTotal = total
	if rows == nil || len(rows) != 0 {
		t.Fatalf("List offset vượt tổng phải trả slice rỗng, nhận %v", rows)
	}

	// Phân trang 3 hàng thành 2 + 1.
	p1, tot1, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, Limit: 2})
	if err != nil {
		t.Fatalf("List page1: %v", err)
	}
	p2, _, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, Limit: 2, Offset: 2})
	if err != nil {
		t.Fatalf("List page2: %v", err)
	}
	obs.Page1Total = tot1
	obs.PageSizes = []int{len(p1), len(p2)}
	// Cố tình KHÔNG so nội dung từng trang: RAM duyệt map nên mỗi lần gọi List
	// cho thứ tự khác nhau, phân trang của RAM không nhất quán giữa các lần gọi.
	// PG có ORDER BY nên phân trang đúng; tính nhất quán đó kiểm ở
	// TestPgCustomerRepositoryListOrdering.

	// "%%" phải hiểu theo nghĩa đen, không phải ký tự đại diện LIKE.
	rows, total, err = repo.List(ctx, port.CustomerFilter{SearchQuery: "%%"})
	if err != nil {
		t.Fatalf("List escape: %v", err)
	}
	obs.EscapeTotal, obs.EscapeIDs = total, sortedIDs0922(rows)

	// --- Update: đọc-rồi-sửa, version tăng ---
	editable, err := repo.GetByID(ctx, bob.CustomerID)
	if err != nil {
		t.Fatalf("GetByID for update: %v", err)
	}
	editable.FullName = "Trần Bình Cập Nhật"
	editable.MaritalStatus = "MARRIED"
	if err := repo.Update(ctx, editable); err != nil {
		t.Fatalf("Update: %v", err)
	}
	obs.UpdatedSnap = snapCustomer0922Reload(t, repo, bob.CustomerID)

	// --- UpdateStatus: ba nhánh maker-checker ---
	if err := repo.UpdateStatus(ctx, bob.CustomerID, entity.CustomerStatusActive, 77, ""); err != nil {
		t.Fatalf("UpdateStatus ACTIVE: %v", err)
	}
	obs.ActiveSnap = snapCustomer0922Reload(t, repo, bob.CustomerID)

	if err := repo.UpdateStatus(ctx, bob.CustomerID, entity.CustomerStatusRejected, 78, "Không đủ giấy tờ"); err != nil {
		t.Fatalf("UpdateStatus REJECTED: %v", err)
	}
	obs.RejectSnap = snapCustomer0922Reload(t, repo, bob.CustomerID)

	if err := repo.UpdateStatus(ctx, bob.CustomerID, entity.CustomerStatusClosed, 79, "Đóng hồ sơ thủ công"); err != nil {
		t.Fatalf("UpdateStatus CLOSED: %v", err)
	}
	obs.ClosedSnap = snapCustomer0922Reload(t, repo, bob.CustomerID)

	// CLOSED không kèm reason phải giữ nguyên reject_reason cũ, y hệt RAM.
	if err := repo.UpdateStatus(ctx, bob.CustomerID, entity.CustomerStatusClosed, 80, ""); err != nil {
		t.Fatalf("UpdateStatus CLOSED no reason: %v", err)
	}
	obs.ClosedNoRsn = snapCustomer0922Reload(t, repo, bob.CustomerID)

	// --- GetPendingKYCOlderThanDays ---
	//
	// Dùng days=1 chứ không phải days=0: với days=0, created_at và time.Now()
	// có thể rơi vào cùng tick 100ns nên Before() là false — kết quả dao động
	// giữa 0 và 2 hàng ngay trên RAM. days=1 cho kết quả tất định: hàng vừa
	// tạo thì không hàng nào được auto-close.
	//
	// Nhánh "> N ngày" không so tương đương được với RAM: RAM Create() luôn đóng
	// dấu created_at = time.Now() nên không tạo nổi hàng cũ qua port. Nhánh đó
	// được kiểm riêng bằng backdate SQL trong TestPgCustomerRepositoryPendingKYCThreshold.
	pending, err := repo.GetPendingKYCOlderThanDays(ctx, 1)
	if err != nil {
		t.Fatalf("GetPendingKYCOlderThanDays: %v", err)
	}
	obs.PendingOver1DayIDs = filterPrefix0922(sortedIDs0922(pending))

	// --- 5 nhóm dữ liệu phụ ---
	for _, n := range []string{"CCCD-1", "PASSPORT-1"} {
		if err := repo.AddDocument(ctx, &entity.KYCDocument{
			CustomerID: alice.CustomerID,
			DocType:    entity.DocTypePassport,
			DocNumber:  n,
			IssuePlace: "Hà Nội",
			Verified:   true,
		}); err != nil {
			t.Fatalf("AddDocument %s: %v", n, err)
		}
	}
	docs, err := repo.GetDocumentsByCustomerID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetDocumentsByCustomerID: %v", err)
	}
	for _, d := range docs {
		obs.DocNumbers = append(obs.DocNumbers, d.DocNumber)
	}

	for _, acct := range []string{"0001", "0002"} {
		if err := repo.AddBankAccount(ctx, &entity.CustomerBankAccount{
			CustomerID: alice.CustomerID, AccountNumber: acct,
			AccountHolder: "Nguyễn An", BankCode: "VCB", BankName: "Vietcombank",
			IsDefault: true,
		}); err != nil {
			t.Fatalf("AddBankAccount %s: %v", acct, err)
		}
	}
	banks, err := repo.GetBankAccountsByCustomerID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetBankAccountsByCustomerID: %v", err)
	}
	for _, b := range banks {
		obs.BankAccts = append(obs.BankAccts, b.AccountNumber)
	}

	// IDNumber ghi tường minh: cắt chuỗi UTF-8 theo byte sẽ cắt giữa rune và
	// Postgres từ chối ("invalid byte sequence for encoding UTF8").
	for _, p := range []struct{ idNumber, name string }{
		{"09887761", "Người Thứ Nhất"},
		{"09887762", "Người Thứ Hai"},
	} {
		if err := repo.AddAuthorizedPerson(ctx, &entity.AuthorizedPerson{
			CustomerID:   alice.CustomerID,
			IDNumber:     p.idNumber,
			FullName:     p.name,
			Relationship: "BROTHER",
		}); err != nil {
			t.Fatalf("AddAuthorizedPerson %s: %v", p.name, err)
		}
	}
	auths, err := repo.GetAuthorizedPersonsByCustomerID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetAuthorizedPersonsByCustomerID: %v", err)
	}
	for _, a := range auths {
		obs.AuthNames = append(obs.AuthNames, a.FullName)
	}

	for _, st := range []string{"TRADING", "DEPOSIT"} {
		if err := repo.RegisterOnlineService(ctx, &entity.OnlineService{
			CustomerID: alice.CustomerID, ServiceType: st,
			AuthMethod: "OTP", Status: "ACTIVE",
		}); err != nil {
			t.Fatalf("RegisterOnlineService %s: %v", st, err)
		}
	}
	svcs, err := repo.GetOnlineServicesByCustomerID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetOnlineServicesByCustomerID: %v", err)
	}
	for _, s := range svcs {
		obs.SvcTypes = append(obs.SvcTypes, s.ServiceType)
	}

	for _, cg := range []string{"NONG_SAN", "KIM_LOAI"} {
		if err := repo.RegisterCommodity(ctx, &entity.CommodityRegistration{
			CustomerID: alice.CustomerID, CommodityGroup: cg, CommodityCode: "ZCE",
		}); err != nil {
			t.Fatalf("RegisterCommodity %s: %v", cg, err)
		}
	}
	comms, err := repo.GetCommodityRegistrationsByCustomerID(ctx, alice.CustomerID)
	if err != nil {
		t.Fatalf("GetCommodityRegistrationsByCustomerID: %v", err)
	}
	for _, c := range comms {
		obs.CommGroups = append(obs.CommGroups, c.CommodityGroup)
	}

	// Getter trên khách hàng chưa có dữ liệu phụ: RAM trả nil, PG phải trả nil.
	noDocs, err := repo.GetDocumentsByCustomerID(ctx, bob.CustomerID)
	if err != nil {
		t.Fatalf("GetDocumentsByCustomerID empty: %v", err)
	}
	obs.EmptyDocListIsNil = noDocs == nil

	noBanks, err := repo.GetBankAccountsByCustomerID(ctx, bob.CustomerID)
	if err != nil {
		t.Fatalf("GetBankAccountsByCustomerID empty: %v", err)
	}
	obs.EmptyBankListIsNil = noBanks == nil

	return obs
}

func snapCustomer0922Reload(t *testing.T, repo port.CustomerRepository, id string) cust0922Snap {
	t.Helper()
	c, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("reload %s: %v", id, err)
	}
	return snapCustomer(c)
}

func sortedIDs0922(rows []*entity.Customer) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.CustomerID)
	}
	sort.Strings(out)
	return out
}

// filterPrefix0922 chỉ giữ hồ sơ của fixture (tiền tố `C0922`).
//
// DB dev `sact` dùng chung: `GetPendingKYCOlderThanDays` là truy vấn **toàn
// bảng**, nên một hồ sơ PENDING_KYC do UI/seed khác tạo từ nhiều ngày trước sẽ
// lọt vào kết quả và làm test đỏ dù code đúng. Cùng lý do đã ghi ở
// `TestPgCustomerRepositoryPendingKYCThreshold`.
func filterPrefix0922(ids []string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if strings.HasPrefix(id, cust0922Prefix) {
			out = append(out, id)
		}
	}
	return out
}

func mustJSON0922(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// TestPgCustomerRepositoryMatchesRAMOnAll18Methods chạy kịch bản đủ 18 method trên
// cả RAM oracle lẫn Postgres, rồi so từng nhóm quan sát.
func TestPgCustomerRepositoryMatchesRAMOnAll18Methods(t *testing.T) {
	pool := requireCustomerPostgres(t)

	ramObs := run0922Scenario(t, inmemory.NewInMemoryCustomerRepository())
	pgObs := run0922Scenario(t, NewPgCustomerRepository(pool))

	checks := []struct {
		name string
		ram  any
		pg   any
	}{
		{"GetByID", ramObs.ByID, pgObs.ByID},
		{"GetByCode không phân biệt hoa/thường", ramObs.ByCode, pgObs.ByCode},
		{"GetByIdNumber", ramObs.ByIdNumber, pgObs.ByIdNumber},
		{"lỗi GetByID không tìm thấy", ramObs.MissingIDErr, pgObs.MissingIDErr},
		{"lỗi GetByCode không tìm thấy", ramObs.MissingCodeErr, pgObs.MissingCodeErr},
		{"lỗi GetByIdNumber không tìm thấy", ramObs.MissingIdNumErr, pgObs.MissingIdNumErr},
		{"lỗi Update khách hàng không tồn tại", ramObs.UpdateMissingErr, pgObs.UpdateMissingErr},
		{"lỗi UpdateStatus khách hàng không tồn tại", ramObs.StatusMissingErr, pgObs.StatusMissingErr},
		{"lỗi Create thiếu customer_id", ramObs.EmptyIDErr, pgObs.EmptyIDErr},
		{"List toàn bộ", []any{ramObs.AllTotal, ramObs.AllIDs}, []any{pgObs.AllTotal, pgObs.AllIDs}},
		{"List lọc theo status", []any{ramObs.ActiveTotal, ramObs.ActiveIDs}, []any{pgObs.ActiveTotal, pgObs.ActiveIDs}},
		{"List lọc theo customer_type", ramObs.CorpTotal, pgObs.CorpTotal},
		{"List tìm kiếm", []any{ramObs.SearchTotal, ramObs.SearchIDs}, []any{pgObs.SearchTotal, pgObs.SearchIDs}},
		{"List offset vượt tổng", ramObs.NoMatchTotal, pgObs.NoMatchTotal},
		{"List phân trang: tổng + số phần tử mỗi trang", []any{ramObs.Page1Total, ramObs.PageSizes}, []any{pgObs.Page1Total, pgObs.PageSizes}},
		{"List escape ký tự đặc biệt của LIKE", []any{ramObs.EscapeTotal, ramObs.EscapeIDs}, []any{pgObs.EscapeTotal, pgObs.EscapeIDs}},
		{"Update tăng version", ramObs.UpdatedSnap, pgObs.UpdatedSnap},
		{"UpdateStatus ACTIVE ghi approved_at", ramObs.ActiveSnap, pgObs.ActiveSnap},
		{"UpdateStatus REJECTED ghi rejected_at + reason", ramObs.RejectSnap, pgObs.RejectSnap},
		{"UpdateStatus CLOSED ghi reason", ramObs.ClosedSnap, pgObs.ClosedSnap},
		{"UpdateStatus CLOSED không reason thì giữ reason cũ", ramObs.ClosedNoRsn, pgObs.ClosedNoRsn},
		{"GetPendingKYCOlderThanDays(1) không auto-close hàng mới", ramObs.PendingOver1DayIDs, pgObs.PendingOver1DayIDs},
		{"giấy tờ theo thứ tự chèn", ramObs.DocNumbers, pgObs.DocNumbers},
		{"tài khoản ngân hàng theo thứ tự chèn", ramObs.BankAccts, pgObs.BankAccts},
		{"người uỷ quyền theo thứ tự chèn", ramObs.AuthNames, pgObs.AuthNames},
		{"dịch vụ trực tuyến theo thứ tự chèn", ramObs.SvcTypes, pgObs.SvcTypes},
		{"rổ hàng hóa theo thứ tự chèn", ramObs.CommGroups, pgObs.CommGroups},
		{"getter rỗng trả nil chứ không phải slice rỗng", []any{ramObs.EmptyDocListIsNil, ramObs.EmptyBankListIsNil}, []any{pgObs.EmptyDocListIsNil, pgObs.EmptyBankListIsNil}},
	}
	for _, c := range checks {
		if !reflect.DeepEqual(c.ram, c.pg) {
			t.Errorf("%s: RAM vs PG lệch\n  RAM = %+v\n  PG  = %+v", c.name, c.ram, c.pg)
		}
	}

	// days=1 phải rỗng trên cả hai: hồ sơ vừa tạo không được tự đóngngay.
	if len(ramObs.PendingOver1DayIDs) != 0 || len(pgObs.PendingOver1DayIDs) != 0 {
		t.Errorf("days=1 phải không trả hàng nào: RAM=%v PG=%v",
			ramObs.PendingOver1DayIDs, pgObs.PendingOver1DayIDs)
	}
}

// TestPgCustomerRepositoryRealValues khẳng định giá trị cụ thể thay vì chỉ so hai
// adapter với nhau — tránh trường hợp cả hai cùng sai.
func TestPgCustomerRepositoryRealValues(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()

	cust := new0922Customer(cust0922Prefix+"R1", "HDSD-0922-R1", "Nguyễn Thật", "0922000011", "0922r1@example.com", "PENDING_KYC")
	cust.MakerID = 4242
	if err := repo.Create(ctx, cust); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.GetByID(ctx, cust.CustomerID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.CustomerCode != "HDSD-0922-R1" {
		t.Errorf("customer_code = %q, cần %q", got.CustomerCode, "HDSD-0922-R1")
	}
	if got.MakerID != 4242 {
		t.Errorf("maker_id = %d, cần 4242", got.MakerID)
	}
	if got.Nationality != "VN" || got.MaritalStatus != "SINGLE" {
		t.Errorf("nationality/marital_status = %q/%q, cần VN/SINGLE", got.Nationality, got.MaritalStatus)
	}
	if got.VersionID != 1 {
		t.Errorf("version_id sau Create = %d, cần 1", got.VersionID)
	}
	if got.CreatedAt.IsZero() {
		t.Error("created_at phải do server sinh, không phải zero")
	}

	// call_pin là bí mật: read path không lấy nên verify bằng SQL trực tiếp.
	var pin string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(call_pin,'') FROM customers WHERE customer_id=$1`, cust.CustomerID).Scan(&pin); err != nil {
		t.Fatalf("đọc call_pin: %v", err)
	}
	if pin != "123456" {
		t.Errorf("call_pin trong DB = %q, cần %q", pin, "123456")
	}
	if strings.Contains(mustJSON0922(got), "123456") {
		t.Error("JSON của Customer chứa call_pin — rò rỉ bí mật ra API")
	}

	// UpdateStatus ACTIVE: set approved_at, ghi checker, tăng version.
	if err := repo.UpdateStatus(ctx, cust.CustomerID, entity.CustomerStatusActive, 99, ""); err != nil {
		t.Fatalf("UpdateStatus: %v", err)
	}
	got, err = repo.GetByID(ctx, cust.CustomerID)
	if err != nil {
		t.Fatalf("GetByID after status: %v", err)
	}
	if got.Status != string(entity.CustomerStatusActive) {
		t.Errorf("status = %q, cần ACTIVE", got.Status)
	}
	if got.ApprovedAt == nil {
		t.Error("approved_at phải được set khi chuyển sang ACTIVE")
	}
	if got.CheckerID != 99 {
		t.Errorf("checker_id = %d, cần 99", got.CheckerID)
	}
	if got.VersionID != 2 {
		t.Errorf("version_id sau 1 lần UpdateStatus = %d, cần 2", got.VersionID)
	}
}

// TestPgCustomerRepositoryPendingKYCThreshold kiểm phép trừ ngày của auto-close.
func TestPgCustomerRepositoryPendingKYCThreshold(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()

	cust := new0922Customer(cust0922Prefix+"K1", "HDSD-0922-K1", "Hồ Sơ Tồn Đọng", "0922000031", "0922k1@example.com", "PENDING_KYC")
	if err := repo.Create(ctx, cust); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := pool.Exec(ctx,
		`UPDATE customers SET created_at = clock_timestamp() - interval '30 days' WHERE customer_id=$1`,
		cust.CustomerID); err != nil {
		t.Fatalf("backdate created_at: %v", err)
	}

	got, err := repo.GetPendingKYCOlderThanDays(ctx, 30)
	if err != nil {
		t.Fatalf("GetPendingKYCOlderThanDays(30): %v", err)
	}
	if len(got) != 1 || got[0].CustomerID != cust.CustomerID {
		t.Errorf("hàng pending 30 ngày phải được trả về, nhận %v", sortedIDs0922(got))
	}

	// Ngưỡng 45 ngày thì hàng 30 ngày không được trả.
	got, err = repo.GetPendingKYCOlderThanDays(ctx, 45)
	if err != nil {
		t.Fatalf("GetPendingKYCOlderThanDays(45): %v", err)
	}
	if len(got) != 0 {
		t.Errorf("hàng 30 ngày không được trả với ngưỡng 45, nhận %d", len(got))
	}

	// Không còn pending thì không được trả, kể cả khi rất cũ.
	if err := repo.UpdateStatus(ctx, cust.CustomerID, entity.CustomerStatusActive, 1, ""); err != nil {
		t.Fatalf("UpdateStatus ACTIVE: %v", err)
	}
	got, err = repo.GetPendingKYCOlderThanDays(ctx, 0)
	if err != nil {
		t.Fatalf("GetPendingKYCOlderThanDays(0): %v", err)
	}
	// DB dev dùng chung: chỉ soi row của fixture này. Assert `len(got)==0` là
	// assert cả bảng customers — một hồ sơ PENDING_KYC khác (vd. tạo từ UI lúc
	// verify) làm test đỏ dù code đúng.
	for _, r := range got {
		if strings.HasPrefix(r.CustomerID, cust0922Prefix) {
			t.Errorf("hồ sơ đã ACTIVE không được tính pending, nhận %s", r.CustomerID)
		}
	}
}

// TestPgCustomerRepositoryListOrdering kiểm thứ tự List có xác định trên PG —
// đây là điểm RAM không bảo đảm được nên không so tương đương được.
func TestPgCustomerRepositoryListOrdering(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()

	// Tạo với created_at tường minh để thứ tự không lệch phụ thuộc thời điểm chạy.
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	want := []string{}
	for i, id := range []string{cust0922Prefix + "O1", cust0922Prefix + "O2", cust0922Prefix + "O3"} {
		c := new0922Customer(id, "HDSD-0922-O"+id[len(id)-1:], "Thứ Tự", "09220000"+string(rune('4'+i)), "0922o"+id[len(id)-1:]+"@example.com", "ACTIVE")
		if err := repo.Create(ctx, c); err != nil {
			t.Fatalf("Create %s: %v", id, err)
		}
		if _, err := pool.Exec(ctx, `UPDATE customers SET created_at = $2 WHERE customer_id = $1`,
			id, base.Add(time.Duration(i)*time.Hour)); err != nil {
			t.Fatalf("set created_at %s: %v", id, err)
		}
		want = append(want, id)
	}
	// created_at tăng dần theo thứ tự tạo ⇒ List phải trả ngược lại (DESC).
	wantReversed := []string{want[2], want[1], want[0]}

	for run := 1; run <= 2; run++ {
		rows, total, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope})
		if err != nil {
			t.Fatalf("List run %d: %v", run, err)
		}
		var got []string
		for _, r := range rows {
			got = append(got, r.CustomerID)
		}
		if !reflect.DeepEqual(got, wantReversed) {
			t.Errorf("List run %d: thứ tự = %v, cần %v (created_at DESC)", run, got, wantReversed)
		}
		if total < len(want) {
			t.Errorf("List run %d: total = %d, phải ≥ %d", run, total, len(want))
		}
	}

	// Phân trang phải liền mạch: 3 hàng thành 2 + 1, không lặp không thiếu.
	var union []string
	for offset := 0; offset < len(want); offset += 2 {
		page, _, err := repo.List(ctx, port.CustomerFilter{SearchQuery: cust0922Scope, Limit: 2, Offset: offset})
		if err != nil {
			t.Fatalf("List offset %d: %v", offset, err)
		}
		for _, r := range page {
			union = append(union, r.CustomerID)
		}
	}
	sort.Strings(union)
	if !reflect.DeepEqual(union, want) {
		t.Errorf("phân trang liền mạch: hợp các trang = %v, cần %v", union, want)
	}
}

// TestPgCustomerRepositoryIntegrityAndSecrets khẳng định các ràng buộc mà RAM
// không có — đây chính là lý do chọn Postgres, nên phải test.
func TestPgCustomerRepositoryIntegrityAndSecrets(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()

	owner := new0922Customer(cust0922Prefix+"G1", "HDSD-0922-G1", "Chủ Hồ Sơ", "0922000021", "0922g1@example.com", "ACTIVE")
	if err := repo.Create(ctx, owner); err != nil {
		t.Fatalf("Create owner: %v", err)
	}

	// Khóa ngoại chặn dữ liệu phụ của khách hàng không tồn tại.
	err := repo.AddDocument(ctx, &entity.KYCDocument{
		CustomerID: cust0922Prefix + "NOPE", DocType: entity.DocTypeCCCD, DocNumber: "X1",
	})
	if err == nil {
		t.Error("AddDocument cho khách hàng không tồn tại phải lỗi (khóa ngoại)")
	}

	// Index uq_customer_documents_type_num chặn trùng (doc_type, doc_number).
	if err := repo.AddDocument(ctx, &entity.KYCDocument{
		CustomerID: owner.CustomerID, DocType: entity.DocTypeCCCD, DocNumber: "DUP1",
	}); err != nil {
		t.Fatalf("AddDocument lần 1: %v", err)
	}
	if err := repo.AddDocument(ctx, &entity.KYCDocument{
		CustomerID: owner.CustomerID, DocType: entity.DocTypeCCCD, DocNumber: "dup1",
	}); err == nil {
		t.Error("trùng (doc_type, doc_number) phải lỗi — index unique phải có hiệu lực")
	}

	// Cột DATE nullable: NULL phải đọc ra zero-time chứ không phải năm 1.
	if err := repo.AddDocument(ctx, &entity.KYCDocument{
		CustomerID: owner.CustomerID, DocType: entity.DocTypePassport, DocNumber: "NULLDATE",
	}); err != nil {
		t.Fatalf("AddDocument null date: %v", err)
	}
	docs, err := repo.GetDocumentsByCustomerID(ctx, owner.CustomerID)
	if err != nil {
		t.Fatalf("GetDocumentsByCustomerID: %v", err)
	}
	var found bool
	for _, d := range docs {
		if d.DocNumber == "NULLDATE" {
			found = true
			if !d.IssueDate.IsZero() || !d.ExpiryDate.IsZero() {
				t.Errorf("DATE NULL phải đọc ra zero-time, nhận issue=%v expiry=%v", d.IssueDate, d.ExpiryDate)
			}
		}
	}
	if !found {
		t.Fatal("không tìm thấy giấy tờ NULLDATE vừa thêm")
	}

	// NULL cho các cột entity kiểu con trỏ.
	bare := new0922Customer(cust0922Prefix+"G2", "HDSD-0922-G2", "Không Ngày", "0922000022", "0922g2@example.com", "PENDING")
	bare.DOB = nil
	bare.IDIssueDate = nil
	bare.UserID = nil
	if err := repo.Create(ctx, bare); err != nil {
		t.Fatalf("Create null date customer: %v", err)
	}
	got, err := repo.GetByID(ctx, bare.CustomerID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.DOB != nil || got.IDIssueDate != nil || got.UserID != nil {
		t.Errorf("cột NULL phải đọc ra con trỏ nil, nhận dob=%v issue=%v user=%v", got.DOB, got.IDIssueDate, got.UserID)
	}
	if got.MakerID != 0 || got.CheckerID != 0 {
		t.Errorf("maker_id/checker_id NULL phải đọc ra 0 qua COALESCE, nhận %d/%d", got.MakerID, got.CheckerID)
	}

	// Xoá khách hàng phải cascade xoá dữ liệu phụ.
	if _, err := pool.Exec(ctx, `DELETE FROM customers WHERE customer_id=$1`, owner.CustomerID); err != nil {
		t.Fatalf("Delete owner: %v", err)
	}
	for _, tbl := range []string{
		"customer_documents", "customer_bank_accounts", "customer_authorized_persons",
		"customer_online_services", "customer_commodity_registrations",
	} {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM `+tbl+` WHERE customer_id=$1`, owner.CustomerID).Scan(&n); err != nil {
			t.Fatalf("đếm %s: %v", tbl, err)
		}
		if n != 0 {
			t.Errorf("%s còn %d dòng sau khi xoá khách hàng — cascade không hoạt động", tbl, n)
		}
	}
}

// TestPgCustomerRepositorySentinelErrors khẳng định sentinel lỗi để handler
// errors.Is được, không chỉ so chuỗi message.
func TestPgCustomerRepositorySentinelErrors(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()

	if _, err := repo.GetByID(ctx, cust0922Prefix+"ZZ"); !errors.Is(err, ErrCustomerNotFound) {
		t.Errorf("GetByID phải trả ErrCustomerNotFound sentinel, nhận %v", err)
	}
	if _, err := repo.GetByCode(ctx, "ZZZ"); !errors.Is(err, ErrCustomerNotFound) {
		t.Errorf("GetByCode phải trả ErrCustomerNotFound sentinel, nhận %v", err)
	}
	if _, err := repo.GetByIdNumber(ctx, "ZZZ"); !errors.Is(err, ErrCustomerNotFound) {
		t.Errorf("GetByIdNumber phải trả ErrCustomerNotFound sentinel, nhận %v", err)
	}
	if err := repo.Update(ctx, &entity.Customer{CustomerID: cust0922Prefix + "ZZ"}); !errors.Is(err, ErrCustomerNotFound) {
		t.Errorf("Update phải trả ErrCustomerNotFound sentinel, nhận %v", err)
	}
	if err := repo.UpdateStatus(ctx, cust0922Prefix+"ZZ", entity.CustomerStatusActive, 1, ""); !errors.Is(err, ErrCustomerNotFound) {
		t.Errorf("UpdateStatus phải trả ErrCustomerNotFound sentinel, nhận %v", err)
	}
}

// TestAuthorizedPerson_PGVersionGuard kiểm chứng UPDATE version-guard trên PG
// (09-65): version_id khớp → bump; stale → "version conflict"; id không tồn tại
// → ErrCustomerNotFound. Mirror UpdateSignature.
func TestAuthorizedPerson_PGVersionGuard(t *testing.T) {
	pool := requireCustomerPostgres(t)
	repo := NewPgCustomerRepository(pool)
	ctx := context.Background()
	t.Cleanup(func() { cleanCustomerScope(t, pool) })

	cust := new0922Customer(cust0922Prefix+"AV", "HDSD-0922-AV", "Người Ủy Quyền", "0922000091", "0922av@example.com", "ACTIVE")
	if err := repo.Create(ctx, cust); err != nil {
		t.Fatalf("Create: %v", err)
	}

	eff := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	exp := time.Date(2035, 1, 1, 0, 0, 0, 0, time.UTC)
	auth := &entity.AuthorizedPerson{
		CustomerID: cust.CustomerID, IDNumber: "0922000091",
		FullName: "Người Ủy Quyền", Relationship: "VO",
		PhoneNumber: "0901234567", Address: "HN",
		IDIssuePlace: "CA Cầu Giấy", EffectiveDate: &eff, ExpiryDate: &exp,
	}
	if err := repo.AddAuthorizedPerson(ctx, auth); err != nil {
		t.Fatalf("AddAuthorizedPerson: %v", err)
	}
	if auth.VersionID != 1 {
		t.Fatalf("Add phải set version_id=1, nhận %d", auth.VersionID)
	}

	// Version đúng → bump lên 2.
	auth.FullName = "Người Ủy Quyền Sửa"
	if err := repo.UpdateAuthorizedPerson(ctx, auth); err != nil {
		t.Fatalf("Update version đúng: %v", err)
	}
	if auth.VersionID != 2 {
		t.Fatalf("Update phải bump version lên 2, nhận %d", auth.VersionID)
	}

	// Stale version → "version conflict" (không phải ErrCustomerNotFound).
	stale := &entity.AuthorizedPerson{
		ID: auth.ID, CustomerID: cust.CustomerID, IDNumber: "0922000091",
		FullName: "Stale", VersionID: 1,
	}
	err := repo.UpdateAuthorizedPerson(ctx, stale)
	if err == nil || err.Error() != "version conflict" {
		t.Fatalf("Update stale version: got %v, want \"version conflict\"", err)
	}

	// ID không tồn tại → ErrCustomerNotFound.
	missing := &entity.AuthorizedPerson{ID: 999999, CustomerID: cust.CustomerID, FullName: "X", VersionID: 1}
	if err := repo.UpdateAuthorizedPerson(ctx, missing); !errors.Is(err, ErrCustomerNotFound) {
		t.Fatalf("Update missing id: got %v, want ErrCustomerNotFound", err)
	}

	// Extended fields còn nguyên sau update (AC-5).
	got, err := repo.GetAuthorizedPersonsByCustomerID(ctx, cust.CustomerID)
	if err != nil || len(got) != 1 {
		t.Fatalf("GetAuthorizedPersons: %v, n=%d", err, len(got))
	}
	a := got[0]
	if a.PhoneNumber != "0901234567" || a.Address != "HN" || a.IDIssuePlace != "CA Cầu Giấy" {
		t.Fatalf("extended fields bị mất: %+v", a)
	}
	if a.EffectiveDate == nil || a.ExpiryDate == nil {
		t.Fatalf("effective/expiry bị null: %+v", a)
	}
}
