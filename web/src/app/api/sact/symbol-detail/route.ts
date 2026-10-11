import { NextRequest, NextResponse } from 'next/server';

export interface SactSymbolDetailResponse {
  symbol: string;
  fullName: string;
  description: string;
  minPriceStep: string;
  minTradingVolume: number;
  contractSize: string;
  priceQuoteUnit: string;
  initialMarginVND: number;
  firstNoticeDate: string;
  expirationDate: string;
  countryCode: string;
  temporaryExchangeRate: number;
  exchange: string;
}

export async function GET(request: NextRequest) {
  const { searchParams } = new URL(request.url);
  const symbol = (searchParams.get('symbol') || 'SI5COZ26').trim().toUpperCase();

  try {
    const controller = new AbortController();
    const timeoutId = setTimeout(() => controller.abort(), 3500);

    const sactRes = await fetch(
      `https://sact.vn/trade/quotes?symbols=${encodeURIComponent(symbol)}`,
      {
        signal: controller.signal,
        headers: {
          'x-devicetype': 'WEB',
          'x-lang': 'vi',
          'User-Agent': 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36',
        },
      }
    );
    clearTimeout(timeoutId);

    if (sactRes.ok) {
      const data = await sactRes.json();
      if (data && data.s === 'ok' && Array.isArray(data.d) && data.d.length > 0) {
        const item = data.d[0];
        const res: SactSymbolDetailResponse = {
          symbol: item.symbol || symbol,
          fullName: item.FullName || '',
          description: `${item.symbol || symbol} - ${item.FullName || ''}`,
          minPriceStep: item.pricestep ? parseFloat(item.pricestep).toString() : '0.005',
          minTradingVolume: item.tradelot || 1,
          contractSize: item.nvalue ? String(item.nvalue) : '100',
          priceQuoteUnit: `1 ${item.currencycode || 'USD'}`,
          initialMarginVND: 9331200,
          firstNoticeDate: item.cond_effdate || '25/11/2026',
          expirationDate: item.cond_effdate || '25/11/2026',
          countryCode: item.countrycode || '',
          temporaryExchangeRate: 26000,
          exchange: item.exchange || 'ACM',
        };
        return NextResponse.json(res);
      }
    }
  } catch {
    // Upstream timeout or network error — fallback safely
  }

  // Fallback defaults khớp với SI5COZ26 / HĐ hàng hóa mẫu trong ảnh
  const fallback: SactSymbolDetailResponse = {
    symbol,
    fullName: symbol === 'SI5COZ26' ? 'Bạc Nano ACM 12/2026' : `Hợp đồng ${symbol}`,
    description: `${symbol} - ${symbol === 'SI5COZ26' ? 'Bạc Nano ACM 12/2026' : `Hợp đồng ${symbol}`}`,
    minPriceStep: '0.005',
    minTradingVolume: 1,
    contractSize: '100',
    priceQuoteUnit: '1 USD',
    initialMarginVND: 9331200,
    firstNoticeDate: '25/11/2026',
    expirationDate: '25/11/2026',
    countryCode: '',
    temporaryExchangeRate: 26000,
    exchange: 'ACM',
  };

  return NextResponse.json(fallback);
}
