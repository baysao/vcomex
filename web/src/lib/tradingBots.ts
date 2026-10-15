/**
 * 16-18 — Trading Bots catalog tĩnh (display-only, frontend-thuần).
 * Không fetch backend mới: Phase 16 Go chỉ có copy masters + paper grid,
 * chưa có API catalog GRID/DCA hay my-bots balance.
 * Số PNL/ROI trong ảnh user, giữ nguyên để khớp mẫu Binance.
 */

export type BotCategory =
  | 'spot-grid'
  | 'futures-grid'
  | 'dca-futures'
  | 'spot-dca'
  | 'snowball'
  | 'arbitrage'
  | 'rebalance'
  | 'twap-spot'
  | 'twap-futures';

export type BotMarket = 'spot' | 'futures';

export interface BotListing {
  id: string;
  symbol: string;
  category: BotCategory;
  market: BotMarket;
  directionLabel: string;
  leverageLabel: string;
  followers: number;
  pnlUsd: number;
  roiPct: number;
  runtimeLabel: string;
  minInvestUsdt: number;
  winTradesLabel: string;
  mdd7dPct: number;
  spark: number[];
}

export const BOT_CATEGORIES: { id: BotCategory | 'all' | 'spot' | 'futures'; title: string }[] = [
  { id: 'all', title: 'Tất cả' },
  { id: 'spot', title: 'Giao ngay' },
  { id: 'futures', title: 'Hợp đồng Tương lai' },
  { id: 'spot-grid', title: 'Lưới Giao ngay' },
  { id: 'futures-grid', title: 'Lưới Hợp đồng Tương lai' },
  { id: 'snowball', title: 'Vị thế Snowball' },
  { id: 'dca-futures', title: 'DCA Futures' },
  { id: 'arbitrage', title: 'Bot KD chênh lệch giá' },
  { id: 'rebalance', title: 'Bot tái cân bằng' },
  { id: 'spot-dca', title: 'Spot DCA' },
  { id: 'twap-spot', title: 'TWAP Spot' },
  { id: 'twap-futures', title: 'Twap Hợp đồng tương lai' },
];

export const BOT_LISTINGS: BotListing[] = [
  { id: 'bot-near', symbol: 'NEARUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Trung lập', leverageLabel: '5x', followers: 26, pnlUsd: 12494.17, roiPct: 2.49, runtimeLabel: '4ngày 23giờ 18phút', minInvestUsdt: 1805.11, winTradesLabel: '1.069/16.570', mdd7dPct: 3.11, spark: [3, 4, 3.5, 5, 4.2, 6, 5.5, 7, 6.8, 8, 9.2] },
  { id: 'bot-zro', symbol: 'ZROUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Short', leverageLabel: '7x', followers: 84, pnlUsd: 2224.07, roiPct: -22.24, runtimeLabel: '5ngày 14giờ 59phút', minInvestUsdt: 76.56, winTradesLabel: '74/484', mdd7dPct: 38.93, spark: [6, 5.5, 5.8, 5, 5.2, 3.5, 4, 4.5, 4.2] },
  { id: 'bot-sgqq', symbol: 'SGQQUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Long', leverageLabel: '10x', followers: 73, pnlUsd: 1564.23, roiPct: 29.41, runtimeLabel: '2ngày 19giờ 15phút', minInvestUsdt: 19.34, winTradesLabel: '7/10', mdd7dPct: 5.35, spark: [2, 2.5, 2.3, 3, 3.5, 4, 4.8, 5.5] },
  { id: 'bot-btw', symbol: 'BTWUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Short', leverageLabel: '3x', followers: 13, pnlUsd: 1523.63, roiPct: 38.09, runtimeLabel: '1ngày 6giờ 45phút', minInvestUsdt: 254.61, winTradesLabel: '449/462', mdd7dPct: 48.7, spark: [5, 4, 4.5, 3.5, 4.2, 3, 3.8, 4.5] },
  { id: 'bot-aster', symbol: 'ASTERUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Trung lập', leverageLabel: '10x', followers: 261, pnlUsd: 1207.45, roiPct: 4.02, runtimeLabel: '4ngày 3giờ 27phút', minInvestUsdt: 16.4, winTradesLabel: '10/25', mdd7dPct: 1.84, spark: [2, 2.4, 2.8, 3, 3.4, 3.8, 4.2, 4.6] },
  { id: 'bot-gtc', symbol: 'GTCUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Short', leverageLabel: '10x', followers: 17, pnlUsd: 1161.75, roiPct: 116.17, runtimeLabel: '2ngày 7giờ 50phút', minInvestUsdt: 120.18, winTradesLabel: '114/338', mdd7dPct: 23.99, spark: [2, 1.8, 2.2, 2.5, 3, 3.5, 4, 4.5] },
  { id: 'bot-wld', symbol: 'WLDUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Short', leverageLabel: '10x', followers: 3, pnlUsd: 1015.06, roiPct: 50.75, runtimeLabel: '5ngày 25phút', minInvestUsdt: 1903.8, winTradesLabel: '14/49', mdd7dPct: 17.92, spark: [3, 3.2, 3, 3.5, 3.8, 4.2, 4.5] },
  { id: 'bot-csops', symbol: 'CSOPSKHYNIX2LUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Short', leverageLabel: '3x', followers: 0, pnlUsd: 974.43, roiPct: 9.74, runtimeLabel: '5ngày 14phút', minInvestUsdt: 1145.08, winTradesLabel: '1.128/3.582', mdd7dPct: 1.38, spark: [4, 3.8, 3.5, 3.8, 4, 4.3, 4.6] },
  { id: 'bot-arc', symbol: 'ARCUSDT', category: 'futures-grid', market: 'futures', directionLabel: 'Long', leverageLabel: '3x', followers: 0, pnlUsd: 844.13, roiPct: 67.53, runtimeLabel: '1ngày 13giờ 19phút', minInvestUsdt: 252.5, winTradesLabel: '838/978', mdd7dPct: 35.99, spark: [3, 2.8, 3.2, 2.9, 3.5, 4, 4.5, 5] },
];

