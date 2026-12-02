# VComex Commodity Derivatives Trading Platform

> Nền tảng giao dịch phái sinh hàng hóa thế hệ mới kết nối Sở Giao dịch Hàng hóa Việt Nam (MXV), xử lý khớp lệnh độ trễ thấp (< 5ms), kiểm soát rủi ro thời gian thực và quản trị nghiệp vụ môi giới/kế toán toàn diện.

## In English

VComex is a commodity derivatives trading platform for brokers connected to the Mercantile Exchange of Vietnam (MXV): order entry, real-time risk checks, and the brokerage and accounting back office. It is my own project, built from September 2026.

- **Backend:** Go (clean architecture: `domain`, `usecase`, `adapter`, `delivery`, `infrastructure`), PostgreSQL via `pgx`, all money in `shopspring/decimal` and `NUMERIC(18,4)`, never floats.
- **Clients:** Next.js 16 web trading app (`web/`) and a Flutter mobile app (`mobile/`).
- **Local stack:** `docker compose up` starts PostgreSQL 16, Redis 7, Kafka, the order engine and the web app.
- **Measured:** 5,000 TPS sustained and P99 under 5 ms on the core order path (risk check plus routing), from `BenchmarkPlaceOrder` in `internal/usecase/order/place_order_bench_test.go`. Run it with `go test -bench PlaceOrder ./internal/usecase/order/`. End-to-end HTTP/WebSocket latency is a separate, larger budget.
- **Tests:** 178 Go test files.

The rest of this document is in Vietnamese.

---

## 1. Tổng quan Dự án (Project Overview)

**VComex Trading Platform** là hệ thống giao dịch tài chính phái sinh hoàn chỉnh tuân thủ các quy định nghiệp vụ của Sở Giao dịch Hàng hóa Việt Nam (MXV) và pháp luật Việt Nam. Hệ thống được thiết kế theo kiến trúc hướng sự kiện (Event-Driven Architecture) với các mục tiêu kỹ thuật cốt lõi:
- **Độ trễ xử lý lệnh:** < 5ms tại Core Order Engine.
- **Thông lượng hệ thống:** 5,000 TPS đồng thời.
- **Độ chính xác tài chính tuyệt đối:** Không bao giờ sử dụng `float`/`double`; toàn bộ số dư, ký quỹ, phí thuế và lãi lỗ được tính toán trên kiểu `shopspring/decimal` (Go) và `NUMERIC(18,4)` (PostgreSQL).
- **Bảo toàn dữ liệu tài sản:** Khóa lạc quan (`version_id`) và lưu vết kiểm toán (Audit Trail) đầy đủ cho mọi biến động số dư.

---

## 2. Ngăn xếp Công nghệ (Tech Stack)

| Lớp (Layer) | Công nghệ lựa chọn | Mục đích & Lý do kỹ thuật |
| :--- | :--- | :--- |
| **Order Engine** | Go (QuickFIX/Go) | Đạt độ trễ microsecond, goroutines tối ưu đa luồng, định tuyến điện FIX Protocol tốc độ cao. |
| **Business Microservices** | Go (Chi / Gin / gRPC) | Đồng nhất toàn bộ backend bằng Go: khởi động tức thời, tiêu thụ ít tài nguyên RAM, goroutines xử lý đồng thời cao, tính toán tiền tệ chính xác tuyệt đối qua `shopspring/decimal`. |
| **Web Trading Frontend** | Next.js (React) + TypeScript | SSR hỗ trợ SEO, kết nối WebSocket Netty và tích hợp TradingView Charting Library. |
| **Mobile Application** | Flutter / React Native | Trải nghiệm 60fps mượt mà trên iOS/Android, hỗ trợ xác thực sinh trắc học (Biometrics). |
| **Backoffice Portal** | React / Angular + Vite | Cổng quản trị phân quyền Maker-Checker cho kế toán, môi giới và giám sát rủi ro. |
| **Primary Database** | PostgreSQL 16 (HA Cluster) | Cơ sở dữ liệu quan hệ mạnh mẽ, ACID, partition bảng `orders` theo thời gian. |
| **State Cache & Pub/Sub** | Redis 7 (Open Source Cluster / Sentinel) | In-memory Orderbook, trạng thái vị thế thời gian thực, khóa phân tán Redlock (Tự chủ hạ tầng, 0% chi phí bản quyền). |
| **Event Streaming Bus** | Apache Kafka | Lưu vết bất biến (Event Sourcing), tách biệt luồng xử lý và báo cáo (CQRS). |
| **Exchange Connectivity** | FIX Protocol 4.4 (QuickFIX/Go) | Chuẩn truyền thông giao dịch tài chính quốc tế kết nối trực tiếp cổng Sở MXV. |
| **DevOps & Infrastructure**| Kubernetes, Helm, ArgoCD, Prometheus, Grafana | Tự động mở rộng (HPA), triển khai GitOps CI/CD không gián đoạn dịch vụ. |

