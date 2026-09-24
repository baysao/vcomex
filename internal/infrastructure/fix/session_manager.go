package fix

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Trạng thái của phiên kết nối FIX 4.4
type SessionState string

const (
	SessionDisconnected SessionState = "DISCONNECTED"
	SessionConnecting   SessionState = "CONNECTING"
	SessionLogonSent    SessionState = "LOGON_SENT"
	SessionActive       SessionState = "ACTIVE"
	SessionLogoutSent   SessionState = "LOGOUT_SENT"
)

var (
	ErrSessionNotActive    = errors.New("fix session is not active")
	ErrSequenceNumberDrift = errors.New("incoming sequence number gap detected")
)

// FIXSessionConfig chứa tham số thiết lập phiên FIX với Sở MXV
type FIXSessionConfig struct {
	SenderCompID         string
	TargetCompID         string
	HeartBtInt           int
	PrimaryHost          string // 10.100.10.50:9800
	BackupHost           string // 10.200.10.50:9800 (Secondary Leased Line)
	Username             string
	Password             string
	MaxReconnectAttempts int
	ReconnectInterval    time.Duration
}

// FIXSessionManager quản lý vòng đời phiên FIX 4.4 và cơ chế chịu lỗi đường truyền
type FIXSessionManager struct {
	mu                sync.RWMutex
	cfg               FIXSessionConfig
	state             SessionState
	inSeqNum          int64
	outSeqNum         int64
	currentHost       string
	isUsingBackup     bool
	reconnectAttempts int
	lastReceivedTime  time.Time
}

// NewFIXSessionManager khởi tạo Session Manager
func NewFIXSessionManager(cfg FIXSessionConfig) *FIXSessionManager {
	if cfg.HeartBtInt <= 0 {
		cfg.HeartBtInt = 30
	}
	if cfg.MaxReconnectAttempts <= 0 {
		cfg.MaxReconnectAttempts = 3
	}
	if cfg.ReconnectInterval <= 0 {
		cfg.ReconnectInterval = 5 * time.Second
	}
	if cfg.PrimaryHost == "" {
		cfg.PrimaryHost = "10.100.10.50:9800"
	}
	if cfg.BackupHost == "" {
		cfg.BackupHost = "10.200.10.50:9800"
	}

	return &FIXSessionManager{
		cfg:         cfg,
		state:       SessionDisconnected,
		inSeqNum:    0,
		outSeqNum:   0,
		currentHost: cfg.PrimaryHost,
	}
}

// State trả về trạng thái phiên hiện tại
func (s *FIXSessionManager) State() SessionState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// CurrentHost trả về địa chỉ IP:Port đường truyền đang hoạt động
func (s *FIXSessionManager) CurrentHost() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentHost
}

// IsUsingBackup kiểm tra xem có đang chạy trên đường truyền Leased Line dự phòng
func (s *FIXSessionManager) IsUsingBackup() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.isUsingBackup
}

// GetSequenceNumbers lấy thông số MsgSeqNum hiện tại
func (s *FIXSessionManager) GetSequenceNumbers() (int64, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.inSeqNum, s.outSeqNum
}

// BuildLogon tạo thông điệp Logon (35=A)
func (s *FIXSessionManager) BuildLogon() string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.outSeqNum++
	s.state = SessionLogonSent

	var sb strings.Builder
	sb.WriteString("8=FIX.4.4|9=0|35=A|")
	sb.WriteString(fmt.Sprintf("34=%d|", s.outSeqNum))
	sb.WriteString(fmt.Sprintf("49=%s|56=%s|", s.cfg.SenderCompID, s.cfg.TargetCompID))
	sb.WriteString(fmt.Sprintf("52=%s|", time.Now().UTC().Format("20060102-15:04:05.000")))
	sb.WriteString("98=0|") // EncryptMethod: None
	sb.WriteString(fmt.Sprintf("108=%d|", s.cfg.HeartBtInt))
	if s.cfg.Username != "" {
		sb.WriteString(fmt.Sprintf("553=%s|", s.cfg.Username))
	}
	if s.cfg.Password != "" {
		sb.WriteString(fmt.Sprintf("554=%s|", s.cfg.Password))
	}
	sb.WriteString("10=000|")

	return sb.String()
}

// BuildHeartbeat tạo thông điệp Heartbeat (35=0)
func (s *FIXSessionManager) BuildHeartbeat(testReqID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.outSeqNum++
	var sb strings.Builder
	sb.WriteString("8=FIX.4.4|9=0|35=0|")
	sb.WriteString(fmt.Sprintf("34=%d|", s.outSeqNum))
	sb.WriteString(fmt.Sprintf("49=%s|56=%s|", s.cfg.SenderCompID, s.cfg.TargetCompID))
	sb.WriteString(fmt.Sprintf("52=%s|", time.Now().UTC().Format("20060102-15:04:05.000")))
	if testReqID != "" {
		sb.WriteString(fmt.Sprintf("112=%s|", testReqID))
	}
	sb.WriteString("10=000|")

	return sb.String()
}

