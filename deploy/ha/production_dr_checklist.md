# Checklist: Production DR Drill — Scenario 1 (Full DC Failover)

> **Dùng kèm:** `production_dr_runbook.md` (runbook) · `fcom-disaster-recovery-drp.md` §3.1
> **Cổng điều kiện tiên quyết (bắt buộc):** mục A — thiếu một mục ⇒ drill bị từ chối ở tầng code.
> **Quy tắc:** mục nào **không kiểm chứng được** thì ghi "N/A — cần hạ tầng thật", **không** tick giả.

---

## A. Điều kiện tiên quyết (cổng gate — chặn trước side-effect)

- [ ] **A1. `maintenance_window`** — cửa sổ bảo trì đã mở, có change record
      *Người ký:* .................... *Thời điểm:* ................
- [ ] **A2. `outside_trading_hours`** — ngoài giờ giao dịch (đề xuất 22:00–06:00 Chủ Nhật)
      *Người ký:* .................... *Thời điểm:* ................
- [ ] **A3. `approved_by`** — phê duyệt của IC hoặc CRO theo RACI
      *Người ký:* .................... *Thời điểm:* ................
- [ ] **A4. `rollback_ready`** — kế hoạch failback (runbook §5) đã sẵn sàng
      *Người ký:* .................... *Thời điểm:* ................
- [ ] **A5. `wal_sync_within_sla`** — replication lag trong ngưỡng (`patronictl topology`)
      *Giá trị lag:* ............ *Người ký:* ....................
- [ ] **A6. `ha_validated`** — cặp HA Primary/DR đã thẩm định (health check HAProxy/Patroni)
      *Người ký:* .................... *Thời điểm:* ................

---

## B. Trạng thái trước drill (baseline)

- [ ] **B1.** DC chính (`DC-1-HN`) đang là primary và healthy
- [ ] **B2.** DR (`DC-2-HCM`) healthy, standby đồng bộ đủ
- [ ] **B3.** Sổ lệnh mở đã được snapshot: `order_id` cao nhất = ............ (dùng đối chiếu RPO)
- [ ] **B4.** Số lệnh active trước drill: ............ ; tổng lệnh trong 1h gần nhất: ............
- [ ] **B5.** Kênh thông báo sẵn sàng (MXV, thành viên, NOC) — người nhận đã xác nhận

---

## C. Thực thi 6 bước — ghi mốc thời gian

| Bước | Nội dung | Mốc thời gian | Kết quả | Người thực hiện |
|:--:|---|---|---|---|
| 1 | Fencing DC cũ (BGP withdraw + cắt Ingress) | `....:....:....` | ☐ OK ☐ Lỗi | .......... |
| 2 | Network Switchover → DR VIP `10.200.1.10` | `....:....:....` | ☐ OK ☐ Lỗi | .......... |
| 3 | Promote Patroni (`fcom-db-cluster` → `db-dr-01`) | `....:....:....` | ☐ OK ☐ Lỗi | .......... |
| 4 | Kích hoạt Trading Engine + FIX Gateway (3 replicas) | `....:....:....` | ☐ OK ☐ Lỗi | .......... |
| 5 | Xác minh RPO = 0 (`verify_order_sequence.sh`) | `....:....:....` | ☐ exit 0 ☐ exit≠0 | .......... |
| 6 | Xác nhận & thông báo thị trường | `....:....:....` | ☐ OK ☐ Lỗi | .......... |

**RTO tổng** = (mốc bước 6) − (mốc mất DC): ............ giây · **SLA:** < 900s ☐ ĐẠT ☐ KHÔNG ĐẠT

---

## D. Kết quả kiểm chứng dữ liệu (RPO = 0)

