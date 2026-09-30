'use client';

import React, { useState } from 'react';
import { useBackoffice } from '../../context';
import { EODProgress, EODStepLog } from '@/components/backoffice/EODProgress';

const DEFAULT_STEPS: EODStepLog[] = [
  { stepName: '1. Đối chiếu Tiền Cuối Ngày (Cash Reconciliation)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '2. Đối chiếu Vị thế Mở/Đóng (Position Reconciliation)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '3. Đối chiếu Sổ Lệnh & Khớp (Order Reconciliation)', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '4. Tính toán Ký quỹ Duy trì & Margin Call', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '5. Tính Lãi dồn tích & Phí giao dịch EOD', status: 'PENDING', recordsProcessed: 0 },
  { stepName: '6. Khởi tạo Báo cáo EOD & Gửi dữ liệu MXV', status: 'PENDING', recordsProcessed: 0 },
];

export default function EODPage() {
  const { currentRole } = useBackoffice();
  const [steps, setSteps] = useState<EODStepLog[]>(DEFAULT_STEPS);
  const [currentStepIndex, setCurrentStepIndex] = useState(-1);
  const [isRunning, setIsRunning] = useState(false);

  const handleStartEOD = () => {
    if (currentRole !== 'ROLE_ADMIN' && currentRole !== 'ROLE_CHECKER') {
      alert('Cần quyền Admin hoặc Risk Manager/Checker để Kích hoạt EOD Batch!');
      return;
    }

    setIsRunning(true);
    setCurrentStepIndex(0);

    // Simulate step progress
    let step = 0;
    const interval = setInterval(() => {
      setSteps((prevSteps) => {
        const next = [...prevSteps];
        if (step < next.length) {
          next[step] = {
            ...next[step],
            status: 'COMPLETED',
            recordsProcessed: Math.floor(Math.random() * 500) + 100,
          };
        }
        return next;
      });

      step++;
      setCurrentStepIndex(step);

      if (step >= DEFAULT_STEPS.length) {
        clearInterval(interval);
        setIsRunning(false);
        alert('🎉 Xử lý Cuối ngày (EOD Batch) đã HOÀN TẤT thành công trong < 15 phút!');
      }
    }, 1500);
  };

  const handleStopEOD = () => {
    setIsRunning(false);
    alert('Đã phát lệnh Dừng Khẩn Cấp Batch EOD!');
  };

  const handleRunStep = (idx: number) => {
    if (currentRole !== 'ROLE_ADMIN' && currentRole !== 'ROLE_CHECKER') {
      alert('Cần quyền Admin hoặc Risk Manager/Checker để chạy từng bước EOD!');
      return;
    }
    if (isRunning) return;
    setIsRunning(true);
    setCurrentStepIndex(idx);
    setTimeout(() => {
      setSteps((prevSteps) => {
        const next = [...prevSteps];
        if (idx < next.length) {
          next[idx] = {
            ...next[idx],
            status: 'COMPLETED',
            recordsProcessed: Math.floor(Math.random() * 500) + 100,
          };
        }
        return next;
      });
      setCurrentStepIndex(-1);
      setIsRunning(false);
    }, 1500);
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

      <EODProgress
        steps={steps}
        currentStepIndex={currentStepIndex}
        isRunning={isRunning}
        onStartEOD={handleStartEOD}
        onStopEOD={handleStopEOD}
        onRunStep={handleRunStep}
      />
    </div>
  );
}
