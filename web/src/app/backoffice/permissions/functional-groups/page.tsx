'use client';

import React, { useEffect, useState } from 'react';
import { useBackoffice } from '../../context';
import { GroupForm, GroupFormData } from '@/components/backoffice/GroupForm';
import {
  approveGroup,
  assignGroupUsers,
  createGroup,
  deleteGroup,
  getGroupUserIds,
  listGroups,
  rejectGroup,
  toGroupItem,
  updateGroup,
  type FuncGroupItem,
} from '@/lib/groupsApi';
import { UsersApiError, listUsers } from '@/lib/usersApi';

interface DirectoryUser {
  id: string;
  staff_code: string;
  username: string;
  name: string;
}

function errText(err: unknown): string {
  if (err instanceof UsersApiError) return err.traceId ? `${err.message} (trace ${err.traceId})` : err.message;
  return err instanceof Error ? err.message : 'Lỗi không xác định';
}

export default function FunctionalGroupsPage() {
  const { currentRole, currentUserId } = useBackoffice();
  void currentRole;
  // 09-16: nguồn thật từ API thay cho INITIAL_GROUPS/MOCK_USERS mock (đã xóa).
  const [groups, setGroups] = useState<FuncGroupItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [allUsers, setAllUsers] = useState<DirectoryUser[]>([]);
  const [showCreateForm, setShowCreateForm] = useState(false);
  const [selectedGroupPerms, setSelectedGroupPerms] = useState<FuncGroupItem | null>(null);
  const [selectedGroupUsers, setSelectedGroupUsers] = useState<FuncGroupItem | null>(null);
  const [assignDraft, setAssignDraft] = useState<string[]>([]);
  const [assignSearchLeft, setAssignSearchLeft] = useState('');
  const [assignSearchRight, setAssignSearchRight] = useState('');
  const [assignPage, setAssignPage] = useState(1);
  const ASSIGN_PAGE_SIZE = 10;
  const [assignPageRight, setAssignPageRight] = useState(1);
  const [assignCheckLeft, setAssignCheckLeft] = useState<string[]>([]);
  const [assignCheckRight, setAssignCheckRight] = useState<string[]>([]);
  const [editingGroup, setEditingGroup] = useState<FuncGroupItem | null>(null);
  const [deletingGroup, setDeletingGroup] = useState<FuncGroupItem | null>(null);
  const [colFilter, setColFilter] = useState({ status: '', code: '', name: '', desc: '' });
  const [page, setPage] = useState(1);
  const PAGE_SIZE = 10;
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // Tree permissions (ảnh mẫu): cây trái + 5 checkbox phải theo leaf.
  const PERM_TREE: { group: string; leaves: string[] }[] = [
    { group: 'Trang chủ', leaves: ['Dashboard'] },
    { group: 'Tham số hệ thống', leaves: ['Tham Số Hệ Thống', 'Tỷ Giá Nguyên Tệ', 'TV Kinh Doanh - Môi Giới', 'Thông Tin Hàng Hóa - Hợp Đồng', 'Rổ Hệ Số Ký Quỹ', 'Rổ Hạn Mức', 'Quản Lý Biểu Phí Giao Dịch', 'Sản Phẩm Vay Ký Quỹ (EPC-10)', 'Quản Lý Loại Hình Tài Khoản'] },
    { group: 'Khách hàng', leaves: ['Quản lý khách hàng', 'Mở Hồ Sơ Mới', 'Gửi thông tin mở TKGD lên MXV', 'Hoàn tất/Từ chối mở tài khoản', 'Tổng hợp tài khoản', 'Tự động đóng xử lý'] },
    { group: 'Quản trị giao dịch tiền', leaves: ['Thông tin quản trị tiền', 'Duyệt Tiền Maker-Checker', 'Danh sách chuyển tiền NH', 'Danh sách nộp MXV', 'Danh sách rút MXV', 'Thay đổi thông tin số dư tài sản'] },
    { group: 'Lệnh', leaves: ['Đặt Lệnh Môi Giới', 'Đẩy Lệnh Hủy/Sửa', 'Khớp Lệnh', 'Sổ Lệnh', 'Hoa Hồng Môi Giới'] },
    { group: 'Quản lý vận hành', leaves: ['Đóng Cửa Hệ Thống', 'Mở Cửa Hệ Thống', 'Xử Lý Lệnh Sau Giờ Giao Dịch', 'Xử Lý Cuối Ngày', 'Truy Vấn Thông Tin MXV', 'Đối Chiếu Số Dư Tiền', 'Đối Chiếu Số Dư Hợp Đồng', 'Đối Chiếu Lệnh', 'Tra Cứu Yêu Cầu Gửi MXV'] },
    { group: 'Quản trị hệ thống', leaves: ['Quản Lý Chi Nhánh', 'Lịch Làm Việc & Giờ GD', 'Mẫu SMS / Email', 'Quản Lý Session Hệ Thống', 'RBAC & Audit Trail'] },
    { group: 'Quản trị rủi ro', leaves: ['Danh Sách Trạng Thái Tài Khoản', 'DS Vi Phạm Mức Hủy Lệnh Chờ (MXV)', 'DS Vi Phạm Mức Hủy Lệnh Chờ (TVKD)', 'DS Vi Phạm Mức Ép Đóng Vị Thế (MXV)', 'DS Vi Phạm Mức Ép Đóng Vị Thế (TVKD)'] },
    { group: 'Vay ký quỹ', leaves: ['Hồ Sơ Vay Ký Quỹ Chờ Duyệt', 'Khoản Vay Đang Chạy', 'Rủi Ro Tín Dụng Vay Ký Quỹ'] },
    { group: 'Phân quyền', leaves: ['Nhóm Quyền Chức Năng', 'Nhóm Careby', 'Quản Lý Người Sử Dụng', 'Tra Cứu Phân Quyền'] },
  ];
  const PERM_ACTIONS = ['Tra cứu', 'Thêm mới', 'Sửa', 'Xóa', 'Duyệt'];
  const [treePerms, setTreePerms] = useState<Record<string, string[]>>({});
  const [treeGroupOpen, setTreeGroupOpen] = useState<Record<string, boolean>>({ 'Tham số hệ thống': true });
  const [treeLeaf, setTreeLeaf] = useState<string>('Tham Số Hệ Thống');

  const toggleTreeAction = (leaf: string, action: string, on: boolean) => {
    const cur = treePerms[leaf] || [];
    setTreePerms({
      ...treePerms,
      [leaf]: on ? [...cur, action] : cur.filter((a) => a !== action),
    });
  };

  const refresh = async () => {
    try {
      const [list, { users }] = await Promise.all([
        listGroups({}, currentUserId),
        listUsers({ limit: 200 }, currentUserId),
      ]);
      setAllUsers(users.map((u) => ({
        id: u.id,
        staff_code: u.staff_code ?? '',
        username: u.username,
        name: u.full_name,
      })));
      // user_count theo từng nhóm (danh mục nhỏ — Promise.all, ghi nhận N+1 có chủ đích).
      const counts = await Promise.all(list.map((g) => getGroupUserIds(g.id, currentUserId)));
      setGroups(list.map((g, i) => toGroupItem(g, counts[i].length)));
      setLoadError(null);
    } catch (err) {
      setLoadError(errText(err));
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void refresh();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const handleCreateGroup = async (data: GroupFormData) => {
    try {
      await createGroup(
        { group_code: data.groupCode, group_name: data.groupName, description: data.description },
        currentUserId,
      );
      setShowCreateForm(false);
      setMessage({ text: `Đã tạo nhóm ${data.groupCode} ở trạng thái Chờ Duyệt (Maker: ${currentUserId})`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleApprove = async (id: string) => {
    // Không check SoD ở client nữa — server 422 là nguồn thật (09-15).
    try {
      const g = await approveGroup(id, currentUserId);
      setMessage({ text: `Đã duyệt thành công nhóm ${g.group_code}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleReject = async (id: string) => {
    try {
      const g = await rejectGroup(id, currentUserId);
      setMessage({ text: `Đã từ chối nhóm ${g.group_code}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleUpdateGroup = async (data: GroupFormData) => {
    if (!editingGroup) return;
    try {
      await updateGroup(
        editingGroup.id,
        { group_name: data.groupName, description: data.description },
        currentUserId,
      );
      setEditingGroup(null);
      setMessage({ text: `Đã cập nhật nhóm ${data.groupCode}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const handleDeleteGroup = async () => {
    if (!deletingGroup) return;
    try {
      await deleteGroup(deletingGroup.id, currentUserId);
      setDeletingGroup(null);
      setMessage({ text: `Đã xóa nhóm ${deletingGroup.group_code}`, type: 'success' });
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  const openAssignUsers = async (g: FuncGroupItem) => {
    // Draft từ server để khớp backend (thay assignedUsers mock toàn cục).
    try {
      const ids = await getGroupUserIds(g.id, currentUserId);
      setSelectedGroupUsers(g);
      setAssignDraft(ids);
    } catch {
      setSelectedGroupUsers(g);
      setAssignDraft([]);
    }
    setAssignSearchLeft('');
    setAssignSearchRight('');
    setAssignPage(1);
    setAssignPageRight(1);
    setAssignCheckLeft([]);
    setAssignCheckRight([]);
  };

  const saveAssignUsers = async () => {
    if (!selectedGroupUsers) return;
    try {
      await assignGroupUsers(selectedGroupUsers.id, assignDraft, currentUserId);
      setMessage({ text: `Đã gán ${assignDraft.length} người dùng vào nhóm ${selectedGroupUsers.group_code}`, type: 'success' });
      setSelectedGroupUsers(null);
      await refresh();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    }
  };

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <div className="bo-crumb">
            <span>Phân quyền</span>
            <span>/</span>
            <span className="bo-sub-sm">Nhóm Quyền Chức Năng</span>
          </div>
          <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Quản Lý Nhóm Quyền Chức Năng</h2>
          <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
            Thiết lập danh mục nhóm quyền chức năng và phân quyền chi tiết (Maker-Checker quy trình GD 9999)
          </p>
        </div>
        <button
          onClick={() => setShowCreateForm(true)}
          disabled={loading}
          style={{
            padding: '8px 16px',
            background: '#fcd535',
            border: 'none',
            borderRadius: 4,
            color: '#0b0e11',
            fontWeight: 600,
            cursor: 'pointer',
            fontSize: 13,
            opacity: loading ? 0.5 : 1,
          }}
        >
          + Tạo Nhóm Quyền Mới
        </button>
      </div>

      {loading && (
        <div style={{ padding: '24px', textAlign: 'center', fontSize: 13, color: '#848e9c' }}>
          Đang tải danh mục nhóm quyền…
        </div>
      )}

      {loadError && !loading && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: 'rgba(246,70,93,0.15)',
          border: '1px solid #f6465d',
          color: '#f6465d',
          fontSize: 13,
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
        }}>
          <span>{loadError}</span>
          <button
            onClick={() => { setLoading(true); void refresh(); }}
            style={{ padding: '4px 12px', background: 'transparent', border: '1px solid #f6465d', color: '#f6465d', borderRadius: 4, fontSize: 12, cursor: 'pointer' }}
          >
            Thử lại
          </button>
        </div>
      )}

      {message && (
        <div style={{
          padding: '10px 14px',
          borderRadius: 4,
          background: message.type === 'success' ? 'rgba(14,203,129,0.15)' : 'rgba(246,70,93,0.15)',
          border: `1px solid ${message.type === 'success' ? '#0ecb81' : '#f6465d'}`,
          color: message.type === 'success' ? '#0ecb81' : '#f6465d',
          fontSize: 13,
        }}>
          {message.text}
        </div>
      )}

      {/* Modal Create Form */}
      {showCreateForm && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <GroupForm
            title="Tạo Nhóm Quyền Chức Năng Mới"
            onSubmit={handleCreateGroup}
            onCancel={() => setShowCreateForm(false)}
          />
        </div>
      )}

      {/* Modal Matrix Config (tree) */}
      {selectedGroupPerms && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100, padding: 20 }}>
          <div style={{ background: '#1e2329', padding: 20, borderRadius: 8, maxWidth: 900, width: '100%', maxHeight: '90vh', overflowY: 'auto' }}>
            <h3 style={{ margin: '0 0 16px', color: '#fcd535' }}>Phân quyền: {selectedGroupPerms.group_name} ({selectedGroupPerms.group_code})</h3>
            <div className="bo-grid2">
              <div className="bo-well bo-stack-2xs" style={{ maxHeight: 420, overflowY: 'auto' }}>
                {PERM_TREE.map((n) => (
                  <div key={n.group}>
                    <button
                      type="button"
                      onClick={() => setTreeGroupOpen({ ...treeGroupOpen, [n.group]: !treeGroupOpen[n.group] })}
                      className="bo-sub-sm"
                      style={{ background: 'transparent', border: 'none', cursor: 'pointer', padding: '4px 0' }}
                    >
                      {treeGroupOpen[n.group] ? '▾' : '▸'} <strong className="bo-strong">{n.group}</strong>
                    </button>
                    {treeGroupOpen[n.group] && n.leaves.map((leaf) => (
                      <div
                        key={leaf}
                        onClick={() => setTreeLeaf(leaf)}
                        className="bo-sub-sm"
                        style={{
                          padding: '4px 8px 4px 24px', cursor: 'pointer', borderRadius: 4,
                          background: treeLeaf === leaf ? 'rgba(252,213,53,0.12)' : 'transparent',
                          color: treeLeaf === leaf ? 'var(--primary, #fcd535)' : undefined,
                        }}
                      >
                        {leaf}
                      </div>
                    ))}
                  </div>
                ))}
              </div>
              <div className="bo-well bo-stack-2xs">
                <div className="bo-strong">{treeLeaf}</div>
                {PERM_ACTIONS.map((a) => (
                  <label key={a} className="bo-row">
                    <input
                      type="checkbox"
                      checked={(treePerms[treeLeaf] || []).includes(a)}
                      onChange={(e) => toggleTreeAction(treeLeaf, a, e.target.checked)}
                      className="bo-check"
                    />
                    <span className="bo-sub-sm">{a}</span>
                  </label>
                ))}
              </div>
            </div>
            <div className="bo-micro" style={{ marginTop: 8 }}>
              Cây phân quyền hiện lưu tạm trên trình duyệt — chưa đồng bộ server (chờ taxonomy label↔enum).
            </div>
            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 16 }}>
              <button
                onClick={() => setSelectedGroupPerms(null)}
                style={{ padding: '8px 16px', background: 'transparent', border: '1px solid #2b3139', color: '#848e9c', borderRadius: 4, cursor: 'pointer' }}
              >
                Đóng
              </button>
              <button
                onClick={() => {
                  setSelectedGroupPerms(null);
                  setMessage({ text: `Đã ghi nhận phân quyền local cho nhóm ${selectedGroupPerms.group_code} (chưa lưu server)`, type: 'success' });
                }}
                style={{ padding: '8px 20px', background: '#fcd535', border: 'none', color: '#0b0e11', fontWeight: 600, borderRadius: 4, cursor: 'pointer' }}
              >
                Chấp nhận
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Modal Edit Group */}
      {editingGroup && (
        <div style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 100 }}>
          <GroupForm
            title={`Sửa Nhóm Quyền ${editingGroup.group_code}`}
            initialData={{ groupCode: editingGroup.group_code, groupName: editingGroup.group_name, description: editingGroup.description }}
            onSubmit={handleUpdateGroup}
            onCancel={() => setEditingGroup(null)}
          />
        </div>
      )}

      {/* Modal Delete Confirm */}
      {deletingGroup && (
        <div className="modal-overlay" onClick={() => setDeletingGroup(null)}>
          <div className="modal-card" onClick={(e) => e.stopPropagation()}>
            <h3 className="bo-title">Xác nhận Xóa Nhóm Quyền</h3>
            <div className="bo-micro" style={{ marginBottom: 16 }}>
              Xóa nhóm <strong className="bo-strong">{deletingGroup.group_code}</strong> — {deletingGroup.group_name} ({deletingGroup.user_count} users)?
            </div>
            <div className="bo-row">
              <button onClick={() => setDeletingGroup(null)} className="bo-btn is-sm is-ghost">Đóng</button>
              <button onClick={handleDeleteGroup} className="bo-btn is-sm is-danger">Chấp nhận xóa</button>
            </div>
          </div>
        </div>
      )}

      {/* Modal Assign Users (dual-list) */}
      {selectedGroupUsers && (() => {
        const q = (s: string) => s.toLowerCase();
        const leftAll = allUsers.filter((u) =>
          !assignDraft.includes(u.id) &&
          (!assignSearchLeft || q(u.username).includes(q(assignSearchLeft)) || q(u.name).includes(q(assignSearchLeft)))
        );
        const rightAll = allUsers.filter((u) =>
          assignDraft.includes(u.id) &&
          (!assignSearchRight || q(u.username).includes(q(assignSearchRight)) || q(u.name).includes(q(assignSearchRight)))
        );
        const leftPages = Math.max(1, Math.ceil(leftAll.length / ASSIGN_PAGE_SIZE));
        const leftCur = Math.min(assignPage, leftPages);
        const leftRows = leftAll.slice((leftCur - 1) * ASSIGN_PAGE_SIZE, leftCur * ASSIGN_PAGE_SIZE);
        const rightPages = Math.max(1, Math.ceil(rightAll.length / ASSIGN_PAGE_SIZE));
        const rightCur = Math.min(assignPageRight, rightPages);
        const rightRows = rightAll.slice((rightCur - 1) * ASSIGN_PAGE_SIZE, rightCur * ASSIGN_PAGE_SIZE);
        const [checkLeft, setCheckLeft] = [assignCheckLeft, setAssignCheckLeft];
        const [checkRight, setCheckRight] = [assignCheckRight, setAssignCheckRight];
        const moveRight = () => {
          const merged = [...assignDraft];
          checkLeft.forEach((id) => {
            if (!merged.includes(id)) merged.push(id);
          });
          setAssignDraft(merged);
          setCheckLeft([]);
        };
        const moveLeft = () => {
          setAssignDraft(assignDraft.filter((id) => !checkRight.includes(id)));
          setCheckRight([]);
        };
        const toggleCheck = (
          list: string[], setList: (v: string[]) => void, id: string, on: boolean
        ) => {
          setList(on ? [...list, id] : list.filter((x) => x !== id));
        };
        return (
          <div className="modal-overlay" onClick={() => setSelectedGroupUsers(null)}>
            <div className="modal-card" style={{ maxWidth: 860 }} onClick={(e) => e.stopPropagation()}>
              <h3 className="bo-title">Gán NSD — {selectedGroupUsers.group_code}</h3>
              <div style={{ display: 'grid', gridTemplateColumns: '1fr auto 1fr', gap: 12, alignItems: 'start' }}>
                <div className="bo-well bo-stack-2xs">
                  <div className="bo-row" style={{ justifyContent: 'space-between' }}>
                    <span className="bo-strong">Danh sách Người sử dụng</span>
                    <span className="bo-sub-sm tabular-nums">☑ {checkLeft.length}/{leftAll.length} TK</span>
                  </div>
                  <input
                    type="text"
                    placeholder="Tìm ở đây"
                    value={assignSearchLeft}
                    onChange={(e) => { setAssignSearchLeft(e.target.value); setAssignPage(1); }}
                    className="bo-field"
                  />
                  <div className="bo-row bo-sub-sm" style={{ color: 'var(--text-muted, #707a8a)' }}>
                    <span style={{ width: 16 }} />
                    <span style={{ width: 72 }}>Mã cán bộ</span>
                    <span>Họ và tên</span>
                  </div>
                  {leftRows.map((u) => (
                    <label key={u.id} className="bo-row">
                      <input
                        type="checkbox"
                        checked={checkLeft.includes(u.id)}
                        onChange={(e) => toggleCheck(checkLeft, setCheckLeft, u.id, e.target.checked)}
                        className="bo-check"
                      />
                      <span className="bo-sub-sm tabular-nums" style={{ width: 72, fontFamily: 'var(--font-mono)' }}>{u.staff_code}</span>
                      <span className="bo-sub-sm">{u.name}</span>
                    </label>
                  ))}
                  <div className="bo-sub-sm" style={{ textAlign: 'right' }}>
                    <button disabled={leftCur <= 1} onClick={() => setAssignPage(leftCur - 1)} className="bo-btn is-sm is-ghost" style={{ marginRight: 4 }}>‹</button>
                    {leftCur} / {leftPages}
                    <button disabled={leftCur >= leftPages} onClick={() => setAssignPage(leftCur + 1)} className="bo-btn is-sm is-ghost" style={{ marginLeft: 4 }}>›</button>
                  </div>
                </div>
                <div className="bo-stack-2xs" style={{ paddingTop: 60 }}>
                  <button
                    onClick={moveRight}
                    disabled={checkLeft.length === 0}
                    title="Gán các TK đã tick sang nhóm"
                    style={{
                      padding: '10px 14px', fontSize: 16, fontWeight: 700,
                      borderRadius: 'var(--radius-md, 6px)', border: 'none',
                      background: checkLeft.length === 0 ? 'var(--surface-elevated-dark, #2b3139)' : 'var(--info, #3b82f6)',
                      color: '#ffffff', cursor: checkLeft.length === 0 ? 'not-allowed' : 'pointer',
                      opacity: checkLeft.length === 0 ? 0.5 : 1,
                    }}
                  >
                    ›
                  </button>
                  <button
                    onClick={moveLeft}
                    disabled={checkRight.length === 0}
                    title="Gỡ các TK đã tick khỏi nhóm"
                    style={{
                      padding: '10px 14px', fontSize: 16, fontWeight: 700,
                      borderRadius: 'var(--radius-md, 6px)',
                      border: '1px solid var(--hairline-on-dark, #2b3139)',
                      background: 'var(--surface-card-dark, #1e2329)',
                      color: 'var(--text-body, #eaecef)',
                      cursor: checkRight.length === 0 ? 'not-allowed' : 'pointer',
                      opacity: checkRight.length === 0 ? 0.5 : 1,
                    }}
                  >
                    ‹
                  </button>
                </div>
                <div className="bo-well bo-stack-2xs">
                  <div className="bo-row" style={{ justifyContent: 'space-between' }}>
                    <span className="bo-strong">Danh sách Người sử dụng đã gán vào Nhóm</span>
                    <span className="bo-sub-sm tabular-nums">{checkRight.length}/{rightAll.length} TK</span>
                  </div>
                  <input
                    type="text"
                    placeholder="Tìm ở đây"
                    value={assignSearchRight}
                    onChange={(e) => { setAssignSearchRight(e.target.value); setAssignPageRight(1); }}
                    className="bo-field"
                  />
                  <div className="bo-row bo-sub-sm" style={{ color: 'var(--text-muted, #707a8a)' }}>
                    <span style={{ width: 16 }} />
                    <span style={{ width: 72 }}>Mã cán bộ</span>
                    <span>Họ và tên</span>
                  </div>
                  {rightRows.map((u) => (
                    <label key={u.id} className="bo-row">
                      <input
                        type="checkbox"
                        checked={checkRight.includes(u.id)}
                        onChange={(e) => toggleCheck(checkRight, setCheckRight, u.id, e.target.checked)}
                        className="bo-check"
                      />
                      <span className="bo-sub-sm tabular-nums" style={{ width: 72, fontFamily: 'var(--font-mono)' }}>{u.staff_code}</span>
                      <span className="bo-sub-sm">{u.name}</span>
                    </label>
                  ))}
                  <div className="bo-sub-sm" style={{ textAlign: 'right' }}>
                    <button disabled={rightCur <= 1} onClick={() => setAssignPageRight(rightCur - 1)} className="bo-btn is-sm is-ghost" style={{ marginRight: 4 }}>‹</button>
                    {rightCur} / {rightPages}
                    <button disabled={rightCur >= rightPages} onClick={() => setAssignPageRight(rightCur + 1)} className="bo-btn is-sm is-ghost" style={{ marginLeft: 4 }}>›</button>
                  </div>
                </div>
              </div>
              <div className="bo-row" style={{ marginTop: 12 }}>
                <span style={{ marginLeft: 'auto' }} className="bo-row">
                  <button onClick={() => setSelectedGroupUsers(null)} className="bo-btn is-sm is-ghost">Đóng</button>
                  <button onClick={saveAssignUsers} className="bo-btn is-sm is-ok">Chấp nhận</button>
                </span>
              </div>
            </div>
          </div>
        );
      })()}

      {/* Table List */}
      <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, fontVariantNumeric: 'tabular-nums' }}>
          <thead>
            <tr style={{ background: '#14181d', borderBottom: '1px solid #2b3139', color: '#848e9c', textAlign: 'left' }}>
              <th style={{ padding: '12px' }}>Thao tác</th>
              <th style={{ padding: '12px' }}>Trạng thái</th>
              <th style={{ padding: '12px' }}>Mã nhóm</th>
              <th style={{ padding: '12px' }}>Tên nhóm</th>
              <th style={{ padding: '12px' }}>Mô tả</th>
            </tr>
            <tr style={{ borderBottom: '1px solid #2b3139' }}>
              <th style={{ padding: '6px 12px' }} />
              {(
                [
                  ['status', colFilter.status],
                  ['code', colFilter.code],
                  ['name', colFilter.name],
                  ['desc', colFilter.desc],
                ] as [string, string][]
              ).map(([key, val], i) => (
                <th key={i} style={{ padding: '6px 12px' }}>
                  <input
                    type="text"
                    value={val}
                    onChange={(e) => {
                      setColFilter({ ...colFilter, [key]: e.target.value });
                      setPage(1);
                    }}
                    placeholder="🔍"
                    style={{
                      width: '100%', padding: '4px 8px', fontSize: 12,
                      background: '#0b0e11', border: '1px solid #2b3139',
                      borderRadius: 4, color: '#eaecef',
                    }}
                  />
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {(() => {
              const q = (s: string) => s.toLowerCase();
              const rows = groups.filter((g) =>
                (!colFilter.status || q(g.status).includes(q(colFilter.status))) &&
                (!colFilter.code || q(g.group_code).includes(q(colFilter.code))) &&
                (!colFilter.name || q(g.group_name).includes(q(colFilter.name))) &&
                (!colFilter.desc || q(g.description).includes(q(colFilter.desc)))
              );
              const totalPages = Math.max(1, Math.ceil(rows.length / PAGE_SIZE));
              const cur = Math.min(page, totalPages);
              const pageRows = rows.slice((cur - 1) * PAGE_SIZE, cur * PAGE_SIZE);
              return (
                <>
                  {pageRows.map((g) => (
                    <tr key={g.id} style={{ borderBottom: '1px solid #2b3139' }}>
                      <td style={{ padding: '12px' }}>
                        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                          <button
                            onClick={() => openAssignUsers(g)}
                            style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.15)', border: 'none', color: '#0ecb81', borderRadius: 4, fontSize: 11, fontWeight: 700, cursor: 'pointer' }}
                          >
                            Gán NSD
                          </button>
                          <button
                            onClick={() => setSelectedGroupPerms(g)}
                            style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.15)', border: 'none', color: '#0ecb81', borderRadius: 4, fontSize: 11, fontWeight: 700, cursor: 'pointer' }}
                          >
                            Phân quyền
                          </button>
                          <button
                            onClick={() => setEditingGroup(g)}
                            title="Sửa"
                            style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.15)', border: 'none', color: '#0ecb81', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                          >
                            ✎
                          </button>
                          <button
                            onClick={() => setDeletingGroup(g)}
                            title="Xóa"
                            style={{ padding: '4px 8px', background: 'rgba(246,70,93,0.15)', border: 'none', color: '#f6465d', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                          >
                            🗑
                          </button>
                          {g.status === 'PENDING' && (
                            <>
                              <button
                                onClick={() => handleApprove(g.id)}
                                style={{ padding: '4px 8px', background: 'rgba(14,203,129,0.2)', border: '1px solid #0ecb81', color: '#0ecb81', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                              >
                                Duyệt
                              </button>
                              <button
                                onClick={() => handleReject(g.id)}
                                style={{ padding: '4px 8px', background: 'rgba(246,70,93,0.2)', border: '1px solid #f6465d', color: '#f6465d', borderRadius: 4, fontSize: 11, cursor: 'pointer' }}
                              >
                                Từ Chối
                              </button>
                            </>
                          )}
                        </div>
                      </td>
                      <td style={{ padding: '12px' }}>
                        <span style={{
                          padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 600,
                          background: g.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : g.status === 'PENDING' ? 'rgba(252,213,53,0.15)' : 'rgba(246,70,93,0.15)',
                          color: g.status === 'ACTIVE' ? '#0ecb81' : g.status === 'PENDING' ? '#fcd535' : '#f6465d',
                        }}>
                          {g.status === 'ACTIVE' ? 'Hoàn tất' : g.status === 'PENDING' ? 'Chờ duyệt' : g.status}
                        </span>
                      </td>
                      <td style={{ padding: '12px', fontWeight: 600 }}>{g.group_code}</td>
                      <td style={{ padding: '12px', color: '#eaecef' }}>{g.group_name}</td>
                      <td style={{ padding: '12px', color: '#848e9c', fontSize: 12 }}>{g.description}</td>
                    </tr>
                  ))}
                  <tr>
                    <td colSpan={5} style={{ padding: '10px 12px', textAlign: 'right', fontSize: 12, color: '#848e9c' }}>
                      Trang {cur} / {totalPages} (Tổng: {rows.length})
                      {' '}
                      <button disabled={cur <= 1} onClick={() => setPage(cur - 1)} style={{ marginLeft: 8, background: 'transparent', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4, cursor: cur <= 1 ? 'not-allowed' : 'pointer', opacity: cur <= 1 ? 0.4 : 1 }}>‹</button>
                      {' '}
                      <button disabled={cur >= totalPages} onClick={() => setPage(cur + 1)} style={{ background: 'transparent', border: '1px solid #2b3139', color: '#eaecef', borderRadius: 4, cursor: cur >= totalPages ? 'not-allowed' : 'pointer', opacity: cur >= totalPages ? 0.4 : 1 }}>›</button>
                    </td>
                  </tr>
                </>
              );
            })()}
          </tbody>
        </table>
      </div>
    </div>
  );
}
