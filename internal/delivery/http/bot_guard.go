package http

import (
	"errors"
	"net/http"
	"strings"

	"fcom-trading-platform/internal/domain/port"
	"fcom-trading-platform/internal/infrastructure/security"
)

// BotRoleClaim là role claim của token principal bot (16-01, U2 = service account).
// Cố ý tách khỏi `entity.UserRole*` của Backoffice (cùng lý do Q5 của investor guard:
// bot không có vai trò nội bộ maker-checker).
const BotRoleClaim = "BOT"

// botCtx là kết quả sau bước xác thực principal, dùng tiếp cho các bước sau.
type botCtx struct {
	PrincipalID string
	SubNo       string
}

// authorizeBot chạy guard đầy đủ cho principal bot và TRẢ VỀ (không tự viết
// response), cùng hợp đồng với authorizeInvestor.
//
// "Không có principal" và "đã revoked" và "lệch sub" gộp chung một mã 403
// (chống enumeration — client không phân biệt được principal nào tồn tại).
// Lỗi hạ tầng (DB down) là 500, không phải 403.
func authorizeBot(w http.ResponseWriter, r *http.Request, repo port.BotPrincipalRepository, issuer *security.TokenIssuer, body subAccountNo) (botCtx, bool) {
	token, ok := BearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "thiếu authorization header")
		return botCtx{}, false
	}
	principalID, role, err := issuer.Verify(token)
	if err != nil {
		WriteError(w, http.StatusUnauthorized, ErrCodeTradeUnauthorized, "token không hợp lệ hoặc đã hết hạn")
		return botCtx{}, false
	}
	if role != BotRoleClaim {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "token không thuộc bot")
		return botCtx{}, false
	}

	sub := strings.TrimSpace(body.SubAccountNo)
	if sub == "" {
		WriteError(w, http.StatusBadRequest, ErrCodeTradeValidation, "thiếu sub_account_no")
		return botCtx{}, false
	}

	p, err := repo.FindByID(r.Context(), principalID)
	if err != nil {
		if errors.Is(err, port.ErrBotPrincipalNotFound) {
			WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "principal không có quyền trên tiểu khoản này")
		} else {
			WriteError(w, http.StatusInternalServerError, ErrCodeTradeValidation, "không tra cứu được principal bot")
		}
		return botCtx{}, false
	}
	if p.IsRevoked() || p.SubAccountNo != sub {
		WriteError(w, http.StatusForbidden, ErrCodeTradeForbidden, "principal không có quyền trên tiểu khoản này")
		return botCtx{}, false
	}

	return botCtx{PrincipalID: p.PrincipalID, SubNo: sub}, true
}