---

## 3. Kiến trúc Hệ thống & Luồng Dữ liệu (Architecture & Data Flow)

Hệ thống hoạt động theo mô hình Microservices phân tán với các thành phần chính:

```
[Web / Mobile Clients] 
          │ (HTTPS REST / WSS)
          ▼
   [API Gateway & WS Gateway]
          │
  ┌───────┴───────────────────────┬─────────────────────────┐
  ▼                               ▼                         ▼
[Order Service]          [Risk Engine (<2ms)]      [Cash & Margin Service]
  │ (Hold Margin)                 ▲                         ▲
  ▼                               │                         │
[Kafka Event Bus] ────────────────┴─────────────────────────┘
  │
  ├───────────────────────────────┐
  ▼                               ▼
[MXV FIX Adapter (35=D/F/G)]    [Position Service]
  │                               │
  ▼                               ▼
[Sở MXV]                  [PostgreSQL / Redis]
```

### Các nguyên tắc luồng xử lý:
1. **Pre-trade Risk Check In-Memory:** Trước khi phát sinh điện FIX gửi Sở, hệ thống kiểm tra 5 điều kiện (Trạng thái TK, Hạn mức, Ký quỹ ban đầu IMR, Biên độ giá) trên Redis trong < 2ms.
2. **CQRS & Event Sourcing:** Khớp lệnh phát sinh sự kiện lên Kafka; các dịch vụ Số dư và Vị thế tiêu thụ bất đồng bộ để cập nhật báo cáo, đảm bảo không block luồng xử lý lệnh chính.

---

## 4. Mô hình Dữ liệu Cốt lõi (Core Data Model)

* **Account & SubAccount:** Phân tách tài khoản chính và các tiểu khoản phái sinh (Future / Nano). Mọi cập nhật số dư đều kiểm tra `version_id`.
* **Contract:** Danh mục hợp đồng hàng hóa (Nông sản, Kim loại, Năng lượng), chứa bước giá (`tick_size`), giá trị bước giá (`tick_value`) và tỷ lệ ký quỹ ban đầu (`imr`).
* **Order & ExecutionReport:** Quản lý vòng đời lệnh từ khi tiếp nhận (`PENDING_NEW`) tới khi khớp lệnh toàn phần (`FILLED`) hoặc hủy (`CANCELED`).
* **Position:** Quản lý số lượng mở Mua (`long_qty`), Bán (`short_qty`) và giá vốn bình quân gia quyền.
* **CashTransaction:** Ghi nhận toàn bộ luồng tiền nộp/rút theo bảng mã chuẩn (DT01–DT62) với cơ chế phê duyệt 2 bước (Maker-Checker).

---

## 5. Bề mặt API (API Surface)

### Nhóm API RESTful
- `/api/v1/auth`: Đăng nhập, làm mới Access/Refresh Token, xác thực 2FA TOTP/SMS.
- `/api/v1/orders`: Đặt lệnh mới (yêu cầu Trading PIN + HMAC-SHA256 signature), sửa lệnh, hủy lệnh.
- `/api/v1/positions`: Truy vấn vị thế và danh mục đầu tư.
- `/api/v1/cash`: Lập yêu cầu nộp/rút tiền tài khoản và chuyển tiền ký quỹ MXV.
- `/api/v1/bo/*`: Nghiệp vụ phê duyệt Backoffice dành riêng cho kế toán và nhân viên vận hành.

### Nhóm Kênh Realtime (WebSocket Gateway)
- `wss://ws-market.fcomtrading.vn/ws/v1`: Kênh công khai stream Ticker giá, Nến OHLCV, Bảng độ sâu thị trường DOM L2.
- `wss://ws-trading.fcomtrading.vn/ws/v1`: Kênh riêng tư gửi thông báo khớp lệnh tức thời, biến động số dư và cảnh báo rủi ro vi phạm tỷ lệ ký quỹ.

---

## 6. Tiêu chuẩn Giao diện & Trải nghiệm Người dùng (UI/UX)

- **Nguyên tắc hiển thị số:** Bắt buộc áp dụng `font-variant-numeric: tabular-nums` cho mọi bảng biểu, sổ lệnh và báo cáo tài chính để dữ liệu không bị rung giật khi cập nhật realtime.
- **Bảng màu giao diện:**
  - Dark Theme mặc định: Tối ưu cho mắt của Trader làm việc liên tục nhiều giờ.
  - Tăng / Mua: Xanh lá (`#00C087`).
  - Giảm / Bán: Đỏ (`#F6465D`).
  - Cảnh báo Ký quỹ: Cam hổ phách (`#FFA800`).
