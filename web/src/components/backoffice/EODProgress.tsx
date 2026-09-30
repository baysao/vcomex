'use client';

import React from 'react';

export interface EODStepLog {
  stepName: string;
  status: 'STARTED' | 'COMPLETED' | 'FAILED' | 'PENDING';
  recordsProcessed: number;
  durationMs?: number;
  errorMessage?: string;
}

interface EODProgressProps {
  steps: EODStepLog[];
  currentStepIndex: number;
  isRunning: boolean;
  onStartEOD: () => void;
  onStopEOD?: () => void;
  onRunStep?: (idx: number) => void;
}

export const EODProgress: React.FC<EODProgressProps> = ({
  steps,
  currentStepIndex,
  isRunning,
  onStartEOD,
  onStopEOD,
  onRunStep,
}) => {
  const completedCount = steps.filter((s) => s.status === 'COMPLETED').length;
  const progressPercent = Math.round((completedCount / steps.length) * 100);

  return (
    <div style={{
      background: 'var(--surface-card-dark, #1e2329)',
      border: '1px solid var(--hairline-on-dark, #2b3139)',
      borderRadius: 'var(--radius-md, 8px)',
      padding: 24,
    }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
        <div>
          <h3 style={{ margin: 0, fontSize: 16, fontWeight: 600 }}>TIẾN TRÌNH XỬ LÝ CUỐI NGÀY (EOD BATCH)</h3>
          <p style={{ margin: '4px 0 0', fontSize: 12, color: 'var(--text-secondary, #848e9c)' }}>
            HDSD 2.6.4: Chạy tự động đối chiếu tiền, vị thế, lệnh và tính lãi/phí cuối ngày
          </p>
        </div>

        <div style={{ display: 'flex', gap: 10 }}>
          <button
            onClick={onStartEOD}
            disabled={isRunning}
            style={{
              padding: '8px 16px',
              fontSize: 13,
              fontWeight: 600,
              borderRadius: 'var(--radius-sm, 4px)',
              border: 'none',
              background: isRunning ? 'var(--text-tertiary, #5e6673)' : 'var(--primary, #fcd535)',
              color: isRunning ? '#ffffff' : '#000000',
              cursor: isRunning ? 'not-allowed' : 'pointer',
            }}
          >
            {isRunning ? '🔄 Đang Chạy EOD...' : '🚀 Kích Hoạt Batch EOD'}
          </button>
          {isRunning && onStopEOD && (
            <button
              onClick={onStopEOD}
              style={{
                padding: '8px 16px',
                fontSize: 13,
                fontWeight: 600,
                borderRadius: 'var(--radius-sm, 4px)',
                border: '1px solid #f6465d',
                background: 'rgba(246,70,93,0.1)',
                color: '#f6465d',
                cursor: 'pointer',
              }}
            >
              🛑 Dừng Khẩn Cấp
            </button>
          )}
        </div>
      </div>

      {/* Progress Bar */}
      <div style={{ marginBottom: 20 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, marginBottom: 6 }}>
          <span>Tiến độ tổng thể</span>
          <span style={{ fontWeight: 600, color: 'var(--primary, #fcd535)' }}>{progressPercent}%</span>
        </div>
        <div style={{
          height: 8,
          background: 'var(--canvas-dark, #0b0e11)',
          borderRadius: 4,
          overflow: 'hidden',
        }}>
          <div style={{
            height: '100%',
            width: `${progressPercent}%`,
            background: 'linear-gradient(90deg, #fcd535, #0ecb81)',
            transition: 'width 0.3s ease',
          }} />
        </div>
      </div>

      {/* Steps List */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {steps.map((step, idx) => {
          const isCurrent = idx === currentStepIndex && isRunning;
          return (
            <div key={step.stepName} style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '10px 14px',
              borderRadius: 'var(--radius-sm, 4px)',
              background: isCurrent ? 'rgba(252,213,53,0.08)' : 'var(--canvas-dark, #0b0e11)',
              border: isCurrent ? '1px solid var(--primary, #fcd535)' : '1px solid var(--hairline-on-dark, #2b3139)',
              fontSize: 13,
            }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                <span style={{
                  fontSize: 14,
                  color: step.status === 'COMPLETED' ? '#0ecb81' : step.status === 'FAILED' ? '#f6465d' : isCurrent ? 'var(--primary, #fcd535)' : 'var(--text-tertiary, #5e6673)',
                }}>
                  {step.status === 'COMPLETED' ? '✅' : step.status === 'FAILED' ? '❌' : isCurrent ? '⏳' : '⚪'}
                </span>
                <span style={{ fontWeight: isCurrent ? 600 : 400 }}>{step.stepName}</span>
              </div>

              <div style={{ display: 'flex', gap: 16, fontSize: 12, color: 'var(--text-secondary, #848e9c)', alignItems: 'center' }}>
                <span>Bản ghi: <b>{step.recordsProcessed.toLocaleString()}</b></span>
                <span style={{
                  fontWeight: 600,
                  color: step.status === 'COMPLETED' ? '#0ecb81' : step.status === 'FAILED' ? '#f6465d' : 'var(--text-secondary, #848e9c)',
                }}>{step.status}</span>
                {onRunStep && step.status !== 'COMPLETED' && (
                  <button
                    onClick={() => onRunStep(idx)}
                    disabled={isRunning}
                    style={{
                      padding: '4px 12px', fontSize: 11, fontWeight: 600,
                      borderRadius: 'var(--radius-sm, 4px)',
                      border: '1px solid var(--primary, #fcd535)',
                      background: isRunning ? 'transparent' : 'rgba(252,213,53,0.1)',
                      color: 'var(--primary, #fcd535)',
                      cursor: isRunning ? 'not-allowed' : 'pointer',
                      opacity: isRunning ? 0.5 : 1,
                    }}
                  >
                    Thực hiện
                  </button>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
};
