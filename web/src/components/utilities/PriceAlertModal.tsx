'use client';

import React, { useState } from 'react';
import { Bell, Volume2, Plus, Trash2, CheckCircle2, AlertCircle } from 'lucide-react';

export interface PriceAlert {
  id: string;
  contractCode: string;
  condition: 'ABOVE' | 'BELOW';
  targetPrice: number;
  note: string;
  active: boolean;
  createdAt: string;
}

export default function PriceAlertModal() {
  const [alerts, setAlerts] = useState<PriceAlert[]>([
    {
      id: 'ALT-01',
      contractCode: 'ZWEU24',
      condition: 'ABOVE',
      targetPrice: 600.0,
      note: 'Vọt đỉnh cản tâm lý',
      active: true,
      createdAt: '2026-09-25 09:30',
    },
    {
      id: 'ALT-02',
      contractCode: 'CLEV24',
      condition: 'BELOW',
      targetPrice: 70.0,
      note: 'Cắt lỗ vị thế Dầu thô',
      active: true,
      createdAt: '2026-09-24 14:15',
    },
  ]);

  const [contractCode, setContractCode] = useState<string>('ZWEU24');
  const [condition, setCondition] = useState<'ABOVE' | 'BELOW'>('ABOVE');
  const [targetPriceStr, setTargetPriceStr] = useState<string>('');
  const [note, setNote] = useState<string>('');
  const [soundEnabled, setSoundEnabled] = useState<boolean>(true);
  const [successMsg, setSuccessMsg] = useState<string>('');

  const playTestAudio = () => {
    try {
      const audioCtx = new (window.AudioContext || (window as any).webkitAudioContext)();
      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      osc.type = 'sine';
      osc.frequency.setValueAtTime(880, audioCtx.currentTime); // 880Hz pitch
      gain.gain.setValueAtTime(0.1, audioCtx.currentTime);
      osc.connect(gain);
      gain.connect(audioCtx.destination);
      osc.start();
      osc.stop(audioCtx.currentTime + 0.3); // 300ms sound beep
    } catch (e) {
      console.error('AudioContext error:', e);
    }
  };

  const handleAddAlert = (e: React.FormEvent) => {
    e.preventDefault();
    const targetPrice = parseFloat(targetPriceStr);
    if (isNaN(targetPrice) || targetPrice <= 0) return;

    const newAlert: PriceAlert = {
      id: `ALT-${Math.floor(10 + Math.random() * 90)}`,
      contractCode,
      condition,
      targetPrice,
      note: note || `Cảnh báo giá ${condition === 'ABOVE' ? '>' : '<'} ${targetPrice}`,
      active: true,
      createdAt: new Date().toISOString().substring(0, 16).replace('T', ' '),
    };

    setAlerts((prev) => [newAlert, ...prev]);
    setSuccessMsg(`Đã tạo cảnh báo giá cho ${contractCode} thành công!`);
    setTargetPriceStr('');
    setNote('');
  };

  const toggleActive = (id: string) => {
    setAlerts((prev) =>
      prev.map((a) => (a.id === id ? { ...a, active: !a.active } : a))
    );
  };

  const deleteAlert = (id: string) => {
    setAlerts((prev) => prev.filter((a) => a.id !== id));
  };

  return (
    <div className="bg-[#1e2329] border border-[#2b3139] rounded-lg p-5 text-white shadow-xl space-y-5">
      <div className="flex items-center justify-between border-b border-[#2b3139] pb-3">
        <div className="flex items-center space-x-2">
          <Bell className="w-5 h-5 text-[#fcd535]" />
          <h2 className="text-sm font-bold text-white uppercase tracking-wider">
            Cài Đặt Cảnh Báo Giá Chủ Động (Price Alerts - HDSD 3.4.2)
          </h2>
        </div>

        <button
          type="button"
          onClick={playTestAudio}
          className="px-3 py-1 bg-[#2b3139] hover:bg-[#363e47] text-white text-xs font-semibold rounded flex items-center space-x-1 transition-colors"
        >
          <Volume2 className="w-4 h-4 text-[#0ecb81]" />
          <span>Thử Chuông Cảnh Báo</span>
        </button>
      </div>

      {successMsg && (
        <div className="p-3 bg-[rgba(14,203,129,0.1)] border border-[#0ecb81] rounded text-[#0ecb81] text-xs flex items-center space-x-2">
          <CheckCircle2 className="w-4 h-4 flex-shrink-0" />
          <span>{successMsg}</span>
        </div>
      )}

      {/* New Alert Form */}
      <form onSubmit={handleAddAlert} className="p-4 bg-[#0b0e11] border border-[#2b3139] rounded space-y-3 text-xs">
        <div className="font-bold text-[#fcd535] flex items-center">
          <Plus className="w-4 h-4 mr-1" /> Thêm Cảnh Báo Giá Mới
        </div>

        <div className="grid grid-cols-1 md:grid-cols-4 gap-3">
          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Hợp Đồng Phái Sinh</label>
            <select
              value={contractCode}
              onChange={(e) => setContractCode(e.target.value)}
              className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white font-bold outline-none focus:border-[#fcd535]"
            >
              <option value="ZWEU24">ZWEU24 (Lúa mì)</option>
              <option value="CLEV24">CLEV24 (Dầu thô WTI)</option>
              <option value="ZCEU24">ZCEU24 (Ngô)</option>
              <option value="ZSEU24">ZSEU24 (Đậu tương)</option>
            </select>
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Điều Kiện Cảnh Báo</label>
            <select
              value={condition}
              onChange={(e) => setCondition(e.target.value as 'ABOVE' | 'BELOW')}
              className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white font-bold outline-none focus:border-[#fcd535]"
            >
              <option value="ABOVE">Giá chạm hoặc vượt lên (≥)</option>
              <option value="BELOW">Giá chạm hoặc giảm xuống (≤)</option>
            </select>
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Giá Mục Tiêu</label>
            <input
              type="number"
              step="0.01"
              value={targetPriceStr}
              onChange={(e) => setTargetPriceStr(e.target.value)}
              placeholder="580.0"
              className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white font-mono font-bold outline-none focus:border-[#fcd535]"
            />
          </div>

          <div>
            <label className="block text-[#eaecef] mb-1 font-medium">Ghi Chú Nhắc Nhở</label>
            <input
              type="text"
              value={note}
              onChange={(e) => setNote(e.target.value)}
              placeholder="VD: Cắt lỗ / Chốt lời..."
              className="w-full bg-[#1e2329] border border-[#2b3139] rounded px-3 py-2 text-white outline-none focus:border-[#fcd535]"
            />
          </div>
        </div>

        <div className="flex justify-end pt-1">
          <button
            type="submit"
            className="px-4 py-2 bg-[#fcd535] hover:bg-[#f0b90b] text-[#181a20] font-bold rounded transition-colors"
          >
            Tạo Cảnh Báo
          </button>
        </div>
      </form>

      {/* Alert List */}
      <div className="space-y-2">
        <h3 className="text-xs font-bold text-[#707a8a] uppercase">Danh Sách Cảnh Báo Đang Hoạt Động</h3>
        <div className="space-y-2">
          {alerts.map((alt) => (
            <div
              key={alt.id}
              className={`p-3 border rounded flex items-center justify-between text-xs transition-colors ${
                alt.active
                  ? 'bg-[#0b0e11] border-[#2b3139]'
                  : 'bg-[#0b0e11] border-[#2b3139] opacity-50'
              }`}
            >
              <div className="flex items-center space-x-3">
                <Bell className={`w-4 h-4 ${alt.active ? 'text-[#fcd535]' : 'text-[#707a8a]'}`} />
                <div>
                  <div className="font-bold text-white flex items-center space-x-2">
                    <span>{alt.contractCode}</span>
                    <span className="text-[#fcd535] font-mono">
                      {alt.condition === 'ABOVE' ? '≥' : '≤'} {alt.targetPrice.toFixed(1)}
                    </span>
                  </div>
                  <div className="text-[11px] text-[#707a8a]">{alt.note}</div>
                </div>
              </div>

              <div className="flex items-center space-x-3">
                <button
                  type="button"
                  onClick={() => toggleActive(alt.id)}
                  className={`px-2 py-0.5 rounded text-[10px] font-bold ${
                    alt.active
                      ? 'bg-[rgba(14,203,129,0.15)] text-[#0ecb81]'
                      : 'bg-[#2b3139] text-[#707a8a]'
                  }`}
                >
                  {alt.active ? 'Đang Bật' : 'Đã Tắt'}
                </button>
                <button
                  type="button"
                  onClick={() => deleteAlert(alt.id)}
                  className="text-[#f6465d] hover:text-white transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