- **Thành phần cốt lõi:** Bảng giá DOM L2 tốc độ cao, Biểu đồ kỹ thuật tương tác, Widget đặt lệnh nhanh 1-Click.

---

## 7. Các Quyết định Thiết kế Kiến trúc (Design Decisions)

1. **Tuyệt đối không dùng Float/Double:** Toàn bộ hệ thống dùng `shopspring/decimal` (Go) và `NUMERIC(18,4)` (PostgreSQL) nhằm loại bỏ triệt để sai số làm tròn tài chính.
2. **Kiểm tra rủi ro In-Memory trên Redis Cluster:** Đảm bảo độ trễ xác thực tiền ký quỹ khả dụng < 2ms trước khi điện giao dịch được đẩy lên MXV.
3. **Mô hình Phê duyệt Kép Maker-Checker:** Bắt buộc áp dụng cho toàn bộ giao dịch điều chỉnh số dư (DC04, DC05) và rút tiền (DT31, DT60).
4. **Bảo mật không lưu vết Secret dạng rõ:** Mã PIN, OTP, mật khẩu và khóa phiên kết nối FIX được mã hóa và loại bỏ hoàn toàn khỏi các file log vận hành.
5. **Khóa lạc quan trên tài khoản tiền:** Ngăn chặn tuyệt đối tình trạng race condition khi người dùng đặt nhiều lệnh đồng thời từ nhiều thiết bị.
6. **Đồng nhất ngăn xếp Backend bằng Go:** Sử dụng Go cho cả Order Engine, Risk Engine và toàn bộ Core Microservices (Cash, Position, Risk, EOD, Auth). Quyết định này giúp loại bỏ sự phân mảnh công nghệ giữa Go và Java, chia sẻ 100% Go structs/DTOs và protobuf/gRPC models, giảm thiểu đáng kể mức tiêu thụ RAM, tăng tốc độ khởi động container (< 1s), và tối ưu hóa chi phí vận hành hạ tầng Kubernetes.

---

---

## 8. Lộ trình Chiến lược 16 Epics & Phân kỳ Quý (Strategic Roadmap & 16 Epics)

Hệ thống được quy hoạch theo danh mục 16 sáng kiến chiến lược (EPC-01 → EPC-16) xếp hạng ưu tiên theo mô hình **RICE Scoring** từ tài liệu [fcom-product-roadmap-v2.md](docs/fcom-product-roadmap-v2.md):

### 8.1 Danh mục 16 Epics & Thứ hạng RICE
| Rank | Mã Epic | Tên Sáng kiến | Phân kỳ | Giả thuyết Giá trị & Đo lường |
|:---:|:---|:---|:---:|:---|
| **#1** | **EPC-03** | Realtime Risk Engine (AF) | Q1-Q2 | Tự động giám sát AF, Call Margin, Force Close < 100ms khi AF ≤ ngưỡng. |
| **#2** | **EPC-01** | Financial & Margin Engine | Q1 | Động cơ tài chính `version_id`, ký quỹ đa tiền tệ, sai lệch số dư = 0. |
| **#3** | **EPC-15** | Design System Đa nền tảng | Q1 | Chuẩn hóa Tokens, bảng màu Up/Down/Ref, font `tabular-nums` cho Web/App. |
| **#4** | **EPC-14** | HA, DR & SRE Observability | Q1-Q3 | Kiến trúc Active-Passive DC-1/DC-2, Patroni failover < 30s, RTO < 15 phút. |
| **#5** | **EPC-06** | Web Backoffice & Duyệt 9999 | Q2 | Chuẩn hóa quy trình Maker-Checker duyệt tiền DT01–DT62, phân quyền RBAC. |
| **#6** | **EPC-07** | MXV 13-Catalog EOD Reconcile | Q2 | Tự động đối chiếu 13 danh mục Sở MXV cuối ngày hoàn thành < 15 phút. |
| **#7** | **EPC-13** | Security & Immutable Audit Trail | Q1 | Mã hóa AES-256-GCM + Audit Log Hash Chain WORM S3 + Fraud rules FRD-01→05. |
| **#8** | **EPC-02** | Core Order Engine & FIX Gateway | Q1 | Khớp lệnh In-Memory QuickFIX/Go 4.4, P99 < 50ms, thông lượng > 5.000 TPS. |
| **#9** | **EPC-16** | Performance & Load Engineering | Q2 | Spike Gate 2.000 users đồng thời, WebSocket 10.000 concurrent < 50ms. |
| **#10**| **EPC-04** | Investor Web Trading Platform | Q2 | Web Next.js chuyên nghiệp, TradingView Chart, DOM L2, load < 1,5s. |
| **#11**| **EPC-08** | Bank Gateway Tự động 24/7 | Q3 | Nộp/rút tiền tự động liên ngân hàng (VCB, BIDV...) thành công > 98% < 30s. |
| **#12**| **EPC-09** | Advanced Order Suite (OCO/Trailing) | Q3 | Lệnh OCO, Trailing Stop tự trượt động bảo vệ lợi nhuận cho NĐT. |
| **#13**| **EPC-05** | Native Mobile App (iOS/Android) | Q2 | Flutter Native 60fps, FaceID/Biometrics, Push Notification retry 3 lần. |
| **#14**| **EPC-10** | TVKD Margin Trading | Q4 | Cấp vốn vay ký quỹ ưu đãi, tính lãi vay tự động cuối ngày (`CIINTACR`). |
| **#15**| **EPC-11** | Spread Trading & Block Trade | Q4 | Giao dịch cặp hợp đồng tương quan, bù trừ ký quỹ chênh lệch giá Spread. |
| **#16**| **EPC-12** | Copy Trade & Algo Backtest | Q4 | Nền tảng eMaster / eFollower, Slippage Guard và Robot tự động hóa GD. |

