package persistence

import "errors"

// ErrInvestorNotFound — username không tồn tại trong bảng `users`.
//
// Handler investor map lỗi này thành 401 CHUNG (cùng message với sai mật khẩu),
// không bao giờ trả "user không tồn tại" — chống user enumeration như 09-18.
var ErrInvestorNotFound = errors.New("không tìm thấy tài khoản nhà đầu tư")
