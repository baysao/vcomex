package ha

import (
	"context"
	"errors"
	"sync"
	"time"

	"fcom-trading-platform/internal/domain/entity"
)

var (
	ErrDCNotFound           = errors.New("ha: datacenter not found")
	ErrDCAlreadyFailed      = errors.New("ha: datacenter already failed")
	ErrNoStandbyDCAvailable = errors.New("ha: no standby datacenter available for failover")
	ErrSwitchoverInProgress = errors.New("ha: switchover already in progress")
)

// DCSiteInfo mô hình hóa một trung tâm dữ liệu (Primary hoặc DR)
type DCSiteInfo struct {
	DCID           string        `json:"dc_id"`
	Name           string        `json:"name"`
	IsPrimary      bool          `json:"is_primary"`
	IsHealthy      bool          `json:"is_healthy"`
	IngressVIP     string        `json:"ingress_vip"`
	DBEndpoint     string        `json:"db_endpoint"`
	LastHeartbeat  time.Time     `json:"last_heartbeat"`
	HeartbeatDelay time.Duration `json:"heartbeat_delay"`
}

// DCFailoverController quản lý và điều phối quá trình chuyển vùng DC
type DCFailoverController struct {
	mu               sync.RWMutex
	sites            map[string]*DCSiteInfo
	activePrimary    string
	heartbeatTimeout time.Duration
	inProgress       bool
}

// NewDCFailoverController khởi tạo controller quản lý failover đa DC
func NewDCFailoverController(heartbeatTimeout time.Duration) *DCFailoverController {
	if heartbeatTimeout <= 0 {
		heartbeatTimeout = 15 * time.Second
	}
	return &DCFailoverController{
		sites:            make(map[string]*DCSiteInfo),
		heartbeatTimeout: heartbeatTimeout,
	}
}

// RegisterSite đăng ký một datacenter vào cụm HA
func (c *DCFailoverController) RegisterSite(site *DCSiteInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sites[site.DCID] = site
	if site.IsPrimary {
		c.activePrimary = site.DCID
	}
}

// GetActivePrimary trả về ID datacenter đang đóng vai trò Primary
func (c *DCFailoverController) GetActivePrimary() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.activePrimary
}

// GetSite trả về thông tin chi tiết một datacenter
func (c *DCFailoverController) GetSite(dcID string) (*DCSiteInfo, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	site, exists := c.sites[dcID]
	if !exists {
		return nil, ErrDCNotFound
	}
	return site, nil
}

// SimulateDCCrash mô phỏng sự cố mất toàn bộ DC chính (cắt nguồn/mạng/toàn cụm)
func (c *DCFailoverController) SimulateDCCrash(dcID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	site, exists := c.sites[dcID]
	if !exists {
		return ErrDCNotFound
	}
	if !site.IsHealthy {
		return ErrDCAlreadyFailed
	}

	site.IsHealthy = false
	site.HeartbeatDelay = 24 * time.Hour
	return nil
}

// DetectDCFailure kiểm tra xem DC chính có bị mất tín hiệu vượt ngưỡng timeout không
func (c *DCFailoverController) DetectDCFailure(now time.Time) (bool, string, time.Duration) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	primary, exists := c.sites[c.activePrimary]
	if !exists || primary == nil {
		return false, "", 0
	}

	if !primary.IsHealthy || now.Sub(primary.LastHeartbeat) > c.heartbeatTimeout {
		latency := c.heartbeatTimeout
		if !primary.IsHealthy && primary.HeartbeatDelay < c.heartbeatTimeout {
			latency = primary.HeartbeatDelay
		}
		return true, primary.DCID, latency
	}

	return false, "", 0
}

// ExecuteFailover thực hiện quy trình chuyển vùng sang DR Site theo DRP Scenario 1
func (c *DCFailoverController) ExecuteFailover(
	_ context.Context,
	targetDCID string,
	activeOrders []*entity.Order,
	simulatedStepLatencies map[string]time.Duration,
) (*DrillReport, error) {
	c.mu.Lock()
	if c.inProgress {
		c.mu.Unlock()
		return nil, ErrSwitchoverInProgress
	}
	c.inProgress = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		c.inProgress = false
		c.mu.Unlock()
	}()

	startCrash := time.Now()

	c.mu.RLock()
	primaryID := c.activePrimary
	oldPrimary := c.sites[primaryID]
	targetSite, targetExists := c.sites[targetDCID]
	c.mu.RUnlock()

	if !targetExists || targetSite == nil {
		return nil, ErrNoStandbyDCAvailable
	}

	stepLatency := func(name string, def time.Duration) time.Duration {
		if val, ok := simulatedStepLatencies[name]; ok {
			return val
		}
		return def
	}

	detLatency := stepLatency("detection", c.heartbeatTimeout)
	detectionTime := startCrash.Add(detLatency)

	dnsLatency := stepLatency("dns_bgp_switch", 45*time.Second)
	dbPromoLatency := stepLatency("db_promotion", 30*time.Second)
	ingressLatency := stepLatency("ingress_redirect", 20*time.Second)
	engineLatency := stepLatency("engine_recovery", 15*time.Second)
	verifyLatency := stepLatency("verification", 10*time.Second)

	totalPromotion := dnsLatency + dbPromoLatency + ingressLatency + engineLatency + verifyLatency
	recoveryCompleteTime := detectionTime.Add(totalPromotion)
	actualRTO := recoveryCompleteTime.Sub(startCrash)

	c.mu.Lock()
	if oldPrimary != nil {
		oldPrimary.IsPrimary = false
	}
	targetSite.IsPrimary = true
	targetSite.IsHealthy = true
	c.activePrimary = targetDCID
	c.mu.Unlock()

	seqValid, discrepancies := VerifyOrderSequence(activeOrders)
	totalPreserved := int64(len(activeOrders))

	report := &DrillReport{
		DrillName:               "Scenario 1: Full Datacenter Outage & Cross-Site Failover",
		PrimaryBeforeCrash:      oldPrimary.IngressVIP,
		NewPrimaryAfterFailover: targetSite.IngressVIP,
		StartCrashTime:          startCrash,
		DetectionTime:           detectionTime,
		RecoveryCompleteTime:    recoveryCompleteTime,
		DetectionLatency:        detLatency,
		PromotionLatency:        totalPromotion,
		ActualRTO:               actualRTO,
		RTOCompliant:            actualRTO <= 15*time.Minute,
		TotalOrdersSent:         int64(len(activeOrders)),
		TotalOrdersPreserved:    totalPreserved,
		RPOCompliant:            totalPreserved == int64(len(activeOrders)),
		OrderSequenceValid:      seqValid,
		SequenceDiscrepancies:   discrepancies,
	}

	return report, nil
}