### 8.2 Lộ trình Phân kỳ 4 Quý & Cột mốc Go-Live (M1 – M4)
* **Quý 1/2026 — Milestone 1 (M1): Nền móng Cốt lõi, Bảo mật & Testnet MXV**
  - **Trọng tâm:** EPC-01, EPC-02, EPC-13, EPC-14, EPC-15.
  - **Exit Criteria:** `TC_ORD_001..003` pass; Vault rotation dry-run OK; Thông tuyến Testnet MXV; DR DB Failover RTO < 30s.
* **Quý 2/2026 — Milestone 2 (M2): Giao diện Giao dịch, Load Testing & Go-Live Pilot**
  - **Trọng tâm:** EPC-03, EPC-04, EPC-05, EPC-06, EPC-07, EPC-16.
  - **Exit Criteria:** `TC_AUTH_004`, `TC_CASH_001..002`, `TC_RISK_004` pass; 0 deadlock DB khi Spike 2.000 users/s; Go-Live Pilot 500 khách hàng.
* **Quý 3/2026 — Milestone 3 (M3): Tự động hóa Dòng tiền 24/7 & Lệnh Nâng cao**
  - **Trọng tâm:** EPC-08, EPC-09, Tinh chỉnh Latency P99 < 50ms & Diễn tập DR Full-DC.
  - **Exit Criteria:** `TC_CASH_004` pass; > 90% nộp/rút tự động qua Bank Gateway; `TC-ORD-OCO-01`, `TC-ORD-TRL-01` pass.
* **Quý 4/2026 — Milestone 4 (M4): Mở rộng Hệ sinh thái Phái sinh Giai đoạn 2**
  - **Trọng tâm:** EPC-10 (Margin Trading), EPC-11 (Spread Trading), EPC-12 (Copy Trade).
  - **Exit Criteria:** Ra mắt chính thức hệ sinh thái phái sinh toàn diện VComex v2.0.

---

## 9. Tài liệu Kỹ thuật Tham chiếu (References)

- Lộ trình Chiến lược: [fcom-product-roadmap-v2.md](docs/fcom-product-roadmap-v2.md)
- PRD & Nghiệp vụ: [prd-fcom-trading-platform-v2.md](docs/prd-fcom-trading-platform-v2.md)
- Cơ sở Dữ liệu: [fcom-database-schema-v2.md](docs/fcom-database-schema-v2.md)
- Đặc tả API: [fcom-api-endpoints-v2.md](docs/fcom-api-endpoints-v2.md) & [fcom-openapi-spec-v2.yaml](docs/fcom-openapi-spec-v2.yaml)
- Sơ đồ Tuần tự: [fcom-sequence-diagrams.md](docs/fcom-sequence-diagrams.md)
- Thuật toán Khớp lệnh & Risk: [fcom-order-engine-algorithms.md](docs/fcom-order-engine-algorithms.md)
- FIX Protocol 4.4: [fcom-fix-protocol-spec.md](docs/fcom-fix-protocol-spec.md)
- UI/UX Guidelines: [fcom-design-system-guidelines.md](docs/fcom-design-system-guidelines.md)
- Kiểm toán & An ninh: [fcom-security-audit-spec-v2.md](docs/fcom-security-audit-spec-v2.md)
- Kế hoạch Ứng phó Thảm họa (DRP): [fcom-disaster-recovery-drp.md](docs/fcom-disaster-recovery-drp.md)
- Kịch bản Kiểm thử & Load Test: [fcom-test-cases-v2.md](docs/fcom-test-cases-v2.md)

---

*Graduated with SEED v1.0 — Chris AI Systems*

