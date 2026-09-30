package persistence

import (
	"context"
	"fmt"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

// PermissionRepository định nghĩa interface quản lý lưu trữ dữ liệu phân quyền
type PermissionRepository interface {
	// Functional Groups (Nhóm quyền chức năng)
	CreateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error
	UpdateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error
	GetFunctionalGroupByID(ctx context.Context, id string) (*entity.FunctionalGroup, error)
	GetFunctionalGroupByCode(ctx context.Context, code string) (*entity.FunctionalGroup, error)
	ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error)
	ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error
	RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error
	DeleteFunctionalGroup(ctx context.Context, id string) error

	// Functional Permissions (Quyền của nhóm)
	SetGroupPermissions(ctx context.Context, groupID string, perms []entity.FunctionalPermission) error
	GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error)

	// Careby Groups (Nhóm Careby)
	CreateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error
	UpdateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error
	GetCarebyGroupByID(ctx context.Context, id string) (*entity.CarebyGroup, error)
	GetCarebyGroupByCode(ctx context.Context, code string) (*entity.CarebyGroup, error)
	ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error)
	DeleteCarebyGroup(ctx context.Context, id string) error

	// Users (Người sử dụng)
	CreateUser(ctx context.Context, user *entity.BackofficeUser) error
	UpdateUser(ctx context.Context, user *entity.BackofficeUser) error
	DeleteUser(ctx context.Context, id string) error
	GetUserByID(ctx context.Context, id string) (*entity.BackofficeUser, error)
	GetUserByUsername(ctx context.Context, username string) (*entity.BackofficeUser, error)
	ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error)

	// User-Group Assignments
	AssignUsersToFunctionalGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error
	AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error
	GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error)
	GetFunctionalGroupUserIDs(ctx context.Context, groupID string) ([]string, error)

	AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error
	AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error
	GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error)
	GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error)

	// Permission Overrides
	SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride) error
	GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error)

	// Effective Permissions & Matrix
	GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error)
	GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error)
}

// InMemPermissionRepository triển khai PermissionRepository lưu trữ trong bộ nhớ cho testing & production
type InMemPermissionRepository struct {
	mu sync.RWMutex

	funcGroups     map[string]*entity.FunctionalGroup       // id -> group
	funcGroupCodes map[string]string                        // code -> id
	funcPerms      map[string][]entity.FunctionalPermission // group_id -> []perms

	carebyGroups     map[string]*entity.CarebyGroup // id -> group
	carebyGroupCodes map[string]string              // code -> id

	users         map[string]*entity.BackofficeUser // id -> user
	userUsernames map[string]string                 // username -> id

	userFuncGroups   map[string]map[string]entity.UserFunctionalGroup // user_id -> group_id -> mapping
	userCarebyGroups map[string]map[string]entity.UserCarebyGroup     // user_id -> group_id -> mapping

	userOverrides map[string][]entity.UserPermissionOverride // user_id -> []override
}

func NewInMemPermissionRepository() *InMemPermissionRepository {
	return &InMemPermissionRepository{
		funcGroups:       make(map[string]*entity.FunctionalGroup),
		funcGroupCodes:   make(map[string]string),
		funcPerms:        make(map[string][]entity.FunctionalPermission),
		carebyGroups:     make(map[string]*entity.CarebyGroup),
		carebyGroupCodes: make(map[string]string),
		users:            make(map[string]*entity.BackofficeUser),
		userUsernames:    make(map[string]string),
		userFuncGroups:   make(map[string]map[string]entity.UserFunctionalGroup),
		userCarebyGroups: make(map[string]map[string]entity.UserCarebyGroup),
		userOverrides:    make(map[string][]entity.UserPermissionOverride),
	}
}

// Implement Functional Groups
func (r *InMemPermissionRepository) CreateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.funcGroupCodes[group.GroupCode]; exists {
		return fmt.Errorf("functional group code %s already exists", group.GroupCode)
	}
	r.funcGroups[group.ID] = group
	r.funcGroupCodes[group.GroupCode] = group.ID
	return nil
}

