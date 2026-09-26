'use client';

import React, { useState } from 'react';

interface PositionCloseFormProps {
  onClosePosition: (data: any) => void;
  onReversePosition: (data: any) => void;
  position: {
    sub_account_no: string;
    contract_code: string;
    long_qty: number;
    short_qty: number;
  };
}

export default function PositionCloseForm({ onClosePosition, onReversePosition, position }: PositionCloseFormProps) {
  const [actionType, setActionType] = useState<'CLOSE' | 'REVERSE'>('CLOSE');

  return (
    <div className="bg-slate-900 border border-slate-800 rounded-lg p-5 space-y-4 text-white">
      <h3 className="text-sm font-semibold border-b border-slate-800 pb-2 text-slate-300">
        Xử Lý Vị Thế Khách Hàng (HDSD 2.5.3 & 2.5.4)
      </h3>

      <div className="grid grid-cols-2 gap-4 text-xs font-mono bg-slate-950 p-3 rounded border border-slate-800">
        <div>
          <span className="text-slate-500">Tiểu khoản:</span> <span className="text-amber-400 font-bold">{position.sub_account_no}</span>
        </div>
        <div>
          <span className="text-slate-500">Mã CK:</span> <span className="text-amber-400 font-bold">{position.contract_code}</span>
        </div>
        <div>
          <span className="text-slate-500">Vị thế Long:</span> <span className="text-emerald-400 font-semibold">{position.long_qty} lô</span>
        </div>
        <div>
          <span className="text-slate-500">Vị thế Short:</span> <span className="text-rose-400 font-semibold">{position.short_qty} lô</span>
        </div>
      </div>

      <div className="flex space-x-3 pt-2">
        <button
          onClick={() => {
            setActionType('CLOSE');
            onClosePosition(position);
          }}
          className="flex-1 bg-amber-600 hover:bg-amber-500 text-white py-2 px-4 rounded text-xs font-medium transition-colors"
        >
          Tất Toán Vị Thế (Close)
        </button>

        <button
          onClick={() => {
            setActionType('REVERSE');
            onReversePosition(position);
          }}
          className="flex-1 bg-purple-600 hover:bg-purple-500 text-white py-2 px-4 rounded text-xs font-medium transition-colors"
        >
          Đảo Chiều Vị Thế (Reverse)
        </button>
      </div>
    </div>
  );
}
