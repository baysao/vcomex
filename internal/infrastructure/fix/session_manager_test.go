package fix_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/infrastructure/fix"
)

func TestFIXSessionManager_LogonLifecycle(t *testing.T) {
	cfg := fix.FIXSessionConfig{
		SenderCompID:         "FCOM_TV045",
		TargetCompID:         "MXV_GW",
		HeartBtInt:           30,
		PrimaryHost:          "10.100.10.50:9800",
		BackupHost:           "10.200.10.50:9800",
		Username:             "fcom_trader",
		Password:             "SecurePass2026",
		MaxReconnectAttempts: 3,
		ReconnectInterval:    5 * time.Second,
	}

	mgr := fix.NewFIXSessionManager(cfg)
	assert.Equal(t, fix.SessionDisconnected, mgr.State())
	assert.Equal(t, "10.100.10.50:9800", mgr.CurrentHost())
	assert.False(t, mgr.IsUsingBackup())

	// 1. Gửi điện Logon 35=A
	logonMsg := mgr.BuildLogon()
	assert.Contains(t, logonMsg, "35=A|")
	assert.Contains(t, logonMsg, "34=1|")
	assert.Contains(t, logonMsg, "49=FCOM_TV045|")
	assert.Contains(t, logonMsg, "56=MXV_GW|")
	assert.Contains(t, logonMsg, "108=30|")
	assert.Contains(t, logonMsg, "553=fcom_trader|")
	assert.Equal(t, fix.SessionLogonSent, mgr.State())

	// 2. Nhận xác nhận Logon từ Sở MXV (35=A, MsgSeqNum=1)
	reply, err := mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=A|34=1|49=MXV_GW|56=FCOM_TV045|10=000|")
	require.NoError(t, err)
	assert.Empty(t, reply)
	assert.Equal(t, fix.SessionActive, mgr.State())

	// 3. Gửi điện Heartbeat 35=0
	hbMsg := mgr.BuildHeartbeat("")
	assert.Contains(t, hbMsg, "35=0|")
	assert.Contains(t, hbMsg, "34=2|")

	// 4. Nhận Test Request 35=1 từ Sở -> Tự động phản hồi Heartbeat 35=0 với cùng TestReqID
	testReqRaw := "8=FIX.4.4|9=0|35=1|34=2|49=MXV_GW|56=FCOM_TV045|112=TEST_REQ_12345|10=000|"
	testReply, err := mgr.HandleIncomingMessage(testReqRaw)
	require.NoError(t, err)
	assert.Contains(t, testReply, "35=0|")
	assert.Contains(t, testReply, "112=TEST_REQ_12345|")

	// 5. Gửi Logout 35=5
	logoutMsg := mgr.BuildLogout("Planned Maintenance")
	assert.Contains(t, logoutMsg, "35=5|")
	assert.Contains(t, logoutMsg, "58=Planned Maintenance|")
	assert.Equal(t, fix.SessionLogoutSent, mgr.State())

	// 6. Nhận Logout xác nhận từ Sở
	_, err = mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=5|34=3|49=MXV_GW|56=FCOM_TV045|10=000|")
	require.NoError(t, err)
	assert.Equal(t, fix.SessionDisconnected, mgr.State())
}

func TestFIXSessionManager_SequenceGap_ResendRequest(t *testing.T) {
	cfg := fix.FIXSessionConfig{
		SenderCompID: "FCOM_TV045",
		TargetCompID: "MXV_GW",
	}
	mgr := fix.NewFIXSessionManager(cfg)
	_ = mgr.BuildLogon()
	_, _ = mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=A|34=1|49=MXV_GW|56=FCOM_TV045|10=000|")

	// Sở gửi nhảy cóc từ sequence 1 lên sequence 5 (bị thiếu 2, 3, 4)
	gapMsg := "8=FIX.4.4|9=0|35=0|34=5|49=MXV_GW|56=FCOM_TV045|10=000|"
	resendReply, err := mgr.HandleIncomingMessage(gapMsg)

	// Hệ thống phát hiện gap và sinh điện 35=2 Resend Request bù từ 2 đến 4
	assert.ErrorIs(t, err, fix.ErrSequenceNumberDrift)
	assert.Contains(t, resendReply, "35=2|")
	assert.Contains(t, resendReply, "7=2|")
	assert.Contains(t, resendReply, "16=4|")
}

func TestFIXSessionManager_LeasedLineFailover_Scenario3(t *testing.T) {
	cfg := fix.FIXSessionConfig{
		SenderCompID:         "FCOM_TV045",
		TargetCompID:         "MXV_GW",
		PrimaryHost:          "10.100.10.50:9800",
		BackupHost:           "10.200.10.50:9800",
		MaxReconnectAttempts: 3,
	}
	mgr := fix.NewFIXSessionManager(cfg)

	// Lần fail 1
	host, switched := mgr.HandleConnectionFailure()
	assert.False(t, switched)
	assert.Equal(t, "10.100.10.50:9800", host)

	// Lần fail 2
	host, switched = mgr.HandleConnectionFailure()
	assert.False(t, switched)
	assert.Equal(t, "10.100.10.50:9800", host)

	// Lần fail 3 -> Vượt ngưỡng max -> Tự động chuyển đổi sang Backup Leased Line
	host, switched = mgr.HandleConnectionFailure()
	assert.True(t, switched)
	assert.Equal(t, "10.200.10.50:9800", host)
	assert.True(t, mgr.IsUsingBackup())

	// Khôi phục lại Primary
	mgr.ResetToPrimary()
	assert.False(t, mgr.IsUsingBackup())
	assert.Equal(t, "10.100.10.50:9800", mgr.CurrentHost())
}

func TestFIXSessionManager_DefaultConfig(t *testing.T) {
	mgr := fix.NewFIXSessionManager(fix.FIXSessionConfig{})
	assert.NotNil(t, mgr)
	assert.Equal(t, "10.100.10.50:9800", mgr.CurrentHost())

	testReq := mgr.BuildTestRequest("TR-001")
	assert.Contains(t, testReq, "35=1|")
	assert.Contains(t, testReq, "112=TR-001|")

	// Message Types Execution Report & Heartbeat
	reply, err := mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=0|34=1|10=000|")
	require.NoError(t, err)
	assert.Empty(t, reply)

	reply, err = mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=8|34=2|10=000|")
	require.NoError(t, err)
	assert.Empty(t, reply)

	reply, err = mgr.HandleIncomingMessage("8=FIX.4.4|9=0|35=UNKNOWN|34=3|10=000|")
	require.NoError(t, err)
	assert.Empty(t, reply)

	inSeq, outSeq := mgr.GetSequenceNumbers()
	assert.Equal(t, int64(3), inSeq)
	assert.Greater(t, outSeq, int64(0))
}
