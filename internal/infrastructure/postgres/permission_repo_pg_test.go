package postgres

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"fcom-trading-platform/internal/domain/entity"
	migrationfiles "fcom-trading-platform/migrations"
)

// requirePostgres bỏ qua test khi DB chưa được cấp, nhưng FAIL khi DB đã cấu
// hình mà không kết nối được. AC-8 yêu cầu lỗi cấu hình phải thành lời, nên test
// không được che lỗi bằng skip trong trường hợp này.
func requirePostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := ConfigFromEnv()
	if strings.TrimSpace(cfg.Host) == "" {
		t.Skip("DB_HOST chưa được đặt: bỏ qua kiểm chứng Postgres thật")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, cfg)
	if err != nil {
		t.Fatalf("Không kết nối được Postgres đã cấu hình: %v", err)
	}
	t.Cleanup(func() { pool.Close() })

	if err := Migrate(ctx, pool, migrationfiles.FS); err != nil {
		t.Fatalf("Migrate error: %v", err)
	}
	cleanPermissionAggregate(t, pool)
	return pool
}

func cleanPermissionAggregate(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for _, statement := range []string{
		`DROP TRIGGER IF EXISTS pg_test_assignment_failure ON user_functional_groups`,
		`DROP FUNCTION IF EXISTS pg_test_assignment_failure()`,
		`DELETE FROM user_functional_groups`,
		`DELETE FROM user_permissions`,
		`DELETE FROM user_careby_groups`,
		`DELETE FROM backoffice_users`,
		`DELETE FROM functional_permissions`,
		`DELETE FROM functional_groups`,
		`DELETE FROM careby_groups`,
	} {
		if _, err := pool.Exec(ctx, statement); err != nil {
			t.Fatalf("cleanup %q error: %v", statement, err)
		}
	}
}

func seedPGGroup(t *testing.T, repo *PgPermissionRepository, id, code string) *entity.FunctionalGroup {
	t.Helper()
	group := &entity.FunctionalGroup{
		ID:          id,
		GroupCode:   code,
		GroupName:   "Nhóm Postgres " + code,
		Description: "Seed kiểm chứng 09-17",
		Status:      entity.StatusActive,
		MakerID:     "pg-seed",
		CreatedAt:   time.Now().UTC().Truncate(time.Microsecond),
		UpdatedAt:   time.Now().UTC().Truncate(time.Microsecond),
		VersionID:   1,
	}
	if err := repo.SeedFunctionalGroup(context.Background(), group); err != nil {
		t.Fatalf("SeedFunctionalGroup error: %v", err)
	}
	return group
}

func newPGUser(id, username string) *entity.BackofficeUser {
	now := time.Now().UTC().Truncate(time.Microsecond)
	hash, err := bcrypt.GenerateFromPassword([]byte("Mat-khau-tam-16-byte"), bcrypt.DefaultCost)
	if err != nil {
		panic(err)
	}
	return &entity.BackofficeUser{
		ID:           id,
		Username:     username,
		FullName:     "Người dùng Postgres",
		Email:        username + "@fcom.vn",
		Role:         entity.UserRoleMaker,
		Status:       entity.StatusActive,
		PasswordHash: string(hash),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func TestPgPermissionRepositoryUserRoundTrip(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgPermissionRepository(pool)

	user := newPGUser("usr_pg_round_trip", "pg_round_trip")
	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	if !strings.HasPrefix(user.PasswordHash, "$2a$") && !strings.HasPrefix(user.PasswordHash, "$2b$") {
		t.Fatalf("password không phải bcrypt: %q", user.PasswordHash)
	}

	stored, err := repo.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID error: %v", err)
	}
	if stored.StaffCode != "" || stored.AccountCode != "" || stored.Department != "" || stored.CCCD != "" {
		t.Fatalf("cột nullable phải về chuỗi rỗng, nhận %+v", stored)
	}

	duplicate := newPGUser("usr_pg_duplicate", user.Username)
	if err := repo.CreateUser(ctx, duplicate); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("username trùng phải báo already exists, nhận %v", err)
	}

	user.FullName = "Người dùng Postgres đã sửa"
	user.StaffCode = "NV-PG-001"
	if err := repo.UpdateUser(ctx, user); err != nil {
		t.Fatalf("UpdateUser error: %v", err)
	}
	updated, err := repo.GetUserByUsername(ctx, user.Username)
	if err != nil {
		t.Fatalf("GetUserByUsername error: %v", err)
	}
	if updated.FullName != user.FullName || updated.StaffCode != "NV-PG-001" {
		t.Fatalf("UpdateUser không lưu đúng: %+v", updated)
	}
}

