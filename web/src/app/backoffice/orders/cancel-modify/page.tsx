'use client';

import React, { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import OrderList from '@/components/backoffice/OrderList';
import PositionCloseForm from '@/components/backoffice/PositionCloseForm';
import { useBackoffice } from '../../context';
import {
  listOrders,
  updateOrderStatus,
  createModification,
  createPositionClosure,
  errText,
  type BrokerOrder,
} from '@/lib/ordersApi';

export default function CancelModifyOrdersPage() {
  const { currentUserId } = useBackoffice();
  const [successMsg, setSuccessMsg] = useState('');
  const [errorMsg, setErrorMsg] = useState('');
  const [orders, setOrders] = useState<BrokerOrder[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  // Nguồn dữ liệu thật: GET /api/v1/backoffice/broker-orders (PG, AC-1).
  const load = useCallback(async () => {
    try {
      const { orders: list } = await listOrders({ limit: 100, offset: 0 }, currentUserId);
      setOrders(list);
      setErrorMsg('');
    } catch (err) {
      setErrorMsg(errText(err));
    } finally {
      setIsLoading(false);
    }
  }, [currentUserId]);

  useEffect(() => {
    load();
  }, [load]);

  const mockPosition = {
    sub_account_no: '045C000123-1',
    contract_code: 'ZCEU26',
    long_qty: 5,
    short_qty: 0,
  };

  const handleApprove = async (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    try {
      await updateOrderStatus(orderId, { status: 'SENT', checker_id: currentUserId }, currentUserId);
      await load();
      setSuccessMsg(`Đã duyệt lệnh ${orderId} và gửi Order Engine thành công.`);
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  const handleReject = async (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    try {
      await updateOrderStatus(orderId, { status: 'REJECTED', checker_id: currentUserId }, currentUserId);
      await load();
      setSuccessMsg(`Đã từ chối lệnh ${orderId}.`);
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  const handleCancel = async (orderId: string) => {
    setSuccessMsg('');
    setErrorMsg('');
    const order = orders.find((o) => o.order_id === orderId);
    try {
      // Ghi yêu cầu hủy vào `order_modifications`, rồi đổi trạng thái lệnh.
      if (order) {
        await createModification(
          orderId,
          {
            action: 'CANCEL',
            original_quantity: order.quantity,
            original_price: order.price,
            maker_id: currentUserId,
          },
          currentUserId,
        );
      }
      await updateOrderStatus(orderId, { status: 'CANCELED', checker_id: currentUserId }, currentUserId);
      await load();
      setSuccessMsg(`Đã ghi nhận yêu cầu hủy và hủy lệnh ${orderId}.`);
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  const handleClosePos = async (pos: any) => {
    setSuccessMsg('');
    setErrorMsg('');
    try {
      await createPositionClosure(
        {
          sub_account_no: pos.sub_account_no,
          contract_code: pos.contract_code,
          long_qty: pos.long_qty,
          short_qty: pos.short_qty,
          close_long_qty: pos.long_qty,
          close_short_qty: pos.short_qty,
          action_type: 'CLOSE',
          maker_id: currentUserId,
        },
        currentUserId,
      );
      setSuccessMsg(`Đã phát sinh lệnh tất toán vị thế ${pos.long_qty} lô ${pos.contract_code} cho tiểu khoản ${pos.sub_account_no}.`);
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  const handleReversePos = async (pos: any) => {
    setSuccessMsg('');
    setErrorMsg('');
    try {
      await createPositionClosure(
        {
          sub_account_no: pos.sub_account_no,
          contract_code: pos.contract_code,
          long_qty: pos.long_qty,
          short_qty: pos.short_qty,
          close_long_qty: pos.long_qty,
          close_short_qty: pos.short_qty,
          action_type: 'REVERSE',
          maker_id: currentUserId,
        },
        currentUserId,
      );
      setSuccessMsg(`Đã phát sinh lệnh đảo chiều vị thế ${pos.contract_code} cho tiểu khoản ${pos.sub_account_no}.`);
    } catch (err) {
      setErrorMsg(errText(err));
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
        <div>
          <div className="bo-crumb">
            <span>Lệnh</span>
            <span>/</span>
            <span className="bo-sub-sm">Đẩy Lệnh Hủy/Sửa</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', letterSpacing: '-0.3px' }}>Hủy / Sửa & Duyệt Lệnh (Cancel / Modify Orders)</h1>
          <p style={{ fontSize: 12, color: 'var(--text-muted, #707a8a)', marginTop: 4 }}>HDSD Section 2.5.2 - Duyệt lệnh SoD và Quản lý Lệnh Chờ Khớp</p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <Link
            href="/backoffice/orders/place"
            style={{
              padding: '6px 12px', borderRadius: 'var(--radius-md, 6px)',
              background: 'var(--trading-up, #0ecb81)', color: '#ffffff',
              fontSize: 12, fontWeight: 500, textDecoration: 'none',
            }}
          >
            + Đặt Lệnh Mới
          </Link>
        </div>
      </div>

      {successMsg && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-lg, 8px)',
          background: 'var(--trading-up-bg, rgba(14,203,129,0.12))',
          border: '1px solid rgba(14,203,129,0.3)',
          color: 'var(--trading-up, #0ecb81)', fontSize: 14, fontWeight: 500,
        }}>
          ✓ {successMsg}
        </div>
      )}

      {errorMsg && (
        <div style={{
          padding: 16, borderRadius: 'var(--radius-lg, 8px)',
          background: 'var(--trading-down-bg, rgba(246,70,93,0.12))',
          border: '1px solid rgba(246,70,93,0.3)',
          color: 'var(--trading-down, #f6465d)', fontSize: 14, fontWeight: 500,
        }}>
          ✕ {errorMsg}
        </div>
      )}

      {/* Danh sách lệnh */}
      {isLoading ? (
        <div style={{
          padding: 32, textAlign: 'center', fontSize: 13,
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-lg, 8px)', color: 'var(--text-muted, #707a8a)',
        }}>
          Đang tải danh sách lệnh...
        </div>
      ) : (
        <OrderList
          orders={orders}
          onApprove={handleApprove}
          onReject={handleReject}
          onCancel={handleCancel}
          currentUserId={currentUserId}
        />
      )}

      {/* Xử lý vị thế mở */}
      <PositionCloseForm
        position={mockPosition}
        onClosePosition={handleClosePos}
        onReversePosition={handleReversePos}
      />
    </div>
  );
}
