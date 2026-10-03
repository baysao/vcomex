package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

var _ persistence.UserAggregate = (*PgPermissionRepository)(nil)

// PgPermissionRepository thực thi aggregate users-nhóm trên PostgreSQL.
// Nó cố ý chỉ bao phủ các bảng users, functional_groups và
// user_functional_groups; vòng đời tạo/duyệt nhóm và các miền careby/override/
// matrix vẫn thuộc in-memory cho tới plan sau.
type PgPermissionRepository struct {
	pool *pgxpool.Pool
}

// NewPgPermissionRepository khởi tạo adapter Postgres từ pool đã Ping.
func NewPgPermissionRepository(pool *pgxpool.Pool) *PgPermissionRepository {
	return &PgPermissionRepository{pool: pool}
}

const userColumns = `id, username, full_name, email, phone, role, status,
	password_hash, staff_code, account_code, department, cccd,
	last_login_at, failed_login_count, locked_until, creator_id,
	created_at, updated_at`

const userSelectColumns = `id, username, full_name, email, phone, role, status,
	password_hash,
	COALESCE(staff_code, ''),
	COALESCE(account_code, ''),
	COALESCE(department, ''),
	COALESCE(cccd, ''),
	last_login_at, failed_login_count, locked_until,
	COALESCE(creator_id, ''),
	created_at, updated_at`

const groupColumns = `id, group_code, group_name, description, status,
	maker_id, checker_id, approved_at, rejected_at,
	created_at, updated_at, version_id`

func scanUser(row pgx.Row) (*entity.BackofficeUser, error) {
	user := &entity.BackofficeUser{}
	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Email,
		&user.Phone,
		&user.Role,
		&user.Status,
		&user.PasswordHash,
		&user.StaffCode,
		&user.AccountCode,
		&user.Department,
		&user.CCCD,
		&user.LastLoginAt,
		&user.FailedLoginCount,
		&user.LockedUntil,
		&user.CreatorID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func scanFunctionalGroup(row pgx.Row) (*entity.FunctionalGroup, error) {
	group := &entity.FunctionalGroup{}
	err := row.Scan(
		&group.ID,
		&group.GroupCode,
		&group.GroupName,
		&group.Description,
		&group.Status,
		&group.MakerID,
		&group.CheckerID,
		&group.ApprovedAt,
		&group.RejectedAt,
		&group.CreatedAt,
		&group.UpdatedAt,
		&group.VersionID,
	)
	if err != nil {
		return nil, err
	}
	return group, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func duplicateUsernameError(username string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "username") {
		return fmt.Errorf("username %s already exists", username)
	}
	return err
}

// CreateUser chèn đúng một hàng users và trả về hàng đã ghi.
func (r *PgPermissionRepository) CreateUser(ctx context.Context, user *entity.BackofficeUser) error {
	const query = `INSERT INTO backoffice_users (` + userColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)
		RETURNING ` + userSelectColumns
	saved, err := scanUser(r.pool.QueryRow(ctx, query,
		user.ID,
		user.Username,
		user.FullName,
		user.Email,
		user.Phone,
		user.Role,
		user.Status,
		user.PasswordHash,
		nullIfEmpty(user.StaffCode),
		nullIfEmpty(user.AccountCode),
		nullIfEmpty(user.Department),
		nullIfEmpty(user.CCCD),
		user.LastLoginAt,
		user.FailedLoginCount,
		user.LockedUntil,
		nullIfEmpty(user.CreatorID),
		user.CreatedAt,
		user.UpdatedAt,
	))
	if err != nil {
		return duplicateUsernameError(user.Username, err)
	}
	*user = *saved
	return nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// UpdateUser ghi đè hồ sơ đã tồn tại. Username phải giữ duy nhất.
func (r *PgPermissionRepository) UpdateUser(ctx context.Context, user *entity.BackofficeUser) error {
	const query = `UPDATE backoffice_users SET
			username=$2, full_name=$3, email=$4, phone=$5, role=$6, status=$7,
			password_hash=$8, staff_code=$9, account_code=$10, department=$11,
			cccd=$12, last_login_at=$13, failed_login_count=$14,
			locked_until=$15, creator_id=$16, updated_at=$17
		WHERE id=$1
		RETURNING ` + userSelectColumns
	saved, err := scanUser(r.pool.QueryRow(ctx, query,
		user.ID,
		user.Username,
		user.FullName,
		user.Email,
		user.Phone,
		user.Role,
		user.Status,
		user.PasswordHash,
		nullIfEmpty(user.StaffCode),
		nullIfEmpty(user.AccountCode),
		nullIfEmpty(user.Department),
		nullIfEmpty(user.CCCD),
		user.LastLoginAt,
		user.FailedLoginCount,
		user.LockedUntil,
		nullIfEmpty(user.CreatorID),
		user.UpdatedAt,
	))
	if isNotFound(err) {
		return fmt.Errorf("user %s not found", user.ID)
	}
	if err != nil {
		return duplicateUsernameError(user.Username, err)
	}
	*user = *saved
	return nil
}

// DeleteUser xóa user; FK cascade dọn mapping/override liên quan.
func (r *PgPermissionRepository) DeleteUser(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM backoffice_users WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user %s not found", id)
	}
	return nil
}

func (r *PgPermissionRepository) GetUserByID(ctx context.Context, id string) (*entity.BackofficeUser, error) {
	user, err := scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userSelectColumns+` FROM backoffice_users WHERE id=$1`, id))
	if isNotFound(err) {
		return nil, fmt.Errorf("user %s not found", id)
	}
	return user, err
}

func (r *PgPermissionRepository) GetUserByUsername(ctx context.Context, username string) (*entity.BackofficeUser, error) {
	user, err := scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userSelectColumns+` FROM backoffice_users WHERE username=$1`, username))
	if isNotFound(err) {
		return nil, fmt.Errorf("username %s not found", username)
	}
	return user, err
}

func (r *PgPermissionRepository) ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+userSelectColumns+` FROM backoffice_users ORDER BY username ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]*entity.BackofficeUser, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return users, nil
}

