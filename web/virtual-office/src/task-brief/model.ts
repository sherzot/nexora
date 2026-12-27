export interface Criterion { id: string; criterion: string; verification: string }
export interface Brief {
  schemaVersion: 1; title: string; objective: string; inScope: string[];
  outOfScope: string[]; acceptance: Criterion[]; constraints: string[];
}
export const byteLimit = 64 * 1024;
export const emptyBrief = (): Brief => ({ schemaVersion: 1, title: '', objective: '', inScope: [''], outOfScope: [''], acceptance: [{ id: 'AC-01', criterion: '', verification: '' }], constraints: [] });
const object = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null && !Array.isArray(v);
const keys = (v: Record<string, unknown>, expected: string[]) => Object.keys(v).length === expected.length && expected.every(k => Object.hasOwn(v, k));
function text(v: unknown, max: number, field: string): asserts v is string {
  if (typeof v !== 'string' || !v.trim() || [...v].length > max || /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u.test(v)) throw Error(`${field}: enter 1–${max} Unicode characters (not only whitespace).`);
}
function list(v: unknown, min: number, field: string): asserts v is string[] {
  if (!Array.isArray(v) || v.length < min || v.length > 20) throw Error(`${field}: use ${min}–20 items.`);
  v.forEach((item, i) => text(item, 500, `${field} item ${i + 1}`));
}
export function validateBrief(v: unknown): Brief {
  if (!object(v) || !keys(v, ['schemaVersion', 'title', 'objective', 'inScope', 'outOfScope', 'acceptance', 'constraints']) || v.schemaVersion !== 1) throw Error('Document: expected exact Task Brief version 1 fields.');
  text(v.title, 160, 'Title'); text(v.objective, 4000, 'Objective');
  list(v.inScope, 1, 'In scope'); list(v.outOfScope, 1, 'Out of scope'); list(v.constraints, 0, 'Constraints');
  if (!Array.isArray(v.acceptance) || v.acceptance.length < 1 || v.acceptance.length > 20) throw Error('Acceptance: use 1–20 criteria.');
  const seen = new Set<string>();
  const acceptance = v.acceptance.map((a: unknown): Criterion => {
    if (!object(a) || !keys(a, ['id', 'criterion', 'verification']) || typeof a.id !== 'string' || !/^AC-(0[1-9]|1[0-9]|20)$/.test(a.id) || seen.has(a.id)) throw Error('Acceptance: use unique IDs AC-01 through AC-20 and exact criterion/verification fields.');
    seen.add(a.id); text(a.criterion, 500, `${a.id} criterion`); text(a.verification, 500, `${a.id} verification`);
    return { id: a.id, criterion: a.criterion, verification: a.verification };
  });
  const result: Brief = { schemaVersion: 1, title: v.title, objective: v.objective, inScope: [...v.inScope], outOfScope: [...v.outOfScope], acceptance, constraints: [...v.constraints] };
  if (new TextEncoder().encode(JSON.stringify(result, null, 2) + '\n').length > byteLimit) throw Error('Document: exported JSON must fit within 64 KiB.');
  return result;
}
export const exportBrief = (v: unknown) => JSON.stringify(validateBrief(v), null, 2) + '\n';

// Schema-local JSON parser: bounded input/depth and duplicate decoded keys reject
// before JSON.parse can silently discard information. No executable evaluation.
export function strictJSON(source: string, maxDepth = 4): unknown {
  let i = 0;
  const space = () => { while (/[\x20\t\r\n]/.test(source[i] ?? '') && i < source.length) i++; };
  const string = (): string => {
    const match = /^"(?:[^"\\\x00-\x1f]|\\(?:["\\/bfnrt]|u[0-9a-fA-F]{4}))*"/.exec(source.slice(i));
    if (!match) throw Error('JSON: invalid string.');
    i += match[0].length; return JSON.parse(match[0]) as string;
  };
  const value = (depth: number): void => {
    if (depth > maxDepth) throw Error('JSON: nesting exceeds Task Brief structure.');
    space(); const c = source[i];
    if (c === '"') { string(); return; }
    if (c === '{' || c === '[') {
      const obj = c === '{'; const end = obj ? '}' : ']'; const seen = new Set<string>(); i++; space();
      if (source[i] === end) { i++; return; }
      for (;;) {
        if (obj) { space(); const key = string(); if (seen.has(key)) throw Error('JSON: duplicate key.'); seen.add(key); space(); if (source[i++] !== ':') throw Error('JSON: expected colon.'); }
        value(depth + 1); space(); if (source[i] === end) { i++; return; }
        if (source[i++] !== ',') throw Error('JSON: expected comma.');
      }
    }
    const match = /^(?:true|false|null|-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?)/.exec(source.slice(i));
    if (!match) throw Error('JSON: invalid value.'); i += match[0].length;
  };
  value(0); space(); if (i !== source.length) throw Error('JSON: trailing data.');
  return JSON.parse(source);
}
export function importBrief(bytes: Uint8Array): Brief {
  if (bytes.byteLength > byteLimit) throw Error('Import: file exceeds 64 KiB.');
  let source: string;
  try { source = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(bytes); }
  catch { throw Error('Import: file must be valid UTF-8.'); }
  return validateBrief(strictJSON(source));
}
