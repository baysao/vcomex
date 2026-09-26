'use client';

import React, { useState } from 'react';

export interface GroupFormData {
  groupCode: string;
  groupName: string;
  description: string;
}

export interface GroupFormProps {
  initialData?: GroupFormData;
  onSubmit: (data: GroupFormData) => void;
  onCancel: () => void;
  title: string;
  typeLabel?: string;
}

export const GroupForm: React.FC<GroupFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
  title,
  typeLabel = 'Nhóm Quyền',
}) => {
  const [groupCode, setGroupCode] = useState(initialData?.groupCode || '');
  const [groupName, setGroupName] = useState(initialData?.groupName || '');
  const [description, setDescription] = useState(initialData?.description || '');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!groupCode || !groupName) return;
    onSubmit({ groupCode, groupName, description });
  };

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-md, 8px)',
      padding: 20,
      maxWidth: 500,
    }}>
      <h3 style={{ margin: '0 0 16px 0', fontSize: 16, color: '#fcd535' }}>{title}</h3>
      <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
        <div>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mã {typeLabel} *</label>
          <input
            type="text"
            value={groupCode}
            onChange={(e) => setGroupCode(e.target.value.toUpperCase())}
            placeholder="VD: GRP_TRADING_OPS"
            required
            disabled={!!initialData}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Tên {typeLabel} *</label>
          <input
            type="text"
            value={groupName}
            onChange={(e) => setGroupName(e.target.value)}
            placeholder="VD: Nhóm Vận Hành Giao Dịch"
            required
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div>
          <label style={{ display: 'block', fontSize: 12, color: '#848e9c', marginBottom: 4 }}>Mô Tả</label>
          <textarea
            value={description}
            onChange={(e) => setDescription(e.target.value)}
            rows={3}
            placeholder="Mô tả phạm vi quyền hạn..."
            style={{
              width: '100%',
              padding: '8px 12px',
              background: '#0b0e11',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#eaecef',
              fontSize: 13,
            }}
          />
        </div>

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 8 }}>
          <button
            type="button"
            onClick={onCancel}
            style={{
              padding: '8px 16px',
              background: 'transparent',
              border: '1px solid #2b3139',
              borderRadius: 4,
              color: '#848e9c',
              cursor: 'pointer',
              fontSize: 13,
            }}
          >
            Hủy
          </button>
          <button
            type="submit"
            style={{
              padding: '8px 20px',
              background: '#fcd535',
              border: 'none',
              borderRadius: 4,
              color: '#0b0e11',
              fontWeight: 600,
              cursor: 'pointer',
              fontSize: 13,
            }}
          >
            Lưu
          </button>
        </div>
      </form>
    </div>
  );
};
