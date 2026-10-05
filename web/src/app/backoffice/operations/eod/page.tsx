'use client';

import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useBackoffice } from '../../context';
import { EODProgress, EODStepLog } from '@/components/backoffice/EODProgress';
import { listEODBatchLogs, createEODBatchLog, updateEODBatchLog, errText, type EODBatchLog } from '@/lib/operationsApi';

// Nhãn bước PHẢI <= 50 ký tự: `eod_batch_log.step_name VARCHAR(50)` — tên dài hơn
// sẽ bị PostgreSQL từ chối (SQLSTATE 22001 → 422 ERR_OPS_003).
const DEFAULT_STEPS: EODStepLog[] = [
  { stepName: '1. Đối chiếu Tiền Cuối Ngày (Cash Reconciliation)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '2. Đối chiếu Vị thế Mở/Đóng (Position Recon)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '3. Đối chiếu Sổ Lệnh & Khớp (Order Reconciliation)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '4. Tính toán Ký quỹ Duy trì & Margin Call', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '5. Tính Lãi dồn tích & Phí giao dịch EOD', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '6. Khởi tạo Báo cáo EOD & Gửi dữ liệu MXV', status: 'PENDING', recordsProcessed: 0 },
];

const today = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};

export default function EODPage() {
  const { currentRole, currentUserId } = useBackoffice();
  const [steps, setSteps] = useState<EODStepLog[]>(DEFAULT_STEPS);
  const [currentStepIndex, setCurrentStepIndex] = useState(-1);
  const [isRunning, setIsRunning] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState('');
  // step_name → log EOD hôm nay; tái dùng id khi chạy lại (tránh duplicate).
  const logsRef = useRef<Map<string, EODBatchLog>>(new Map());
  const stopRef = useRef(false);
  const runningLogIdRef = useRef<number | null>(null);

  // Trạng thái từng bước đọc từ `eod_batch_log` của hôm nay (PG, AC-2).
  const load = useCallback(async () => {
    try {
      const logs = await listEODBatchLogs(today(), currentUserId);
      const byName = new Map(logs.map((l) => [l.step_name, l]));
      logsRef.current = byName;
      setSteps((prev) =>
        prev.map((s) => {
          const log = byName.get(s.stepName);
          return log
            ? {
                ...s,
                status: (log.status as EODStepLog['status']) || 'PENDING',
                recordsProcessed: log.records_processed,
                errorMessage: log.error_message,
              }
            : s;
        }),
      );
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

  // Chạy 1 bước: mở log STARTED (nếu chưa có) → mô phỏng xử lý → ghi COMPLETED.
  const runStep = async (idx: number): Promise<boolean> => {
    const label = DEFAULT_STEPS[idx].stepName;
    try {
      let log = logsRef.current.get(label);
      if (!log) {
        log = await createEODBatchLog({ batch_date: today(), step_name: label }, currentUserId);
        logsRef.current.set(label, log);
      }
      runningLogIdRef.current = log.id;
      setSteps((prev) => prev.map((s, i) => (i === idx ? { ...s, status: 'STARTED' } : s)));
      await new Promise((r) => setTimeout(r, 1200));
      if (stopRef.current) return false;
      const records = Math.floor(Math.random() * 500) + 100;
      const updated = await updateEODBatchLog(
        log.id,
        { status: 'COMPLETED', records_processed: records },
        currentUserId,
      );
      logsRef.current.set(label, updated);
      setSteps((prev) =>
        prev.map((s, i) => (i === idx ? { ...s, status: 'COMPLETED', recordsProcessed: records } : s)),
      );
      return true;
    } catch (err) {
      setErrorMsg(errText(err));
      return false;
    } finally {
      runningLogIdRef.current = null;
    }
  };

  const handleStartEOD = () => {
    if (currentRole !== 'ROLE_ADMIN' && currentRole !== 'ROLE_CHECKER') {
      alert('Cần quyền Admin hoặc Risk Manager/Checker để Kích hoạt EOD Batch!');
      return;
    }
    if (isRunning) return;
    stopRef.current = false;
    setIsRunning(true);
    setErrorMsg('');
    (async () => {
      let allOk = true;
      for (let i = 0; i < DEFAULT_STEPS.length; i++) {
        if (stopRef.current) {
          allOk = false;
          break;
        }
        setCurrentStepIndex(i);
        const ok = await runStep(i);
        if (!ok) {
          allOk = false;
          break;
        }
      }
      setCurrentStepIndex(-1);
      setIsRunning(false);
      if (allOk) alert('🎉 Xử lý Cuối ngày (EOD Batch) đã HOÀN TẤT thành công trong < 15 phút!');
      await load();
    })();
  };

  const handleStopEOD = () => {
    stopRef.current = true;
    const id = runningLogIdRef.current;
    if (id !== null) {
      // Đóng bước đang dở là FAILED ngay trên route PUT /eod/batches/{id}.
      updateEODBatchLog(id, { status: 'FAILED', error_message: 'Dừng khẩn cấp bởi admin' }, currentUserId).catch(
        (err) => setErrorMsg(errText(err)),
      );
    }
    alert('Đã phát lệnh Dừng Khẩn Cấp Batch EOD!');
  };

  const handleRunStep = (idx: number) => {
    if (currentRole !== 'ROLE_ADMIN' && currentRole !== 'ROLE_CHECKER') {
      alert('Cần quyền Admin hoặc Risk Manager/Checker để chạy từng bước EOD!');
      return;
    }
    if (isRunning) return;
    stopRef.current = false;
    setIsRunning(true);
    setErrorMsg('');
    setCurrentStepIndex(idx);
    (async () => {
      await runStep(idx);
      setCurrentStepIndex(-1);
      setIsRunning(false);
      await load();
    })();
  };

  return (
    <div>
      <div style={{ marginBottom: 20 }}>
        <div className="bo-crumb">
          <span>Quản lý vận hành</span>
          <span>/</span>
          <span className="bo-sub-sm">Xử Lý Cuối Ngày</span>
        </div>
        <h1 style={{ margin: 0, fontSize: 20, fontWeight: 700 }}>XỬ LÝ CUỐI NGÀY - EOD BATCH (HDSD 2.6.4)</h1>
        <p style={{ margin: '4px 0 0', fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Hệ thống chạy tự động chuỗi tác vụ EOD trong &lt; 15 phút và phát sinh 13 danh mục báo cáo cuối ngày với Sở MXV
        </p>
      </div>

      {errorMsg && (
        <div style={{
          marginBottom: 16, padding: 12, borderRadius: 6, fontSize: 13,
          background: 'rgba(246,70,93,0.12)', border: '1px solid #f6465d', color: '#f6465d',
        }}>
          ✕ {errorMsg}
        </div>
      )}

      {isLoading ? (
        <div style={{ fontSize: 13, color: 'var(--text-secondary, #848e9c)' }}>
          Đang tải tiến trình EOD từ server...
        </div>
      ) : (
        <EODProgress
          steps={steps}
          currentStepIndex={currentStepIndex}
          isRunning={isRunning}
          onStartEOD={handleStartEOD}
          onStopEOD={handleStopEOD}
          onRunStep={handleRunStep}
        />
      )}
    </div>
  );
}
