package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"

	"fcom-trading-platform/internal/domain/entity"
	"fcom-trading-platform/internal/domain/port"
)

// PgPositionRepository hiện thực `port.PositionReadPort` (07-19 option-a).
//
// NGUỒN SỰ THẬT LÀ `order_matches`, KHÔNG PHẢI `positions`. Bảng `positions` là
// projection: mỗi lần dựng lại, nó xoá hết rồi tính từ đầu từ chuỗi khớp. Cách này
// chậm hơn việc cập nhật dần, nhưng nó **không thể** lệch với nguồn — và hiện chưa nối
// MXV nên chuỗi khớp còn nhỏ, đổi lấy tính đúng là đáng.
// TODO(07-19): khi có execution report thật, thay bằng writer tăng dần và bỏ chế độ
// dựng lại toàn bộ. Ghi lại ở đây để người đọc không tưởng là quên.
type PgPositionRepository struct {
	pool *pgxpool.Pool
}

func NewPgPositionRepository(pool *pgxpool.Pool) *PgPositionRepository {
	return &PgPositionRepository{pool: pool}
}

var _ port.PositionReadPort = (*PgPositionRepository)(nil)

// matchRow là một dòng khớp, đã đọc thẳng từ `order_matches`.
type matchRow struct {
	subAccountNo string
	contractCode string
	side         string
	quantity     int64
	price        decimal.Decimal
	fee          decimal.Decimal
}

// sideState là trạng thái vị thế đang dựng cho một (tiểu khoản, hợp đồng, phía).
type sideState struct {
	qty  int64
	cost decimal.Decimal // bình quân gia quyền
}

// applyMatch dồn một dòng khớp vào cặp trạng thái (long, short).
//
// Quy tắc: khớp đóng trước phía đang mở, phần dư mới mở phía kia. Vì vậy sau mỗi
// lần dồn, một trong hai phía luôn bằng 0 — đây là **đánh bù theo hợp đồng** (netting),
// giống cách MXV đối soát.
//
// Bản đầu viết `apply(other, ...)` truyền nhãn đối diện vào từng `sideState`, và vì
// đọc nhầm nghĩa nên lệnh MUA lại **đóng** vị thế long. Test `TestSideStateApply`
// bắt được (mong `qty=4`, nhận `qty=2`). Sửa bằng cách đổi thành hàm một đầu vào cả
// cặp, không vá bằng điều kiện.
//
// Giá vốn của lô **còn lại không đổi** khi đóng một phần; khi đóng trọn thì về 0 vì
// lô sau không được trộn với lô đã đóng.
func applyMatch(long, short *sideState, side string, qty int64, price decimal.Decimal) {
	if side == "BUY" {
		if short.qty > 0 {
			closeQty := minInt64(short.qty, qty)
			short.qty -= closeQty
			if short.qty == 0 {
				short.cost = decimal.Zero
			}
			qty -= closeQty
		}
		if qty > 0 {
			long.cost = weightedAvg(long.cost, long.qty, price, qty)
			long.qty += qty
		}
		return
	}
	// SELL: đóng long trước, dư thì mở short.
	if side != "SELL" {
		// Không đoán chiều. `applyMatch` được gọi từ nơi đã lọc, nhưng để nhánh
		// `else` coi mọi giá trị lạ là SELL thì chỉ cần một chỗ gọi sai là ra vị thế
		// sai — mà vị thế sai thì báo cáo tài chính sai, không phải chỉ sai hiển thị.
		return
	}
	if long.qty > 0 {
		closeQty := minInt64(long.qty, qty)
		long.qty -= closeQty
		if long.qty == 0 {
			long.cost = decimal.Zero
		}
		qty -= closeQty
	}
	if qty > 0 {
		short.cost = weightedAvg(short.cost, short.qty, price, qty)
		short.qty += qty
	}
}

