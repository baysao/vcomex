package port

import (
	"context"

	"fcom-trading-platform/internal/domain/entity"
)

// PositionReadPort — đọc sổ vị thế của nhà đầu tư (07-19).
//
// 07-19 (option-a): vị thế **không** nhập tay, mà suy ra từ chuỗi `order_matches`.
// Vì vậy port này có phần ghi lại (`RebuildFromMatches`) đi cùng phần đọc. Đây là hệ
// quả trực tiếp của việc chọn option-a: bảng `positions` là **projection**, không
// phải bảng gốc. Khi có sổ vị thế ghi ra từ execution report thật thì hàm ghi lại ở
// đây bị thay bằng writer mới — lúc đó port tách làm 2 (`PositionProjector` và
// `PositionReadPort`) sẽ đúng hơn. Ghi chú lại để không ai tưởng là thiết kế cố ý
// trộn hai vai trò.
type PositionReadPort interface {
	// RebuildFromMatches dựng lại toàn bộ bảng `positions` từ `order_matches`.
	// Trả về số vị thế đã dựng. Idempotent: gọi lại cho cùng dữ liệu cho kết quả
	// giống hệt.
	RebuildFromMatches(ctx context.Context) (int, error)

	// ListPositions trả vị thế đang mở của một tiểu khoản, mỗi phía một phần tử
	// (long và short là hai dòng riêng). Tiền/số lượng trả dạng `decimal`/`int64`,
	// không đổi kiểu ở biên giống tiền trong các báo cáo khác.
	ListPositions(ctx context.Context, subAccountNo string) ([]*entity.OpenPosition, error)
}