// BuildTestRequest tạo thông điệp Test Request (35=1)
func (s *FIXSessionManager) BuildTestRequest(testReqID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.outSeqNum++
	var sb strings.Builder
	sb.WriteString("8=FIX.4.4|9=0|35=1|")
	sb.WriteString(fmt.Sprintf("34=%d|", s.outSeqNum))
	sb.WriteString(fmt.Sprintf("49=%s|56=%s|", s.cfg.SenderCompID, s.cfg.TargetCompID))
	sb.WriteString(fmt.Sprintf("52=%s|", time.Now().UTC().Format("20060102-15:04:05.000")))
	sb.WriteString(fmt.Sprintf("112=%s|", testReqID))
	sb.WriteString("10=000|")

	return sb.String()
}

// BuildResendRequest tạo thông điệp Resend Request (35=2) bù đắp sequence gap
func (s *FIXSessionManager) BuildResendRequest(beginSeq, endSeq int64) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.outSeqNum++
	var sb strings.Builder
	sb.WriteString("8=FIX.4.4|9=0|35=2|")
	sb.WriteString(fmt.Sprintf("34=%d|", s.outSeqNum))
	sb.WriteString(fmt.Sprintf("49=%s|56=%s|", s.cfg.SenderCompID, s.cfg.TargetCompID))
	sb.WriteString(fmt.Sprintf("52=%s|", time.Now().UTC().Format("20060102-15:04:05.000")))
	sb.WriteString(fmt.Sprintf("7=%d|16=%d|", beginSeq, endSeq))
	sb.WriteString("10=000|")

	return sb.String()
}

// BuildLogout tạo thông điệp Logout (35=5)
func (s *FIXSessionManager) BuildLogout(reason string) string {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.outSeqNum++
	s.state = SessionLogoutSent

	var sb strings.Builder
	sb.WriteString("8=FIX.4.4|9=0|35=5|")
	sb.WriteString(fmt.Sprintf("34=%d|", s.outSeqNum))
	sb.WriteString(fmt.Sprintf("49=%s|56=%s|", s.cfg.SenderCompID, s.cfg.TargetCompID))
	sb.WriteString(fmt.Sprintf("52=%s|", time.Now().UTC().Format("20060102-15:04:05.000")))
	if reason != "" {
		sb.WriteString(fmt.Sprintf("58=%s|", reason))
	}
	sb.WriteString("10=000|")

	return sb.String()
}

// HandleIncomingMessage giải mã thông điệp nhận từ Sở MXV và tự động kích hoạt phản hồi session
func (s *FIXSessionManager) HandleIncomingMessage(raw string) (string, error) {
	tags := parseRawTags(raw)
	msgType := tags["35"]
	seqStr := tags["34"]

	seq, _ := strconv.ParseInt(seqStr, 10, 64)

	s.mu.Lock()
	s.lastReceivedTime = time.Now()

	// Kiểm tra sequence gap (chỉ khi seq > inSeqNum + 1)
	if s.inSeqNum > 0 && seq > s.inSeqNum+1 {
		gapBegin := s.inSeqNum + 1
		gapEnd := seq - 1
		s.inSeqNum = seq
		s.mu.Unlock()

		// Sinh điện Resend Request 35=2 để bù các thông điệp bị sót
		resendMsg := s.BuildResendRequest(gapBegin, gapEnd)
		return resendMsg, fmt.Errorf("%w: expected %d, got %d", ErrSequenceNumberDrift, gapBegin, seq)
	}

	s.inSeqNum = seq
	s.mu.Unlock()

	switch msgType {
	case "A": // Logon Confirm từ Sở
		s.mu.Lock()
		s.state = SessionActive
		s.reconnectAttempts = 0
		s.mu.Unlock()
		return "", nil

	case "1": // Test Request từ Sở -> Phản hồi Heartbeat 35=0 với cùng TestReqID
		testReqID := tags["112"]
		reply := s.BuildHeartbeat(testReqID)
		return reply, nil

	case "0": // Heartbeat từ Sở
		return "", nil

	case "5": // Logout từ Sở
		s.mu.Lock()
		s.state = SessionDisconnected
		s.mu.Unlock()
		return "", nil

	case "8": // Execution Report từ Sở
		return "", nil

	default:
		return "", nil
	}
}

// HandleConnectionFailure xử lý khi ngắt kết nối socket Leased Line (Scenario 3)
func (s *FIXSessionManager) HandleConnectionFailure() (newHost string, switchedToBackup bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.state = SessionDisconnected
	s.reconnectAttempts++

	// Nếu số lần thử lại vượt ngưỡng tối đa và chưa dùng backup -> Switch sang Backup Leased Line
	if s.reconnectAttempts >= s.cfg.MaxReconnectAttempts && !s.isUsingBackup {
		s.currentHost = s.cfg.BackupHost
		s.isUsingBackup = true
		s.reconnectAttempts = 0
		return s.currentHost, true
	}

	return s.currentHost, false
}

// ResetToPrimary phục hồi đường truyền chính sau khi bảo trì xong
func (s *FIXSessionManager) ResetToPrimary() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.currentHost = s.cfg.PrimaryHost
	s.isUsingBackup = false
	s.reconnectAttempts = 0
}

func parseRawTags(raw string) map[string]string {
	tags := make(map[string]string)
	pairs := strings.Split(raw, "|")
	for _, pair := range pairs {
		if idx := strings.Index(pair, "="); idx != -1 {
			tags[pair[:idx]] = pair[idx+1:]
		}
	}
	return tags
}
