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

> **Mã hoá trong code (`internal/infrastructure/ha/production_drill.go`):** runner Production đánh giá
> lại các tiêu chí trên và ghi kết quả vào `ProductionDrillReport.Aborted` / `AbortStep` / `AbortReason`:
> mục **1** (RPO & gap chuỗi) · mục **2** (ngân sách RTO 900s) · mục **3** (split-brain) · cộng **SLA từng
> phần** của §3. Thứ tự ưu tiên báo cáo: mất dữ liệu → split-brain → SLA bước cụ thể → tổng RTO.
> Mục **4** (promote DB) đã trả `error` từ `ExecuteFailover`; mục **5** (FIX/MXV) và **6** (thu bằng chứng)
> thuộc phạm vi vận hành — `switch_dc.sh` xử lý mục 6 bằng cách trả `exit 2` thay vì báo thành công.
> Vòng chạy vi phạm tiêu chí DỪNG vẫn **trả về báo cáo** (kèm lý do) để lưu bằng chứng phân tích.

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

# Luyện đủ cổng + 6 bước + tiêu chí DỪNG (8 test)
go test -run TestRunProductionScenario1Drill ./internal/infrastructure/ha/... -v
```

**Mã thoát của script** (để CI/ops giám sát): `0` thành công · `1` lỗi bước · `2` input sai / không xác minh được · `3` vi phạm SLA RTO.

> ⚠️ **`exit 0` ở chế độ `staging` KHÔNG đồng nghĩa RPO = 0.** Khi `psql` có mặt nhưng DB không reachable,
> `verify_order_sequence.sh` trả `exit 1` (WARN) và `switch_dc.sh` vẫn kết luận thành công. Muốn kết
> luận RPO = 0 phải chạy `DRILL_MODE=production` với DB thật — nếu không, script dừng ở bước 5 với `exit 2`.

---

## 8. Điểm vào chương trình & kết quả vòng chạy gần nhất

**Điểm vào duy nhất cho diễn tập Production:** `ha.RunProductionScenario1Drill(ctx, ctrl, opts)`
(`internal/infrastructure/ha/production_drill.go`). Hàm bọc `RunScenario1Drill` (không nhân bản logic
chuyển vùng), ép chế độ `production`, áp cổng 6 điều kiện, tách độ trễ thành **6 bước** kèm SLA từng
phần + mốc thời gian tích luỹ, rồi đánh giá tiêu chí DỪNG. Báo cáo trả về là `ProductionDrillReport`
(nhúng `DrillReport` chung nên JSON được phẳng hoá).

```go
report, err := ha.RunProductionScenario1Drill(ctx, ctrl, ha.ProductionDrillOptions{
    TargetDC:      "DC-2-HCM",
    ActiveOrders:  activeOrders,
    Precondition:  pre,                   // đủ 6 điều kiện, nếu không sẽ bị từ chối
    StepLatencies: measuredStepLatencies, // đo thật; nil = dùng mặc định của ExecuteFailover
    StepSLAs:      nil,                   // nil = SLA mặc định §3; có thể siết lại theo tên bước
    RTOBudget:     ha.DefaultProductionRTOBudget, // 15 phút
})
```

**Kết quả vòng chạy 2026-09-27 (modeled, production-profile):** RTO **90s** (< 900s) · RPO **10/10, 0 gap** ·
6/6 bước trong SLA · `split_brain_detected=false` · `aborted=false` · 3/3 exit criteria Phase 13 đạt
(trong phạm vi modeled). Bảng chi tiết từng bước, log 3 lần chạy harness, phân tích ngân sách lỗi uptime
và danh sách hạng mục **chưa kiểm chứng trên hạ tầng thật**: `docs/dr-scenario1-production-drill-report-13-03.md`.
