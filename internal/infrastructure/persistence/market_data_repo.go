package persistence

import "errors"

// ErrQuoteNotFound — hợp đồng chưa có dòng trong `contract_quotes`.
//
// Vì sao có error riêng thay vì trả `Quote{}` rỗng: giá 0 là **dữ liệu hỏng**, và
// nếu trả về im lặng thì UI sẽ hiện giá 0 cho khách hàng. Adapter 07-12 buộc phải
// xử lý tường minh (đóng connection hoặc báo "chưa có giá").
var ErrQuoteNotFound = errors.New("chưa có dòng giá cho hợp đồng này trong contract_quotes")
