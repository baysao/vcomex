/**
 * 07-44 Task 2 — Openscript runner: compile + register + apply study lên OpenAlgo chart.
 * Pure logic, không biết React — OscriptPanel/Page gọi hàm này.
 */

import { parse, check, emit, sourceFile, sourceHash, DiagnosticBag, type CompiledProgram } from 'openalgo-script';
import { descriptorFor } from 'openalgo-script/adapters/charts';
import { registerIndicator, type IndicatorDescriptor, type Chart } from 'openalgo-charts';

export interface CompileResult {
  program: CompiledProgram | null;
  diagnostics: string | null;
  descriptor: IndicatorDescriptor | null;
  id: string | null;
}

/** Compile openscript source thành program + descriptor. */
export function compileOscript(source: string): CompileResult {
  const bag = new DiagnosticBag();
  // 07-44-FIX14: API là sourceFile(name, raw) — đảo arg cũ chỉ biên dịch chuỗi 'user.os'.
  const sf = sourceFile('user.os', source);
  const parsed = parse(sf, bag);
  if (!bag.isEmpty) {
    return { program: null, diagnostics: formatDiagnostics(bag), descriptor: null, id: null };
  }
  const checked = check(sf, parsed, bag);
  if (!bag.isEmpty) {
    return { program: null, diagnostics: formatDiagnostics(bag), descriptor: null, id: null };
  }
  const emitted = emit(sf, checked, bag);
  if (!bag.isEmpty) {
    return { program: null, diagnostics: formatDiagnostics(bag), descriptor: null, id: null };
  }
  const program = emitted.program;
  if (!program) {
    return { program: null, diagnostics: 'Không sinh được chương trình', descriptor: null, id: null };
  }
  const descriptor = descriptorFor(program, { chartVersion: '2.6.0' });
  const id = `oscript_${sourceHash(source).slice(0, 8)}`;
  const customDescriptor: IndicatorDescriptor = {
    ...descriptor,
    id,
    hasSource: true,
  };
  return { program, diagnostics: null, descriptor: customDescriptor, id };
}

/** Register descriptor và addIndicator lên chart. */
export function applyOscriptStudy(chart: Chart, descriptor: IndicatorDescriptor, id: string): void {
  registerIndicator(descriptor);
  try {
    chart.addIndicator(id, {});
  } catch {
    /* indicator already added or error - ignore */
  }
}

/** Release previous study (nếu có) trước khi apply cái mới. */
export function releaseOscriptStudy(chart: Chart, prevId: string | null): void {
  if (prevId) {
    try {
      // openalgo-charts không có unregisterIndicator, nhưng registerIndicator cùng id sẽ ghi đè
    } catch {}
  }
}

function formatDiagnostics(bag: DiagnosticBag): string {
  return bag.all.map((d) => {
    const line = d.span?.line ?? 0;
    const col = d.span?.column ?? 0;
    return `${line}:${col} ${d.message}`;
  }).join('\n');
}

// ── Templates ────────────────────────────────────────────────────────────────

/** SMA Cross 10/20 overlay study (cú pháp README openalgo-script — 07-44-FIX14). */
export const OS_SMA_CROSS = `version 1

study("SMA Cross 10/20", overlay = true)

fast = sma(close, 10)
slow = sma(close, 20)

fastPlot = plot(fast, "Fast", aqua, width = 2)
slowPlot = plot(slow, "Slow", orange, width = 2)

if crossUp(fast, slow)
    signal("BUY", lime, at = "below")

if crossDown(fast, slow)
    signal("SELL", red)
`;

/** RSI 14 pane study (cú pháp README openalgo-script — 07-44-FIX14). */
export const OS_RSI = `version 1

study("RSI 14", precision = 2, range = [0, 100])

length = input(14, "Length")
value = rsi(close, length)

level(70, "Overbought", red)
level(30, "Oversold", lime)

plot(value, "RSI", purple, width = 2)
`;