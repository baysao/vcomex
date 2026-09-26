/// Một bài tin tức thị trường hàng hóa (HDSD 2.1.3).
class NewsItem {
  const NewsItem({
    required this.title,
    required this.source,
    required this.time,
    required this.snippet,
  });

  final String title;

  /// Nguồn phát hành (VD: "MXV", "Reuters").
  final String source;

  /// Thời gian công bố (HH:mm).
  final String time;

  /// Trích đoạn ngắn 2 dòng.
  final String snippet;
}