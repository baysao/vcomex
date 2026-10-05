'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { PermissionMatrix } from '@/components/backoffice/PermissionMatrix';
import { useBackoffice } from '../../context';
import { getPermissionMatrix, type PermissionMatrixRow } from '@/lib/permissionMatrixApi';
import { listGroups, type FunctionalGroup } from '@/lib/groupsApi';
import { listUsers, type BackofficeUser } from '@/lib/usersApi';

export default function PermissionMatrixPage() {
  const { currentUserId } = useBackoffice();
  const [targetType, setTargetType] = useState<'USER' | 'GROUP'>('USER');

  // 09-21: danh sách đích tra cứu và ma trận đều lấy từ API thật.
  const [users, setUsers] = useState<BackofficeUser[]>([]);
  const [groups, setGroups] = useState<FunctionalGroup[]>([]);
  const [selectedTargetId, setSelectedTargetId] = useState('');
  const [rows, setRows] = useState<Record<string, PermissionMatrixRow>>({});
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    Promise.all([listUsers({ limit: 200 }, currentUserId), listGroups({}, currentUserId)])
      .then(([userRes, groupList]) => {
        const userList = userRes.users;
        setUsers(userList);
        setGroups(groupList);
        setSelectedTargetId(targetType === 'USER' ? (userList[0]?.id ?? '') : (groupList[0]?.id ?? ''));
      })
      .catch((err) =>
        setError(err instanceof Error ? err.message : 'Lỗi tải danh sách người dùng / nhóm quyền'),
      );
  }, [currentUserId, targetType]);

  const loadMatrix = useCallback(async () => {
    if (!selectedTargetId) {
      setRows({});
      return;
    }
    setLoading(true);
    setError(null);
    try {
      const matrix = await getPermissionMatrix(
        targetType === 'USER' ? { userId: selectedTargetId } : { groupId: selectedTargetId },
        currentUserId,
      );
      setRows(matrix.rows);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Lỗi tải ma trận phân quyền');
      setRows({});
    } finally {
      setLoading(false);
    }
  }, [currentUserId, selectedTargetId, targetType]);

  useEffect(() => {
    void loadMatrix();
  }, [loadMatrix]);

  const selectedTargetName =
    targetType === 'USER'
      ? users.find((u) => u.id === selectedTargetId)?.username
      : groups.find((g) => g.id === selectedTargetId)?.group_name;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>
      {/* Header */}
      <div>
        <div className="bo-crumb">
          <span>Phân quyền</span>
          <span>/</span>
          <span className="bo-sub-sm">Tra Cứu Phân Quyền</span>
        </div>
        <h2 style={{ margin: 0, fontSize: 18, color: '#fcd535' }}>Tra Cứu Phân Quyền (Permission Matrix)</h2>
        <p style={{ margin: '4px 0 0', fontSize: 12, color: '#848e9c' }}>
          Tra cứu ma trận quyền hiệu lực của Người sử dụng hoặc Nhóm quyền chức năng (HDSD Section 2.9.4)
        </p>
      </div>

      {/* Lookup Controls */}
      <div style={{
        background: '#1e2329',
        border: '1px solid #2b3139',
        borderRadius: 8,
        padding: 16,
        display: 'flex',
        alignItems: 'center',
        gap: 16,
        flexWrap: 'wrap',
      }}>
        <div>
          <label style={{ display: 'block', fontSize: 11, color: '#848e9c', marginBottom: 4 }}>Đối Tượng Tra Cứu</label>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={() => setTargetType('USER')}
              style={{
                padding: '6px 12px',
                borderRadius: 4,
                border: targetType === 'USER' ? '1px solid #fcd535' : '1px solid #2b3139',
                background: targetType === 'USER' ? 'rgba(252,213,53,0.1)' : 'transparent',
                color: targetType === 'USER' ? '#fcd535' : '#848e9c',
                cursor: 'pointer',
                fontSize: 12,
                fontWeight: 600,
              }}
            >
              👤 Người Sử Dụng
            </button>
            <button
              onClick={() => setTargetType('GROUP')}
              style={{
                padding: '6px 12px',
                borderRadius: 4,
                border: targetType === 'GROUP' ? '1px solid #fcd535' : '1px solid #2b3139',
                background: targetType === 'GROUP' ? 'rgba(252,213,53,0.1)' : 'transparent',
                color: targetType === 'GROUP' ? '#fcd535' : '#848e9c',
                cursor: 'pointer',
                fontSize: 12,
                fontWeight: 600,
              }}
            >
              🔑 Nhóm Quyền
            </button>
          </div>
        </div>

        <div style={{ flex: 1, minWidth: 280 }}>
          <label style={{ display: 'block', fontSize: 11, color: '#848e9c', marginBottom: 4 }}>
            {targetType === 'USER' ? 'Chọn Người Sử Dụng' : 'Chọn Nhóm Quyền Chức Năng'}
          </label>
          <select
            value={selectedTargetId}
            onChange={(e) => setSelectedTargetId(e.target.value)}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          >
            {targetType === 'USER'
              ? users.map((u) => (
                  <option key={u.id} value={u.id}>
                    {u.username} — {u.full_name}
                  </option>
                ))
              : groups.map((g) => (
                  <option key={g.id} value={g.id}>
                    {g.group_code} — {g.group_name}
                  </option>
                ))}
          </select>
        </div>
      </div>

      {error && (
        <div
          style={{
            padding: '10px 14px',
            borderRadius: 4,
            background: 'rgba(240,80,80,0.15)',
            border: '1px solid #f05050',
            color: '#f05050',
            fontSize: 13,
          }}
        >
          {error}
        </div>
      )}

      {/* Permission Matrix Display */}
      {loading && (
        <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, padding: 24, textAlign: 'center', color: '#848e9c', fontSize: 13 }}>
          Đang tải ma trận phân quyền…
        </div>
      )}
      {!loading && !error && selectedTargetId && (
        <PermissionMatrix targetName={selectedTargetName} rows={rows} editable={false} />
      )}
      {!loading && !error && !selectedTargetId && (
        <div style={{ background: '#1e2329', border: '1px solid #2b3139', borderRadius: 8, padding: 24, textAlign: 'center', color: '#848e9c', fontSize: 13 }}>
          {targetType === 'USER'
            ? 'Chưa có người dùng nào để tra cứu.'
            : 'Chưa có nhóm quyền chức năng nào để tra cứu.'}
        </div>
      )}
    </div>
  );
}
