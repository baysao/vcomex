package http

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// ---------------------------------------------------------------------------
// Guard dùng chung cho MỌI endpoint của nhà đầu tư (07-17 tạo, 07-18 tách ra).
//
// VÌ SAO TÁCH RA HÀM CHUNG thay vì để method trên `InvestorOrderHandler`: 07-18 thêm
// các API đọc, và nếu chúng tự viết bản kiểm tra thứ hai thì guard sẽ trôi lệch nhau
// — đúng kiểu "hai bản tồn tại" đã dính nhiều lần ở đây (`broker_orders` vs `orders`,
// `entity.UserRole*` vs `security.Role*`, `ERR_ORDER_*` vs `ERR_TRADE_*`). Một hàm duy
// nhất, mọi handler gọi chung, thì không có chỗ để lệch.
//
// Cố ý KHÔNG dùng `RBACGuard` của Backoffice (Q5, 2026-10-05): nhà đầu tư không có
// vai trò nội bộ trong mô hình maker-checker; ở đây cần kiểm token thuộc đúng **chủ
// tiểu khoản**.
// ---------------------------------------------------------------------------

// investorCtx là kết quả sau bước xác thực, dùng tiếp cho các bước sau.
type investorCtx struct {
	UserID int64
	// CustomerID lấy từ cùng lần tra quyền sở hữu — không tốn thêm query. Cần cho
	// API đọc ngân hàng (`customer_bank_accounts.customer_id`).
	CustomerID string
	SubNo      string
}

// subAccountNo là phần định danh trong body mà guard cần.
type subAccountNo struct {
	SubAccountNo string `json:"sub_account_no"`
	CallPIN      string `json:"call_pin"`
}

// authorizeInvestor chạy guard đầy đủ và TRẢ VỀ (không tự viết response) để mỗi
// route tự quyết định bước kế tiếp.
//
// Gộp cả "tiểu khoản không tồn tại" lẫn "không phải của tôi" vào **cùng** mã 403:
// nếu tách mã, client dò ra được tiểu khoản nào tồn tại (chống enumeration).
func authorizeInvestor(w http.ResponseWriter, r *http.Request, ownership port.InvestorOwnershipPort, issuer *security.TokenIssuer, body subAccountNo) (investorCtx, bool) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return investorCtx{}, false
	}
	userIDStr, role, err := issuer.Verify(token)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "token không hợp lệ hoặc đã hết hạn")
		return investorCtx{}, false
	}
	if role != InvestorRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc phía nhà đầu tư")
		return investorCtx{}, false
	}
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "token không hợp lệ")
		return investorCtx{}, false
	}

	sub := strings.TrimSpace(body.SubAccountNo)
	if sub == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu sub_account_no")
		return investorCtx{}, false
	}

	rec, err := ownership.FindOwnershipBySubAccount(r.Context(), sub)
	if err != nil {
		switch {
		case errors.Is(err, port.ErrInvestorOwnershipNotFound),
			errors.Is(err, port.ErrInvestorOwnershipUnresolved):
			WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "tiểu khoản không thuộc nhà đầu tư này")
		default:
			// Lỗi hạ tầng (DB down…) KHÔNG phải 403 — 403 sẽ khiến client tưởng mình
			// không có quyền rồi ngừng thử. Phải là lỗi server.
			WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không tra cứu được quyền sở hữu tiểu khoản")
		}
		return investorCtx{}, false
	}
	if rec.UserID != userID {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "tiểu khoản không thuộc nhà đầu tư này")
		return investorCtx{}, false
	}

	// Q5 (2026-10-05): `call_pin` chỉ bắt buộc khi khách giao dịch qua điện thoại.
	if rec.IsCallTrading {
		supplied := strings.TrimSpace(body.CallPIN)
		if supplied == "" || subtle.ConstantTimeCompare([]byte(supplied), []byte(rec.CallPIN)) != 1 {
			// KHÔNG log `supplied`/`rec.CallPIN` ở đâu cả — mật khẩu giao dịch.
			WriteError(w, http.StatusUnauthorized, ErrCodeTradeCallPINInvalid, "call_pin không đúng")
			return investorCtx{}, false
		}
	}

	return investorCtx{UserID: userID, CustomerID: rec.CustomerID, SubNo: sub}, true
}
