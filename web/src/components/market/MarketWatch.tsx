'use client';

import React, { useState } from 'react';
import { Contract, CommodityGroup } from '@/types/trading';
import { Search, Flame } from 'lucide-react';

interface MarketWatchProps {
  contracts: Contract[];
  selectedSymbol: string;
  onSelectContract: (contract: Contract) => void;
  priceFlashMap?: Record<string, 'up' | 'down'>;
}

const GROUPS: { key: CommodityGroup; label: string }[] = [
  { key: 'ALL', label: 'Tất cả' },
  { key: 'AGRI', label: 'Nông sản' },
  { key: 'METAL', label: 'Kim loại' },
  { key: 'ENERGY', label: 'Năng lượng' },
  { key: 'RAW', label: 'Nguyên liệu' },
];

export const MarketWatch: React.FC<MarketWatchProps> = ({
  contracts,
  selectedSymbol,
  onSelectContract,
  priceFlashMap = {},
}) => {
  const [selectedGroup, setSelectedGroup] = useState<CommodityGroup>('ALL');
  const [searchQuery, setSearchQuery] = useState('');

  const filteredContracts = contracts.filter((c) => {
    const matchesGroup = selectedGroup === 'ALL' || c.group === selectedGroup;
    const matchesSearch =
      c.symbol.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.name.toLowerCase().includes(searchQuery.toLowerCase());
    return matchesGroup && matchesSearch;
  });

  return (
    <div className="panel-card" style={{ height: '100%', borderRight: '1px solid var(--hairline-on-dark)' }}>
      {/* Header with Search and Group Filter */}
      <div style={{ padding: '8px', borderBottom: '1px solid var(--hairline-on-dark)', backgroundColor: 'var(--surface-card-dark)' }}>
        <div style={{ position: 'relative', marginBottom: '8px' }}>
          <Search
            size={14}
            style={{
              position: 'absolute',
              left: '8px',
              top: '50%',
              transform: 'translateY(-50%)',
              color: 'var(--text-muted)',
            }}
          />
          <input
            type="text"
            placeholder="Tìm mã / tên hàng hóa..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            style={{
              width: '100%',
              height: '28px',
              paddingLeft: '28px',
              paddingRight: '8px',
              fontSize: '12px',
              border: '1px solid var(--hairline-on-dark)',
              backgroundColor: 'var(--canvas-dark)',
              color: 'var(--text-on-dark)',
              borderRadius: 'var(--radius-sm)',
            }}
          />
        </div>

        {/* Group Tabs */}
        <div style={{ display: 'flex', gap: '4px', overflowX: 'auto' }}>
          {GROUPS.map((g) => (
            <button
              key={g.key}
              onClick={() => setSelectedGroup(g.key)}
              style={{
                padding: '4px 8px',
                fontSize: '11px',
                fontWeight: selectedGroup === g.key ? 600 : 400,
                color: selectedGroup === g.key ? 'var(--primary)' : 'var(--text-muted)',
                backgroundColor: selectedGroup === g.key ? 'var(--surface-elevated-dark)' : 'transparent',
                borderRadius: 'var(--radius-xs)',
                whiteSpace: 'nowrap',
              }}
            >
              {g.label}
            </button>
          ))}
        </div>
      </div>

      {/* Table Header */}
      <div
        style={{
          display: 'grid',
          gridTemplateColumns: '70px 65px 55px 65px 65px',
          padding: '6px 8px',
          fontSize: '11px',
          fontWeight: 600,
          color: 'var(--text-muted)',
          borderBottom: '1px solid var(--hairline-on-dark)',
          backgroundColor: 'var(--surface-card-dark)',
        }}
      >
        <div>Mã HĐ</div>
        <div style={{ textAlign: 'right' }}>Giá</div>
        <div style={{ textAlign: 'right' }}>+/- %</div>
        <div style={{ textAlign: 'right' }}>Mua / KL</div>
        <div style={{ textAlign: 'right' }}>Bán / KL</div>
      </div>

      {/* Contract List */}
      <div style={{ flex: 1, overflowY: 'auto' }}>
        {filteredContracts.length === 0 ? (
          <div style={{ padding: '24px', textAlign: 'center', color: 'var(--text-muted)', fontSize: '12px' }}>
            Không tìm thấy mã hợp đồng phù hợp
          </div>
        ) : (
          filteredContracts.map((c) => {
            const isSelected = c.symbol === selectedSymbol;
            const flash = priceFlashMap[c.symbol];
            const isUp = c.change >= 0;
            const priceColor = isUp ? 'var(--trading-up)' : 'var(--trading-down)';

            return (
              <div
                key={c.symbol}
                onClick={() => onSelectContract(c)}
                style={{
                  display: 'grid',
                  gridTemplateColumns: '70px 65px 55px 65px 65px',
                  padding: '7px 8px',
                  alignItems: 'center',
                  fontSize: '12px',
                  borderBottom: '1px solid rgba(43, 49, 57, 0.4)',
                  backgroundColor: isSelected
                    ? 'rgba(252, 213, 53, 0.08)'
                    : 'transparent',
                  borderLeft: isSelected ? '3px solid var(--primary)' : '3px solid transparent',
                  cursor: 'pointer',
                  transition: 'background-color 0.15s ease',
                }}
                className={flash === 'up' ? 'flash-up' : flash === 'down' ? 'flash-down' : ''}
              >
                {/* Symbol & Name */}
                <div>
                  <div style={{ fontWeight: 600, color: 'var(--text-on-dark)', display: 'flex', alignItems: 'center', gap: '3px' }}>
                    {c.symbol}
                    {c.group === 'ENERGY' && <Flame size={10} color="var(--primary)" />}
                  </div>
                  <div style={{ fontSize: '10px', color: 'var(--text-muted)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {c.name}
                  </div>
                </div>

                {/* Last Price */}
                <div style={{ textAlign: 'right', fontWeight: 600, color: priceColor }} className="tabular-nums">
                  {c.lastPrice.toFixed(2)}
                </div>

                {/* Change Percent */}
                <div
                  style={{
                    textAlign: 'right',
                    fontSize: '11px',
                    fontWeight: 500,
                    color: priceColor,
                  }}
                  className="tabular-nums"
                >
                  {isUp ? `+${c.changePercent.toFixed(2)}%` : `${c.changePercent.toFixed(2)}%`}
                </div>

                {/* Bid Price / Qty */}
                <div style={{ textAlign: 'right' }} className="tabular-nums">
                  <span style={{ color: 'var(--trading-up)', fontSize: '11px', fontWeight: 500 }}>
                    {c.bidPrice.toFixed(2)}
                  </span>
                  <div style={{ fontSize: '9px', color: 'var(--text-muted)' }}>
                    {c.bidQty} lot
                  </div>
                </div>

                {/* Ask Price / Qty */}
                <div style={{ textAlign: 'right' }} className="tabular-nums">
                  <span style={{ color: 'var(--trading-down)', fontSize: '11px', fontWeight: 500 }}>
                    {c.askPrice.toFixed(2)}
                  </span>
                  <div style={{ fontSize: '9px', color: 'var(--text-muted)' }}>
                    {c.askQty} lot
                  </div>
                </div>
              </div>
            );
          })
        )}
      </div>

      {/* Footer Info */}
      <div
        style={{
          padding: '6px 8px',
          borderTop: '1px solid var(--hairline-on-dark)',
          fontSize: '10.5px',
          color: 'var(--text-muted)',
          display: 'flex',
          justifyContent: 'space-between',
          backgroundColor: 'var(--surface-card-dark)',
        }}
      >
        <span>12 HĐ MXV / CME / ICE</span>
        <span>Tick: 300ms</span>
      </div>
    </div>
  );
};
