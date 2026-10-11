'use client';

import React, { useState } from 'react';
import { Contract, CommodityGroup } from '@/types/trading';
import { Search, Flame, Plus, Pencil, Trash2, X } from 'lucide-react';
import {
  Watchlist,
  load as loadWatchlists,
  addGroup,
  renameGroup,
  deleteGroup,
  addSymbol,
  removeSymbol,
} from '@/lib/watchlist';

interface MarketWatchProps {
  contracts: Contract[];
  selectedSymbol: string;
  onSelectContract: (contract: Contract) => void;
  priceFlashMap?: Record<string, 'up' | 'down'>;
}

export const GROUPS: { key: CommodityGroup; label: string }[] = [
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
  // 07-10-FIX F3 — danh mục của người dùng (guide §3.1 a/b/c), lưu localStorage.
  // `null` = xem tất cả (hành vi cũ). `load()` đã bọc try/catch cho SSR.
  const [watchlists, setWatchlists] = useState<Watchlist[]>(() => loadWatchlists());
  const [selectedWatchlistId, setSelectedWatchlistId] = useState<string | null>(null);
  const [showAddGroup, setShowAddGroup] = useState(false);
  const [newGroupName, setNewGroupName] = useState('');
  const [renamingId, setRenamingId] = useState<string | null>(null);
  const [renameName, setRenameName] = useState('');

  const activeWatchlist = watchlists.find((w) => w.id === selectedWatchlistId) ?? null;

  const filteredContracts = contracts.filter((c) => {
    const matchesGroup = selectedGroup === 'ALL' || c.group === selectedGroup;
    const matchesSearch =
      c.symbol.toLowerCase().includes(searchQuery.toLowerCase()) ||
      c.name.toLowerCase().includes(searchQuery.toLowerCase());
    // Danh mục đang chọn thì chỉ hiện mã trong danh mục đó.
    const matchesWatchlist = !activeWatchlist || activeWatchlist.symbols.includes(c.symbol);
    return matchesGroup && matchesSearch && matchesWatchlist;
  });

  // Sau khi xoá danh mục đang chọn: chuyển về xem tất cả, không để id trỏ rác.
  const handleDeleteGroup = (id: string) => {
    setWatchlists(deleteGroup(id));
    if (selectedWatchlistId === id) setSelectedWatchlistId(null);
    if (renamingId === id) setRenamingId(null);
  };

  // Enter trong ô tìm kiếm mà khớp đúng 1 mã và đang mở 1 danh mục ⇒ thêm mã đó.
  const handleSearchKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key !== 'Enter' || !activeWatchlist) return;
    const q = searchQuery.trim().toLowerCase();
    if (q === '') return;
    const hit = contracts.find(
      (c) => c.symbol.toLowerCase() === q || c.name.toLowerCase() === q
    );
    if (hit) {
      setWatchlists(addSymbol(activeWatchlist.id, hit.symbol));
      setSearchQuery('');
    }
  };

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
            onKeyDown={handleSearchKeyDown}
            title={
              activeWatchlist
                ? 'Nhập đúng mã rồi Enter để thêm vào danh mục đang mở'
                : undefined
            }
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

        {/* 07-10-FIX F3 — Danh mục của người dùng (guide §3.1 a: thêm mới,
            sửa tên, xoá danh mục). Chưa có danh mục nào thì chỉ hiện nút +. */}
        <div style={{ display: 'flex', gap: '4px', overflowX: 'auto', marginTop: '6px', alignItems: 'center' }}>
          <span style={{ fontSize: '10px', color: 'var(--text-muted)', whiteSpace: 'nowrap' }}>
            Danh mục:
          </span>
          {watchlists.map((w) => {
            const active = w.id === selectedWatchlistId;
            if (renamingId === w.id) {
              return (
                <input
                  key={w.id}
                  autoFocus
                  value={renameName}
                  onChange={(e) => setRenameName(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') {
                      setWatchlists(renameGroup(w.id, renameName));
                      setRenamingId(null);
                    } else if (e.key === 'Escape') {
                      setRenamingId(null);
                    }
                  }}
                  onBlur={() => setRenamingId(null)}
                  style={{
                    width: '90px',
                    fontSize: '11px',
                    padding: '3px 6px',
                    backgroundColor: 'var(--canvas-dark)',
                    color: 'var(--text-on-dark)',
                    border: '1px solid var(--primary)',
                    borderRadius: 'var(--radius-xs)',
                  }}
                />
              );
            }
            return (
              <span
                key={w.id}
                style={{
                  display: 'inline-flex',
                  alignItems: 'center',
                  gap: '3px',
                  padding: '3px 4px 3px 8px',
                  fontSize: '11px',
                  fontWeight: active ? 600 : 400,
                  color: active ? 'var(--primary)' : 'var(--text-muted)',
                  backgroundColor: active ? 'var(--surface-elevated-dark)' : 'transparent',
                  borderRadius: 'var(--radius-xs)',
                  whiteSpace: 'nowrap',
                }}
              >
                <span
                  onClick={() => setSelectedWatchlistId(active ? null : w.id)}
                  title={active ? 'Bỏ chọn — xem tất cả' : `Chỉ hiện ${w.symbols.length} mã trong ${w.name}`}
                  style={{ cursor: 'pointer' }}
                >
                  {w.name} ({w.symbols.length})
                </span>
                <span
                  title="Sửa tên danh mục"
                  onClick={() => {
                    setRenamingId(w.id);
                    setRenameName(w.name);
                  }}
                  style={{ cursor: 'pointer', display: 'inline-flex' }}
                >
                  <Pencil size={11} style={{ opacity: 0.7 }} />
                </span>
                <span
                  title="Xoá danh mục"
                  onClick={() => handleDeleteGroup(w.id)}
                  style={{ cursor: 'pointer', display: 'inline-flex' }}
                >
                  <Trash2 size={11} style={{ opacity: 0.7 }} />
                </span>
              </span>
            );
          })}
          {showAddGroup ? (
            <input
              autoFocus
              value={newGroupName}
              onChange={(e) => setNewGroupName(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === 'Enter') {
                  setWatchlists(addGroup(newGroupName));
                  setNewGroupName('');
                  setShowAddGroup(false);
                } else if (e.key === 'Escape') {
                  setShowAddGroup(false);
                }
              }}
              onBlur={() => setShowAddGroup(false)}
              placeholder="Tên danh mục mới…"
              style={{
                width: '110px',
                fontSize: '11px',
                padding: '3px 6px',
                backgroundColor: 'var(--canvas-dark)',
                color: 'var(--text-on-dark)',
                border: '1px solid var(--primary)',
                borderRadius: 'var(--radius-xs)',
              }}
            />
          ) : (
            <button
              onClick={() => setShowAddGroup(true)}
              title="Thêm danh mục mới (guide §3.1 a)"
              style={{
                display: 'inline-flex',
                alignItems: 'center',
                gap: '2px',
                padding: '3px 6px',
                fontSize: '11px',
                color: 'var(--text-muted)',
                background: 'transparent',
                borderRadius: 'var(--radius-xs)',
                whiteSpace: 'nowrap',
                cursor: 'pointer',
              }}
            >
              <Plus size={11} /> Mới
            </button>
          )}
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
                    {/* 07-10-FIX F3 — gỡ mã khỏi danh mục (guide §3.1 c): chỉ hiện
                        khi đang mở 1 danh mục. Luôn hiện mờ (không giấu theo hover)
                        để bấm được trên mobile lẫn desktop. */}
                    {activeWatchlist && (
                      <span
                        title={`Gỡ ${c.symbol} khỏi ${activeWatchlist.name}`}
                        onClick={(e) => {
                          e.stopPropagation();
                          setWatchlists(removeSymbol(activeWatchlist.id, c.symbol));
                        }}
                        style={{ cursor: 'pointer', display: 'inline-flex', flexShrink: 0 }}
                      >
                        <X size={12} style={{ opacity: 0.45, color: 'var(--text-muted)' }} />
                      </span>
                    )}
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

      {/* Footer Info — đếm ĐỘNG theo dữ liệu thật (07-13 phát hiện "12 HĐ" in cứng
        thành sai khi có dòng live thứ 13; 07-10-FIX F3 sửa luôn tại đây). */}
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
        <span>
          {filteredContracts.length}/{contracts.length} HĐ
          {activeWatchlist ? ` · ${activeWatchlist.name}` : ' MXV / CME / ICE'}
        </span>
        <span>Tick: 300ms</span>
      </div>
    </div>
  );
};
