'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';

interface TradingMember {
  id: string;
  member_code: string;
  member_type: string;
  company_name: string;
  address: string;
  phone: string;
  website: string;
  status: string;
}

const INITIAL_MEMBERS: TradingMember[] = [
  { id: 'MB-001', member_code: 'TVKD-001', member_type: 'TRADING_MEMBER', company_name: 'Công ty Cổ phần Hàng hóa SACT', address: 'Tầng 1, Tòa nhà SACT, Quận 1, TP.HCM', phone: '028-3829-1000', website: 'https://sact.example.vn', status: 'ACTIVE' },
  { id: 'MB-002', member_code: 'TVMG-002', member_type: 'BROKERAGE_MEMBER', company_name: 'Môi giới Hàng hóa Gia Định', address: 'Số 1, Đường Gia Định, TP.HCM', phone: '028-3829-2000', website: '', status: 'ACTIVE' },
  { id: 'MB-003', member_code: 'TVKD-003', member_type: 'TRADING_MEMBER', company_name: 'Công ty Đầu tư Nông sản Việt', address: 'Số 9, Đường Nông Sản, Hà Nội', phone: '024-3999-8888', website: '', status: 'PAUSED' },
];

export default function MembersPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [members, setMembers] = useState<TradingMember[]>(INITIAL_MEMBERS);
  const [showAddModal, setShowAddModal] = useState(false);
  const [memberCode, setMemberCode] = useState('');
  const [companyName, setCompanyName] = useState('');
  const [memberType, setMemberType] = useState('TRADING_MEMBER');
  const [address, setAddress] = useState('');
  const [phone, setPhone] = useState('');
  const [website, setWebsite] = useState('');
  const [memberStatus, setMemberStatus] = useState('ACTIVE');
  const [message, setMessage] = useState('');
  const [pendingTx, setPendingTx] = useState<{ id: string; memberCode: string; companyName: string; memberType: string; address: string; phone: string; website: string; status: string; makerId: string } | null>(null);

  const handleSubmitAdd = (e: React.FormEvent) => {
    e.preventDefault();
    setPendingTx({
      id: `GD-9999-MB-${Date.now().toString().slice(-4)}`,
      memberCode,
      companyName,
      memberType,
      address,
      phone,
      website,
      status: memberStatus,
      makerId: currentUserId,
    });
    setMessage(`[GD 9999] Đã tạo yêu cầu thêm mới Thành viên ${memberCode}. Đang chờ Checker duyệt!`);
    setShowAddModal(false);
    setMemberCode('');
    setCompanyName('');
    setAddress('');
    setPhone('');
    setWebsite('');
    setMemberStatus('ACTIVE');
  };

  const handleApproveTx = () => {
    if (!pendingTx) return;

    if (pendingTx.makerId === currentUserId) {
      setMessage(`❌ [SOD BREACH SEV-1]: Kiểm soát viên (${currentUserId}) không được trùng với Maker (${pendingTx.makerId})!`);
      return;
    }

    const newMB: TradingMember = {
      id: `MB-${Date.now().toString().slice(-3)}`,
      member_code: pendingTx.memberCode,
      member_type: pendingTx.memberType,
      company_name: pendingTx.companyName,
      address: pendingTx.address,
      phone: pendingTx.phone,
      website: pendingTx.website,
      status: pendingTx.status,
    };
    setMembers(prev => [...prev, newMB]);
    setMessage(`✅ [GD 9999 APPROVED]: Đã duyệt thành công Thành viên ${pendingTx.memberCode}!`);
    setPendingTx(null);
  };

  return (
    <div style={{ padding: 24, background: '#0b0e11', color: '#eaecef', minHeight: '100vh', fontFamily: "'Inter', sans-serif" }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 20 }}>
        <div>
          <div className="bo-crumb">
            <span>Tham số hệ thống</span>
            <span>/</span>
            <span className="bo-sub-sm">TV Kinh Doanh - Môi Giới</span>
          </div>
          <h1 style={{ fontSize: 20, fontWeight: 700, color: 'var(--text-on-dark, #ffffff)', margin: 0 }}>🏛️ HDSD 2.2.7 - Thành Viên Kinh Doanh & Môi Giới</h1>
          <p style={{ fontSize: 13, color: '#848e9c', margin: '4px 0 0' }}>Quản lý khai báo thông tin các Thành viên liên thông sàn MXV</p>
        </div>
        <button onClick={() => setShowAddModal(true)} style={{
          background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer'
        }}>+ Thêm Thành Viên (GD 9999)</button>
      </div>

      {message && (
        <div style={{
          padding: 12, borderRadius: 6, marginBottom: 16, fontSize: 13, fontWeight: 500,
          background: message.includes('❌') ? 'rgba(246,70,93,0.15)' : 'rgba(14,203,129,0.15)',
          color: message.includes('❌') ? '#f6465d' : '#0ecb81',
          border: `1px solid ${message.includes('❌') ? '#f6465d' : '#0ecb81'}`,
        }}>
          {message}
        </div>
      )}

      {pendingTx && (
        <div style={{ background: '#1e2329', border: '1px dashed #fcd535', borderRadius: 8, padding: 16, marginBottom: 20 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
            <div>
              <span style={{ background: '#fcd535', color: '#0b0e11', padding: '2px 8px', borderRadius: 4, fontWeight: 700, fontSize: 11 }}>GD 9999 PENDING</span>
              <h3 style={{ margin: '8px 0 4px', fontSize: 14 }}>Chờ duyệt Thêm mới Thành viên: <code>{pendingTx.memberCode}</code></h3>
              <p style={{ margin: 0, fontSize: 12, color: '#848e9c' }}>Tên công ty: <b>{pendingTx.companyName}</b> | Loại: <b>{pendingTx.memberType}</b> | SĐT: <b>{pendingTx.phone}</b> | Trạng thái: <b>{pendingTx.status}</b> | Maker: <code>{pendingTx.makerId}</code></p>
            </div>
            <div style={{ display: 'flex', gap: 10 }}>
              <button onClick={handleApproveTx} style={{ background: '#0ecb81', color: '#fff', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Duyệt Thành Viên</button>
              <button onClick={() => { setPendingTx(null); setMessage('Đã hủy giao dịch pending'); }} style={{ background: '#2b3139', color: '#848e9c', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Từ chối</button>
            </div>
          </div>
        </div>
      )}

      <div style={{ background: '#1e2329', borderRadius: 8, border: '1px solid #2b3139', overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left', fontSize: 13 }}>
          <thead>
            <tr style={{ background: '#181a20', borderBottom: '1px solid #2b3139', color: '#848e9c' }}>
              <th style={{ padding: 12 }}>Mã Thành Viên</th>
              <th style={{ padding: 12 }}>Tên Công Ty</th>
              <th style={{ padding: 12 }}>Loại Thành Viên</th>
              <th style={{ padding: 12 }}>Điện Thoại</th>
              <th style={{ padding: 12 }}>Trạng Thái</th>
            </tr>
          </thead>
          <tbody>
            {members.map((m) => (
              <tr key={m.id} style={{ borderBottom: '1px solid #2b3139' }}>
                <td style={{ padding: 12, fontWeight: 700, color: '#fcd535' }}>{m.member_code}</td>
                <td style={{ padding: 12, fontWeight: 500 }}>{m.company_name}</td>
                <td style={{ padding: 12 }}><span style={{ background: '#2b3139', padding: '2px 8px', borderRadius: 4, fontSize: 11 }}>{m.member_type}</span></td>
                <td style={{ padding: 12, color: '#848e9c' }}>{m.phone}</td>
                <td style={{ padding: 12 }}>
                  <span style={{
                    background: m.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
                    color: m.status === 'ACTIVE' ? '#0ecb81' : '#f6465d',
                    padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                  }}>{m.status}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {showAddModal && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <form onSubmit={handleSubmitAdd} style={{ background: '#1e2329', padding: 24, borderRadius: 8, width: 440, border: '1px solid #2b3139' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>Tạo Yêu Cầu GD 9999 - Thêm Thành Viên</h3>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã Thành Viên</label>
              <input type="text" value={memberCode} onChange={(e) => setMemberCode(e.target.value)} required placeholder="TVKD-004" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên Công Ty</label>
              <input type="text" value={companyName} onChange={(e) => setCompanyName(e.target.value)} required placeholder="Công ty TNHH Đầu tư FX" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Loại Thành Viên</label>
              <select value={memberType} onChange={(e) => setMemberType(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                <option value="TRADING_MEMBER">TRADING_MEMBER (Thành viên Kinh doanh)</option>
                <option value="BROKERAGE_MEMBER">BROKERAGE_MEMBER (Thành viên Môi giới)</option>
              </select>
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Địa chỉ *</label>
              <input type="text" value={address} onChange={(e) => setAddress(e.target.value)} required placeholder="Số nhà, đường, quận/huyện, tỉnh/thành" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Số điện thoại *</label>
              <input type="tel" value={phone} onChange={(e) => setPhone(e.target.value)} required placeholder="028-3xxx-xxxx" style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Website</label>
              <input type="url" value={website} onChange={(e) => setWebsite(e.target.value)} placeholder="https://..." style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }} />
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Trạng thái *</label>
              <select value={memberStatus} onChange={(e) => setMemberStatus(e.target.value)} style={{ width: '100%', padding: '8px 12px', background: '#0b0e11', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4 }}>
                <option value="ACTIVE">Đang hoạt động</option>
                <option value="PAUSED">Tạm dừng giao dịch</option>
                <option value="CLOSED">Ngừng giao dịch</option>
                <option value="TERMINATED">Đã chấm dứt tư cách</option>
              </select>
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button type="button" onClick={() => setShowAddModal(false)} style={{ background: '#2b3139', color: '#eaecef', border: 'none', padding: '8px 16px', borderRadius: 4, cursor: 'pointer' }}>Hủy</button>
              <button type="submit" style={{ background: '#fcd535', color: '#0b0e11', border: 'none', padding: '8px 16px', borderRadius: 4, fontWeight: 600, cursor: 'pointer' }}>Gửi Trình Duyệt (GD 9999)</button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
