-- Rollback 07: xoá đúng bảng `contract_quotes`.
--
-- CỐ Ý KHÔNG đụng `commodities` / `contracts`: 2 bảng đó được `000002` tạo và
-- 09_27 bổ sung cột. Migration này không thêm cột nào vào chúng, nên `down` ở
-- đây không có lý do gì phải chạm tới (ràng buộc của 09-27-PLAN: không sửa
-- migration cũ, không đổi tên cột).

DROP TABLE IF EXISTS contract_quotes;