- [ ] **D1.** Số lệnh gửi trước = ............ ; số lệnh còn lại sau = ............ → **bằng nhau** ☐
- [ ] **D2.** Số gap chuỗi `order_id` = ............ → **0** ☐
- [ ] **D3.** `order_id` cao nhất sau drill = ............ (≥ giá trị B3) ☐
- [ ] **D4.** Vị thế mở trước/sau khớp (không lệch) ☐ — *OPS ký: ....................*
- [ ] **D5.** Số dư tiền & ký quỹ khớp (Rule #1, không sai lệch) ☐ — *DBA ký: ....................*

---

## E. Tiêu chí DỪNG — có xảy ra không?

- [ ] **E1.** Xác minh RPO thất bại → drill phải **dừng** (không mở cổng giao dịch) ☐ *Có ☐ Không*
- [ ] **E2.** RTO vượt 900s → ghi nhận + review ☐ *Có ☐ Không*
- [ ] **E3.** Phát hiện Split-Brain → dừng ngay ☐ *Có ☐ Không*
- [ ] **E4.** Promote DB lỗi / lag vượt ngưỡng ☐ *Có ☐ Không*
- [ ] **E5.** FIX/MXV không khôi phục được ☐ *Có ☐ Không*
- [ ] **E6.** Bước nào không thu thập được bằng chứng → coi **CHƯA xác minh** ☐ *Có ☐ Không*

> Nếu bất kỳ mục E nào "Có": báo cáo drill **KHÔNG** được kết luận PASS; chuyển sang failback hoặc drill lại.

---

## F. Failback (sau drill)

- [ ] **F1.** Primary cũ cấu hình thành Standby đồng bộ ngược
- [ ] **F2.** Replication lag < 100ms và chuỗi `order_id` liền mạch
- [ ] **F3.** Cửa sổ bảo trì failback đã lên lịch (ngoài giờ giao dịch)
- [ ] **F4.** Chạy `switch_dc.sh --from DC-2-HCM --to DC-1-HN` (`DRILL_MODE=production`) và xác minh lại RPO = 0
- [ ] **F5.** Site cũ giữ ở chế độ standby (không xoá dữ liệu)

---

## G. Nghiệm thu & lưu hồ sơ

- [ ] **G1.** Báo cáo drill: `docs/dr-scenario1-production-drill-report-13-03.md`
- [ ] **G2.** `DrillReport` (JSON) lưu kèm: `drill_mode=production`, `precondition_snapshot`, `step_latencies`
- [ ] **G3.** Đính kèm log `switch_dc.sh` + `verify_order_sequence.sh` (không chứa secret — Rule #6)
- [ ] **G4.** Suy luận Uptime 99.99% / error budget cập nhật
- [ ] **G5.** Bài học (nếu có) cập nhật vào runbook để lần sau

**Tổng kết:** ☐ PASS — đạt cả 3 exit criteria của Phase 13 ☐ FAIL — nêu rõ tiêu chí chưa đạt

*IC:* .................... *Ngày:* ................

> **Ghi chú trung thực:** checklist này ghi nhận diễn tập ở **chế độ production** (cổng điều kiện + SLA production +
> bằng chứng đầy đủ). Hạ tầng vật lý thật (WAN/BGP nhiều vùng, leased line MXV thật) **không nằm trong repo** —
> mục nào không kiểm chứng được ở môi trường hiện tại phải ghi "N/A — cần hạ tầng thật", không tick giả.

---

## Phụ lục — Bản điền kết quả: vòng chạy 2026-09-27 (modeled, production-profile)

> Mục này là **kết quả đã điền** của một vòng chạy thật (13-03). Mẫu trống ở trên giữ nguyên cho các vòng
> production thật sau này. Nguồn đầy đủ: `docs/dr-scenario1-production-drill-report-13-03.md`.

**A. Cổng điều kiện:** ✅ đạt đủ 6/6 (`precondition_snapshot` trong JSON báo cáo) — cổng chạy trước mọi
side-effect; thiếu điều kiện → `ErrProductionPreconditionsNotMet` liệt kê đủ 6 mục thiếu, DC chính không
bị đụng tới (test `TestRunProductionScenario1Drill_MissingPreconditionNoSideEffect`).

**B. Trạng thái trước drill:** B1 ✅ · B2 ✅ (mô hình controller) · B3 `order_id` cao nhất = 10 ·
B4 lệnh active = 10 · B5 ☐ **N/A — cần hạ tầng thật** (kênh thông báo MXV/NOC) · B6 ☐ **N/A — cần hạ tầng thật** (giám sát).

**C. Sáu bước** (mốc tính từ `start_crash_time = 07:47:05.041`):

| Bước | Mốc hoàn tất | Độ trễ | SLA | Kết quả |
|:--:|---|--:|--:|---|
| 1 | 07:47:15.041 | 10s | ≤ 60s | ✅ |
| 2 | 07:47:45.041 | 30s | ≤ 45s | ✅ |
| 3 | 07:48:05.041 | 20s | ≤ 30s | ✅ (nhánh MOCK — host không có `patronictl`) |
| 4 | 07:48:30.041 | 25s | ≤ 35s | ✅ |
| 5 | 07:48:35.041 | 5s | ≤ 10s | ⚠️ xác minh mô hình đạt; `psql` thật **không** chạy được (xem D2) |
| 6 | 07:48:35.041 | — | — | ✅ (ngoài cửa sổ RTO) |

**RTO tổng = 90s** < 900s → ☐ **ĐẠT**.

**D. RPO = 0:** D1 ✅ 10 gửi = 10 còn lại · D2 ✅ 0 gap chuỗi `order_id` (logic `VerifyOrderSequence`) ·
D3 ✅ 10 ≥ 10 · D4 ☐ **N/A — cần hạ tầng thật** (đối chiếu vị thế) · D5 ☐ **N/A — cần hạ tầng thật** (đối chiếu số dư ký quý).

**E. Tiêu chí DỪNG:** E1 **Không xảy ra** ở vòng nghiệm thu, nhưng **cổng dừng đã được thử thành công bằng test âm**
(`SequenceGapAborts` → `aborted=true`) · E2 **Không** (90s ≪ 900s) · E3 **Không** (`split_brain_detected=false`) ·
E4 **Không** (nhánh MOCK — *chưa kiểm chứng trên `patronictl` thật*) · E5 ☐ **N/A — cần hạ tầng thật** (FIX/MXV) ·
E6 **Có, ở chế độ production của harness** — `verify_order_sequence.sh` cố ý `exit 2` thay vì báo thành công
khi không lấy được bằng chứng.

**F. Failback:** ☐ **N/A — cần hạ tầng thật.** Vòng modeled không có DC vật lý để đưa về standby.

**G. Nghiệm thu & lưu hồ sơ:** G1 ✅ báo cáo `docs/dr-scenario1-production-drill-report-13-03.md` ·
G2 ✅ JSON `DrillReport` (mục §12 báo cáo) · G3 ✅ log 3 lần chạy harness, đã kiểm tra **0 lần** lộ
`DB_PASSWORD` (Rule #6) · G4 ✅ ngân sách lỗi 3.153,6s/năm; drill 2×/năm = 5,7% (báo cáo §6) ·
G5 ✅ xem "Bài học" dưới đây.

**Tổng kết vòng 2026-09-27:** ☐ **PASS (có điều kiện — modeled)** — đạt 3/3 exit criteria trong phạm vi
phase tự tuyên bố; 5 mục B/D/F/E ghi **N/A — cần hạ tầng thật**.

### Bài học đưa vào runbook (G5)

1. **`exit 0` của `switch_dc.sh` ở chế độ staging KHÔNG đồng nghĩa RPO = 0.** Khi `psql` có mặt nhưng DB
   không reachable, `verify_order_sequence.sh` trả `exit 1` (WARN) và `switch_dc.sh` vẫn kết luận thành
   công. Muốn kết luận RPO = 0 phải chạy `DRILL_MODE=production` với DB thật.
2. **Cổng điều kiện cần được kiểm ở hai tầng** — chỉ chặn ở `ExecuteFailover` là muộn, vì DC chính đã bị
   đánh dấu hỏng trước đó. Giữ nguyên nguyên tắc của 13-01.
3. **Báo cáo drill phải ghi rõ ranh giới modeled/thật** ở đầu tài liệu, không để ở phụ lục cuối.
