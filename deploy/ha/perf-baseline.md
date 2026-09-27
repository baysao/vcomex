# Perf Baseline — mốc hiệu năng cho các phase sau

> **Mục đích:** một trang tra cứu ngắn để phase sau **so sánh**, không đo lại từ đầu.
> **Nguồn đầy đủ:** [`../../docs/perf-p99-rebaseline-13-02.md`](../../docs/perf-p99-rebaseline-13-02.md) (13-02)
> và [`../../docs/perf-load-report-101.md`](../../docs/perf-load-report-101.md) (10-01).
> **Lệnh tái lập:** [`../../perf/README.md`](../../perf/README.md) § "Re-baseline Phase 13 (13-02)".

---

## 1. Mốc đo gần nhất — Phase 13-02 (2026-09-27)

| Tầng | Chỉ số | Mốc 13-02 | Ngưỡng | Phase 10 baseline |
|---|---|---|---|---|
| **Core** (`place_order`) | P99 | **1.002–1.011 ms** | < 5ms (PRD §9.1) | 1.000–1.039 ms |
| **Core** (`trigger_engine/perOrder`) | P99 | **0.030–0.359 ms** | < 5ms (gate 12-03) | ~0.005–0.009 ms |
| **Core** throughput | orders/s | 88,104–107,655 | ≥ 5,000 TPS | 132k–296k |
| **E2E** spike 2,000 users | P99 | median **34 ms** (9/11 lần < 50; max 74) | < 50ms | 30 ms |
| **E2E** spike 2,000 users | TPS | median 16,257 | ≥ 5,000 | 16,478 |
| **E2E** spike 5,000 users | P99 | median **30 ms** (3/3) | < 50ms | 42 ms |
| **E2E** spike 5,000 users | TPS | median 17,496 | ≥ 5,000 | 17,507 |
| **E2E** error / FRD-03 false-ban | — | **0% / 0 ban** | < 1% / 0 | 0% / 0 |

**Môi trường đo:** i5-8365U (4c/8t) · 7.97GB · go1.27.0 · `GOMAXPROCS=8` · server in-memory (`cmd/server`).
**Kết luận 13-02:** đạt cả hai ngưỡng → **không cần tuning**; không phát hiện hồi quy từ Phase 11/12.

---

## 2. Ngưỡng dùng để quyết định (tra cứu nhanh)

| Ngưỡng | Giá trị | Căn cứ | Áp dụng ở đâu |
|---|---|---|---|
| Core order latency P99 | **< 5 ms** | PRD §9.1 | Benchmark `place_order`, `trigger_engine` |
| End-to-end order P99 | **< 50 ms** | ROADMAP exit Phase 10/13 | `goload -mode spike`, k6 `spike-orders.js` |
| Throughput | **≥ 5,000 TPS** | ROADMAP exit | Cả core bench lẫn e2e |
| Error rate | **< 1%** | ROADMAP exit | e2e spike |
| DR RPO / RTO | **0 / < 15 phút** | DRP §2.1 | `production_dr_runbook.md` (13-01) |

> **Quan hệ với DR:** sau failover, đường lệnh phải trở lại ngưỡng P99 < 50ms mà **không** vi phạm RPO = 0.
> Bằng chứng cả hai vế nằm ở báo cáo drill 13-03, không nằm ở file này.

---

## 3. Quy tắc khi so sánh (tránh kết luận sai)

1. **Đo ≥ 3 lần mỗi kịch bản** và lưu raw output — không ước lượng.
2. **Đọc cả TPS lẫn p99 cùng lúc**: p99 tăng kèm TPS giảm ⇒ tranh chấp CPU của máy đo, **không** phải hồi quy code.
3. **Biết độ mẫu:** p99 ở n=2,000 chỉ dựa trên ~20 mẫu (dễ đảo chiều); n=5,000 ổn định hơn (~50 mẫu).
4. **Ghi kèm điều kiện máy** (CPU, tiến trình nền). Máy 4-core dùng chung + Docker ⇒ đuôi P99 dao động mạnh.
5. **Đừng dùng số k6 qua Docker Desktop làm tín hiệu P99**: đã đo NAT làm p99 ramp 5,000 VU lên **6.66s**
   (10-01 §8.3). Muốn gate latency thật thì chạy trên runner Linux nhiều core.
6. **Không so chéo công cụ**: mốc 13-02 đo bằng `goload -mode spike` (native, dial-warmup pool) — cùng công cụ
   với lần đo 30ms/42ms của 10-02.

---

## 4. Khi nào phải mở lại việc tuning

- Core `place_order` P99 > 5ms **ổn định** qua ≥ 3 lần; **hoặc**
- E2E P99 > 50ms ở **≥ 3/5 lần chạy liên tiếp** cùng điều kiện máy; **hoặc**
- Xuất hiện `blocked_429` (FRD-03 ban nhầm) hoặc error > 1% dưới tải.

Khi đó: định vị bằng `-cpuprofile` trên `cmd/server` **kèm số liệu**, rồi mới đề xuất thay đổi.
