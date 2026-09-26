'use client';

import React, { useState } from 'react';

export interface TemplateData {
  templateCode: string;
  templateName: string;
  channel: 'SMS' | 'EMAIL';
  subject: string;
  content: string;
}

interface TemplateFormProps {
  initialData?: TemplateData;
  onSubmit: (data: TemplateData) => void;
  onCancel: () => void;
  isEditing?: boolean;
}

const AVAILABLE_VARIABLES = [
  { name: '{{customer_name}}', desc: 'Tên nhà đầu tư' },
  { name: '{{sub_account}}', desc: 'Số tiểu khoản' },
  { name: '{{amount}}', desc: 'Số tiền biến động' },
  { name: '{{af_ratio}}', desc: 'Tỷ lệ ký quỹ AF' },
  { name: '{{order_id}}', desc: 'Mã lệnh giao dịch' },
];

export const TemplateForm: React.FC<TemplateFormProps> = ({
  initialData,
  onSubmit,
  onCancel,
  isEditing,
}) => {
  const [templateCode, setTemplateCode] = useState(initialData?.templateCode || '');
  const [templateName, setTemplateName] = useState(initialData?.templateName || '');
  const [channel, setChannel] = useState<'SMS' | 'EMAIL'>(initialData?.channel || 'SMS');
  const [subject, setSubject] = useState(initialData?.subject || '');
  const [content, setContent] = useState(initialData?.content || '');

  const insertVariable = (varName: string) => {
    setContent((prev) => prev + ' ' + varName);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!templateCode || !templateName || !content) {
      alert('Vui lòng điền đủ Mã, Tên và Nội dung Template!');
      return;
    }
    onSubmit({ templateCode, templateName, channel, subject, content });
  };

  return (
    <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
      <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>
        {isEditing ? 'CẬP NHẬT MẪU THÔNG BÁO' : 'TẠO MẪU THÔNG BÁO MỚI'}
      </h3>

      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Mã Template *</label>
          <input
            type="text"
            value={templateCode}
            onChange={(e) => setTemplateCode(e.target.value.toUpperCase())}
            disabled={isEditing}
            placeholder="VD: MARGIN_CALL_SMS..."
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
            }}
          />
        </div>

        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Kênh gửi *</label>
          <select
            value={channel}
            onChange={(e) => setChannel(e.target.value as 'SMS' | 'EMAIL')}
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box', cursor: 'pointer',
            }}
          >
            <option value="SMS">📱 Kênh SMS</option>
            <option value="EMAIL">📧 Kênh EMAIL</option>
          </select>
        </div>
      </div>

      <div>
        <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Tên Template *</label>
        <input
          type="text"
          value={templateName}
          onChange={(e) => setTemplateName(e.target.value)}
          placeholder="Tên gợi nhớ..."
          style={{
            width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
          }}
        />
      </div>

      {channel === 'EMAIL' && (
        <div>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Tiêu đề Email (Subject)</label>
          <input
            type="text"
            value={subject}
            onChange={(e) => setSubject(e.target.value)}
            placeholder="Tiêu đề Email..."
            style={{
              width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
              border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
              color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
            }}
          />
        </div>
      )}

      <div>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 4 }}>
          <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>Nội dung mẫu *</label>
          <div style={{ fontSize: 11, color: 'var(--text-tertiary, #5e6673)' }}>Click chọn biến động bên dưới:</div>
        </div>

        {/* Variable Badges */}
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', marginBottom: 8 }}>
          {AVAILABLE_VARIABLES.map((v) => (
            <button
              key={v.name}
              type="button"
              onClick={() => insertVariable(v.name)}
              title={v.desc}
              style={{
                padding: '3px 8px', borderRadius: 4, border: '1px solid var(--primary, #fcd535)',
                background: 'rgba(252,213,53,0.1)', color: 'var(--primary, #fcd535)', fontSize: 11, cursor: 'pointer',
              }}
            >
              + {v.name}
            </button>
          ))}
        </div>

        <textarea
          rows={4}
          value={content}
          onChange={(e) => setContent(e.target.value)}
          placeholder="Nhập nội dung thông báo kèm tham số {{bien_so}}..."
          style={{
            width: '100%', padding: '10px 12px', borderRadius: 4,
            border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
            color: '#ffffff', fontSize: 13, boxSizing: 'border-box', fontFamily: 'sans-serif',
          }}
        />
      </div>

      <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10, marginTop: 12 }}>
        <button
          type="button"
          onClick={onCancel}
          style={{
            padding: '8px 16px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
            background: 'transparent', color: 'var(--text-secondary, #848e9c)', cursor: 'pointer', fontSize: 13,
          }}
        >Hủy</button>
        <button
          type="submit"
          style={{
            padding: '8px 16px', borderRadius: 4, border: 'none',
            background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer', fontSize: 13, fontWeight: 600,
          }}
        >{isEditing ? 'Cập Nhật Template' : 'Lưu Template'}</button>
      </div>
    </form>
  );
};
