'use client';

import React, { useEffect, useState } from 'react';
import { Contract } from '@/types/trading';
import { SactSymbolDetailResponse } from '@/app/api/sact/symbol-detail/route';

interface ContractInfoTabProps {
  contract: Contract;
}

export const ContractInfoTab: React.FC<ContractInfoTabProps> = ({ contract }) => {
  const [subTab, setSubTab] = useState<'info' | 'specs'>('info');
  const [detail, setDetail] = useState<SactSymbolDetailResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(true);

  useEffect(() => {
    let isCancelled = false;
    setLoading(true);

    fetch(`/api/sact/symbol-detail?symbol=${encodeURIComponent(contract.symbol)}`)
      .then((res) => res.json())
      .then((data: SactSymbolDetailResponse) => {
        if (!isCancelled) {
          setDetail(data);
          setLoading(false);
        }
      })
      .catch(() => {
        if (!isCancelled) {
          setLoading(false);
        }
      });

    return () => {
      isCancelled = true;
    };
  }, [contract.symbol]);

  // Fallback map từ contract props nếu API chưa kịp về
  const description = detail?.description || `${contract.symbol} - ${contract.name}`;
  const minPriceStep = detail?.minPriceStep || (contract.tickSize ? String(contract.tickSize) : '0.005');
  const minTradingVolume = detail?.minTradingVolume ?? 1;
  const contractSize = detail?.contractSize || (contract.multiplier ? String(contract.multiplier) : '100');
  const priceQuoteUnit = detail?.priceQuoteUnit || `1 ${contract.currency || 'USD'}`;
  const initialMarginVND = detail?.initialMarginVND
    ? detail.initialMarginVND.toLocaleString('vi-VN')
    : (contract.initialMarginVND ? contract.initialMarginVND.toLocaleString('vi-VN') : '9,331,200');
  const firstNoticeDate = detail?.firstNoticeDate || '25/11/2026';
  const expirationDate = detail?.expirationDate || '25/11/2026';
  const countryCode = detail?.countryCode || '';
  const temporaryExchangeRate = detail?.temporaryExchangeRate
    ? detail.temporaryExchangeRate.toLocaleString('vi-VN')
    : '26,000';

  return (
    <div
      style={{
        display: 'flex',
        flexDirection: 'column',
        height: '100%',
        width: '100%',
        backgroundColor: '#181a20',
        padding: '16px',
        overflowY: 'auto',
        boxSizing: 'border-box',
      }}
      className="custom-scrollbar"
    >
      {/* Sub Tabs: [Thông tin] [Thông số giao dịch] */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '8px', marginBottom: '16px' }}>
        <button
          onClick={() => setSubTab('info')}
          style={{
            padding: '4px 14px',
            borderRadius: '4px',
            fontSize: '12px',
            fontWeight: 600,
            cursor: 'pointer',
            border: 'none',
            backgroundColor: subTab === 'info' ? '#2b313a' : 'transparent',
            color: subTab === 'info' ? '#eaecef' : '#848e9c',
            transition: 'all 0.15s ease',
          }}
        >
          Thông tin
        </button>
        <button
          onClick={() => setSubTab('specs')}
          style={{
            padding: '4px 14px',
            borderRadius: '4px',
            fontSize: '12px',
            fontWeight: 600,
            cursor: 'pointer',
            border: 'none',
            backgroundColor: subTab === 'specs' ? '#2b313a' : 'transparent',
            color: subTab === 'specs' ? '#eaecef' : '#848e9c',
            transition: 'all 0.15s ease',
          }}
        >
          Thông số giao dịch
        </button>

        {loading && (
          <span style={{ fontSize: '11px', color: '#848e9c', marginLeft: 'auto' }}>
            Đang tải dữ liệu từ SACT…
          </span>
        )}
      </div>

      {/* Thông tin hợp đồng Card (Khớp hình ảnh SACT) */}
      <div
        style={{
          backgroundColor: '#1e2329',
          borderRadius: '8px',
          border: '1px solid #2b3139',
          padding: '20px',
          maxWidth: '520px',
          width: '100%',
          boxSizing: 'border-box',
        }}
      >
        <h3
          style={{
            margin: '0 0 16px 0',
            fontSize: '16px',
            fontWeight: 700,
            color: '#eaecef',
            letterSpacing: '-0.2px',
          }}
        >
          Thông tin hợp đồng
        </h3>

        <div style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
          {/* Mô tả */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Mô tả</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef', textAlign: 'right' }}>
              {description}
            </span>
          </div>

          {/* Bước giá tối thiểu */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Bước giá tối thiểu</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {minPriceStep}
            </span>
          </div>

          {/* KL giao dịch tối thiểu */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>KL giao dịch tối thiểu</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {minTradingVolume}
            </span>
          </div>

          {/* Độ lớn hợp đồng */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Độ lớn hợp đồng</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {contractSize}
            </span>
          </div>

          {/* Đơn vị yết giá */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Đơn vị yết giá</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }}>
              {priceQuoteUnit}
            </span>
          </div>

          {/* Mức ký quỹ ban đầu */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Mức ký quỹ ban đầu</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {initialMarginVND}
            </span>
          </div>

          {/* Ngày thông báo đầu tiên */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Ngày thông báo đầu tiên</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {firstNoticeDate}
            </span>
          </div>

          {/* Ngày đáo hạn */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Ngày đáo hạn</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {expirationDate}
            </span>
          </div>

          {/* Country code */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Country code</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }}>
              {countryCode || '--'}
            </span>
          </div>

          {/* Tỷ giá tạm tính */}
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'baseline' }}>
            <span style={{ fontSize: '13px', color: '#848e9c' }}>Tỷ giá tạm tính</span>
            <span style={{ fontSize: '13px', fontWeight: 600, color: '#eaecef' }} className="tabular-nums">
              {temporaryExchangeRate}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
};
