package postgres

// 09-21: vòng đời nhóm chức năng, phân quyền theo nhóm, ghi đè quyền cá nhân và
// ma trận phân quyền trên PostgreSQL. Trước 09-21 các method này chỉ có
// trong CompositePermissionRepository và dữ liệu nằm trong RAM.
//
// Nguyên tắc: hành vi phải tương đương InMemPermissionRepository. Chỉ có hai
// chỗ cố ý khác, đều đã là tiền lệ của 09-17:
//   - Gán nhóm/careby với user không tồn tại thì trả lỗi rõ ràng thay vì
//     lặng lẽ bỏ qua (RAM dùng `continue`).
//   - ID và thời điểm của dòng mapping/permission do PostgreSQL sinh khi
//     người gọi không truyền, vì cột NOT NULL không cho phép để trống.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/infrastructure/persistence"
)

// Compile-time bảo đảm adapter Postgres thoả trọn hợp đồng PermissionRepository
// sau khi 09-21 bỏ composite.
var (
	_ persistence.PermissionRepository = (*PgPermissionRepository)(nil)
)

const carebyColumns = `id, group_code, group_name, description, status,
	maker_id, checker_id, created_at, updated_at`

const funcPermColumns = `id, group_id, function_code, action, allowed, created_at`

const overrideColumns = `id, user_id, function_code, action, allowed, assigned_by, assigned_at`

