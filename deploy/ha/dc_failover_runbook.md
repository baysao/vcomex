# Runbook: SRE Datacenter Failover (Scenario 1 - Full DC Outage)

> **Căn cứ tài liệu:** `fcom-disaster-recovery-drp.md` §3.1 (Scenario 1)  
> **Mục tiêu SLA:** **RTO < 15 phút** (900s), **RPO = 0** (Zero loss dữ liệu giao dịch đã commit)  
> **Uptime cam kết:** **99.99%** (Downtime cho phép tối đa 52.56 phút/năm, loại trừ bảo trì)

---

## 1. Điều kiện kích hoạt Failover (Trigger Conditions)

Quy trình Scenario 1 **chỉ được kích hoạt** khi xảy ra một trong các tình huống sau:
1. **Mất hoàn toàn kết nối mạng/nguồn điện** tới Data Center chính (Primary DC - Hà Nội) quá 3 phút và NOC xác nhận không thể khôi phục trong vòng 10 phút.
2. **Thảm họa vật lý** (cháy nổ, ngập lụt, thiên tai) gây tê liệt toàn bộ hạ tầng tại Primary DC.
3. **Lệnh từ Trưởng ban Quản lý Rủi ro (Chief Risk Officer - CRO) hoặc Ban Giám đốc**.

---

## 2. Ma trận Trách nhiệm & Liên lạc Khẩn cấp (RACI)

| Vai trò | Phụ trách | Nhiệm vụ chính |
|---|---|---|
| **Incident Commander (IC)** | Head of Infrastructure / SRE Lead | Ra quyết định kích hoạt failover, điều phối các đội |
| **Database Administrator (DBA)** | Senior DBA On-call | Giám sát đồng bộ WAL, xác nhận promote Patroni Leader tại DR |
| **Network / SRE Engineer** | Core Network Specialist | Điều chuyển BGP Anycast, Global DNS Cloudflare, VIP Ingress |
| **Trading Operations (OPS)** | Head of Trading Operations | Xác nhận tính toàn vẹn sổ lệnh, thông báo MXV và Thành viên |

---

## 3. Quy trình 6 bước Chuyển vùng Khẩn cấp (Execution Steps)

```
[BƯỚC 1] Fencing DC cũ 
   └── Thu hồi BGP routes, ngắt Ingress traffic tránh Split-Brain
[BƯỚC 2] Network Switchover
   └── Chuyển BGP Anycast / Cloudflare DNS sang DR VIP (10.200.1.10)
[BƯỚC 3] DB Promotion
   └── Promote Patroni PostgreSQL tại DR Site (DC-2-HCM) lên Leader
[BƯỚC 4] Application Activation
   └── Scale-up Trading Engine, Order Router, FIX Gateway Pods tại DR
[BƯỚC 5] Data Integrity Verification
   └── Chạy verify_order_sequence.sh xác nhận RPO = 0
[BƯỚC 6] Final Confirmation & Market Notification
   └── Thông báo hệ thống sẵn sàng giao dịch trở lại
```

### Chi tiết các bước thực hiện bằng lệnh:

#### Bước 1: Cô lập Datacenter cũ (Fencing)
Ngăn chặn hiện tượng ghi đè 2 đầu (Split-Brain) khi mạng DC cũ chập chờn:
```bash
# Trên Router Biên: Thu hồi BGP route cho dải IP DC cũ
vtysh -c "configure terminal" -c "router bgp 65001" -c "no neighbor 10.100.0.1 announce"

# Ngắt Ingress Controller tại DC cũ
kubectl scale deployment/ingress-nginx-controller --replicas=0 -n ingress-nginx
```

#### Bước 2: Chuyển hướng Network Traffic sang DR
```bash
# Chạy script tự động điều hướng hạ tầng
./deploy/ha/switch_dc.sh DC-1-HN DC-2-HCM
```

#### Bước 3: Promote PostgreSQL DR Cluster
```bash
# Kiểm tra trạng thái replication trước khi promote
patronictl -c /etc/patroni/patroni.yml topology

# Thực hiện failover sang node standby tại DR
patronictl -c /etc/patroni/patroni.yml failover fcom-db-cluster --candidate db-dr-01 --force
```

#### Bước 4: Kích hoạt ứng dụng tại DR
```bash
# Kích hoạt FIX Gateway kết nối Leased Line dự phòng Viettel tới MXV
./deploy/ha/switch_session.sh SECONDARY

# Scale up Order Engine tại DR namespace
kubectl scale deployment/fcom-order-engine --replicas=3 -n fcom-dr
```

#### Bước 5: Thẩm tra RPO = 0
```bash
# Kiểm tra chuỗi thứ tự lệnh, bảo đảm không có lỗ hổng (Gap)
./deploy/ha/verify_order_sequence.sh
```

---

## 4. Kế hoạch Phục hồi & Trả lại Site chính (Failback Plan)

Sau khi Primary DC được khắc phục hoàn toàn:
1. Thiết lập cấu hình PostgreSQL tại Primary cũ thành **Standby Replica** đồng bộ ngược từ DR Site.
2. Chờ thời gian đồng bộ LSN (Replication Lag < 100ms).
3. Lên lịch bảo trì ngoài giờ giao dịch (22:00 - 06:00 ngày cuối tuần) để chuyển giao ngược lại.
4. Chạy lại `./deploy/ha/switch_dc.sh DC-2-HCM DC-1-HN`.
