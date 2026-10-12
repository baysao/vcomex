'use client';

import React, { useState } from 'react';
import { loadScripts, saveScript, GATE_NOTE, SavedScript, ScriptLang, defaultEngineFor } from '@/lib/scriptStore';
import { OS_SMA_CROSS, OS_RSI } from '@/lib/oscriptRunner';

// 07-44-FIX17: editor TV-style duy nhất, sống ở split (chart 2/3 + editor 1/3).
// Hợp nhất VelaScriptPanel + OscriptPanel + menu dialog FIX2/FIX16 (đã xóa ở dialog).

export const PINE_SMA_CROSS = `//@version=6
indicator("SMA Cross 10/20", overlay=true)
fast = ta.sma(close, 10)
slow = ta.sma(close, 20)
plot(fast, "Fast", color.blue)
plot(slow, "Slow", color.red)
`;

export const PINE_RSI = `//@version=6
indicator("RSI 14", overlay=false)
plot(ta.rsi(close, 14), "RSI", color.orange)
`;

interface SplitScriptEditorProps {
  script: SavedScript;
  onApply: (source: string) => void;
  error: string | null;
  onClose: () => void;
  onPickScript: (s: SavedScript) => void;
  onCreateNew: (lang: ScriptLang) => void;
}

export const SplitScriptEditor: React.FC<SplitScriptEditorProps> = ({ script, onApply, error, onClose, onPickScript, onCreateNew }) => {
  const isPine = script.lang === 'pine';
  const [source, setSource] = useState<string>(script.source);
  const [name, setName] = useState<string>(script.name);
  const [menuOpen, setMenuOpen] = useState(false);
  const [subOpen, setSubOpen] = useState(false);
  const [moreOpen, setMoreOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [wordWrap, setWordWrap] = useState(() => {
    try { return localStorage.getItem('fcom_editor_wordwrap') === 'true'; } catch { return false; }
  });
  const [hint, setHint] = useState<string | null>(null);
  const [err, setErr] = useState<string | null>(null);

  const title = name.trim() || 'Untitled script';
  const recent = [...loadScripts()].sort((a, b) => b.updatedAt - a.updatedAt).slice(0, 5);
  const all = loadScripts();

  const save = () => {
    const label = name.trim() || `My script ${loadScripts().length + 1}`;
    if (!source.trim()) {
      setErr('Script rong — khong luu.');
      return;
    }
    if (loadScripts().some((s) => s.name === label && s.id !== script.id)) {
      if (!window.confirm(`Ghi de script "${label}"?`)) return;
    }
    saveScript(label, source, script.lang, 'indicator', script.engine);
    setName(label);
    setHint(`Da luu "${label}".`);
    setErr(null);
    setMenuOpen(false);
  };

  const copy = () => {
    if (!source.trim()) {
      setErr('Script rong — khong luu.');
      setMenuOpen(false);
      return;
    }
    const base = name.trim() || `My script ${loadScripts().length + 1}`;
    const label = `${base} copy`;
    if (loadScripts().some((s) => s.name === label)) {
      if (!window.confirm(`Ghi de script "${label}"?`)) { setMenuOpen(false); return; }
    }
    saveScript(label, source, script.lang, 'indicator', script.engine);
    setName(label);
    setHint(`Da tao ban copy "${label}".`);
    setErr(null);
    setMenuOpen(false);
  };

  const rename = () => {
    const next = window.prompt('Doi ten script:', name.trim());
    setMenuOpen(false);
    if (next == null) return;
    if (!next.trim()) {
      setErr('Ten script rong — giu ten cu.');
      return;
    }
    setName(next.trim());
    setHint(null);
  };

  const menuRow: React.CSSProperties = {
    display: 'flex', alignItems: 'center', gap: 8, width: '100%', padding: '7px 10px',
    fontSize: 12, borderRadius: 6, border: 'none', background: 'transparent',
    color: 'inherit', cursor: 'pointer', textAlign: 'left', boxSizing: 'border-box',
  };
  const menuOff: React.CSSProperties = { ...menuRow, cursor: 'not-allowed', opacity: 0.5 };
  const menuHead: React.CSSProperties = {
    fontSize: 10, fontWeight: 700, letterSpacing: 1, textTransform: 'uppercase',
    color: 'var(--text-muted, #707a8a)', padding: '8px 10px 2px',
  };
  const menuNote: React.CSSProperties = { marginLeft: 'auto', fontSize: 10, color: 'var(--text-muted, #707a8a)' };
  const kbdStyle: React.CSSProperties = { marginLeft: 'auto', fontSize: 10, color: 'var(--text-muted, #707a8a)' };
  const templates = isPine
    ? [{ label: 'Mau SMA-cross', src: PINE_SMA_CROSS }, { label: 'Mau RSI', src: PINE_RSI }]
    : [{ label: 'Mau SMA-cross', src: OS_SMA_CROSS }, { label: 'Mau RSI', src: OS_RSI }];

  return (
    <div style={{ display: 'flex', flexDirection: 'column', height: '100%', minHeight: 0 }}>
      {/* Header kiểu TV */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '8px 12px', borderBottom: '1px solid var(--hairline-on-dark)' }}>
        <span style={{ fontSize: 12, fontWeight: 700 }}>{isPine ? 'Pine Editor' : 'Openscript Editor'}</span>
        <button onClick={onClose} style={{ marginLeft: 'auto', fontSize: 12, cursor: 'pointer', background: 'none', border: 'none', color: 'var(--text-muted, #707a8a)' }}>✕</button>
      </div>
      {/* Toolbar */}
      <div style={{ display: 'flex', gap: 8, alignItems: 'center', padding: '10px 12px', flexWrap: 'wrap' }}>
        <div style={{ position: 'relative' }}>
          <button onClick={() => setMenuOpen((o) => !o)} style={{ fontSize: 12, fontWeight: 700, cursor: 'pointer', padding: '6px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit' }}>
            {title} {menuOpen ? '▴' : '▾'}
          </button>
          {menuOpen && (
            <>
              <div onClick={() => setMenuOpen(false)} style={{ position: 'fixed', inset: 0, zIndex: 60, background: 'transparent' }} />
              <div style={{ position: 'absolute', top: 'calc(100% + 4px)', left: 0, zIndex: 70, minWidth: 250, background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 8, padding: 4, boxShadow: '0 8px 24px rgba(0,0,0,0.5)' }}>
                <button onClick={save} style={menuRow}><span>Save script</span><span style={kbdStyle}>Ctrl + S</span></button>
                <button onClick={copy} style={menuRow}><span>Make a copy…</span></button>
                <button onClick={rename} style={menuRow}><span>Rename…</span></button>
                <div style={menuOff} title="Version history chưa hỗ trợ — không có backend lưu phiên bản"><span>Version history…</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="Move script to bottom chưa hỗ trợ — danh sách chưa có thứ tự tay"><span>Move script to bottom</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div onMouseEnter={() => setSubOpen(true)} onMouseLeave={() => setSubOpen(false)} style={{ position: 'relative' }}>
                  <button onClick={() => setSubOpen((o) => !o)} style={menuRow}><span>+ Create new</span><span style={kbdStyle}>›</span></button>
                  {subOpen && (
                    <div style={{ position: 'absolute', left: '100%', top: 0, zIndex: 80, minWidth: 220, background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 8, padding: 4, boxShadow: '0 8px 24px rgba(0,0,0,0.5)' }}>
                      <button onClick={() => onCreateNew('pine')} style={menuRow}><span>Indicator — PineScript</span></button>
                      <button onClick={() => onCreateNew('oscript')} style={menuRow}><span>Indicator — Openscript</span></button>
                      <div onClick={() => setHint(GATE_NOTE.pineStrategy)} style={menuOff} title={GATE_NOTE.pineStrategy}><span>Strategy</span><span style={menuNote}>GATED</span></div>
                      <div onClick={() => setHint(GATE_NOTE.library)} style={menuOff} title={GATE_NOTE.library}><span>Library</span><span style={menuNote}>GATED</span></div>
                      <div onClick={() => setHint(GATE_NOTE.builtinPack)} style={menuOff} title={GATE_NOTE.builtinPack}><span>Built-in…</span><span style={menuNote}>GATED</span></div>
                    </div>
                  )}
                </div>
                <div style={menuHead}>Recently used</div>
                {recent.length > 0 ? recent.map((s) => (
                  <button key={s.id} onClick={() => { onPickScript(s); setMenuOpen(false); }} style={menuRow}><span>{s.name}</span></button>
                )) : <div style={menuOff}><span>Chưa có</span></div>}
                <div style={menuHead}>Open script…</div>
                {all.length > 0 ? all.map((s) => (
                  <button key={s.id} onClick={() => { onPickScript(s); setMenuOpen(false); }} style={menuRow}><span>{s.name}</span><span style={kbdStyle}>{s.lang === 'pine' ? 'Pine' : 'Oscript'}</span></button>
                )) : <div style={menuOff}><span>Chưa lưu script nào</span></div>}
              </div>
            </>
          )}
        </div>
        <button
          onClick={() => onApply(source)}
          style={{ fontSize: 12, fontWeight: 700, cursor: 'pointer', padding: '6px 12px', borderRadius: 6, border: 'none', background: 'var(--primary, #fcd535)', color: '#0b0e11' }}
        >
          ▷ Add to chart
        </button>
        <button onClick={save} style={{ fontSize: 12, cursor: 'pointer', padding: '6px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit' }}>
          Save
        </button>
        <button onClick={() => setHint('Publish script chua ho tro — khong co backend feed.')} title="Publish script chưa hỗ trợ — không có backend feed" style={{ fontSize: 12, cursor: 'pointer', padding: '6px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'var(--text-muted, #707a8a)' }}>
          Publish script <span style={{ fontSize: 10, border: '1px solid currentColor', borderRadius: 4, padding: '0 4px', marginLeft: 4 }}>GATED</span>
        </button>
        <button onClick={() => setSettingsOpen(true)} title="Editor settings" style={{ fontSize: 12, cursor: 'pointer', padding: '6px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit' }}>
          ⚙
        </button>
        <div style={{ position: 'relative' }}>
          <button onClick={() => setMoreOpen((o) => !o)} title="More" style={{ fontSize: 12, cursor: 'pointer', padding: '6px 10px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit' }}>
            ⋯
          </button>
          {moreOpen && (
            <>
              <div onClick={() => setMoreOpen(false)} style={{ position: 'fixed', inset: 0, zIndex: 60, background: 'transparent' }} />
              <div style={{ position: 'absolute', top: 'calc(100% + 4px)', right: 0, zIndex: 70, minWidth: 230, background: 'var(--surface-card-dark, #1e2329)', border: '1px solid var(--hairline-on-dark, #2b3139)', borderRadius: 8, padding: 4, boxShadow: '0 8px 24px rgba(0,0,0,0.5)' }}>
                <button onClick={() => { setMoreOpen(false); setSettingsOpen(true); }} style={menuRow}><span>Editor settings…</span></button>
                <div style={menuHead}>Open editor</div>
                <div style={menuOff} title="New window chưa hỗ trợ — editor single-window"><span>New window</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="New tab chưa hỗ trợ — editor single-window"><span>New tab</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuHead}>Developer tools</div>
                <div style={menuOff} title="Profiler chưa hỗ trợ — không có profiler backend"><span>Profiler mode</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="Pine logs chưa hỗ trợ — log compile hiện ở vùng lỗi editor"><span>Pine logs</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="Command Palette chưa hỗ trợ"><span>Command Palette</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="Release notes chưa hỗ trợ — chưa có feed phát hành"><span>Release notes</span><span style={menuNote}>chưa hỗ trợ</span></div>
                <div style={menuOff} title="Help chưa hỗ trợ"><span>Help</span><span style={menuNote}>chưa hỗ trợ</span></div>
              </div>
            </>
          )}
        </div>
      </div>
      {/* Body */}
      <div style={{ padding: '0 12px 12px', flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}>
        <textarea
          value={source}
          onChange={(e) => { setSource(e.target.value); setErr(null); }}
          onKeyDown={(e) => { if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') { e.preventDefault(); save(); } }}
          spellCheck={false}
          style={{ width: '100%', flex: 1, minHeight: 140, fontFamily: 'monospace', fontSize: 12, padding: 8, borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'var(--canvas-dark, #0b0e11)', color: 'inherit', boxSizing: 'border-box', whiteSpace: wordWrap ? 'pre-wrap' : 'pre', overflowX: 'auto' }}
        />
        {err && <pre style={{ color: 'var(--trading-down)', fontSize: 12, whiteSpace: 'pre-wrap', marginTop: 8 }}>{err}</pre>}
        {error && <pre style={{ color: 'var(--trading-down)', fontSize: 12, whiteSpace: 'pre-wrap', marginTop: 8 }}>{error}</pre>}
        {hint && <p style={{ fontSize: 12, color: 'var(--primary, #fcd535)', marginTop: 8 }}>{hint}</p>}
        <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
          {templates.map((tpl) => (
            <button key={tpl.label} onClick={() => setSource(tpl.src)} style={{ fontSize: 12, cursor: 'pointer' }}>
              {tpl.label}
            </button>
          ))}
        </div>
      </div>
      {/* Settings dialog */}
      {settingsOpen && (
        <div
          onClick={(e) => { e.stopPropagation(); setSettingsOpen(false); }}
          style={{
            position: 'fixed', inset: 0, zIndex: 60, backgroundColor: 'rgba(0,0,0,0.6)',
            display: 'flex', alignItems: 'center', justifyContent: 'center',
          }}
        >
          <div
            onClick={(e) => e.stopPropagation()}
            style={{
              width: 480, maxWidth: '96vw', display: 'flex', flexDirection: 'column',
              backgroundColor: 'var(--surface-card-dark, #1e2329)', borderRadius: 12, overflow: 'hidden',
              border: '1px solid var(--hairline-on-dark, #2b3139)',
            }}
          >
            <div style={{ padding: '14px 16px', borderBottom: '1px solid var(--hairline-on-dark, #2b3139)', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontSize: 14, fontWeight: 700 }}>Editor settings</span>
              <button onClick={() => setSettingsOpen(false)} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-muted, #707a8a)', fontSize: 18 }}>✕</button>
            </div>
            <div style={{ padding: 16, display: 'flex', flexDirection: 'column', gap: 16 }}>
              <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13, cursor: 'pointer' }}>
                <input
                  type="checkbox"
                  checked={wordWrap}
                  onChange={(e) => {
                    setWordWrap(e.target.checked);
                    try { localStorage.setItem('fcom_editor_wordwrap', e.target.checked.toString()); } catch { /* storage khóa */ }
                  }}
                />
                <span>Word wrap</span>
              </label>
              <div style={{ fontSize: 11, color: 'var(--text-muted, #707a8a)', paddingTop: 4 }}>
                Các tùy chọn dưới đây chưa được hỗ trợ trong phiên bản này.
              </div>
              <div style={{ display: 'flex', flexDirection: 'column', gap: 6, fontSize: 12 }}>
                {['Minimap', 'Suggestions', 'Inlay hints', 'Diff editor', 'Version history', 'Publish', 'Copy', 'Rename', 'Move', 'New window/tab', 'Profiler', 'Logs', 'Help'].map((item) => (
                  <label key={item} style={{ display: 'flex', alignItems: 'center', gap: 8, cursor: 'not-allowed', opacity: 0.5 }}>
                    <input type="checkbox" disabled />
                    <span>{item}</span>
                    <span style={{ marginLeft: 'auto', fontSize: 10, color: 'var(--text-muted, #707a8a)' }}>chưa hỗ trợ</span>
                  </label>
                ))}
              </div>
              <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end', marginTop: 8 }}>
                <button onClick={() => { setWordWrap(false); try { localStorage.setItem('fcom_editor_wordwrap', 'false'); } catch { /* storage khóa */ } }} style={{ fontSize: 12, padding: '6px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit', cursor: 'pointer' }}>Reset</button>
                <button onClick={() => setSettingsOpen(false)} style={{ fontSize: 12, padding: '6px 12px', borderRadius: 6, border: '1px solid var(--hairline-on-dark, #2b3139)', background: 'transparent', color: 'inherit', cursor: 'pointer' }}>Cancel</button>
                <button onClick={() => setSettingsOpen(false)} style={{ fontSize: 12, padding: '6px 12px', borderRadius: 6, border: 'none', background: 'var(--primary, #fcd535)', color: '#0b0e11', fontWeight: 700, cursor: 'pointer' }}>Ok</button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