func TestPgPermissionRepositoryAssignGroupsAtomically(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgPermissionRepository(pool)

	user := newPGUser("usr_pg_assign", "pg_assign")
	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("CreateUser error: %v", err)
	}
	first := seedPGGroup(t, repo, "fg_pg_first", "GRP_PG_FIRST")
	second := seedPGGroup(t, repo, "fg_pg_second", "GRP_PG_SECOND")
	marker := seedPGGroup(t, repo, "fg_pg_marker", "GRP_PG_MARKER")

	if err := repo.AssignFunctionalGroupsToUser(ctx, user.ID, []string{first.ID}, "pg-checker"); err != nil {
		t.Fatalf("assign lần đầu error: %v", err)
	}
	if err := repo.AssignUsersToFunctionalGroup(ctx, second.ID, []string{user.ID}, "pg-checker"); err != nil {
		t.Fatalf("assign theo chiều nhóm error: %v", err)
	}
	groups, err := repo.GetUserFunctionalGroups(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserFunctionalGroups error: %v", err)
	}
	if len(groups) != 2 || groups[0].GroupCode != first.GroupCode || groups[1].GroupCode != second.GroupCode {
		t.Fatalf("mapping phải có 2 nhóm theo code, nhận %+v", groups)
	}
	memberIDs, err := repo.GetFunctionalGroupUserIDs(ctx, second.ID)
	if err != nil {
		t.Fatalf("GetFunctionalGroupUserIDs error: %v", err)
	}
	if len(memberIDs) != 1 || memberIDs[0] != user.ID {
		t.Fatalf("nhóm phải chứa đúng user, nhận %v", memberIDs)
	}

	if _, err := pool.Exec(ctx, `CREATE OR REPLACE FUNCTION pg_test_assignment_failure()
		RETURNS trigger AS $$
		BEGIN
			IF NEW.functional_group_id = 'fg_pg_marker' THEN
				RAISE EXCEPTION 'pg_test_assignment_failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`); err != nil {
		t.Fatalf("tạo trigger failure error: %v", err)
	}
	if _, err := pool.Exec(ctx, `CREATE TRIGGER pg_test_assignment_failure
		BEFORE INSERT ON user_functional_groups
		FOR EACH ROW EXECUTE FUNCTION pg_test_assignment_failure()`); err != nil {
		t.Fatalf("gắn trigger failure error: %v", err)
	}

	if err := repo.AssignFunctionalGroupsToUser(ctx, user.ID, []string{second.ID, marker.ID}, "pg-checker"); err == nil {
		t.Fatal("assign hỏng giữa chừng phải trả lỗi")
	}
	afterFailure, err := repo.GetUserFunctionalGroups(ctx, user.ID)
	if err != nil {
		t.Fatalf("đọc sau lỗi error: %v", err)
	}
	if len(afterFailure) != 2 || afterFailure[0].ID != first.ID || afterFailure[1].ID != second.ID {
		t.Fatalf("rollback phải giữ nguyên 2 nhóm cũ, nhận %+v", afterFailure)
	}

	if err := repo.AssignFunctionalGroupsToUser(ctx, user.ID, []string{"fg_pg_unknown"}, "pg-checker"); err == nil ||
		!strings.Contains(err.Error(), "not found") {
		t.Fatalf("group lạ phải báo not found, nhận %v", err)
	}
}

func TestPgPermissionRepositoryGroupReads(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()
	repo := NewPgPermissionRepository(pool)

	first := seedPGGroup(t, repo, "fg_pg_bravo", "GRP_PG_BRAVO")
	second := seedPGGroup(t, repo, "fg_pg_alpha", "GRP_PG_ALPHA")

	byID, err := repo.GetFunctionalGroupByID(ctx, first.ID)
	if err != nil || byID.GroupCode != first.GroupCode {
		t.Fatalf("GetFunctionalGroupByID = %+v, %v", byID, err)
	}
	byCode, err := repo.GetFunctionalGroupByCode(ctx, second.GroupCode)
	if err != nil || byCode.ID != second.ID {
		t.Fatalf("GetFunctionalGroupByCode = %+v, %v", byCode, err)
	}
	list, err := repo.ListFunctionalGroups(ctx)
	if err != nil {
		t.Fatalf("ListFunctionalGroups error: %v", err)
	}
	if len(list) != 2 || list[0].GroupCode != second.GroupCode || list[1].GroupCode != first.GroupCode {
		t.Fatalf("ListFunctionalGroups phải sắp xếp theo code, nhận %+v", list)
	}
}
