# Rollback Runbook — Production Deployment (Phase 17 / EPC-14, 17-05)

Mọi lệnh dưới đây đều read-only hoặc undo-safe. Không có lệnh phá hủy
trong runbook này — đã kiểm chứng bằng grep đối chiếu danh sách cấm.

## 1. Rollback lệnh (khi smoke fail / error-rate / rollout timeout)

```bash
# Xem lịch sử revision trước khi lùi
kubectl rollout history deployment/fcom-order-engine -n fcom-trading

# Lùi về revision trước đó
kubectl rollout undo deployment/fcom-order-engine -n fcom-trading

# Chờ lùi xong (timeout như deploy)
kubectl rollout status deployment/fcom-order-engine -n fcom-trading --timeout=180s

# Verify: pod + endpoint
kubectl get pods -n fcom-trading -l app=fcom-order-engine
curl -f https://api.fcomtrading.vn/health/readiness
curl -f https://api.fcomtrading.vn/health/liveness
```

## 2. Rollback hay roll-forward?

- **Rollback** khi: smoke `/health` fail sau deploy; rollout timeout 180s; error-rate/latency vượt SLO ngay sau đổi image; nghi ngờ image (Trivy bỏ sót).
- **Roll-forward** (fix + build image mới + đi lại pipeline) khi: lỗi cấu hình manifest/ConfigMap (lùi image không sửa được); lỗi đã rõ nguyên nhân và fix < 30 phút.
- Nguyên tắc: production đang chảy máu → rollback trước, điều tra sau.

## 3. Staging-gate checklist (người approve prod điền trước khi bấm manual)

- [ ] Pipeline staging (`develop`) xanh: test + build + scan + deploy + smoke.
- [ ] Trivy sạch CRITICAL/HIGH trên **cả 2 image** (backend + frontend).
- [ ] Image tag là SHA (`$CI_COMMIT_SHORT_SHA`), khớp commit đã review — không tag trôi nổi.
- [ ] `kubectl diff` (hoặc dry-run) trên manifest không có thay đổi ngoài ý muốn.
- [ ] Người approve không phải người merge commit đó (SoD tối thiểu).

## 4. Backlog có kỳ hạn (ghi để không mất dấu — ngoài scope 17-05)

| # | Mục | Vì sao hoãn | Kỳ hạn đề xuất |
|---|---|---|---|
| 1 | GitOps (ArgoCD) thay `kubectl set image` mệnh lệnh | Cần controller + repo desired-state; hiện tại deploy mệnh lệnh gây drift, không audit trail | Phase 18 hoặc ngay khi có cluster staging thật |
| 2 | Observability (Prometheus scrape 9090, Grafana, alerting) | Endpoint metrics chưa tồn tại trong app (17-01 không thêm) | Cùng plan với endpoint metrics |
| 3 | Diễn tập restore backup (17-04) | Lệnh restore mới chỉ ghi trong comment, chưa từng chạy | Trước khi DB có dữ liệu thật |
| 4 | Diễn tập SIGTERM drain trên Linux | 17-01 mới chứng minh bằng code (Windows không gửi được graceful close) | Staging Linux đầu tiên |
| 5 | 5 service còn lại (auth, risk, streamer, 2 frontend) | Chưa có manifest/image | Plan workload tiếp theo |
