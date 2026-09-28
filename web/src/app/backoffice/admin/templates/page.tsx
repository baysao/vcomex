'use client';

import React, { useState } from 'react';
import { TemplateForm, TemplateData } from '@/components/backoffice/TemplateForm';

interface TemplateItem extends TemplateData {
  id: string;
  status: 'ACTIVE' | 'INACTIVE';
  makerId: string;
}

const INITIAL_TEMPLATES: TemplateItem[] = [
  {
    id: 'tmpl-01',
    templateCode: 'MARGIN_CALL_SMS',
    templateName: 'Cảnh Báo Margin Call SMS',
    channel: 'SMS',
    subject: '',
    content: 'SACT: TK {{sub_account}} bi Margin Call. Ti le AF: {{af_ratio}}%. Vui long nop ky quy bo sung!',
    status: 'ACTIVE',
    makerId: 'ADMIN01',
  },
  {
    id: 'tmpl-02',
    templateCode: 'EOD_SUMMARY_EMAIL',
    templateName: 'Báo Cáo EOD Hàng Ngày Email',
    channel: 'EMAIL',
    subject: 'SACT - Sao kê giao dịch & dư tiền EOD {{customer_name}}',
    content: 'Kính gửi {{customer_name}}, SACT xin thông báo dư tiền EOD của TK {{sub_account}} là {{amount}} VND.',
    status: 'ACTIVE',
    makerId: 'ADMIN01',
  },
];