func (r *InMemPermissionRepository) UpdateFunctionalGroup(ctx context.Context, group *entity.FunctionalGroup) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.funcGroups[group.ID]
	if !exists {
		return fmt.Errorf("functional group %s not found", group.ID)
	}
	group.VersionID = existing.VersionID + 1
	r.funcGroups[group.ID] = group
	return nil
}

func (r *InMemPermissionRepository) GetFunctionalGroupByID(ctx context.Context, id string) (*entity.FunctionalGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	group, exists := r.funcGroups[id]
	if !exists {
		return nil, fmt.Errorf("functional group %s not found", id)
	}
	return group, nil
}

func (r *InMemPermissionRepository) GetFunctionalGroupByCode(ctx context.Context, code string) (*entity.FunctionalGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.funcGroupCodes[code]
	if !exists {
		return nil, fmt.Errorf("functional group code %s not found", code)
	}
	return r.funcGroups[id], nil
}

func (r *InMemPermissionRepository) ListFunctionalGroups(ctx context.Context) ([]*entity.FunctionalGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.FunctionalGroup, 0, len(r.funcGroups))
	for _, g := range r.funcGroups {
		list = append(list, g)
	}
	return list, nil
}

func (r *InMemPermissionRepository) ApproveFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	g, exists := r.funcGroups[id]
	if !exists {
		return fmt.Errorf("functional group %s not found", id)
	}
	now := time.Now().UTC()
	g.Status = entity.StatusActive
	g.CheckerID = &checkerID
	g.ApprovedAt = &now
	g.UpdatedAt = now
	g.VersionID++
	return nil
}

func (r *InMemPermissionRepository) RejectFunctionalGroup(ctx context.Context, id string, checkerID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	g, exists := r.funcGroups[id]
	if !exists {
		return fmt.Errorf("functional group %s not found", id)
	}
	now := time.Now().UTC()
	g.Status = entity.StatusRejected
	g.CheckerID = &checkerID
	g.RejectedAt = &now
	g.UpdatedAt = now
	g.VersionID++
	return nil
}

func (r *InMemPermissionRepository) DeleteFunctionalGroup(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	g, exists := r.funcGroups[id]
	if !exists {
		return fmt.Errorf("functional group %s not found", id)
	}
	delete(r.funcGroupCodes, g.GroupCode)
	delete(r.funcGroups, id)
	delete(r.funcPerms, id)
	return nil
}

// Functional Permissions
func (r *InMemPermissionRepository) SetGroupPermissions(ctx context.Context, groupID string, perms []entity.FunctionalPermission) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.funcGroups[groupID]; !exists {
		return fmt.Errorf("functional group %s not found", groupID)
	}
	r.funcPerms[groupID] = perms
	return nil
}

func (r *InMemPermissionRepository) GetGroupPermissions(ctx context.Context, groupID string) ([]entity.FunctionalPermission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	perms, exists := r.funcPerms[groupID]
	if !exists {
		return []entity.FunctionalPermission{}, nil
	}
	return perms, nil
}

// Careby Groups
func (r *InMemPermissionRepository) CreateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.carebyGroupCodes[group.GroupCode]; exists {
		return fmt.Errorf("careby group code %s already exists", group.GroupCode)
	}
	r.carebyGroups[group.ID] = group
	r.carebyGroupCodes[group.GroupCode] = group.ID
	return nil
}

func (r *InMemPermissionRepository) UpdateCarebyGroup(ctx context.Context, group *entity.CarebyGroup) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.carebyGroups[group.ID]; !exists {
		return fmt.Errorf("careby group %s not found", group.ID)
	}
	r.carebyGroups[group.ID] = group
	return nil
}

func (r *InMemPermissionRepository) GetCarebyGroupByID(ctx context.Context, id string) (*entity.CarebyGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	g, exists := r.carebyGroups[id]
	if !exists {
		return nil, fmt.Errorf("careby group %s not found", id)
	}
	return g, nil
}

