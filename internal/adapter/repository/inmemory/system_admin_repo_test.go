package inmemory_test

import (
	"context"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInMemorySystemAdminRepository_BranchOperations(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	ctx := context.Background()

	branch := &entity.Branch{
		ID:         "br-101",
		BranchCode: "HO",
		BranchName: "Hội Sở Chính",
		Address:    "100 Nguyen Hue, Q1, HCMC",
		Phone:      "02838221122",
		Email:      "ho@fcom.com.vn",
		Status:     entity.BranchStatusActive,
		MakerID:    "ADMIN1",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	// Create
	err := repo.CreateBranch(ctx, branch)
	require.NoError(t, err)

	// Get by ID & Code
	fetched, err := repo.GetBranchByID(ctx, "br-101")
	require.NoError(t, err)
	assert.Equal(t, "Hội Sở Chính", fetched.BranchName)

	byCode, err := repo.GetBranchByCode(ctx, "HO")
	require.NoError(t, err)
	assert.Equal(t, "br-101", byCode.ID)

	// List
	list, err := repo.ListBranches(ctx)
	require.NoError(t, err)
	assert.Len(t, list, 1)
}

func TestInMemorySystemAdminRepository_CalendarAndTemplates(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	ctx := context.Background()

	// Calendar
	cal := &entity.TradingCalendar{
		ID:           "cal-2026-09-02",
		CalendarDate: "2026-09-02",
		IsHoliday:    true,
		HolidayName:  "Quốc khánh 2/9",
		MakerID:      "ADMIN1",
	}
	err := repo.SaveCalendarDate(ctx, cal)
	require.NoError(t, err)

	gotCal, err := repo.GetCalendarDate(ctx, "2026-09-02")
	require.NoError(t, err)
	assert.True(t, gotCal.IsHoliday)

	// Template
	tmpl := &entity.MessageTemplate{
		ID:           "tmpl-01",
		TemplateCode: "MARGIN_CALL_SMS",
		TemplateName: "Cảnh báo Margin Call SMS",
		Channel:      entity.TemplateChannelSMS,
		Content:      "FCOM: TK {{sub_account}} bi Margin Call. Ti le AF: {{af_ratio}}%",
		Status:       "ACTIVE",
		MakerID:      "ADMIN1",
	}
	err = repo.SaveTemplate(ctx, tmpl)
	require.NoError(t, err)

	gotTmpl, err := repo.GetTemplateByCode(ctx, "MARGIN_CALL_SMS")
	require.NoError(t, err)
	rendered := gotTmpl.Render(map[string]string{
		"sub_account": "00010001-01",
		"af_ratio":    "75.5",
	})
	assert.Equal(t, "FCOM: TK 00010001-01 bi Margin Call. Ti le AF: 75.5%", rendered)
}

func TestInMemorySystemAdminRepository_Sessions(t *testing.T) {
	repo := inmemory.NewInMemorySystemAdminRepository()
	ctx := context.Background()

	sess := &entity.SystemSession{
		ID:        "s-1",
		SessionID: "sess-abc-123",
		UserID:    "USER101",
		UserRole:  "ROLE_BROKER",
		IPAddress: "192.168.1.50",
		UserAgent: "Mozilla/5.0",
		Status:    entity.SessionStatusActive,
		LoginAt:   time.Now(),
	}

	err := repo.SaveSession(ctx, sess)
	require.NoError(t, err)

	// Kill Session
	err = repo.KillSession(ctx, "sess-abc-123", "ADMIN01")
	require.NoError(t, err)

	killed, err := repo.GetSessionByID(ctx, "sess-abc-123")
	require.NoError(t, err)
	assert.Equal(t, entity.SessionStatusKilled, killed.Status)
	assert.Equal(t, "ADMIN01", *killed.KilledBy)
}