export function filterByCategory(
  list: BotListing[],
  cat: BotCategory | 'all' | 'spot' | 'futures',
): BotListing[] {
  if (cat === 'all') return list;
  if (cat === 'spot' || cat === 'futures') return list.filter((b) => b.market === cat);
  return list.filter((b) => b.category === cat);
}

export function fmtUsd(n: number): string {
  const sign = n >= 0 ? '+' : '−';
  return `${sign}${Math.abs(n).toLocaleString('vi-VN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
}

/**
 * Slug URL cho trang detail: /trading-bots/<slug>/<SYMBOL>.
 * Bao gồm alias legacy (id nội bộ cũ) để redirect tương thích.
 */
export type BotDetailSlug =
  | 'grid' | 'futures' | 'snowball' | 'dca-bot' | 'arbitrage' | 'twap';

export type BotInternalType = BotCategory | 'spot-grid';

export const TYPE_SLUG_MAP: Record<BotDetailSlug, BotInternalType> = {
  'grid': 'spot-grid',
  'futures': 'futures-grid',
  'snowball': 'snowball',
  'dca-bot': 'dca-futures',
  'arbitrage': 'arbitrage',
  'twap': 'twap-futures',
};

const LEGACY_ID_TO_SLUG: Record<string, BotDetailSlug> = {
  'spot-grid': 'grid',
  'futures-grid': 'futures',
  'snowball': 'snowball',
  'dca-futures': 'dca-bot',
  'arbitrage': 'arbitrage',
  'spot-dca': 'grid',
  'twap-spot': 'twap',
  'twap-futures': 'twap',
};

/** Chuẩn hóa segment URL (slug mới hoặc id legacy) về slug chính tắc, lạ → null. */
export function canonicalBotSlug(segment: string): BotDetailSlug | null {
  if ((Object.keys(TYPE_SLUG_MAP) as string[]).includes(segment)) return segment as BotDetailSlug;
  const legacy = LEGACY_ID_TO_SLUG[segment];
  return legacy ?? null;
}

export const DEFAULT_BOT_SYMBOL = 'SI5COF27';

export function botDetailHref(slug: BotDetailSlug, symbol: string = DEFAULT_BOT_SYMBOL): string {
  return `/trading-bots/${slug}/${symbol}`;
}
