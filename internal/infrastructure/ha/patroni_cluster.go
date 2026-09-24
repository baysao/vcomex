package ha

import (
	"errors"
	"fmt"
	"sort"
	"sync"
	"time"
)

// Các vai trò của Node trong cụm Patroni
type NodeRole string

const (
	RoleLeader      NodeRole = "LEADER"
	RoleSyncStandby NodeRole = "SYNC_STANDBY"
	RoleStandby     NodeRole = "STANDBY"
)

// Trạng thái vận hành của Node
type NodeState string

const (
	StateRunning NodeState = "RUNNING"
	StateStopped NodeState = "STOPPED"
	StateFenced  NodeState = "FENCED"
)

var (
	ErrNoLeaderAvailable   = errors.New("no healthy leader available in patroni cluster")
	ErrNodeNotFound        = errors.New("node not found in cluster")
	ErrNoCandidateEligible = errors.New("no eligible standby candidate found with sufficient LSN")
)

// NodeInfo lưu trữ siêu dữ liệu và trạng thái của một Database Node
type NodeInfo struct {
	NodeID        string    `json:"node_id"`
	DC            string    `json:"dc"` // DC-1-HN, DC-2-HCM
	Role          NodeRole  `json:"role"`
	Endpoint      string    `json:"endpoint"`      // IP:5432
	RestEndpoint  string    `json:"rest_endpoint"` // IP:8008
	LSN           uint64    `json:"lsn"`           // Log Sequence Number
	State         NodeState `json:"state"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

// FailoverEvent ghi lại diễn biến của một phiên chuyển giao quyền điều hành
type FailoverEvent struct {
	ClusterName    string        `json:"cluster_name"`
	PreviousLeader string        `json:"previous_leader"`
	NewLeader      string        `json:"new_leader"`
	TriggerReason  string        `json:"trigger_reason"`
	FailoverTime   time.Time     `json:"failover_time"`
	RTO            time.Duration `json:"rto"`
}

// PatroniClusterManager quản lý và giám sát cụm PostgreSQL Patroni High Availability
type PatroniClusterManager struct {
	mu               sync.RWMutex
	clusterName      string
	heartbeatTimeout time.Duration
	nodes            map[string]*NodeInfo
	failoverHistory  []*FailoverEvent
}

// NewPatroniClusterManager khởi tạo bộ quản lý cụm Patroni HA
func NewPatroniClusterManager(clusterName string, heartbeatTimeout time.Duration) *PatroniClusterManager {
	if heartbeatTimeout <= 0 {
		heartbeatTimeout = 10 * time.Second
	}
	return &PatroniClusterManager{
		clusterName:      clusterName,
		heartbeatTimeout: heartbeatTimeout,
		nodes:            make(map[string]*NodeInfo),
		failoverHistory:  make([]*FailoverEvent, 0),
	}
}

// RegisterNode đăng ký node mới vào cụm
func (m *PatroniClusterManager) RegisterNode(node *NodeInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nodes[node.NodeID] = node
}

// GetNode trả về thông tin chi tiết của một node
func (m *PatroniClusterManager) GetNode(nodeID string) (*NodeInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	node, exists := m.nodes[nodeID]
	if !exists {
		return nil, ErrNodeNotFound
	}
	return node, nil
}

// ListNodes trả về danh sách tất cả các node trong cụm
func (m *PatroniClusterManager) ListNodes() []*NodeInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*NodeInfo, 0, len(m.nodes))
	for _, n := range m.nodes {
		list = append(list, n)
	}
	return list
}

// GetPrimaryEndpoint trả về địa chỉ kết nối Read-Write của Leader hiện tại
func (m *PatroniClusterManager) GetPrimaryEndpoint() (string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, n := range m.nodes {
		if n.Role == RoleLeader && n.State == StateRunning {
			return n.Endpoint, nil
		}
	}
	return "", ErrNoLeaderAvailable
}

// GetReplicaEndpoints trả về danh sách địa chỉ Read-Only đang chạy khỏe mạnh
func (m *PatroniClusterManager) GetReplicaEndpoints() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var endpoints []string
	for _, n := range m.nodes {
		if n.Role != RoleLeader && n.State == StateRunning {
			endpoints = append(endpoints, n.Endpoint)
		}
	}
	return endpoints
}

// RecordHeartbeat ghi nhận tín hiệu nhịp tim và cập nhật vị trí LSN
func (m *PatroniClusterManager) RecordHeartbeat(nodeID string, lsn uint64, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	node, exists := m.nodes[nodeID]
	if !exists {
		return ErrNodeNotFound
	}
	node.LastHeartbeat = now
	node.LSN = lsn
	return nil
}

// SimulateNodeCrash giả lập sự cố phần cứng hoặc crash tiến trình trên node
func (m *PatroniClusterManager) SimulateNodeCrash(nodeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	node, exists := m.nodes[nodeID]
	if !exists {
		return ErrNodeNotFound
	}
	node.State = StateStopped
	return nil
}

// CheckAndTriggerFailover kiểm tra nhịp tim Leader và tự động chuyển đổi nếu Leader chết
func (m *PatroniClusterManager) CheckAndTriggerFailover(now time.Time) (*FailoverEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var currentLeader *NodeInfo
	for _, n := range m.nodes {
		if n.Role == RoleLeader {
			currentLeader = n
			break
		}
	}

	// Nếu Leader vẫn đang chạy và còn heartbeat trong ngưỡng timeout -> không cần failover
	if currentLeader != nil && currentLeader.State == StateRunning {
		if now.Sub(currentLeader.LastHeartbeat) <= m.heartbeatTimeout {
			return nil, nil
		}
	}

	previousLeaderID := "NONE"
	startFailover := now
	if currentLeader != nil {
		previousLeaderID = currentLeader.NodeID
		currentLeader.State = StateFenced
		currentLeader.Role = RoleStandby
		startFailover = currentLeader.LastHeartbeat
	}

	// Chọn Standby Node khỏe mạnh có LSN lớn nhất (ưu tiên SyncStandby)
	var candidates []*NodeInfo
	for _, n := range m.nodes {
		if n.NodeID != previousLeaderID && n.State == StateRunning {
			candidates = append(candidates, n)
		}
	}

	if len(candidates) == 0 {
		return nil, ErrNoCandidateEligible
	}

	// Sắp xếp ưu tiên: Role SyncStandby trước, sau đó so sánh LSN giảm dần
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Role == RoleSyncStandby && candidates[j].Role != RoleSyncStandby {
			return true
		}
		if candidates[i].Role != RoleSyncStandby && candidates[j].Role == RoleSyncStandby {
			return false
		}
		return candidates[i].LSN > candidates[j].LSN
	})

	newLeader := candidates[0]
	newLeader.Role = RoleLeader

	rto := now.Sub(startFailover)
	if rto < 0 {
		rto = time.Second
	}

	event := &FailoverEvent{
		ClusterName:    m.clusterName,
		PreviousLeader: previousLeaderID,
		NewLeader:      newLeader.NodeID,
		TriggerReason:  fmt.Sprintf("Leader %s stopped or heartbeat timeout > %v", previousLeaderID, m.heartbeatTimeout),
		FailoverTime:   now,
		RTO:            rto,
	}

	m.failoverHistory = append(m.failoverHistory, event)
	return event, nil
}

// GetFailoverHistory trả về lịch sử các lần chuyển giao
func (m *PatroniClusterManager) GetFailoverHistory() []*FailoverEvent {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.failoverHistory
}
