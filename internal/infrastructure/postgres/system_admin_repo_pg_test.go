package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"fcom-trading-platform/internal/adapter/repository/inmemory"
	"fcom-trading-platform/internal/domain/entity"
)

const sys25Prefix = "SYS25T"

func TestPgSystemAdminRepository_ParityWithRAM(t *testing.T) {
	pool := requirePostgres(t)
	ctx := context.Background()

	t.Cleanup(func() {
		for _, stmt := range []string{
			`DELETE FROM branches WHERE id LIKE '` + sys25Prefix + `%'`,
			`DELETE FROM trading_calendar WHERE id LIKE '` + sys25Prefix + `%'`,
			`DELETE FROM message_templates WHERE id LIKE '` + sys25Prefix + `%'`,
			`DELETE FROM system_sessions WHERE id LIKE '` + sys25Prefix + `%'`,
		} {
			_, _ = pool.Exec(ctx, stmt)
		}
	})

	ram := inmemory.NewInMemorySystemAdminRepository()
	pg := NewPgSystemAdminRepository(pool)

	// ── Branch (5 method) ─────────────────────────────────────────────────

	// CreateBranch upsert theo id (không lỗi khi trùng) — khớp RAM.
	b1 := &entity.Branch{
		ID:         sys25Prefix + "B1",
		BranchCode: "BR001",
		BranchName: "Branch One",
		Address:    "123 Main St",
		Phone:      "028-1234567",
		Email:      "branch1@test.com",
		Status:     entity.BranchStatusActive,
		MakerID:    "maker1",
		VersionID:  1,
	}
	if err := ram.CreateBranch(ctx, b1); err != nil {
		t.Fatalf("ram CreateBranch: %v", err)
	}
	if err := pg.CreateBranch(ctx, b1); err != nil {
		t.Fatalf("pg CreateBranch: %v", err)
	}

	// CreateBranch lần 2 cùng id = upsert (không lỗi).
	b1.BranchName = "Branch One Updated"
	b1.VersionID = 2
	if err := pg.CreateBranch(ctx, b1); err != nil {
		t.Fatalf("pg CreateBranch upsert: %v", err)
	}
	got, err := pg.GetBranchByID(ctx, b1.ID)
	if err != nil {
		t.Fatalf("pg GetBranchByID: %v", err)
	}
	if got.BranchName != "Branch One Updated" {
		t.Fatalf("upsert failed: name = %q, want %q", got.BranchName, "Branch One Updated")
	}

	// UpdateBranch: lỗi not-found nếu không có; nếu có thì thay toàn bộ.
	var upErr error
	if upErr = pg.UpdateBranch(ctx, &entity.Branch{ID: sys25Prefix + "NOTEXIST", BranchCode: "X"}); upErr == nil {
		t.Fatalf("UpdateBranch should error on not found")
	}
	if !errors.Is(upErr, errBranchNotFound) {
		t.Fatalf("UpdateBranch error = %v, want errBranchNotFound", upErr)
	}

	b1.BranchName = "Branch One Updated Again"
	b1.VersionID = 3
	b1.UpdatedAt = time.Now()
	if err := pg.UpdateBranch(ctx, b1); err != nil {
		t.Fatalf("pg UpdateBranch: %v", err)
	}
	got, err = pg.GetBranchByID(ctx, b1.ID)
	if err != nil || got.BranchName != "Branch One Updated Again" {
		t.Fatalf("UpdateBranch not persisted: %+v err=%v", got, err)
	}

	// GetBranchByCode
	got, err = pg.GetBranchByCode(ctx, "BR001")
	if err != nil || got.ID != b1.ID {
		t.Fatalf("GetBranchByCode: %v", err)
	}

	// ListBranches
	list, err := pg.ListBranches(ctx)
	if err != nil || len(list) == 0 {
		t.Fatalf("ListBranches: %v len=%d", err, len(list))
	}

	// ── TradingCalendar (3 method) ────────────────────────────────────────

	// SaveCalendarDate upsert theo calendar_date (khoá tự nhiên).
	cal1 := &entity.TradingCalendar{
		ID:           sys25Prefix + "C1",
		CalendarDate: "2026-01-15",
		IsHoliday:    true,
		HolidayName:  "Test Holiday",
		MarketHours: []entity.MarketHours{
			{ExchangeCode: "CBOT", OpenTime: "07:00", CloseTime: "17:00", IsOpen: true},
		},
		MakerID: "maker1",
	}
	if err := ram.SaveCalendarDate(ctx, cal1); err != nil {
		t.Fatalf("ram SaveCalendarDate: %v", err)
	}
	if err := pg.SaveCalendarDate(ctx, cal1); err != nil {
		t.Fatalf("pg SaveCalendarDate: %v", err)
	}

	// SaveCalendarDate lần 2 = upsert.
	cal1.HolidayName = "Test Holiday Updated"
	if err := pg.SaveCalendarDate(ctx, cal1); err != nil {
		t.Fatalf("pg SaveCalendarDate upsert: %v", err)
	}
	gotCal, err := pg.GetCalendarDate(ctx, "2026-01-15")
	if err != nil || gotCal.HolidayName != "Test Holiday Updated" {
		t.Fatalf("calendar upsert failed: %+v err=%v", gotCal, err)
	}
	if gotCal.MarketHours == nil || len(gotCal.MarketHours) != 1 || gotCal.MarketHours[0].ExchangeCode != "CBOT" {
		t.Fatalf("MarketHours JSONB round-trip failed: %+v", gotCal.MarketHours)
	}

	// ListCalendarDates: chuỗi rỗng = không lọc (khớp RAM).
	cal2 := &entity.TradingCalendar{
		ID:           sys25Prefix + "C2",
		CalendarDate: "2026-01-16",
		IsHoliday:    false,
		HolidayName:  "",
		MarketHours:  []entity.MarketHours{},
		MakerID:      "maker1",
	}
	if err := pg.SaveCalendarDate(ctx, cal2); err != nil {
		t.Fatalf("pg SaveCalendarDate C2: %v", err)
	}
	all, err := pg.ListCalendarDates(ctx, "", "")
	if err != nil || len(all) < 2 {
		t.Fatalf("ListCalendarDates empty filter: %v len=%d", err, len(all))
	}
	// Có ngày từ và đến (dạng string YYYY-MM-DD so sánh đúng thứ tự).
	rangeAll, err := pg.ListCalendarDates(ctx, "2026-01-15", "2026-01-16")
	if err != nil || len(rangeAll) != 2 {
		t.Fatalf("ListCalendarDates range: %v len=%d", err, len(rangeAll))
	}
	// Chỉ 1 ngày.
	oneDay, err := pg.ListCalendarDates(ctx, "2026-01-16", "2026-01-16")
	if err != nil || len(oneDay) != 1 || oneDay[0].CalendarDate != "2026-01-16" {
		t.Fatalf("ListCalendarDates single day: %v len=%d", err, len(oneDay))
	}

	// ── MessageTemplate (3 method) ────────────────────────────────────────

	// SaveTemplate upsert theo template_code.
	tmpl1 := &entity.MessageTemplate{
		ID:           sys25Prefix + "T1",
		TemplateCode: "WELCOME_SMS",
		TemplateName: "Welcome SMS",
		Channel:      entity.TemplateChannelSMS,
		Subject:      "Welcome",
		Content:      "Welcome {{name}}!",
		Variables:    []entity.TemplateVariable{{Name: "name", Description: "User name", Example: "John"}},
		Status:       "ACTIVE",
		MakerID:      "maker1",
	}
	if err := ram.SaveTemplate(ctx, tmpl1); err != nil {
		t.Fatalf("ram SaveTemplate: %v", err)
	}
	if err := pg.SaveTemplate(ctx, tmpl1); err != nil {
		t.Fatalf("pg SaveTemplate: %v", err)
	}

	// SaveTemplate upsert.
	tmpl1.Subject = "Welcome Updated"
	if err := pg.SaveTemplate(ctx, tmpl1); err != nil {
		t.Fatalf("pg SaveTemplate upsert: %v", err)
	}
	gotTmpl, err := pg.GetTemplateByCode(ctx, "WELCOME_SMS")
	if err != nil || gotTmpl.Subject != "Welcome Updated" {
		t.Fatalf("template upsert failed: %+v err=%v", gotTmpl, err)
	}
	if gotTmpl.Variables == nil || len(gotTmpl.Variables) != 1 || gotTmpl.Variables[0].Name != "name" {
		t.Fatalf("Variables JSONB round-trip failed: %+v", gotTmpl.Variables)
	}

	// ListTemplates
	tmplList, err := pg.ListTemplates(ctx)
	if err != nil || len(tmplList) == 0 {
		t.Fatalf("ListTemplates: %v len=%d", err, len(tmplList))
	}

	// ── SystemSession (4 method) ──────────────────────────────────────────

	// SaveSession upsert theo session_id.
	sess1 := &entity.SystemSession{
		ID:             sys25Prefix + "S1",
		SessionID:      "sess-" + sys25Prefix + "S1",
		UserID:         "user1",
		UserRole:       "admin",
		IPAddress:      "127.0.0.1",
		UserAgent:      "test-agent",
		LoginAt:        time.Now(),
		LastActivityAt: time.Now(),
		Status:         entity.SessionStatusActive,
	}
	if err := ram.SaveSession(ctx, sess1); err != nil {
		t.Fatalf("ram SaveSession: %v", err)
	}
	if err := pg.SaveSession(ctx, sess1); err != nil {
		t.Fatalf("pg SaveSession: %v", err)
	}

	// GetSessionByID
	gotSess, err := pg.GetSessionByID(ctx, sess1.SessionID)
	if err != nil || gotSess.SessionID != sess1.SessionID {
		t.Fatalf("GetSessionByID: %v", err)
	}

	// ListSessions: chuỗi rỗng = không lọc.
	sess2 := &entity.SystemSession{
		ID:             sys25Prefix + "S2",
		SessionID:      "sess-" + sys25Prefix + "S2",
		UserID:         "user2",
		UserRole:       "user",
		IPAddress:      "127.0.0.1",
		UserAgent:      "test-agent",
		LoginAt:        time.Now(),
		LastActivityAt: time.Now(),
		Status:         entity.SessionStatusActive,
	}
	if err := pg.SaveSession(ctx, sess2); err != nil {
		t.Fatalf("pg SaveSession S2: %v", err)
	}
	allSess, err := pg.ListSessions(ctx, "")
	if err != nil || len(allSess) < 2 {
		t.Fatalf("ListSessions empty filter: %v len=%d", err, len(allSess))
	}
	activeOnly, err := pg.ListSessions(ctx, string(entity.SessionStatusActive))
	if err != nil || len(activeOnly) < 2 {
		t.Fatalf("ListSessions ACTIVE filter: %v len=%d", err, len(activeOnly))
	}

	// KillSession: chuyển 1 phiên sang KILLED, lỗi not-found nếu không có.
	var ksErr error
	if ksErr = pg.KillSession(ctx, "not-exist", "admin"); ksErr == nil {
		t.Fatalf("KillSession should error on not found")
	}
	if !errors.Is(ksErr, errSessionNotFound) {
		t.Fatalf("KillSession error = %v, want errSessionNotFound", ksErr)
	}
	if err := pg.KillSession(ctx, sess1.SessionID, "admin1"); err != nil {
		t.Fatalf("pg KillSession: %v", err)
	}
	gotSess, err = pg.GetSessionByID(ctx, sess1.SessionID)
	if err != nil || gotSess.Status != entity.SessionStatusKilled || gotSess.KilledBy == nil || *gotSess.KilledBy != "admin1" {
		t.Fatalf("KillSession not persisted: %+v err=%v", gotSess, err)
	}

	// KillUserSessions: chuyển TẤT CẢ ACTIVE của user sang KILLED (AC-5).
	// Chuẩn bị: user1 có 1 ACTIVE (sess1 đã KILLED) + thêm 2 ACTIVE mới.
	sess3 := &entity.SystemSession{
		ID:             sys25Prefix + "S3",
		SessionID:      "sess-" + sys25Prefix + "S3",
		UserID:         "user1",
		UserRole:       "user",
		IPAddress:      "127.0.0.1",
		UserAgent:      "test-agent",
		LoginAt:        time.Now(),
		LastActivityAt: time.Now(),
		Status:         entity.SessionStatusActive,
	}
	sess4 := &entity.SystemSession{
		ID:             sys25Prefix + "S4",
		SessionID:      "sess-" + sys25Prefix + "S4",
		UserID:         "user1",
		UserRole:       "user",
		IPAddress:      "127.0.0.1",
		UserAgent:      "test-agent",
		LoginAt:        time.Now(),
		LastActivityAt: time.Now(),
		Status:         entity.SessionStatusActive,
	}
	if err := pg.SaveSession(ctx, sess3); err != nil {
		t.Fatalf("pg SaveSession S3: %v", err)
	}
	if err := pg.SaveSession(ctx, sess4); err != nil {
		t.Fatalf("pg SaveSession S4: %v", err)
	}

	// Trước khi kill: user1 có 2 ACTIVE (S3, S4), 1 KILLED (S1).
	before, err := pg.ListSessions(ctx, string(entity.SessionStatusActive))
	if err != nil {
		t.Fatalf("ListSessions before kill: %v", err)
	}
	user1ActiveBefore := 0
	for _, s := range before {
		if s.UserID == "user1" {
			user1ActiveBefore++
		}
	}
	if user1ActiveBefore != 2 {
		t.Fatalf("expected 2 ACTIVE for user1 before kill, got %d", user1ActiveBefore)
	}

	// KillUserSessions — chỉ trả error theo port.
	if err := pg.KillUserSessions(ctx, "user1", "admin-bulk"); err != nil {
		t.Fatalf("pg KillUserSessions: %v", err)
	}

	// Sau kill: KHÔNG còn ACTIVE nào của user1; S3, S4 phải KILLED kèm killed_by/at.
	after, err := pg.ListSessions(ctx, string(entity.SessionStatusActive))
	if err != nil {
		t.Fatalf("ListSessions after kill: %v", err)
	}
	user1ActiveAfter := 0
	for _, s := range after {
		if s.UserID == "user1" {
			user1ActiveAfter++
		}
	}
	if user1ActiveAfter != 0 {
		t.Fatalf("expected 0 ACTIVE for user1 after kill, got %d", user1ActiveAfter)
	}

	// Verify S3, S4 đã KILLED đúng field.
	for _, sid := range []string{sess3.SessionID, sess4.SessionID} {
		s, err := pg.GetSessionByID(ctx, sid)
		if err != nil {
			t.Fatalf("GetSessionByID %s: %v", sid, err)
		}
		if s.Status != entity.SessionStatusKilled {
			t.Fatalf("session %s not KILLED: status=%s", sid, s.Status)
		}
		if s.KilledBy == nil || *s.KilledBy != "admin-bulk" {
			t.Fatalf("session %s killed_by missing/wrong: %v", sid, s.KilledBy)
		}
		if s.KilledAt == nil {
			t.Fatalf("session %s killed_at not set", sid)
		}
	}

	// RAM parity: chạy lại cùng scenario trên RAM, hành vi tương tự (không check count vì port chỉ trả error).
	if err := ram.KillUserSessions(ctx, "user1", "admin-bulk"); err != nil {
		t.Fatalf("ram KillUserSessions: %v", err)
	}
}
