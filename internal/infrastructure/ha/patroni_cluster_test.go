package ha_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fcom-trading-platform/internal/infrastructure/ha"
)

func TestPatroniClusterManager_LifecycleAndRouting(t *testing.T) {
	now := time.Now()
	manager := ha.NewPatroniClusterManager("fcom-db-cluster", 10*time.Second)

	// Đăng ký 3 node theo kiến trúc DC-1 / DC-2
	node1 := &ha.NodeInfo{
		NodeID:        "db-prod-01",
		DC:            "DC-1-HN",
		Role:          ha.RoleLeader,
		Endpoint:      "10.100.1.21:5432",
		RestEndpoint:  "10.100.1.21:8008",
		LSN:           100500,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	}
	node2 := &ha.NodeInfo{
		NodeID:        "db-prod-02",
		DC:            "DC-1-HN",
		Role:          ha.RoleSyncStandby,
		Endpoint:      "10.100.1.22:5432",
		RestEndpoint:  "10.100.1.22:8008",
		LSN:           100500,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	}
	node3 := &ha.NodeInfo{
		NodeID:        "db-dr-01",
		DC:            "DC-2-HCM",
		Role:          ha.RoleStandby,
		Endpoint:      "10.200.1.21:5432",
		RestEndpoint:  "10.200.1.21:8008",
		LSN:           100480,
		State:         ha.StateRunning,
		LastHeartbeat: now,
	}

	manager.RegisterNode(node1)
	manager.RegisterNode(node2)
	manager.RegisterNode(node3)

	assert.Equal(t, 3, len(manager.ListNodes()))

	// Kiểm tra định tuyến Primary RW (phải là db-prod-01)
	primary, err := manager.GetPrimaryEndpoint()
	require.NoError(t, err)
	assert.Equal(t, "10.100.1.21:5432", primary)

	// Kiểm tra định tuyến Replicas RO (phải gồm db-prod-02 và db-dr-01)
	replicas := manager.GetReplicaEndpoints()
	assert.Len(t, replicas, 2)
	assert.Contains(t, replicas, "10.100.1.22:5432")
	assert.Contains(t, replicas, "10.200.1.21:5432")

	// Heartbeat bình thường -> không phát sinh failover
	event, err := manager.CheckAndTriggerFailover(now.Add(2 * time.Second))
	require.NoError(t, err)
	assert.Nil(t, event)

	// Mô phỏng Leader db-prod-01 bị crash
	err = manager.SimulateNodeCrash("db-prod-01")
	require.NoError(t, err)

	// Tự động kiểm tra và chuyển giao quyền điều hành
	failoverTime := now.Add(11 * time.Second)
	event, err = manager.CheckAndTriggerFailover(failoverTime)
	require.NoError(t, err)
	require.NotNil(t, event)

	assert.Equal(t, "db-prod-01", event.PreviousLeader)
	assert.Equal(t, "db-prod-02", event.NewLeader) // Sync standby có LSN cao nhất được thăng cấp

	// Sau failover, Primary RW phải tự động chuyển sang db-prod-02
	newPrimary, err := manager.GetPrimaryEndpoint()
	require.NoError(t, err)
	assert.Equal(t, "10.100.1.22:5432", newPrimary)

	// Kiểm tra lịch sử failover
	history := manager.GetFailoverHistory()
	assert.Len(t, history, 1)
	assert.Equal(t, "db-prod-02", history[0].NewLeader)
}

func TestPatroniClusterManager_ErrorCases(t *testing.T) {
	manager := ha.NewPatroniClusterManager("fcom-empty-cluster", 0)

	_, err := manager.GetPrimaryEndpoint()
	assert.ErrorIs(t, err, ha.ErrNoLeaderAvailable)

	_, err = manager.GetNode("UNKNOWN")
	assert.ErrorIs(t, err, ha.ErrNodeNotFound)

	err = manager.SimulateNodeCrash("UNKNOWN")
	assert.ErrorIs(t, err, ha.ErrNodeNotFound)

	err = manager.RecordHeartbeat("UNKNOWN", 123, time.Now())
	assert.ErrorIs(t, err, ha.ErrNodeNotFound)

	// Không có candidate nào khi failover
	_, err = manager.CheckAndTriggerFailover(time.Now())
	assert.ErrorIs(t, err, ha.ErrNoCandidateEligible)
}
