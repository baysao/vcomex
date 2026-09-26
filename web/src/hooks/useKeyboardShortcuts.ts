'use client';

import { useEffect } from 'react';
import { OrderSide } from '@/types/trading';

interface UseKeyboardShortcutsProps {
  onSelectSide: (side: OrderSide) => void;
  onCancelAllOrders: () => void;
  onCloseAllPositions: () => void;
  onEscape: () => void;
}

export function useKeyboardShortcuts({
  onSelectSide,
  onCancelAllOrders,
  onCloseAllPositions,
  onEscape,
}: UseKeyboardShortcutsProps) {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Don't trigger shortcuts if user is typing in an input or textarea
      const target = e.target as HTMLElement;
      if (
        target.tagName === 'INPUT' ||
        target.tagName === 'TEXTAREA' ||
        target.isContentEditable
      ) {
        if (e.key === 'Escape') {
          target.blur();
          onEscape();
        }
        return;
      }

      if (e.key === 'b' || e.key === 'B') {
        e.preventDefault();
        onSelectSide('BUY');
      } else if (e.key === 's' || e.key === 'S') {
        e.preventDefault();
        onSelectSide('SELL');
      } else if (e.key === 'Escape') {
        e.preventDefault();
        onEscape();
      } else if (e.shiftKey && (e.key === 'c' || e.key === 'C')) {
        e.preventDefault();
        onCancelAllOrders();
      } else if (e.shiftKey && (e.key === 'x' || e.key === 'X')) {
        e.preventDefault();
        onCloseAllPositions();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [onSelectSide, onCancelAllOrders, onCloseAllPositions, onEscape]);
}
