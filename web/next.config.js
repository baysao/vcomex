/** @type {import('next').NextConfig} */

// `FCOM_API_ORIGIN` tro toi may chay Go (xem `cmd/server/main.go`). Mac dinh
// khop voi port cua `FCOM_PORT` o do.
const apiOrigin = process.env.FCOM_API_ORIGIN || 'http://localhost:8080';

const nextConfig = {
  reactStrictMode: true,
  poweredByHeader: false,

  // Proxy `/api/v1/backoffice/loans*` sang may Go thay vi goi thang tu browser.
  //
  // LY DO: goi thang `http://localhost:8080` tu trang `http://localhost:3080`
  // la CROSS-ORIGIN, trinh duyet se chan bang CORS. Server Go hien tai KHONG
  // set header CORS (khong phai production wiring), va them CORS middleware vao
  // mot binary DEV/load-test de phuc vu mot trang demo la sai ty le.
  // Rewrite giu request o cung origin => khong can CORS, va la duong dan
  // dung khi len production (API o duoi cung domain).
  //
  // Chay ca nhanh co va co duong: `:path*` khop ca rong, nen `/loans` va
  // `/loans/{id}/repay` deu qua day.
  async rewrites() {
    return [
      {
        source: '/api/v1/backoffice/loans/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/loans/:path*`,
      },
      // 09-22: cùng lý do CORS như loans — proxy customers (CRUD + 6 route phụ)
      // sang máy Go, giữ cùng origin, không cần CORS middleware ở binary DEV.
      {
        source: '/api/v1/backoffice/customers/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/customers/:path*`,
      },
      // 09-14: cùng lý do CORS như loans — proxy users + permission-groups
      // sang máy Go, giữ cùng origin, không cần CORS middleware ở binary DEV.
      {
        source: '/api/v1/backoffice/users/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/users/:path*`,
      },
      {
        source: '/api/v1/backoffice/permission-groups/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/permission-groups/:path*`,
      },
      // 09-18: cùng lý do CORS — proxy auth login sang máy Go.
      {
        source: '/api/v1/backoffice/auth/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/auth/:path*`,
      },
      {
        source: '/api/v1/backoffice/careby-groups/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/careby-groups/:path*`,
      },
      // 09-23: cùng lý do CORS — proxy cash (balances, transactions,
      // position-cost) sang máy Go.
      {
        source: '/api/v1/backoffice/cash/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/cash/:path*`,
      },
      // 09-24: cung ly do CORS — proxy broker-orders + operations sang may Go.
      {
        source: '/api/v1/backoffice/broker-orders/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/broker-orders/:path*`,
      },
      {
        source: '/api/v1/backoffice/operations/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/operations/:path*`,
      },
      {
        source: '/api/v1/backoffice/permissions/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/permissions/:path*`,
      },
      // 09-25 Task 4: cùng lý do CORS - proxy admin (chi nhánh/lịch/template/
      // phiên) + params (7 aggregate tham số) sang máy Go.
      {
        source: '/api/v1/backoffice/admin/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/admin/:path*`,
      },
      {
        source: '/api/v1/backoffice/params/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/params/:path*`,
      },
      // 09-26 Task 2: risk (trạng thái AF / vi phạm ký quỹ / lệnh chờ hủy /
      // vị thế buộc đóng).
      {
        source: '/api/v1/backoffice/risk/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/risk/:path*`,
      },
      // 09-28 Task 2: security (chuỗi audit bất biến). Thiếu mục này thì
      // `/api/v1/backoffice/security/audit` rơi vào router của Next ⇒ trả
      // **HTML 404** chứ không phải JSON, và client báo "Phản hồi không phải
      // JSON hợp lệ" — đúng loại lỗi mà màn dữ liệu mô phỏng đã che giấu suốt
      // từ trước.
      {
        source: '/api/v1/backoffice/security/:path*',
destination: `${apiOrigin}/api/v1/backoffice/security/:path*`,
          },
          // 07-14: đăng nhập nhà đầu tư — cùng lý do CORS như các API backoffice:
          // proxy `/api/v1/trading/auth/*` sang máy Go, giữ cùng origin.
          {
            source: '/api/v1/trading/auth/:path*',
            destination: `${apiOrigin}/api/v1/trading/auth/:path*`,
          },
          // 07-13: giá thị trường phía investor — cùng lý do CORS như trên.
          {
            source: '/api/v1/trading/market/:path*',
            destination: `${apiOrigin}/api/v1/trading/market/:path*`,
          },
          // 07-17: lệnh của nhà đầu tư. Endpoint hiện fail-closed (422) nhưng
          // guard chạy thật nên vẫn cần proxy.
          {
            source: '/api/v1/trading/orders/:path*',
            destination: `${apiOrigin}/api/v1/trading/orders/:path*`,
          },
          // 07-18: báo cáo đọc của nhà đầu tư.
          {
            source: '/api/v1/trading/reports/:path*',
            destination: `${apiOrigin}/api/v1/trading/reports/:path*`,
          },
          // 16-06: copy-trade follower — cùng lý do CORS như trên.
          {
            source: '/api/v1/trading/copy/:path*',
            destination: `${apiOrigin}/api/v1/trading/copy/:path*`,
          },
          // 15-04: spread trading (EPC-11) — cùng lý do CORS.
          {
            source: '/api/v1/trading/spread/:path*',
            destination: `${apiOrigin}/api/v1/trading/spread/:path*`,
          },
          // 07-36: đặt lệnh SACT thật — route riêng, cùng lý do CORS như trên.
          {
            source: '/api/v1/trading/sact/:path*',
            destination: `${apiOrigin}/api/v1/trading/sact/:path*`,
          },
          // 16-21: trading-bots paper — cùng lý do CORS như trên.
          {
            source: '/api/v1/trading/trading-bots/:path*',
            destination: `${apiOrigin}/api/v1/trading/trading-bots/:path*`,
          },
    ];
  },
};

module.exports = nextConfig;