func (r *InMemPermissionRepository) GetCarebyGroupByCode(ctx context.Context, code string) (*entity.CarebyGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.carebyGroupCodes[code]
	if !exists {
		return nil, fmt.Errorf("careby group code %s not found", code)
	}
	return r.carebyGroups[id], nil
}

func (r *InMemPermissionRepository) ListCarebyGroups(ctx context.Context) ([]*entity.CarebyGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.CarebyGroup, 0, len(r.carebyGroups))
	for _, g := range r.carebyGroups {
		list = append(list, g)
	}
	return list, nil
}

func (r *InMemPermissionRepository) DeleteCarebyGroup(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	g, exists := r.carebyGroups[id]
	if !exists {
		return fmt.Errorf("careby group %s not found", id)
	}
	delete(r.carebyGroupCodes, g.GroupCode)
	delete(r.carebyGroups, id)
	return nil
}

// Users
func (r *InMemPermissionRepository) CreateUser(ctx context.Context, user *entity.BackofficeUser) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.userUsernames[user.Username]; exists {
		return fmt.Errorf("username %s already exists", user.Username)
	}
	r.users[user.ID] = user
	r.userUsernames[user.Username] = user.ID
	return nil
}

func (r *InMemPermissionRepository) UpdateUser(ctx context.Context, user *entity.BackofficeUser) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	existing, exists := r.users[user.ID]
	if !exists {
		return fmt.Errorf("user %s not found", user.ID)
	}
	// Giữ index username đúng khi đổi username; username mới trùng người khác → lỗi.
	if user.Username != existing.Username {
		if otherID, taken := r.userUsernames[user.Username]; taken && otherID != user.ID {
			return fmt.Errorf("username %s already exists", user.Username)
		}
		delete(r.userUsernames, existing.Username)
		r.userUsernames[user.Username] = user.ID
	}
	r.users[user.ID] = user
	return nil
}

func (r *InMemPermissionRepository) DeleteUser(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	u, exists := r.users[id]
	if !exists {
		return fmt.Errorf("user %s not found", id)
	}
	delete(r.userUsernames, u.Username)
	delete(r.users, id)
	delete(r.userFuncGroups, id)
	delete(r.userCarebyGroups, id)
	delete(r.userOverrides, id)
	return nil
}

func (r *InMemPermissionRepository) GetUserByID(ctx context.Context, id string) (*entity.BackofficeUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	u, exists := r.users[id]
	if !exists {
		return nil, fmt.Errorf("user %s not found", id)
	}
	return u, nil
}

func (r *InMemPermissionRepository) GetUserByUsername(ctx context.Context, username string) (*entity.BackofficeUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.userUsernames[username]
	if !exists {
		return nil, fmt.Errorf("username %s not found", username)
	}
	return r.users[id], nil
}

func (r *InMemPermissionRepository) ListUsers(ctx context.Context) ([]*entity.BackofficeUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.BackofficeUser, 0, len(r.users))
	for _, u := range r.users {
		list = append(list, u)
	}
	return list, nil
}

// User-Group Assignments
func (r *InMemPermissionRepository) AssignUsersToFunctionalGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.funcGroups[groupID]; !exists {
		return fmt.Errorf("functional group %s not found", groupID)
	}

	for _, uid := range userIDs {
		if _, exists := r.users[uid]; !exists {
			continue
		}
		if _, ok := r.userFuncGroups[uid]; !ok {
			r.userFuncGroups[uid] = make(map[string]entity.UserFunctionalGroup)
		}
		r.userFuncGroups[uid][groupID] = entity.UserFunctionalGroup{
			ID:                fmt.Sprintf("ufg_%s_%s", uid, groupID),
			UserID:            uid,
			FunctionalGroupID: groupID,
			AssignedBy:        assignedBy,
			AssignedAt:        time.Now().UTC(),
		}
	}
	return nil
}