// SeedFunctionalGroup nhập hàng nhóm dev vào Postgres theo group_code.
// Gọi lại nhiều lần không tạo trùng vì upsert theo UNIQUE group_code.
func (r *PgPermissionRepository) SeedFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	const query = `INSERT INTO functional_groups (` + groupColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		ON CONFLICT (group_code) DO UPDATE SET
			group_name=EXCLUDED.group_name,
			description=EXCLUDED.description,
			status=EXCLUDED.status,
			maker_id=EXCLUDED.maker_id,
			checker_id=EXCLUDED.checker_id,
			approved_at=EXCLUDED.approved_at,
			rejected_at=EXCLUDED.rejected_at,
			updated_at=EXCLUDED.updated_at,
			version_id=EXCLUDED.version_id
		RETURNING ` + groupColumns
	saved, err := scanFunctionalGroup(r.pool.QueryRow(ctx, query,
		group.ID,
		group.GroupCode,
		group.GroupName,
		group.Description,
		group.Status,
		group.MakerID,
		group.CheckerID,
		group.ApprovedAt,
		group.RejectedAt,
		group.CreatedAt,
		group.UpdatedAt,
		group.VersionID,
	))
	if err != nil {
		return err
	}
	*group = *saved
	return nil
}

func (r *PgPermissionRepository) GetFunctionalGroupByID(ctx context.Context, id string) (*entity.FunctionalGroup, error) {
	group, err := scanFunctionalGroup(r.pool.QueryRow(ctx,
		`SELECT `+groupColumns+` FROM functional_groups WHERE id=$1`, id))
	if isNotFound(err) {
		return nil, fmt.Errorf("functional group %s not found", id)
	}
	return group, err
}

func (r *PgPermissionRepository) GetFunctionalGroupByCode(ctx context.Context, code string) (*entity.FunctionalGroup, error) {
	group, err := scanFunctionalGroup(r.pool.QueryRow(ctx,
		`SELECT `+groupColumns+` FROM functional_groups WHERE group_code=$1`, code))
	if isNotFound(err) {
		return nil, fmt.Errorf("functional group code %s not found", code)
	}
	return group, err
}

func (r *PgPermissionRepository) ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+groupColumns+` FROM functional_groups ORDER BY group_code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]*entity.FunctionalGroup, 0)
	for rows.Next() {
		group, err := scanFunctionalGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return groups, nil
}

// AssignUsersToFunctionalGroup gán nhiều user vào một nhóm trong transaction.
// User không tồn tại bị từ chối rõ ràng thay vì lặng lẽ bỏ qua.
func (r *PgPermissionRepository) AssignUsersToFunctionalGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureFunctionalGroup(ctx, tx, groupID); err != nil {
		return err
	}
	for _, userID := range userIDs {
		if err := ensureUser(ctx, tx, userID); err != nil {
			return err
		}
		if err := insertUserFunctionalGroup(ctx, tx, userID, groupID, assignedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// AssignFunctionalGroupsToUser thay thế toàn bộ nhóm của một user trong một
// transaction duy nhất. Kiểm tra tồn tại trước khi xóa để lỗi không để lại
// user ở trạng thái mất hết nhóm.
func (r *PgPermissionRepository) AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureUser(ctx, tx, userID); err != nil {
		return err
	}
	for _, groupID := range groupIDs {
		if err := ensureFunctionalGroup(ctx, tx, groupID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_functional_groups WHERE user_id=$1`, userID); err != nil {
		return err
	}
	for _, groupID := range groupIDs {
		if err := insertUserFunctionalGroup(ctx, tx, userID, groupID, assignedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func qualifiedColumns(prefix, columns string) string {
	parts := strings.Split(columns, ",")
	for i, part := range parts {
		parts[i] = prefix + strings.TrimSpace(part)
	}
	return strings.Join(parts, ", ")
}

func (r *PgPermissionRepository) GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+qualifiedColumns("g.", groupColumns)+`
		FROM functional_groups g
		JOIN user_functional_groups m ON m.functional_group_id = g.id
		WHERE m.user_id=$1
		ORDER BY g.group_code ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]*entity.FunctionalGroup, 0)
	for rows.Next() {
		group, err := scanFunctionalGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return groups, nil
}

func (r *PgPermissionRepository) GetFunctionalGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT u.id
		FROM backoffice_users u
		JOIN user_functional_groups m ON m.user_id = u.id
		WHERE m.functional_group_id=$1
		ORDER BY u.username ASC`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	userIDs := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return userIDs, nil
}

type pgQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func ensureUser(ctx context.Context, q pgQuerier, userID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM backoffice_users WHERE id=$1)`, userID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("user %s not found", userID)
	}
	return nil
}

func ensureFunctionalGroup(ctx context.Context, q pgQuerier, groupID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM functional_groups WHERE id=$1)`, groupID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("functional group %s not found", groupID)
	}
	return nil
}

func insertUserFunctionalGroup(ctx context.Context, q pgQuerier, userID, groupID, assignedBy string) error {
	_, err := q.Exec(ctx, `INSERT INTO user_functional_groups(id, user_id, functional_group_id, assigned_by)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (user_id, functional_group_id) DO UPDATE SET assigned_by=EXCLUDED.assigned_by`,
		"ufg_"+userID+"_"+groupID, userID, groupID, assignedBy)
	return err
}