export default function TemplatesPage() {
  const [templates, setTemplates] = useState<TemplateItem[]>(INITIAL_TEMPLATES);
  const [isFormOpen, setIsFormOpen] = useState(false);
  const [previewTemplate, setPreviewTemplate] = useState<TemplateItem | null>(null);
  const [testTarget, setTestTarget] = useState('');

  const handleSaveTemplate = (data: TemplateData) => {
    const newTmpl: TemplateItem = {
      ...data,
      id: `tmpl-0${templates.length + 1}`,
      status: 'ACTIVE',
      makerId: 'ADMIN01',
    };
    setTemplates([newTmpl, ...templates.filter((t) => t.templateCode !== data.templateCode)]);
    setIsFormOpen(false);
    alert('Đã lưu mẫu thông báo thành công!');
  };

  const handleTestSend = (tmpl: TemplateItem) => {
    if (!testTarget) {
      alert('Vui lòng nhập Số điện thoại hoặc Email người nhận thử nghiệm!');
      return;
    }
    alert(`🚀 Đã gửi thử nghiệm ${tmpl.channel} [${tmpl.templateCode}] đến: ${testTarget} thành công!`);
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản trị hệ thống</span>
          <span>/</span>
          <span className="bo-sub-sm">Mẫu SMS / Email</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>QUẢN LÝ MẪU THÔNG BÁO SMS / EMAIL (HDSD 2.7.3)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Cấu hình mẫu tin SMS/Email tự động, kiểm tra xem trước (Preview) và gửi thử nghiệm đến số điện thoại/email thực tế
        </p>
      </div>

      <div style={{
        background: 'var(--surface-card-dark, #1e2329)',
        border: '1px solid var(--hairline-on-dark, #2b3139)',
        borderRadius: 'var(--radius-md, 8px)',
        padding: 20,
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: 14, fontWeight: 600 }}>DANH SÁCH MẪU THÔNG BÁO TỰ ĐỘNG</div>
          <button
            onClick={() => setIsFormOpen(true)}
            style={{
              padding: '8px 16px', fontSize: 13, fontWeight: 600, borderRadius: 4, border: 'none',
              background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer',
            }}
          >+ Tạo Mẫu Template Mới</button>
        </div>

        {isFormOpen && (
          <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 20, borderRadius: 6, marginBottom: 20 }}>
            <TemplateForm
              onSubmit={handleSaveTemplate}
              onCancel={() => setIsFormOpen(false)}
            />
          </div>
        )}

        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13, textAlign: 'left' }}>
          <thead>
            <tr style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', color: 'var(--text-secondary, #848e9c)', fontSize: 11 }}>
              <th style={{ padding: 10 }}>MÃ TEMPLATE</th>
              <th style={{ padding: 10 }}>TÊN TEMPLATE</th>
              <th style={{ padding: 10 }}>KÊNH</th>
              <th style={{ padding: 10 }}>TIÊU ĐỀ / NỘI DUNG MẪU</th>
              <th style={{ padding: 10 }}>TRẠNG THÁI</th>
              <th style={{ padding: 10, textAlign: 'center' }}>THAO TÁC</th>
            </tr>
          </thead>
          <tbody>
            {templates.map((t) => (
              <tr key={t.id} style={{ borderBottom: '1px solid var(--hairline-on-dark, #2b3139)' }}>
                <td style={{ padding: 10, fontWeight: 700, fontFamily: 'monospace', color: 'var(--primary, #fcd535)' }}>{t.templateCode}</td>
                <td style={{ padding: 10, fontWeight: 600 }}>{t.templateName}</td>
                <td style={{ padding: 10 }}>
                  <span style={{
                    padding: '2px 8px', borderRadius: 4, fontSize: 11, fontWeight: 700,
                    background: t.channel === 'SMS' ? 'rgba(252,213,53,0.15)' : 'rgba(14,203,129,0.15)',
                    color: t.channel === 'SMS' ? 'var(--primary, #fcd535)' : '#0ecb81',
                  }}>{t.channel === 'SMS' ? '📱 SMS' : '📧 EMAIL'}</span>
                </td>
                <td style={{ padding: 10, fontSize: 12, maxWidth: 350 }}>
                  {t.subject && <div style={{ fontWeight: 600, color: '#ffffff' }}>Subject: {t.subject}</div>}
                  <div style={{ color: 'var(--text-secondary, #848e9c)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>
                    {t.content}
                  </div>
                </td>
                <td style={{ padding: 10 }}>
                  <span style={{ color: '#0ecb81', fontWeight: 600, fontSize: 11 }}>{t.status}</span>
                </td>
                <td style={{ padding: 10, textAlign: 'center' }}>
                  <button
                    onClick={() => setPreviewTemplate(t)}
                    style={{
                      padding: '4px 10px', fontSize: 11, borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
                      background: 'transparent', color: 'var(--text-primary, #eaecef)', cursor: 'pointer',
                    }}
                  >👁️ Preview / Test Send</button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Preview & Test Send Modal */}
      {previewTemplate && (
        <div style={{
          position: 'fixed', top: 0, left: 0, right: 0, bottom: 0,
          background: 'rgba(0,0,0,0.7)', display: 'flex', alignItems: 'center', justifyContent: 'center', zIndex: 1000,
        }}>
          <div style={{
            background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)',
            borderRadius: 8, padding: 24, width: 520,
          }}>
            <h3 style={{ margin: '0 0 12px', fontSize: 16 }}>
              XEM TRƯỚC TEMPLATE [{previewTemplate.templateCode}]
            </h3>

            <div style={{ background: 'var(--canvas-dark, #0b0e11)', padding: 14, borderRadius: 6, fontSize: 13, marginBottom: 16 }}>
              {previewTemplate.subject && (
                <div style={{ fontWeight: 600, color: 'var(--primary, #fcd535)', marginBottom: 6 }}>
                  Subj: {previewTemplate.subject.replace('{{customer_name}}', 'Nguyễn Văn A')}
                </div>
              )}
              <div style={{ lineHeight: 1.5, color: '#ffffff' }}>
                {previewTemplate.content
                  .replace('{{sub_account}}', '00010001-01')
                  .replace('{{af_ratio}}', '74.2')
                  .replace('{{customer_name}}', 'Nguyễn Văn A')
                  .replace('{{amount}}', '1,500,000,000')}
              </div>
            </div>

            <div style={{ marginBottom: 16 }}>
              <label style={{ fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
                {previewTemplate.channel === 'SMS' ? 'Số điện thoại nhận thử nghiệm' : 'Email nhận thử nghiệm'}
              </label>
              <input
                type="text"
                placeholder={previewTemplate.channel === 'SMS' ? '0901234567' : 'test@fcom.com.vn'}
                value={testTarget}
                onChange={(e) => setTestTarget(e.target.value)}
                style={{
                  width: '100%', padding: '8px 12px', marginTop: 4, borderRadius: 4,
                  border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)',
                  color: '#ffffff', fontSize: 13, boxSizing: 'border-box',
                }}
              />
            </div>

            <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
              <button
                onClick={() => setPreviewTemplate(null)}
                style={{
                  padding: '8px 16px', borderRadius: 4, border: '1px solid var(--hairline-on-dark, #2b3139)',
                  background: 'transparent', color: 'var(--text-secondary, #848e9c)', cursor: 'pointer', fontSize: 12,
                }}
              >Đóng</button>
              <button
                onClick={() => handleTestSend(previewTemplate)}
                style={{
                  padding: '8px 16px', borderRadius: 4, border: 'none',
                  background: 'var(--primary, #fcd535)', color: '#000000', cursor: 'pointer', fontSize: 12, fontWeight: 600,
                }}
              >🚀 Gửi Thử Nghiệm Realtime</button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
