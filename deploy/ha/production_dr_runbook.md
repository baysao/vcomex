# Runbook: Production DR Drill — Scenario 1 (Full DC Failover)

> **Căn cứ tài liệu:** `fcom-disaster-recovery-drp.md` §3.1 (Scenario 1), §2.1 (SLA), §6 (lịch diễn tập)
> **Mở rộng của:** `dc_failover_runbook.md` (runbook staging/testbed — Phase 10-04, giữ nguyên)
> **Mục tiêu SLA:** **RPO = 0**, **RTO < 15 phút (900s)**, **Uptime 99.99%**
> **Phạm vi:** diễn tập trên hạ tầng **Production ngoài giờ giao dịch**. Chạy thử (`DRILL_MODE=staging`) được phép ở mọi thời điểm.

---

## 1. Cổng điều kiện tiên quyết (BẮT BUỘC — chặn trước mọi side-effect)

Diễn tập Production **bị từ chối** nếu thiếu bất kỳ điều kiện nào. Cổng được kiểm tra ở tầng code (`ValidatePreconditions`) **trước** khi mô phỏng sự cố DC và trước khi khoá chuyển vùng — lỗi trả về liệt kê đúng các điều kiện thiếu.

| # | Điều kiện (`DrillPrecondition`) | Ý nghĩa | Cách xác minh |
|:--:|---|---|---|
| 1 | `maintenance_window` | Đã mở cửa sổ bảo trì được phê duyệt | Change record / lịch bảo trì |
| 2 | `outside_trading_hours` | Ngoài giờ giao dịch (DRP §6) | Đồng hồ giao dịch MXV; cửa sổ đề xuất **22:00–06:00 Chủ Nhật** |
| 3 | `approved_by` | Có người phê duyệt theo RACI (IC hoặc CRO) | Tick ở checklist + tên người ký (không phải secret) |
| 4 | `rollback_ready` | Kế hoạch failback §5 đã sẵn sàng | Checklist mục F |
| 5 | `wal_sync_within_sLA` | Độ trễ đồng bộ WAL trong ngưỡng | `patronictl topology` — replication lag |
| 6 | `ha_validated` | Cặp HA Primary/DR đã thẩm định | HAProxy/Patroni health check |

> **Cổng ở cả hai tầng:** `RunScenario1Drill` (trước `SimulateDCCrash`) và `ExecuteFailover` (trước khoá chuyển vùng). Sau khi bị từ chối, controller **không** bị kẹt — sửa đủ điều kiện là chạy lại được ngay.

---

## 2. Ma trận RACI

| Vai trò | Phụ trách | Nhiệm vụ tại drill Production |
|---|---|---|
| **Incident Commander (IC)** | Head of Infrastructure / SRE Lead | Quyết định kích hoạt, phê duyệt `approved_by`, điều phối |
| **DBA** | Senior DBA On-call | Xác nhận WAL sync lag, theo dõi promote Patroni Leader |
| **Network / SRE** | Core Network Specialist | Fencing BGP, chuyển DNS/Anycast, VIP Ingress |
| **Trading Operations (OPS)** | Head of Trading Operations | Xác nhận sổ lệnh liền mạch, thông báo MXV và thành viên |

---

## 3. Quy trình 6 bước (DRP §3.1)

Mỗi bước ghi lại **mốc thời gian** để tính RTO. Tổng RTO = thời gian từ mất DC đến khi hệ thống sẵn sàng nhận lệnh.

| Bước | Nội dung | Lệnh | SLA từng phần |
|:--:|---|---|---|
| 1 | **Fencing** DC cũ (thu hồi BGP, cắt Ingress) | `vtysh … no neighbor … announce` · `kubectl scale deployment/ingress-nginx-controller --replicas=0 -n ingress-nginx` | ≤ 60s |
| 2 | **Network Switchover** sang DR VIP | `./deploy/ha/switch_dc.sh --from DC-1-HN --to DC-2-HCM` (thực thi bước 2) | ≤ 45s |
| 3 | **DB Promotion** — Patroni standby → Leader | `patronictl -c /etc/patroni/patroni.yml failover fcom-db-cluster --candidate db-dr-01 --force` | ≤ 30s |
| 4 | **Application Activation** — Engine + FIX Gateway | `kubectl scale deployment/fcom-order-engine --replicas=3 -n fcom-dr` · `./deploy/ha/switch_session.sh SECONDARY` | ≤ 35s |
| 5 | **Data Integrity Verification** (RPO = 0) | `./deploy/ha/verify_order_sequence.sh` (`DRILL_MODE=production`) | ≤ 10s |
| 6 | **Confirmation & Market Notification** | Thông báo MXV + thành viên; ghi nhận thời điểm sẵn sàng | — |

