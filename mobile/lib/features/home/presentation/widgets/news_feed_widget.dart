import 'package:flutter/material.dart';

import '../../../../core/theme/app_colors.dart';
import '../../../../core/theme/app_typography.dart';
import '../../data/seed_news_data.dart';
import '../../models/news_item.dart';

/// Khu vực Tin tức (HDSD 2.1.3): danh sách bài mới nhất + nút "Xem thêm"
/// (màn tin tức đầy đủ thuộc plan sau).
class NewsFeedWidget extends StatelessWidget {
  const NewsFeedWidget({super.key});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Tin tức',
                  style: AppTypography.tabular(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textBody,
                  ),
                ),
              ),
              TextButton(
                onPressed: () {
                  ScaffoldMessenger.of(context)
                    ..hideCurrentSnackBar()
                    ..showSnackBar(
                      const SnackBar(
                        content: Text('Danh sách tin tức đầy đủ — sẽ có trong bản sau'),
                      ),
                    );
                },
                child: const Text(
                  'Xem thêm',
                  style: TextStyle(
                    color: AppColors.primaryYellow,
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          for (final news in seedNewsItems) _NewsCard(news: news),
        ],
      ),
    );
  }
}

/// Một thẻ bài tin tức (title, nguồn · time, snippet).
class _NewsCard extends StatelessWidget {
  const _NewsCard({required this.news});

  final NewsItem news;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.only(bottom: 10),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: AppColors.surfaceCard,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: AppColors.hairline),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            news.title,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: AppTypography.tabular(
              fontSize: 13,
              fontWeight: FontWeight.w600,
              color: AppColors.textWhite,
            ),
          ),
          const SizedBox(height: 6),
          Text(
            '${news.source} · ${news.time}',
            style: AppTypography.tabular(fontSize: 11, color: AppColors.textMuted),
          ),
          const SizedBox(height: 6),
          Text(
            news.snippet,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: AppTypography.tabular(fontSize: 12, color: AppColors.textBody),
          ),
        ],
      ),
    );
  }
}