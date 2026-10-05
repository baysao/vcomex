package system_admin_test

import (
	"context"
	"testing"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/usecase/system_admin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSystemAdminService_BranchMakerChecker(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	svc := system_admin.NewSystemAdminService(repo, nil)
	ctx := context.Background()

	// 1. Non-admin create fails
	branchReq := &entity.Branch{
		BranchCode: "DN",
		BranchName: "Chi nhánh Đà Nẵng",
		Address:    "123 Nguyen Van Linh, Da Nang",
		Phone:      "02363888999",
		Email:      "danang@fcom.com.vn",
		MakerID:    "MAKER01",
	}
	err := svc.CreateBranch(ctx, "ROLE_USER", branchReq)
	assert.Equal(t, system_admin.ErrUnauthorized, err)

	// 2. Admin create succeeds (PENDING_APPROVAL)
	err = svc.CreateBranch(ctx, string(entity.UserRoleAdmin), branchReq)
	require.NoError(t, err)

	branches, err := svc.ListBranches(ctx)
	require.NoError(t, err)
	assert.Len(t, branches, 1)
	assert.Equal(t, entity.BranchStatusPending, branches[0].Status)

	// 3. Same user approval fails (SoD rule)
	err = svc.ApproveBranch(ctx, string(entity.UserRoleAdmin), branches[0].ID, "MAKER01")
	assert.Equal(t, system_admin.ErrMakerCheckerSame, err)

	// 4. Different checker approves
	err = svc.ApproveBranch(ctx, string(entity.UserRoleAdmin), branches[0].ID, "CHECKER01")
	require.NoError(t, err)

	approvedBranch, err := repo.GetBranchByID(ctx, branches[0].ID)
	require.NoError(t, err)
	assert.Equal(t, entity.BranchStatusActive, approvedBranch.Status)
	assert.Equal(t, "CHECKER01", *approvedBranch.CheckerID)
}

func TestSystemAdminService_CalendarAndTemplates(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	svc := system_admin.NewSystemAdminService(repo, nil)
	ctx := context.Background()

	// Calendar
	cal := &entity.TradingCalendar{
		CalendarDate: "2026-01-01",
		IsHoliday:    true,
		HolidayName:  "Tết Dương Lịch",
		MarketHours: []entity.MarketHours{
			{ExchangeCode: "CBOT", IsOpen: false},
			{ExchangeCode: "CME", IsOpen: false},
		},
		MakerID: "ADMIN1",
	}
	err := svc.SaveCalendarDate(ctx, string(entity.UserRoleAdmin), cal)
	require.NoError(t, err)

	cals, err := svc.ListCalendarDates(ctx, "2026-01-01", "2026-01-01")
	require.NoError(t, err)
	assert.Len(t, cals, 1)

	// Template
	tmpl := &entity.MessageTemplate{
		TemplateCode: "EOD_SUMMARY_EMAIL",
		TemplateName: "Báo cáo Tổng kết Cuối ngày Email",
		Channel:      entity.TemplateChannelEmail,
		Subject:      "FCOM - Báo cáo EOD ngày {{date}}",
		Content:      "Kính gửi {{customer_name}}, tổng dư tiền EOD của quý khách là {{cash}} VND.",
		MakerID:      "ADMIN1",
	}
	err = svc.SaveTemplate(ctx, string(entity.UserRoleAdmin), tmpl)
	require.NoError(t, err)

	rendered, err := svc.RenderTemplate(ctx, "EOD_SUMMARY_EMAIL", map[string]string{
		"date":          "2026-09-25",
		"customer_name": "Nguyen Van A",
		"cash":          "1,500,000,000",
	})
	require.NoError(t, err)
	assert.Equal(t, "Kính gửi Nguyen Van A, tổng dư tiền EOD của quý khách là 1,500,000,000 VND.", rendered)
}

func TestSystemAdminService_SessionManagement(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	svc := system_admin.NewSystemAdminService(repo, nil)
	ctx := context.Background()

	sess1 := &entity.SystemSession{SessionID: "s1", UserID: "U001", UserRole: "ROLE_BROKER", IPAddress: "10.0.0.1", UserAgent: "Chrome"}
	sess2 := &entity.SystemSession{SessionID: "s2", UserID: "U001", UserRole: "ROLE_BROKER", IPAddress: "10.0.0.2", UserAgent: "Safari"}

	require.NoError(t, svc.CreateSession(ctx, sess1))
	require.NoError(t, svc.CreateSession(ctx, sess2))

	sessions, err := svc.ListSessions(ctx, string(entity.UserRoleAdmin), "ACTIVE")
	require.NoError(t, err)
	assert.Len(t, sessions, 2)

	// Kill all user sessions
	require.NoError(t, svc.KillAllUserSessions(ctx, string(entity.UserRoleAdmin), "U001", "ADMIN_SUPER"))

	sessionsAfter, err := svc.ListSessions(ctx, string(entity.UserRoleAdmin), "ACTIVE")
	require.NoError(t, err)
	assert.Len(t, sessionsAfter, 0)
}
