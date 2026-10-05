'use client';

import React, { useCallback, useEffect, useState } from 'react';
import { TemplateForm, TemplateData } from '@/components/backoffice/TemplateForm';
import {
  listTemplates,
  saveTemplate,
  errText,
  type MessageTemplate,
} from '@/lib/adminApi';

/** DTO snake_case → shape camelCase của `TemplateForm`. */
function toFormData(t: MessageTemplate): TemplateData {
  return {
    templateCode: t.template_code,
    templateName: t.template_name ?? '',
    channel: t.channel,
    subject: t.subject ?? '',
    content: t.content ?? '',
  };
}

export default function TemplatesPage() {
  const [templates, setTemplates] = useState<MessageTemplate[]>([]);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [editing, setEditing] = useState<MessageTemplate | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState<{ text: string; type: 'success' | 'error' } | null>(null);

  // 09-25 Task 4: đọc từ API thật (`message_templates`).
  const load = useCallback(async () => {
    setLoading(true);
    try {
      setTemplates(await listTemplates(undefined));
      setMessage(null);
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  const handleSave = async (data: TemplateData) => {
    setBusy(true);
    try {
      // Server upsert theo `template_code`, nên sửa và tạo dùng chung một lệnh.
      await saveTemplate(
        {
          template_code: data.templateCode,
          template_name: data.templateName,
          channel: data.channel,
          subject: data.subject,
          content: data.content,
        },
        undefined,
      );
      setIsFormOpen(false);
      setEditing(null);
      setMessage({
        text: `Đã lưu template ${data.templateCode}.`,
        type: 'success',
      });
      await load();
    } catch (err) {
      setMessage({ text: errText(err), type: 'error' });
    } finally {
      setBusy(false);
    }
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Quản Lý Mẫu Thông Báo</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>
          QUẢN LÝ MẪU THÔNG BÁO (HDSD 2.7.4)
        </h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Khai báo nội dung mẫu tin nhắn SMS / email dùng cho cảnh báo hệ thống
        </p>
      </div>

      {message && (
        <div
          role="alert"
          style={{
            marginBottom: 12, padding: '8px 12px', borderRadius: 4, fontSize: 13,
            background: message.type === 'error' ? 'rgba(246,70,93,0.12)' : 'rgba(14,203,129,0.12)',
            color: message.type === 'error' ? '#f6465d' : '#0ecb81',
          }}
        >
          {message.text}
        </div>
      )}

      <div
        style={{
          background: 'var(--surface-card-dark, #1e2329)',
          border: '1px solid var(--hairline-on-dark, #2b3139)',
          borderRadius: 'var(--radius-md, 8px)',
          padding: 20,
        }}
      >
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH MẪU THÔNG BÁO</div>
          <div style={{ display: 'flex', gap: 8 }}>
            <button
              onClick={() => void load()}
              disabled={loading}
              style={{
                padding: '8px 12px', fontSize: 13, borderRadius: 4, cursor: 'pointer',
                background: 'transparent', color: '#eaecef', border: '1px solid #2b3139',
              }}
            >
              {loading ? 'Đang tải…' : 'Tải lại'}
            </button>
            <button
              onClick={() => { setEditing(null); setIsFormOpen(true); }}
              style={{
                padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
                background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
              }}
            >
              + Tạo Mẫu Mới
            </button>
          </div>
        </div>

        {isFormOpen ? (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <TemplateForm
              initialData={editing ? toFormData(editing) : undefined}
              onSubmit={(d) => void handleSave(d)}
              onCancel={() => { setIsFormOpen(false); setEditing(null); }}
            />
          </div>
        ) : null}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>MÃ TEMPLATE</th>
              <th style={{ padding: 10 }}>TÊN TEMPLATE</th>
              <th style={{ padding: 10 }}>KÊNH</th>
              <th style={{ padding: 10 }}>TIÊU ĐỀ / NỘI DUNG MẪU</th>
              <th style={{ padding: 10 }}>BIẾN</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
              <th style={{ padding: 10, textAlign: 'center' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Đang tải dữ liệu từ máy chủ…
                </td>
              </tr>
            )}
            {!loading && templates.length === 0 && (
              <tr>
                <td colSpan={7} style={{ padding: 24, textAlign: 'center', color: '#848e9c' }}>
                  Chưa có mẫu thông báo nào.
                </td>
              </tr>
            )}
            {!loading &&
              templates.map((t) => (
                <tr key={t.template_code} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                  <td style={{ padding: 10, fontFamily: 'monospace', fontWeight: 700, color: 'var(--primary, #fcd535)' }}>
                    {t.template_code}
                  </td>
                  <td style={{ padding: 10, fontWeight: 600 }}>{t.template_name || '—'}</td>
                  <td style={{ padding: 10 }}>
                    <span
                      style={{
                        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                        background: t.channel === 'SMS' ? 'rgba(252,213,53,0.15)' : 'rgba(102,153,204,0.15)',
                        color: t.channel === 'SMS' ? '#fcd535' : '#6699cc',
                      }}
                    >
                      {t.channel}
                    </span>
                  </td>
                  <td style={{ padding: 10, fontSize: 12, maxWidth: 340 }}>
                    {t.subject ? (
                      <div style={{ fontWeight: 600, color: '#eaecef' }}>{t.subject}</div>
                    ) : null}
                    <div style={{ color: '#848e9c', wordBreak: 'break-word' }}>{t.content}</div>
                  </td>
                  <td style={{ padding: 10, fontSize: 11, color: '#848e9c' }}>
                    {(t.variables ?? []).length === 0 ? (
                      '—'
                    ) : (
                      (t.variables ?? []).map((v) => (
                        <div key={v.name}>
                          <code style={{ color: '#fcd535' }}>{`{{${v.name}}}`}</code>
                        </div>
                      ))
                    )}
                  </td>
                  <td style={{ padding: 10 }}>
                    <span
                      style={{
                        padding: '3px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                        background: t.status === 'ACTIVE' ? 'rgba(14,203,129,0.15)' : 'rgba(132,142,156,0.15)',
                        color: t.status === 'ACTIVE' ? '#0ecb81' : '#848e9c',
                      }}
                    >
                      {t.status || 'ACTIVE'}
                    </span>
                  </td>
                  <td style={{ padding: 10, textAlign: 'center' }}>
                    <button
                      onClick={() => { setEditing(t); setIsFormOpen(true); }}
                      disabled={busy}
                      style={{
                        padding: '4px 8px', fontSize: 11, borderRadius: 4, cursor: 'pointer', border: 'none',
                        background: 'rgba(252,213,53,0.15)', color: '#fcd535', fontWeight: 600,
                      }}
                    >
                      Sửa
                    </button>
                  </td>
                </tr>
              ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}