package persistence

import (
	"context"
	"errors"
	"testing"

	"fcom-trading-platform/internal/domain/entity"
)

type failingUserAggregate struct {
	UserAggregate
	err error
}

func (f failingUserAggregate) ListUsers(_ context.Context) ([]*entity.BackofficeUser, error) {
	return nil, f.err
}

func TestCompositePermissionRepositoryDelegation(t *testing.T) {
	wantErr := errors.New("postgres unavailable")
	repo := NewCompositePermissionRepository(
		failingUserAggregate{err: wantErr},
		NewInMemPermissionRepository(),
	)
	if _, err := repo.ListUsers(context.Background()); !errors.Is(err, wantErr) {
		t.Fatalf("ListUsers error = %v, want %v", err, wantErr)
	}

	careby := &entity.CarebyGroup{
		ID:        "cg_composite",
		GroupCode: "CG_COMPOSITE",
		GroupName: "Careby composite",
		Status:    entity.StatusActive,
		MakerID:   "tester",
	}
	if err := repo.CreateCarebyGroup(context.Background(), careby); err != nil {
		t.Fatalf("CreateCarebyGroup error: %v", err)
	}
	got, err := repo.GetCarebyGroupByID(context.Background(), careby.ID)
	if err != nil {
		t.Fatalf("GetCarebyGroupByID error: %v", err)
	}
	if got.GroupCode != careby.GroupCode {
		t.Fatalf("GetCarebyGroupByID code = %q, want %q", got.GroupCode, careby.GroupCode)
	}
}
