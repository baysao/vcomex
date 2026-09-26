'use client';

import React from 'react';
import { AssetSummaryDetail, MarginStatusLevel } from '@/types/report';
import { PieChart, ShieldAlert, ShieldCheck, DollarSign, Wallet, Percent, TrendingUp } from 'lucide-react';

interface AssetSummaryViewProps {
  asset: AssetSummaryDetail;
}

export default function AssetSummaryView({ asset }: AssetSummaryViewProps) {
  const getMarginBadge = (level: MarginStatusLevel) => {
    switch (level) {
      case 'SAFE':
        return (
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[rgba(14,203,129,0.15)] text-[#0ecb81] flex items-center space-x-1">
            <ShieldCheck className="w-4 h-4 mr-1" /> An Toàn (SAFE)
          </span>
        );
      case 'WARNING':
        return (
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[rgba(252,213,53,0.15)] text-[#fcd535] flex items-center space-x-1">
            <ShieldAlert className="w-4 h-4 mr-1" /> Cảnh Báo (WARNING)
          </span>
        );
      case 'CALL_MARGIN':
        return (
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[rgba(246,70,93,0.15)] text-[#f6465d] flex items-center space-x-1 animate-pulse">
            <ShieldAlert className="w-4 h-4 mr-1" /> CALL MARGIN (Bổ sung quỹ)
          </span>
        );
      case 'FORCE_CLOSE':
        return (
          <span className="px-2.5 py-1 rounded text-xs font-bold bg-[#f6465d] text-white flex items-center space-x-1 animate-bounce">
            <ShieldAlert className="w-4 h-4 mr-1" /> FORCE CLOSE (Giải chấp)
          </span>
        );
      default:
        return null;
    }
  };

  // Asset allocation percentages for Donut chart
  const tvkdPct = asset.totalEquityVND > 0 ? (asset.cashTVKDVND / asset.totalEquityVND) * 100 : 0;
  const mxvPct = asset.totalEquityVND > 0 ? (asset.cashMXVVND / asset.totalEquityVND) * 100 : 0;
  const posPct = Math.max(0, 100 - tvkdPct - mxvPct);

  return (
    <div className="space-y-6">
      {/* Top Banner: NAV & Margin Status */}
      <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
        <div>
          <span className="text-xs text-[#707a8a] block uppercase font-medium">
            Giá trị tài sản ròng (NAV - Total Equity)
          </span>
          <div className="flex items-baseline space-x-2 mt-1">
            <span className="text-2xl font-bold font-mono text-[#fcd535] tabular-nums">
              {asset.totalEquityVND.toLocaleString()}
            </span>
            <span className="text-xs text-[#707a8a] font-bold">VND</span>
          </div>
        </div>

        <div className="flex items-center space-x-4">
          <div className="text-right">
            <span className="text-xs text-[#707a8a] block">Tỷ lệ ký quỹ (Margin Ratio):</span>
            <span className="text-lg font-bold font-mono text-white tabular-nums">
              {asset.marginRatio.toFixed(1)}%
            </span>
          </div>
          <div>{getMarginBadge(asset.statusLevel)}</div>
        </div>
      </div>

      {/* Margin Gauge Bar */}
      <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-2">
        <div className="flex justify-between items-center text-xs font-bold">
          <span className="text-[#eaecef] uppercase tracking-wider flex items-center">
            <Percent className="w-4 h-4 mr-1 text-[#fcd535]" /> Mức Sử Dụng Ký Quỹ (HDSD 3.5.1)
          </span>
          <span className="text-[#707a8a]">
            Ký quỹ sử dụng: <strong className="text-white font-mono">{asset.initialMarginVND.toLocaleString()} VND</strong> / Usable: <strong className="text-[#0ecb81] font-mono">{asset.usableMarginVND.toLocaleString()} VND</strong>
          </span>
        </div>

        {/* Multi-segment Progress Bar */}
        <div className="w-full h-3 bg-[#0b0e11] rounded-full overflow-hidden flex border border-[#2b3139] relative">
          <div
            style={{ width: `${Math.min(100, asset.marginRatio)}%` }}
            className={`h-full transition-all duration-500 ${
              asset.marginRatio > 85
                ? 'bg-[#f6465d]'
                : asset.marginRatio > 70
                ? 'bg-[#fcd535]'
                : 'bg-[#0ecb81]'
            }`}
          />
        </div>

        {/* Legend */}
        <div className="flex justify-between text-[11px] text-[#707a8a] pt-1">
          <span className="text-[#0ecb81]">0% - 70% (An Toàn)</span>
          <span className="text-[#fcd535]">70% - 85% (Cảnh Báo)</span>
          <span className="text-[#f6465d]">85% - 100% (Call Margin)</span>
          <span className="text-[#f6465d] font-bold">&gt;100% (Force Close)</span>
        </div>
      </div>

      {/* Grid: Breakdown Cards & Asset Donut Chart */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        {/* Left Column: Financial Metric Breakdown */}
        <div className="md:col-span-2 grid grid-cols-2 gap-4">
          <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-4">
            <span className="text-xs text-[#707a8a] block font-medium">Tiền mặt TVKD (Cash TVKD)</span>
            <span className="text-base font-bold font-mono text-white tabular-nums block mt-1">
              {asset.cashTVKDVND.toLocaleString()} VND
            </span>
            <span className="text-[11px] text-[#707a8a] block mt-1">Sẵn sàng để rút hoặc nộp MXV</span>
          </div>

          <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-4">
            <span className="text-xs text-[#707a8a] block font-medium">Tiền ký quỹ MXV (Cash MXV)</span>
            <span className="text-base font-bold font-mono text-[#0ecb81] tabular-nums block mt-1">
              {asset.cashMXVVND.toLocaleString()} VND
            </span>
            <span className="text-[11px] text-[#707a8a] block mt-1">Đang quản lý tại Sở MXV</span>
          </div>

          <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-4">
            <span className="text-xs text-[#707a8a] block font-medium">Lãi / Lỗ vị thế mở (Open PnL)</span>
            <span
              className={`text-base font-bold font-mono tabular-nums block mt-1 ${
                asset.openPnLVND >= 0 ? 'text-[#0ecb81]' : 'text-[#f6465d]'
              }`}
            >
              {asset.openPnLVND >= 0 ? '+' : ''}
              {asset.openPnLVND.toLocaleString()} VND
            </span>
            <span className="text-[11px] text-[#707a8a] block mt-1">
              ({asset.openPnLUSD >= 0 ? '+' : ''}${asset.openPnLUSD.toLocaleString()} USD)
            </span>
          </div>

          <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-4">
            <span className="text-xs text-[#707a8a] block font-medium">Ký quỹ ban đầu yêu cầu (IM)</span>
            <span className="text-base font-bold font-mono text-[#fcd535] tabular-nums block mt-1">
              {asset.initialMarginVND.toLocaleString()} VND
            </span>
            <span className="text-[11px] text-[#707a8a] block mt-1">Duy trì các vị thế mở hiện tại</span>
          </div>
        </div>

        {/* Right Column: Donut Allocation Chart */}
        <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-4 flex flex-col justify-between">
          <div className="flex items-center space-x-2 border-b border-[#2b3139] pb-2 mb-3">
            <PieChart className="w-4 h-4 text-[#fcd535]" />
            <span className="text-xs font-bold text-white uppercase">Phân Bổ Tài Sản</span>
          </div>

          {/* Simple SVG Donut representation */}
          <div className="relative flex items-center justify-center py-4">
            <svg className="w-32 h-32 transform -rotate-90" viewBox="0 0 36 36">
              <path
                className="text-[#2b3139]"
                strokeWidth="3.8"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
              <path
                className="text-[#0ecb81]"
                strokeDasharray={`${mxvPct}, 100`}
                strokeWidth="3.8"
                stroke="currentColor"
                fill="none"
                d="M18 2.0845 a 15.9155 15.9155 0 0 1 0 31.831 a 15.9155 15.9155 0 0 1 0 -31.831"
              />
            </svg>
            <div className="absolute text-center">
              <span className="text-xs text-[#707a8a] block">Ký quỹ</span>
              <span className="text-sm font-bold text-[#0ecb81]">{mxvPct.toFixed(0)}%</span>
            </div>
          </div>

          <div className="space-y-1 text-[11px] pt-2 border-t border-[#2b3139]">
            <div className="flex justify-between items-center">
              <span className="flex items-center text-[#707a8a]">
                <span className="w-2 h-2 rounded-full bg-white mr-1.5" /> Tiền mặt TVKD:
              </span>
              <span className="font-mono text-white font-bold">{tvkdPct.toFixed(1)}%</span>
            </div>
            <div className="flex justify-between items-center">
              <span className="flex items-center text-[#707a8a]">
                <span className="w-2 h-2 rounded-full bg-[#0ecb81] mr-1.5" /> Ký quỹ MXV:
              </span>
              <span className="font-mono text-[#0ecb81] font-bold">{mxvPct.toFixed(1)}%</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}
