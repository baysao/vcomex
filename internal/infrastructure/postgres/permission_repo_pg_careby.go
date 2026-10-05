package postgres

// 09-21: nhóm careby và mapping user-careby trên PostgreSQL.
// Trước 09-21 mọi method ở đây chỉ tồn tại trong RAM qua
// CompositePermissionRepository, nên restart là mất sạt nhóm careby và các
// quan hệ user↔careby.

import (
	"context"
	"fmt"

	"fcom-trading-platform/internal/domain/entity"
)

// ── Vòng đời nhóm careby (CarebyGroupRepository) ────────────────────────────

// CreateCarebyGroup chèn nhóm careby mới. group_code phải duy nhất.
func (r *PgPermissionRepository) CreateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	const query = `INSERT INTO careby_groups (` + carebyColumns + `)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING ` + carebyColumns
	saved, err := scanCarebyGroup(r.pool.QueryRow(ctx, query,
		group.ID, group.GroupCode, group.GroupName, group.Description, group.Status,
		group.MakerID, group.CheckerID, group.CreatedAt, group.UpdatedAt,
	))
	if err != nil {
		return duplicateGroupCodeError("careby", group.GroupCode, err)
	}
	*group = *saved
	return nil
}

// UpdateCarebyGroup ghi đè nhóm careby. careby_groups không có version_id nên
// không tăng phiên bản, đúng như RAM.
func (r *PgPermissionRepository) UpdateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	const query = `UPDATE careby_groups SET
			group_name=$2, description=$3, status=$4, maker_id=$5, checker_id=$6, updated_at=$7
		WHERE id=$1
		RETURNING ` + carebyColumns
	saved, err := scanCarebyGroup(r.pool.QueryRow(ctx, query,
		group.ID, group.GroupName, group.Description, group.Status,
		group.MakerID, group.CheckerID, group.UpdatedAt,
	))
	if isNotFound(err) {
		return fmt.Errorf("careby group %s not found", group.ID)
	}
	if err != nil {
		return err
	}
	*group = *saved
	return nil
}

func (r *PgPermissionRepository) GetCarebyGroupByID(ctx context.Context, id string) (*entity.CarebyGroup, error) {
	group, err := scanCarebyGroup(r.pool.QueryRow(ctx,
		`SELECT `+carebyColumns+` FROM careby_groups WHERE id=$1`, id))
	if isNotFound(err) {
		return nil, fmt.Errorf("careby group %s not found", id)
	}
	return group, err
}

func (r *PgPermissionRepository) GetCarebyGroupByCode(ctx context.Context, code string) (*entity.CarebyGroup, error) {
	group, err := scanCarebyGroup(r.pool.QueryRow(ctx,
		`SELECT `+carebyColumns+` FROM careby_groups WHERE group_code=$1`, code))
	if isNotFound(err) {
		return nil, fmt.Errorf("careby group code %s not found", code)
	}
	return group, err
}

func (r *PgPermissionRepository) ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+carebyColumns+` FROM careby_groups ORDER BY group_code ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]*entity.CarebyGroup, 0)
	for rows.Next() {
		group, err := scanCarebyGroup(rows)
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

func (r *PgPermissionRepository) DeleteCarebyGroup(ctx context.Context, id string) error {
	// user_careby_groups cascade theo FK.
	tag, err := r.pool.Exec(ctx, `DELETE FROM careby_groups WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("careby group %s not found", id)
	}
	return nil
}

// ── Mapping user-careby (CarebyAssignmentRepository) ────────────────────────

func ensureCarebyGroup(ctx context.Context, q pgQuerier, groupID string) error {
	var exists bool
	if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM careby_groups WHERE id=$1)`, groupID).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("careby group %s not found", groupID)
	}
	return nil
}

func insertUserCarebyGroup(ctx context.Context, q pgQuerier, userID, groupID, assignedBy string) error {
	_, err := q.Exec(ctx, `INSERT INTO user_careby_groups(id, user_id, careby_group_id, assigned_by)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (user_id, careby_group_id) DO UPDATE SET assigned_by=EXCLUDED.assigned_by`,
		"ucg_"+userID+"_"+groupID, userID, groupID, assignedBy)
	return err
}

// AssignUsersToCarebyGroup gán nhiều user vào một nhóm trong transaction.
// User không tồn tại bị từ chối rõ ràng, cùng tiền lệ của
// AssignUsersToFunctionalGroup trong 09-17.
func (r *PgPermissionRepository) AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureCarebyGroup(ctx, tx, groupID); err != nil {
		return err
	}
	for _, userID := range userIDs {
		if err := ensureUser(ctx, tx, userID); err != nil {
			return err
		}
		if err := insertUserCarebyGroup(ctx, tx, userID, groupID, assignedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// AssignCarebyGroupsToUser thay thế toàn bộ nhóm careby của một user trong một
// transaction, kiểm tra tồn tại trước khi xóa để lỗi không để lại user mất
// hết nhóm.
func (r *PgPermissionRepository) AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := ensureUser(ctx, tx, userID); err != nil {
		return err
	}
	for _, groupID := range groupIDs {
		if err := ensureCarebyGroup(ctx, tx, groupID); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_careby_groups WHERE user_id=$1`, userID); err != nil {
		return err
	}
	for _, groupID := range groupIDs {
		if err := insertUserCarebyGroup(ctx, tx, userID, groupID, assignedBy); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *PgPermissionRepository) GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+qualifiedColumns("g.", carebyColumns)+`
		FROM careby_groups g
		JOIN user_careby_groups m ON m.careby_group_id = g.id
		WHERE m.user_id=$1
		ORDER BY g.group_code ASC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	groups := make([]*entity.CarebyGroup, 0)
	for rows.Next() {
		group, err := scanCarebyGroup(rows)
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

func (r *PgPermissionRepository) GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT u.id
		FROM backoffice_users u
		JOIN user_careby_groups m ON m.user_id = u.id
		WHERE m.careby_group_id=$1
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
