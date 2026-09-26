import '../models/news_item.dart';

/// Tin tức mẫu cho feed Trang chủ (HDSD 2.1.3) — nguồn API thật thuộc plan sau.
final List<NewsItem> seedNewsItems = <NewsItem>[
  NewsItem(
    title: 'Giá cà phê Robusta chạm đỉnh 3 tháng do lo ngại nguồn cung',
    source: 'MXV',
    time: '10:24',
    snippet: 'Áp lực tồn kho thấp tại Việt Nam đẩy giá Robusta lên mức cao nhất kể từ tháng 6.',
  ),
  NewsItem(
    title: 'Quặng sắt giảm phiên thứ 3 liên tiếp trước tín hiệu hạ nhiệt nhu cầu',
    source: 'Sở GDCB',
    time: '09:41',
    snippet: 'Khối lượng khớp lệnh hợp đồng quặng sắt LS218 tăng mạnh khi nhà đầu tư chốt lời ngắn hạn.',
  ),
  NewsItem(
    title: 'Dầu Brent đi ngang trong biên độ hẹp chờ dữ liệu tồn kho Mỹ',
    source: 'Reuters',
    time: '08:55',
    snippet: 'Thị trường năng lượng giữ nhịp thận trọng trước cuộc họp chính sách của các ngân hàng trung ương.',
  ),
  NewsItem(
    title: 'MXV công bố chuẩn phí giao dịch mới từ quý sau',
    source: 'MXV',
    time: '08:12',
    snippet: 'Biểu phí điều chỉnh nhằm cải thiện thanh khoản các hợp đồng nông sản và kim loại cơ bản.',
  ),
];