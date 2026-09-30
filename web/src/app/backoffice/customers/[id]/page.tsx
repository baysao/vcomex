'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { CustomerStatus } from '@/types/customer';

export default function CustomerDetailPage({ params }: { params: { id: string } }) {
  const customerId = params.id;

  const [customer, setCustomer] = useState({    customer_id: customerId,
    customer_code: '045C000123',
    full_name: 'Nguyễn Văn An',
    customer_type: 'INDIVIDUAL',
    resident_status: 'DOMESTIC',
    id_type: 'CCCD',
    id_number: '012345678901',
    id_issue_date: '2021-05-10',
    id_issue_place: 'Cục CSQLHC về TTXH',
    dob: '1990-05-15',
    gender: 'MALE',
    email: 'nguyenvanan@gmail.com',
    phone_number: '0903123456',
    address: '123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP.HCM',
    mailing_address: '123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP.HCM',
    nationality: 'Việt Nam',
    marital_status: 'Đã kết hôn',
    status: 'ACTIVE' as CustomerStatus,
    is_online_trading: true,
    is_call_trading: true,
    maker_id: 1001,
    checker_id: 1002,
    approved_at: '2026-09-20 10:30:00',
    created_at: '2026-09-20 09:15:00',
    version_id: 2,
  });

  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState<typeof customer | null>(null);
  const [saveMsg, setSaveMsg] = useState('');

  const startEdit = () => {
    setDraft({ ...customer });
    setEditing(true);
    setSaveMsg('');
  };

  const cancelEdit = () => {
    setDraft(null);
    setEditing(false);
  };

  const saveEdit = () => {
    if (!draft) return;
    if (!draft.full_name.trim() || !draft.id_number.trim() || !draft.email.includes('@')) {
      setSaveMsg('Tên, số giấy tờ và email hợp lệ là bắt buộc.');
      return;
    }
    setCustomer({ ...draft, version_id: customer.version_id + 1 });
    setDraft(null);
    setEditing(false);
    setSaveMsg('Đã lưu thông tin khách hàng (phiên demo, chờ backend duyệt GD).');
  };

  const set = (k: keyof typeof customer, v: string) => {
    setDraft((d) => (d ? { ...d, [k]: v } : d));
  };

  const documents = [
    { doc_type: 'CCCD Mặt trước', doc_number: '012345678901', verified: true },
    { doc_type: 'CCCD Mặt sau', doc_number: '012345678901', verified: true },
  ];

  const bankAccounts = [
    { bank_name: 'Techcombank', bank_code: 'TCB', account_number: '1903123456789', account_holder: 'NGUYEN VAN AN', is_default: true },
  ];

  return (
    <div className="bo-page bo-page-xl">
      {/* Top Header */}
      <div className="bo-header-row bordered">
        <div>
          <div className="bo-crumb">
            <Link href="/backoffice/customers">
              Quản lý Khách hàng
            </Link>
            <span>/</span>
            <span className="bo-cur">Hồ sơ #{customer.customer_code}</span>
          </div>
          <h1 className="bo-h1">{customer.full_name}</h1>
        </div>
        <div className="bo-row">
          {!editing ? (
            <button onClick={startEdit} className="bo-btn is-sm is-primary">
              Sửa thông tin
            </button>
          ) : (
            <>
              <button onClick={saveEdit} className="bo-btn is-sm is-ok">
                Lưu
              </button>
              <button onClick={cancelEdit} className="bo-btn is-sm is-ghost">
                Hủy
              </button>
            </>
          )}
          <Link
            href="/backoffice/customers"
            className="bo-btn is-ghost"
          >
            Quay lại danh sách
          </Link>
        </div>
      </div>

      {saveMsg && (
        <div className="bo-banner is-ok">{saveMsg}</div>
      )}

      {/* Main Grid */}
      <div className="bo-detail-grid">
        {/* Left 2 Cols: Details */}
        <div className="bo-detail-main">
          {/* Status Banner */}
          <div className="bo-card bo-between">
            <div>
              <span className="bo-label">Trạng thái Hồ sơ</span>
              <span className="bo-ok-text">ĐÃ KÍCH HOẠT (ACTIVE)</span>
            </div>
            <div className="bo-right">
              <span className="bo-label">Mã Lưu Ký TVKD</span>
              <span className="bo-code-primary">{customer.customer_code}</span>
            </div>
          </div>

          {/* Info Card */}
          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Thông Tin Định Danh Khách Hàng</h3>
            {!editing || !draft ? (
            <div className="bo-grid2">
              <div>
                <span className="bo-label">Họ và tên:</span>
                <span className="bo-strong">{customer.full_name}</span>
              </div>
              <div>
                <span className="bo-label">Loại khách hàng:</span>
                <span className="bo-strong">{customer.customer_type}</span>
              </div>
              <div>
                <span className="bo-label">Số CCCD/CMND:</span>
                <span className="bo-mono-strong">{customer.id_number}</span>
              </div>
              <div>
                <span className="bo-label">Ngày cấp / Nơi cấp:</span>
                <span className="bo-body">{customer.id_issue_date} - {customer.id_issue_place}</span>
              </div>
              <div>
                <span className="bo-label">Email:</span>
                <span className="bo-body">{customer.email}</span>
              </div>
              <div>
                <span className="bo-label">Số điện thoại:</span>
                <span className="bo-body">{customer.phone_number}</span>
              </div>
              <div className="span-all">
                <span className="bo-label">Địa chỉ đăng ký:</span>
                <span className="bo-body">{customer.address}</span>
              </div>
            </div>
            ) : (
            <div className="bo-grid2">
              <div>
                <label className="bo-label">Họ và tên (*)</label>
                <input type="text" value={draft.full_name} onChange={(e) => set('full_name', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Số CCCD/CMND (*)</label>
                <input type="text" value={draft.id_number} onChange={(e) => set('id_number', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Ngày cấp</label>
                <input type="date" value={draft.id_issue_date} onChange={(e) => set('id_issue_date', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Nơi cấp</label>
                <input type="text" value={draft.id_issue_place} onChange={(e) => set('id_issue_place', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Email (*)</label>
                <input type="email" value={draft.email} onChange={(e) => set('email', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Số điện thoại</label>
                <input type="text" value={draft.phone_number} onChange={(e) => set('phone_number', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Địa chỉ đăng ký</label>
                <input type="text" value={draft.address} onChange={(e) => set('address', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Địa chỉ gửi thư</label>
                <input type="text" value={draft.mailing_address} onChange={(e) => set('mailing_address', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Quốc tịch</label>
                <input type="text" value={draft.nationality} onChange={(e) => set('nationality', e.target.value)} className="bo-field" />
              </div>
              <div>
                <label className="bo-label">Tình trạng hôn nhân</label>
                <input type="text" value={draft.marital_status} onChange={(e) => set('marital_status', e.target.value)} className="bo-field" />
              </div>
            </div>
            )}
          </div>

          {/* KYC Documents */}
          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Giấy Tờ Định Danh (KYC Documents)</h3>
            <div className="bo-stack-xs">
              {documents.map((d, idx) => (
                <div key={idx} className="bo-well bo-between">
                  <div>
                    <div className="bo-strong">{d.doc_type}</div>
                    <div className="bo-mono-muted">Số: {d.doc_number}</div>
                  </div>
                  <span className="bo-pill is-ok">
                    Đã xác minh (KYC Passed)
                  </span>
                </div>
              ))}
            </div>
          </div>

          {/* Bank Accounts */}
          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Tài Khoản Ngân Hàng Thụ Hưởng</h3>
            <div className="bo-stack-xs">
              {bankAccounts.map((b, idx) => (
                <div key={idx} className="bo-well bo-between">
                  <div>
                    <div className="bo-strong">{b.bank_name} ({b.bank_code})</div>
                    <div className="bo-mono-muted">STK: {b.account_number} - Chủ TK: {b.account_holder}</div>
                  </div>
                  {b.is_default && (
                    <span className="bo-pill is-warn">
                      Mặc định
                    </span>
                  )}
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Right 1 Col: Audit Log & Maker-Checker Timeline */}
        <div className="bo-detail-side">
          <div className="bo-card bo-stack-sm">
            <h3 className="bo-card-title">Lịch Sử Duyệt (Maker-Checker Audit)</h3>
            <div className="bo-stack-xs bo-xs">
              <div className="bo-timeline">
                <div className="bo-timeline-dot is-ok" />
                <div className="bo-strong">Đã Phê Duyệt Hồ Sơ</div>
                <div className="bo-sub-sm">Checker ID: #{customer.checker_id}</div>
                <div className="bo-sub-sm">{customer.approved_at}</div>
              </div>

              <div className="bo-timeline">
                <div className="bo-timeline-dot is-warn" />
                <div className="bo-strong">Tạo Mới Hồ Sơ</div>
                <div className="bo-sub-sm">Maker ID: #{customer.maker_id}</div>
                <div className="bo-sub-sm">{customer.created_at}</div>
              </div>
            </div>
          </div>

          <div className="bo-card bo-stack-xs bo-xs">
            <h3 className="bo-card-title">Kiểm Soát An Toàn (SoD Guard)</h3>
            <p className="bo-sub-sm">
              Hệ thống áp dụng WORM Audit Trail & Nguyên tắc Bất kiêm nhiệm. Người tạo hồ sơ (Maker) bị cấm tự phê duyệt (Checker) trên cùng một tài khoản.
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}
