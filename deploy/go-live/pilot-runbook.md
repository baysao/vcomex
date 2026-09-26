# SRE & Operations Runbook — Go-Live Pilot Phase 10

> **Căn cứ:** `fcom-devops-deployment-cicd-v2.md` & `fcom-disaster-recovery-drp.md`  
> **Phiên bản hệ thống:** v1.1.0 (Milestone 2 Final)  
> **Mục tiêu SLO:** Uptime 99.99% | Order Execution Latency P99 < 50ms | Error Rate < 0.1%

---

## 1. Kiến trúc Triển khai Go-Live (Kubernetes Production Topology)

```
[Internet Users] 
       │ 
       ▼
 [Cloudflare WAF / Magic Transit DDoS Protection]
       │ (Anycast BGP)
       ▼
 [HAProxy L4/L7 Load Balancers] ── (Keepalived VIP)
       │
       ▼
 [NGINX Ingress Controller] (mTLS / TLS 1.3 Termination)
       ├── /ws             ──▶ [fcom-ws-gateway (3 Pods, HPA max 10)]
       ├── /api/v1/orders  ──▶ [fcom-order-engine (3 Pods, Memory Lock)]
       ├── /api/v1/risk    ──▶ [fcom-risk-engine-af (2 Pods)]
       └── /api/v1/bo      ──▶ [fcom-backoffice-api (2 Pods)]
```

---

## 2. Quy trình Triển khai Chuẩn (GitOps & ArgoCD Sync)

1. **Kiểm tra Pre-deployment:**
   ```bash
   # Kiểm tra trạng thái cụm Kubernetes
   kubectl get nodes -o wide
   kubectl top nodes
   
   # Kiểm tra cụm Patroni PostgreSQL 3 nodes
   patronictl -c /etc/patroni/patroni.yml list
   ```
2. **Kích hoạt Pipeline Deploy:**
   - Tạo thẻ phát hành (Release Tag): `git tag v1.1.0-pilot && git push origin v1.1.0-pilot`
   - Kiểm tra CI Pipeline trên GitHub Actions/GitLab CI:
     - `go test -race ./...` (All PASS)
     - `docker build` & quét lỗ hổng Trivy (0 Critical)
     - Ký số image qua Cosign.
3. **Đồng bộ qua ArgoCD:**
   ```bash
   argocd app sync fcom-trading-platform-pilot
   argocd app wait fcom-trading-platform-pilot --health --timeout 300
   ```

---

## 3. Bảng Chỉ số SLO & Quy tắc Cảnh báo (Monitoring & Alerting Matrix)

| Chỉ số SLO | Ngưỡng Cảnh báo Warning | Ngưỡng Báo động Critical (SEV-1) | Kênh Thông báo | Hành động Ứng cứu |
|---|---|---|---|---|
| **API Availability (Uptime)** | $< 99.99\%$ trong 5m | $< 99.90\%$ trong 1m | PagerDuty, Telegram NOC | Kích hoạt kịch bản điều tra khẩn cấp SRE |
| **Order P99 Latency** | $> 35$ms liên tục 1m | $> 50$ms liên tục 30s | Telegram SRE Alert | Tự động scale-up Pod Order Engine |
| **WebSocket Dropped Conns** | $> 2\%$ disconnects/phút | $> 5\%$ disconnects/phút | Telegram NOC | Kiểm tra ingress proxy & TCP buffers |
| **CSDL Replication Lag** | $> 100$ms | $> 500$ms | PagerDuty On-call DBA | Kiểm tra tắc nghẽn WAL, chuyển kênh mạng |
| **Order Spamming (FRD-03)** | 5 tài khoản bị khóa/giờ | $> 20$ tài khoản bị khóa/giờ | Telegram Risk Alert | Khảo sát nguy cơ tấn công từ bot mạng |

---

## 4. Kế hoạch Hoàn nguyên Sự cố (Rollback Strategy)

Trong trường hợp phát sinh lỗi nghiêm trọng sau khi triển khai phiên bản mới:
1. **Rollback Ứng dụng tức thời qua ArgoCD:**
   ```bash
   argocd app rollback fcom-trading-platform-pilot
   ```
2. **Kích hoạt Kịch bản Khẩn cấp:**
   - Nếu sập trạm CSDL: Tự động kích hoạt kịch bản Scenario 2 (`Patroni failover`).
   - Nếu sập đường mạng DC: Kích hoạt kịch bản Scenario 1 (`./deploy/ha/switch_dc.sh`).
3. **Bảo toàn Dữ liệu:**
   - Không thực hiện rollback database migration làm mất dữ liệu cột giao dịch (`orders`, `transactions`).
   - Mọi thay đổi schema phải là backward-compatible (mô hình Expand-Contract).

---

## 5. Danh bạ Hỗ trợ & Kênh Liên lạc Vận hành (Support Directory)

- **Hotline Khẩn cấp Ban Điều hành:** 1900-xxxx (Ext: 9999)
- **Kênh Telegram Tác chiến Kỹ thuật:** `https://t.me/fcom_sre_incident_war_room`
- **Email Trực ban Rủi ro:** `risk-monitoring@fcom-derivatives.vn`