**Nguyên tắc Split-Brain:** bước 1 (fencing) **bắt buộc hoàn thành và xác nhận** trước khi bước 2 chuyển traffic. Không bao giờ để hai DC cùng ghi.

---

## 4. Tiêu chí DỪNG (Abort Criteria) — dừng và failback ngay nếu:

1. **Xác minh RPO thất bại** (`verify_order_sequence.sh` trả ≠ 0, hoặc có gap chuỗi `order_id`) → dữ liệu lệnh có thể đã mất → **dừng, không mở cổng giao dịch**.
2. **RTO vượt 900s** → drill đạt SLA là bắt buộc; vượt ngưỡng phải ghi nhận và review.
3. **Split-Brain phát hiện** (DC cũ vẫn nhận/ghi traffic) → dừng ngay, ưu tiên fencing.
4. **Promote DB thất bại** hoặc replication lag vượt ngưỡng → dữ liệu có thể lệch, không phục vụ giao dịch.
5. **Kết nối MXV/FIX không khôi phục** được sau bước 4 → thị trường không giao dịch được.
6. Bất kỳ bước nào **không thể thu thập bằng chứng** ở chế độ production → coi như chưa xác minh (không được coi là PASS).

> Script `switch_dc.sh` tự dừng ở **bước 5** nếu xác minh RPO thất bại (`DRILL_MODE=production`, exit ≠ 0) và báo cáo `RTO` vượt ngưỡng với **exit 3**. Không có "bỏ qua" thủ công.

---

## 5. Kế hoạch Failback (trả site chính)

Sau khi Primary DC khắc phục xong:

1. Cấu hình PostgreSQL tại Primary cũ thành **Standby** đồng bộ ngược từ DR.
2. Chờ **replication lag < 100ms** và xác nhận chuỗi `order_id` liền mạch.
3. Lên lịch bảo trì ngoài giờ giao dịch (**22:00–06:00**, cuối tuần).
4. Chạy ngược: `./deploy/ha/switch_dc.sh --from DC-2-HCM --to DC-1-HN` (`DRILL_MODE=production`).
5. Xác minh lại RPO = 0 ở site mới trở lại primary + thông báo OPS.
6. Giữ site cũ ở chế độ **standby**, không xoá dữ liệu cho tới khi báo cáo drill được duyệt.

---

## 6. Bằng chứng cần thu thập (evidence)

| # | Bằng chứng | Nguồn |
|:--:|---|---|
| 1 | Mốc thời gian từng bước + RTO tổng | Output `switch_dc.sh`, `DrillReport.StepLatencies` |
| 2 | `RPO = 0` (số lệnh gửi = số lệnh giữ, gap chuỗi = 0) | `verify_order_sequence.sh` (exit 0) + `DrillReport` |
| 3 | Snapshot điều kiện tiên quyết đã ký | `DrillReport.PreconditionSnapshot` + checklist §A |
| 4 | Trạng thái hạ tầng sau chuyển vùng | `patronictl topology`, `kubectl get pods -n fcom-dr` |
| 5 | Suy luận Uptime 99.99% (error budget) | Báo cáo drill Phase 13 |

Báo cáo tổng hợp: `docs/dr-scenario1-production-drill-report-13-03.md` (Plan 13-03).

---

## 7. Chạy thử an toàn (không cần cửa sổ bảo trì)

```bash
# Mô phỏng đầy đủ 6 bước trên testbed — KHÔNG chạm hạ tầng thật
DRILL_MODE=staging ./deploy/ha/switch_dc.sh --from DC-1-HN --to DC-2-HCM

# Luyện cổng điều kiện (kỹ thuật): gọi trực tiếp runner ở chế độ Production
# mà không truyền precondition -> phải bị từ chối với danh sách điều kiện thiếu
go test -run TestRunScenario1Drill_ProductionGateRejectsMissingPrecondition ./internal/infrastructure/ha/... -v
```

**Mã thoát của script** (để CI/ops giám sát): `0` thành công · `1` lỗi bước · `2` input sai / không xác minh được · `3` vi phạm SLA RTO.