func (r *InMemPermissionRepository) AssignFunctionalGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[userID]; !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	// Reset groups for user
	r.userFuncGroups[userID] = make(map[string]entity.UserFunctionalGroup)
	for _, gid := range groupIDs {
		if _, exists := r.funcGroups[gid]; !exists {
			continue
		}
		r.userFuncGroups[userID][gid] = entity.UserFunctionalGroup{
			ID:                fmt.Sprintf("ufg_%s_%s", userID, gid),
			UserID:            userID,
			FunctionalGroupID: gid,
			AssignedBy:        assignedBy,
			AssignedAt:        time.Now().UTC(),
		}
	}
	return nil
}

func (r *InMemPermissionRepository) GetUserFunctionalGroups(ctx context.Context, userID string) ([]*entity.FunctionalGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	groupsMap, ok := r.userFuncGroups[userID]
	if !ok {
		return []*entity.FunctionalGroup{}, nil
	}

	list := make([]*entity.FunctionalGroup, 0, len(groupsMap))
	for gid := range groupsMap {
		if g, exists := r.funcGroups[gid]; exists {
			list = append(list, g)
		}
	}
	return list, nil
}

func (r *InMemPermissionRepository) GetFunctionalGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userIDs := make([]string, 0)
	for uid, groups := range r.userFuncGroups {
		if _, ok := groups[groupID]; ok {
			userIDs = append(userIDs, uid)
		}
	}
	return userIDs, nil
}

func (r *InMemPermissionRepository) AssignUsersToCarebyGroup(ctx context.Context, groupID string, userIDs []string, assignedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.carebyGroups[groupID]; !exists {
		return fmt.Errorf("careby group %s not found", groupID)
	}

	for _, uid := range userIDs {
		if _, exists := r.users[uid]; !exists {
			continue
		}
		if _, ok := r.userCarebyGroups[uid]; !ok {
			r.userCarebyGroups[uid] = make(map[string]entity.UserCarebyGroup)
		}
		r.userCarebyGroups[uid][groupID] = entity.UserCarebyGroup{
			ID:            fmt.Sprintf("ucg_%s_%s", uid, groupID),
			UserID:        uid,
			CarebyGroupID: groupID,
			AssignedBy:    assignedBy,
			AssignedAt:    time.Now().UTC(),
		}
	}
	return nil
}

func (r *InMemPermissionRepository) AssignCarebyGroupsToUser(ctx context.Context, userID string, groupIDs []string, assignedBy string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[userID]; !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	r.userCarebyGroups[userID] = make(map[string]entity.UserCarebyGroup)
	for _, gid := range groupIDs {
		if _, exists := r.carebyGroups[gid]; !exists {
			continue
		}
		r.userCarebyGroups[userID][gid] = entity.UserCarebyGroup{
			ID:            fmt.Sprintf("ucg_%s_%s", userID, gid),
			UserID:        userID,
			CarebyGroupID: gid,
			AssignedBy:    assignedBy,
			AssignedAt:    time.Now().UTC(),
		}
	}
	return nil
}

func (r *InMemPermissionRepository) GetUserCarebyGroups(ctx context.Context, userID string) ([]*entity.CarebyGroup, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	groupsMap, ok := r.userCarebyGroups[userID]
	if !ok {
		return []*entity.CarebyGroup{}, nil
	}

	list := make([]*entity.CarebyGroup, 0, len(groupsMap))
	for gid := range groupsMap {
		if g, exists := r.carebyGroups[gid]; exists {
			list = append(list, g)
		}
	}
	return list, nil
}

func (r *InMemPermissionRepository) GetCarebyGroupUserIDs(ctx context.Context, groupID string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userIDs := make([]string, 0)
	for uid, groups := range r.userCarebyGroups {
		if _, ok := groups[groupID]; ok {
			userIDs = append(userIDs, uid)
		}
	}
	return userIDs, nil
}

// Permission Overrides
func (r *InMemPermissionRepository) SetUserPermissionOverrides(ctx context.Context, userID string, overrides []entity.UserPermissionOverride) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.users[userID]; !exists {
		return fmt.Errorf("user %s not found", userID)
	}
	r.userOverrides[userID] = overrides
	return nil
}