// weightedAvg trả bình quân gia quyền sau khi thêm `addQty` lô giá `addPrice` vào
// `qty` lô giá vốn `cost`. Dùng `decimal` vì giá là NUMERIC và phải khớp tuyệt đối —
// float sẽ làm lệch số dư vốn.
func weightedAvg(cost decimal.Decimal, qty int64, addPrice decimal.Decimal, addQty int64) decimal.Decimal {
	newQty := qty + addQty
	if newQty == 0 {
		return decimal.Zero
	}
	totalCost := cost.Mul(decimal.NewFromInt(qty)).
		Add(addPrice.Mul(decimal.NewFromInt(addQty)))
	return totalCost.Div(decimal.NewFromInt(newQty)).Round(4)
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

// RebuildFromMatches dựng lại `positions` từ `order_matches`.
func (r *PgPositionRepository) RebuildFromMatches(ctx context.Context) (int, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT sub_account_no, contract_code, side, quantity, price, fee
		   FROM order_matches
		  WHERE sub_account_no IS NOT NULL
		    AND EXISTS (SELECT 1 FROM sub_accounts s WHERE s.sub_account_no = order_matches.sub_account_no)
		  ORDER BY sub_account_no, contract_code, matched_at, match_id`)
	if err != nil {
		return 0, fmt.Errorf("đọc order_matches để dựng vị thế: %w", err)
	}
	defer rows.Close()

	type key struct{ sub, contract string }
	longs := map[key]*sideState{}
	shorts := map[key]*sideState{}
	fees := map[key]decimal.Decimal{}

	for rows.Next() {
		var m matchRow
		if err := rows.Scan(&m.subAccountNo, &m.contractCode, &m.side, &m.quantity, &m.price, &m.fee); err != nil {
			return 0, fmt.Errorf("quét dòng khớp: %w", err)
		}
		k := key{m.subAccountNo, m.contractCode}
		if _, ok := longs[k]; !ok {
			longs[k] = &sideState{}
			shorts[k] = &sideState{}
		}
		if m.quantity <= 0 {
			// Số lượng <= 0 không phải khớp hợp lệ; bỏ qua thay vì làm vị thế âm
			// (CHECK `chk_positions_*_qty >= 0` sẽ chặn như lỗi ở đây rõ hơn).
			continue
		}
		if m.side != "BUY" && m.side != "SELL" {
			// `order_matches.side` không có CHECK; giá trị lạ thì bỏ qua chứ không
			// đoán, vì đoán sai sẽ ra vị thế sai.
			continue
		}
		applyMatch(longs[k], shorts[k], m.side, m.quantity, m.price)
		fees[k] = fees[k].Add(m.fee)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("duyệt kết quả order_matches: %w", err)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("bắt đầu transaction dựng vị thế: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `DELETE FROM positions`); err != nil {
		return 0, fmt.Errorf("xoá projection cũ: %w", err)
	}

	written := 0
	for k, lng := range longs {
		shrt := shorts[k]
		fee := fees[k]
		// Bỏ dòng đã đóng trọn vẹn (cả hai phía rỗng) — không phải vị thế đang mở.
		if lng.qty == 0 && shrt.qty == 0 {
			continue
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO positions
			   (sub_account_no, contract_code, long_qty, short_qty,
			    avg_long_cost, avg_short_cost, total_fee_vnd, version_id, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,1, now())`,
			k.sub, k.contract, lng.qty, shrt.qty,
			lng.cost, shrt.cost, fee); err != nil {
			return 0, fmt.Errorf("ghi vị thế %s/%s: %w", k.sub, k.contract, err)
		}
		written++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit dựng vị thế: %w", err)
	}
	return written, nil
}

// ListPositions trả vị thế đang mở của một tiểu khoản, mỗi phía một phần tử.
func (r *PgPositionRepository) ListPositions(ctx context.Context, subAccountNo string) ([]*entity.OpenPosition, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT contract_code, long_qty, avg_long_cost, short_qty, avg_short_cost, total_fee_vnd
		   FROM positions
		  WHERE sub_account_no = $1
		  ORDER BY contract_code`, subAccountNo)
	if err != nil {
		return nil, fmt.Errorf("đọc vị thế của %s: %w", subAccountNo, err)
	}
	defer rows.Close()

	out := []*entity.OpenPosition{}
	for rows.Next() {
		var (
			contract     string
			longQty      int64
			avgLongCost  decimal.Decimal
			shortQty     int64
			avgShortCost decimal.Decimal
			totalFee     decimal.Decimal
		)
		if err := rows.Scan(&contract, &longQty, &avgLongCost, &shortQty, &avgShortCost, &totalFee); err != nil {
			return nil, fmt.Errorf("quét vị thế %s: %w", subAccountNo, err)
		}
		if longQty > 0 {
			out = append(out, &entity.OpenPosition{
				SubAccountNo: subAccountNo, ContractCode: contract, Side: entity.SideBuy,
				OpenQuantity: longQty, AvgCostPrice: avgLongCost, TotalFeeVND: totalFee,
			})
		}
		if shortQty > 0 {
			out = append(out, &entity.OpenPosition{
				SubAccountNo: subAccountNo, ContractCode: contract, Side: entity.SideSell,
				OpenQuantity: shortQty, AvgCostPrice: avgShortCost, TotalFeeVND: totalFee,
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("duyệt vị thế %s: %w", subAccountNo, err)
	}
	return out, nil
}
