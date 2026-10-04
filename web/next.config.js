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
      {
        source: '/api/v1/backoffice/permissions/:path*',
        destination: `${apiOrigin}/api/v1/backoffice/permissions/:path*`,
      },
    ];
  },
};

module.exports = nextConfig;