func scanCarebyGroup(row pgx.Row) (*entity.CarebyGroup, error) {
	g := &entity.CarebyGroup{}
	err := row.Scan(
		&g.ID, &g.GroupCode, &g.GroupName, &g.Description, &g.Status,
		&g.MakerID, &g.CheckerID, &g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func scanFunctionalPermission(row pgx.Row) (*entity.FunctionalPermission, error) {
	p := &entity.FunctionalPermission{}
	err := row.Scan(&p.ID, &p.GroupID, &p.FunctionCode, &p.Action, &p.Allowed, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func scanOverride(row pgx.Row) (*entity.UserPermissionOverride, error) {
	o := &entity.UserPermissionOverride{}
	err := row.Scan(
		&o.ID, &o.UserID, &o.FunctionCode, &o.Action, &o.Allowed,
		&o.AssignedBy, &o.AssignedAt,
	)
	if err != nil {
		return nil, err
	}
	return o, nil
}

func duplicateGroupCodeError(kind, code string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && strings.Contains(pgErr.ConstraintName, "group_code") {
		return fmt.Errorf("%s group code %s already exists", kind, code)
	}
	return err
}

// ── Vòng đời nhóm chức năng (FunctionalGroupLifecycleRepository) ──────────────

// CreateFunctionalGroup chèn nhóm mới. group_code phải duy nhất.
func (r *PgPermissionRepository) CreateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	const query = `INSERT INTO functional_groups (` + groupColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		RETURNING ` + groupColumns
	saved, err := scanFunctionalGroup(r.pool.QueryRow(ctx, query,
		group.ID, group.GroupCode, group.GroupName, group.Description, group.Status,
		group.MakerID, group.CheckerID, group.ApprovedAt, group.RejectedAt,
		group.CreatedAt, group.UpdatedAt, group.VersionID,
	))
	if err != nil {
		return duplicateGroupCodeError("functional", group.GroupCode, err)
	}
	*group = *saved
	return nil
}

// UpdateFunctionalGroup ghi đè nhóm và tăng version_id, giống RAM.
func (r *PgPermissionRepository) UpdateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	const query = `UPDATE functional_groups SET
			group_name=$2, description=$3, status=$4, maker_id=$5, checker_id=$6,
			approved_at=$7, rejected_at=$8, updated_at=$9, version_id=version_id+1
		WHERE id=$1
		RETURNING ` + groupColumns
	saved, err := scanFunctionalGroup(r.pool.QueryRow(ctx, query,
		group.ID, group.GroupName, group.Description, group.Status, group.MakerID,
		group.CheckerID, group.ApprovedAt, group.RejectedAt, group.UpdatedAt,
	))
	if isNotFound(err) {
		return fmt.Errorf("functional group %s not found", group.ID)
	}
	if err != nil {
		return duplicateGroupCodeError("functional", group.GroupCode, err)
	}
	*group = *saved
	return nil
}

func (r *PgPermissionRepository) ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	const query = `UPDATE functional_groups SET
			status=$2, checker_id=$3, approved_at=$4, updated_at=$4, version_id=version_id+1
		WHERE id=$1
		RETURNING ` + groupColumns
	now := time.Now().UTC()
	if _, err := scanFunctionalGroup(r.pool.QueryRow(ctx, query, id, entity.StatusActive, checkerID, now)); err != nil {
		if isNotFound(err) {
			return fmt.Errorf("functional group %s not found", id)
		}
		return err
	}
	return nil
}

func (r *PgPermissionRepository) RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	const query = `UPDATE functional_groups SET
			status=$2, checker_id=$3, rejected_at=$4, updated_at=$4, version_id=version_id+1
		WHERE id=$1
		RETURNING ` + groupColumns
	now := time.Now().UTC()
	if _, err := scanFunctionalGroup(r.pool.QueryRow(ctx, query, id, entity.StatusRejected, checkerID, now)); err != nil {
		if isNotFound(err) {
			return fmt.Errorf("functional group %s not found", id)
		}
		return err
	}
	return nil
}

func (r *PgPermissionRepository) DeleteFunctionalGroup(ctx context.Context, id string) error {
	// functional_permissions và user_functional_groups cascade theo FK.
	tag, err := r.pool.Exec(ctx, `DELETE FROM functional_groups WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("functional group %s not found", id)
	}
	return nil
}

// ── Phân quyền theo nhóm (FunctionalGroupPermissionRepository) ────────────────

// SetGroupPermissions thay toàn bộ quyền của nhóm trong một transaction.
func (r *PgPermissionRepository) SetGroupPermissions(ctx context.Context, groupID string, perms []entity.FunctionalPermission) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureFunctionalGroup(ctx, tx, groupID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM functional_permissions WHERE group_id=$1`, groupID); err != nil {
		return err
	}
	for _, p := range perms {
		if err := insertFunctionalPermission(ctx, tx, groupID, p); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func insertFunctionalPermission(ctx context.Context, q pgQuerier, groupID string, p entity.FunctionalPermission) error {
	id := p.ID
	if id == "" {
		id = fmt.Sprintf("fp_%s_%s_%s", groupID, p.FunctionCode, p.Action)
	}
	owner := p.GroupID
	if owner == "" {
		owner = groupID
	}
	createdAt := p.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := q.Exec(ctx, `INSERT INTO functional_permissions(id, group_id, function_code, action, allowed, created_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (group_id, function_code, action) DO UPDATE SET allowed=EXCLUDED.allowed`,
		id, owner, p.FunctionCode, p.Action, p.Allowed, createdAt)
	return err
}

// GetGroupPermissions trả về mảng rỗng khi nhóm chưa có quyền nào (không lỗi).
func (r *PgPermissionRepository) GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+funcPermColumns+`
		FROM functional_permissions WHERE group_id=$1
		ORDER BY function_code ASC, action ASC`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	perms := make([]entity.FunctionalPermission, 0)
	for rows.Next() {
		p, err := scanFunctionalPermission(rows)
		if err != nil {
			return nil, err
		}
		perms = append(perms, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return perms, nil
}

// ── Ghi đè quyền cá nhân (UserOverrideRepository) ────────────────────────────

func (r *PgPermissionRepository) SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureUser(ctx, tx, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_permissions WHERE user_id=$1`, userID); err != nil {
		return err
	}
	for _, o := range overrides {
		id := o.ID
		if id == "" {
			id = fmt.Sprintf("upo_%s_%s_%s", userID, o.FunctionCode, o.Action)
		}
		assignedAt := o.AssignedAt
		if assignedAt.IsZero() {
			assignedAt = time.Now().UTC()
		}
		if _, err := tx.Exec(ctx, `INSERT INTO user_permissions(id, user_id, function_code, action, allowed, assigned_by, assigned_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (user_id, function_code, action) DO UPDATE SET
				allowed=EXCLUDED.allowed, assigned_by=EXCLUDED.assigned_by, assigned_at=EXCLUDED.assigned_at`,
			id, userID, o.FunctionCode, o.Action, o.Allowed, o.AssignedBy, assignedAt); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PgPermissionRepository) GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+overrideColumns+`
		FROM user_permissions WHERE user_id=$1
		ORDER BY function_code ASC, action ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	overrides := make([]entity.UserPermissionOverride, 0)
	for rows.Next() {
		o, err := scanOverride(rows)
		if err != nil {
			return nil, err
		}
		overrides = append(overrides, *o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return overrides, nil
}

// ── Quyền hiệu lực và ma trận (PermissionMatrixRepository) ──────────────────

// GetEffectivePermissions gộp quyền của các nhóm ACTIVE với override cá nhân.
// Override thắng nhóm, đúng như entity.ComputeEffectivePermissions.
func (r *PgPermissionRepository) GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error) {
	if err := ensureUser(ctx, r.pool, userID); err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `SELECT `+qualifiedColumns("p.", funcPermColumns)+`
		FROM functional_permissions p
		JOIN functional_groups g ON g.id = p.group_id
		JOIN user_functional_groups m ON m.functional_group_id = g.id
		WHERE m.user_id=$1 AND g.status=$2`, userID, entity.StatusActive)
	if err != nil {
		return nil, err
	}
	groupPerms := make([]entity.FunctionalPermission, 0)
	for rows.Next() {
		p, err := scanFunctionalPermission(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		groupPerms = append(groupPerms, *p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	overrideRows, err := r.pool.Query(ctx, `SELECT `+overrideColumns+`
		FROM user_permissions WHERE user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	overrides := make([]entity.UserPermissionOverride, 0)
	for overrideRows.Next() {
		o, err := scanOverride(overrideRows)
		if err != nil {
			overrideRows.Close()
			return nil, err
		}
		overrides = append(overrides, *o)
	}
	if err := overrideRows.Err(); err != nil {
		overrideRows.Close()
		return nil, err
	}
	overrideRows.Close()

	return entity.ComputeEffectivePermissions(userID, groupPerms, overrides), nil
}

// matrixFunctions và matrixActions là lưới cố định 7×7 mà RAM dựng.
// Thứ tự phải giữ nguyên để ma trận hai backend giống nhau.
var matrixFunctions = []string{
	entity.FuncCustomerMgmt,
	entity.FuncCashMgmt,
	entity.FuncOrderMgmt,
	entity.FuncRiskMgmt,
	entity.FuncAdmin,
	entity.FuncReconciliation,
	entity.FuncSystem,
}

var matrixActions = []string{
	entity.PermActionView,
	entity.PermActionCreate,
	entity.PermActionEdit,
	entity.PermActionDelete,
	entity.PermActionApprove,
	entity.PermActionReject,
	entity.PermActionExport,
}

// GetPermissionMatrix dựng ma trận cho USER (từ quyền hiệu lực) hoặc cho GROUP
// (từ quyền gán trực tiếp). Phải truyền userID hoặc groupID, không truyền cả hai.
func (r *PgPermissionRepository) GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error) {
	matrix := &entity.PermissionMatrix{Rows: make(map[string]entity.PermissionMatrixRow)}

	switch {
	case userID != "":
		matrix.TargetType = "USER"
		matrix.TargetID = userID
		eff, err := r.GetEffectivePermissions(ctx, userID)
		if err != nil {
			return nil, err
		}
		for _, fn := range matrixFunctions {
			row := entity.PermissionMatrixRow{FunctionCode: fn, Actions: make(map[string]entity.PermissionMatrixCell)}
			for _, act := range matrixActions {
				cell := entity.PermissionMatrixCell{
					FunctionCode: fn, Action: act, Allowed: false, Source: "NONE",
				}
				if fnMap, ok := eff[fn]; ok {
					if effCell, ok := fnMap[act]; ok {
						cell.Allowed = effCell.Allowed
						cell.Source = effCell.Source
						cell.GroupID = effCell.GroupID
					}
				}
				row.Actions[act] = cell
			}
			matrix.Rows[fn] = row
		}
		return matrix, nil

	case groupID != "":
		matrix.TargetType = "GROUP"
		matrix.TargetID = groupID
		perms, err := r.GetGroupPermissions(ctx, groupID)
		if err != nil {
			return nil, err
		}
		allowed := make(map[string]map[string]bool)
		for _, p := range perms {
			if _, ok := allowed[p.FunctionCode]; !ok {
				allowed[p.FunctionCode] = make(map[string]bool)
			}
			allowed[p.FunctionCode][p.Action] = p.Allowed
		}
		for _, fn := range matrixFunctions {
			row := entity.PermissionMatrixRow{FunctionCode: fn, Actions: make(map[string]entity.PermissionMatrixCell)}
			for _, act := range matrixActions {
				cell := entity.PermissionMatrixCell{
					FunctionCode: fn, Action: act, Allowed: false,
					Source: entity.PermSourceGroup, GroupID: groupID,
				}
				if actMap, ok := allowed[fn]; ok {
					if v, ok := actMap[act]; ok {
						cell.Allowed = v
					}
				}
				row.Actions[act] = cell
			}
			matrix.Rows[fn] = row
		}
		return matrix, nil
	}

	return nil, fmt.Errorf("must specify either groupID or userID")
}