func (r *InMemPermissionRepository) GetUserPermissionOverrides(ctx context.Context, userID string) ([]entity.UserPermissionOverride, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ov, exists := r.userOverrides[userID]
	if !exists {
		return []entity.UserPermissionOverride{}, nil
	}
	return ov, nil
}

// Effective Permissions & Matrix
func (r *InMemPermissionRepository) GetEffectivePermissions(ctx context.Context, userID string) (map[string]map[string]entity.EffectivePermission, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if _, exists := r.users[userID]; !exists {
		return nil, fmt.Errorf("user %s not found", userID)
	}

	// 1. Get User's Active Functional Groups
	allGroupPerms := make([]entity.FunctionalPermission, 0)
	if groupsMap, ok := r.userFuncGroups[userID]; ok {
		for gid := range groupsMap {
			if g, exists := r.funcGroups[gid]; exists && g.Status == entity.StatusActive {
				if perms, ok := r.funcPerms[gid]; ok {
					allGroupPerms = append(allGroupPerms, perms...)
				}
			}
		}
	}

	// 2. Get User Overrides
	overrides := r.userOverrides[userID]

	// 3. Compute
	eff := entity.ComputeEffectivePermissions(userID, allGroupPerms, overrides)
	return eff, nil
}

func (r *InMemPermissionRepository) GetPermissionMatrix(ctx context.Context, groupID string, userID string) (*entity.PermissionMatrix, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	functions := []string{
		entity.FuncCustomerMgmt,
		entity.FuncCashMgmt,
		entity.FuncOrderMgmt,
		entity.FuncRiskMgmt,
		entity.FuncAdmin,
		entity.FuncReconciliation,
		entity.FuncSystem,
	}

	actions := []string{
		entity.PermActionView,
		entity.PermActionCreate,
		entity.PermActionEdit,
		entity.PermActionDelete,
		entity.PermActionApprove,
		entity.PermActionReject,
		entity.PermActionExport,
	}

	matrix := &entity.PermissionMatrix{
		Rows: make(map[string]entity.PermissionMatrixRow),
	}

	if userID != "" {
		matrix.TargetType = "USER"
		matrix.TargetID = userID

		// Get effective permissions
		effMap, err := r.GetEffectivePermissions(ctx, userID)
		if err != nil {
			return nil, err
		}

		for _, fn := range functions {
			row := entity.PermissionMatrixRow{
				FunctionCode: fn,
				Actions:      make(map[string]entity.PermissionMatrixCell),
			}
			for _, act := range actions {
				cell := entity.PermissionMatrixCell{
					FunctionCode: fn,
					Action:       act,
					Allowed:      false,
					Source:       "NONE",
				}
				if fnMap, hasFn := effMap[fn]; hasFn {
					if effCell, hasAct := fnMap[act]; hasAct {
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
	}

	if groupID != "" {
		matrix.TargetType = "GROUP"
		matrix.TargetID = groupID

		perms := r.funcPerms[groupID]
		permMap := make(map[string]map[string]bool)
		for _, p := range perms {
			if _, ok := permMap[p.FunctionCode]; !ok {
				permMap[p.FunctionCode] = make(map[string]bool)
			}
			permMap[p.FunctionCode][p.Action] = p.Allowed
		}

		for _, fn := range functions {
			row := entity.PermissionMatrixRow{
				FunctionCode: fn,
				Actions:      make(map[string]entity.PermissionMatrixCell),
			}
			for _, act := range actions {
				cell := entity.PermissionMatrixCell{
					FunctionCode: fn,
					Action:       act,
					Allowed:      false,
					Source:       entity.PermSourceGroup,
					GroupID:      groupID,
				}
				if fnMap, hasFn := permMap[fn]; hasFn {
					if allowed, hasAct := fnMap[act]; hasAct {
						cell.Allowed = allowed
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
