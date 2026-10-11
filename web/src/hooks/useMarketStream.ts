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
  /** 07-41 multi-symbol: giá mới nhất theo mã (flush gộp mỗi 500ms). */
  all: Record<string, { price: number; ts: number }>;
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
  /** 07-41: nhiều mã trên 1 conn (`symbols=a,b,c`). Vắng ⇒ 1 mã như cũ. */
  symbols?: string[];
}

const MAX_BACKOFF_MS = 30000;
/** 07-41: gộp ticks đa mã, flush 1 lần — tránh 130 renders/s (13 mã × 10 kỳ/s). */
const MULTI_FLUSH_MS = 500;

export function useMarketStream({ sub, symbol, userId, enabled = true, symbols }: UseMarketStreamOpts): MarketTick {
  const [tick, setTick] = useState<MarketTick>({
    price: null,
    bidPrice: null,
    askPrice: null,
    ts: 0,
    stale: true,
    connected: false,
    latencyMs: null,
    all: {},
  });
  const backoffRef = useRef(1000);
  // Key ổn định để đổi set mã mới reconnect (parent tạo array mới mỗi render).
  const symKey = (symbols ?? []).join(',');
  const multi = symKey.length > 0;

  useEffect(() => {
    if (!enabled || !sub || (!symbol && !multi) || !userId) return;
    let dead = false;
    let ws: WebSocket | null = null;
    let retryTimer: ReturnType<typeof setTimeout> | null = null;
    // 07-41: buffer ticks đa mã, flush gộp theo MULTI_FLUSH_MS.
    let pending: Record<string, { price: number; ts: number }> = {};
    let flushTimer: ReturnType<typeof setTimeout> | null = null;
    const flush = () => {
      flushTimer = null;
      if (dead || Object.keys(pending).length === 0) return;
      const batch = pending;
      pending = {};
      setTick((t) => ({ ...t, all: { ...t.all, ...batch } }));
    };

    const connect = () => {
      if (dead) return;
      const symParam = multi
        ? `&symbols=${encodeURIComponent(symKey)}`
        : `&symbol=${encodeURIComponent(symbol)}`;
      const url =
        `${wsBaseUrl()}/ws?sub=${encodeURIComponent(sub)}` +
        symParam + `&user=${encodeURIComponent(userId)}`;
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
          const msg = JSON.parse(String(ev.data)) as { symbol?: string; price?: string; ts?: number };
          // Chuỗi decimal → number NGAY TẠI BIÊN (xem ghi chú đầu file).
          const price = msg.price === undefined || msg.price === '' ? null : Number(msg.price);
          if (price === null || Number.isNaN(price)) {
            setTick((t) => ({ ...t, stale: true, connected: true }));
            return;
          }
          const now = Date.now();
          const ts = typeof msg.ts === 'number' ? msg.ts : now;
          if (multi) {
            if (typeof msg.symbol === 'string' && msg.symbol !== '') {
              pending[msg.symbol] = { price, ts };
              if (!flushTimer) flushTimer = setTimeout(flush, MULTI_FLUSH_MS);
            }
            setTick((t) => ({
              ...t, connected: true, stale: false,
              latencyMs: typeof msg.ts === 'number' ? Math.max(0, now - msg.ts) : null,
            }));
            return;
          }
          setTick({
            price,
            bidPrice: null,
            askPrice: null,
            ts,
            stale: false,
            connected: true,
            // Độ trễ đo thật: lúc tick về trừ mốc server gửi (không bịa như trước).
            latencyMs: typeof msg.ts === 'number' ? Math.max(0, now - msg.ts) : null,
            all: {},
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
      if (flushTimer) clearTimeout(flushTimer);
      try {
        ws?.close();
      } catch {
        /* bỏ qua */
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [sub, symbol, userId, enabled, symKey]);

  return tick;
}
