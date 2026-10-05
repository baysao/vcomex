'use client';

/**
 * 07-13 — Hook WebSocket giá thật cho màn giao dịch.
 *
 * Nối tới `GET /ws?sub=&symbol=&user=` của backend (đã phát giá đọc từ
 * PostgreSQL từ 07-12). Vì `new WebSocket()` trong trình duyệt KHÔNG gửi được
 * header `X-User-ID`, hook truyền danh tính qua `?user=` (đường dự phòng đã mở
 * ở 07-14 — cả hai đường đều qua `security.ValidateID` phía server).
 *
 * Ranh giới float (Rule #1): `Tick.price` về là **chuỗi decimal**; hook parse
 * sang `number` NGAY TẠI ĐÂY để render. Từ đây vào trong chỉ là hiển thị —
 * không bao giờ chảy ngược ra tiền/lệnh. Giá thiếu (`price === ""`) thì giữ
 * giá cũ + cờ `stale`, KHÔNG bịa giá thay thế.
 *
 * Reconnect: backoff 1s → 2s → 4s … tối đa 30s, để không dồn reconnect vào
 * throttle 429 của server (`TC-WS-THR-01`).
 */

import { useEffect, useRef, useState } from 'react';

export interface MarketTick {
  price: number | null;
  bidPrice: number | null;
  askPrice: number | null;
  ts: number;
  stale: boolean;
  connected: boolean;
  latencyMs: number | null;
}

/** Origin của backend WS. Mặc định cùng host với web, cổng 8080; override bằng
 *  `NEXT_PUBLIC_FCOM_WS_URL` khi deploy tách (vd `wss://api.example.com`).
 *  Không hardcode `localhost` vì production không chạy ở đó. */
function wsBaseUrl(): string {
  const override = process.env.NEXT_PUBLIC_FCOM_WS_URL;
  if (override && override.trim() !== '') return override.replace(/\/+$/, '');
  if (typeof window === 'undefined') return 'ws://localhost:8080';
  const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  return `${proto}//${window.location.hostname}:8080`;
}

interface UseMarketStreamOpts {
  sub: string;
  symbol: string;
  userId: string;
  enabled?: boolean;
}

const MAX_BACKOFF_MS = 30000;

export function useMarketStream({ sub, symbol, userId, enabled = true }: UseMarketStreamOpts): MarketTick {
  const [tick, setTick] = useState<MarketTick>({
    price: null,
    bidPrice: null,
    askPrice: null,
    ts: 0,
    stale: true,
    connected: false,
    latencyMs: null,
  });
  const backoffRef = useRef(1000);

  useEffect(() => {
    if (!enabled || !sub || !symbol || !userId) return;
    let dead = false;
    let ws: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;

    const connect = () => {
      if (dead) return;
      const url =
        `${wsBaseUrl()}/ws?sub=${encodeURIComponent(sub)}` +
        `&symbol=${encodeURIComponent(symbol)}&user=${encodeURIComponent(userId)}`;
      try {
        ws = new WebSocket(url);
      } catch {
        scheduleRetry();
        return;
      }
      ws.onopen = () => {
        backoffRef.current = 1000;
        if (!dead) setTick((t) => ({ ...t, connected: true }));
      };
      ws.onmessage = (ev) => {
        if (dead) return;
        try {
          const msg = JSON.parse(String(ev.data)) as { price?: string; ts?: number };
          // Chuỗi decimal → number NGAY TẠI BIÊN (xem ghi chú đầu file).
          const price = msg.price === undefined || msg.price === '' ? null : Number(msg.price);
          if (price === null || Number.isNaN(price)) {
            setTick((t) => ({ ...t, stale: true, connected: true }));
            return;
          }
          const now = Date.now();
          setTick({
            price,
            bidPrice: null,
            askPrice: null,
            ts: typeof msg.ts === 'number' ? msg.ts : now,
            stale: false,
            connected: true,
            // Độ trễ đo thật: lúc tick về trừ mốc server gửi (không bịa như trước).
            latencyMs: typeof msg.ts === 'number' ? Math.max(0, now - msg.ts) : null,
          });
        } catch {
          /* frame lạ — bỏ qua, giữ giá cũ */
        }
      };
      const onClose = () => {
        if (!dead) {
          setTick((t) => ({ ...t, connected: false }));
          scheduleRetry();
        }
      };
      ws.onclose = onClose;
      ws.onerror = () => {
        try {
          ws?.close();
        } catch {
          /* bỏ qua */
        }
      };
    };
    const scheduleRetry = () => {
      if (dead) return;
      const wait = backoffRef.current;
      backoffRef.current = Math.min(backoffRef.current * 2, MAX_BACKOFF_MS);
      retryTimer = setTimeout(connect, wait);
    };

    connect();
    return () => {
      dead = true;
      if (retryTimer) clearTimeout(retryTimer);
      try {
        ws?.close();
      } catch {
        /* bỏ qua */
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sub, symbol, userId, enabled]);

  return tick;
}
