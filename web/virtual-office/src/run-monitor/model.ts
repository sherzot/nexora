export type RunState = 'Created' | 'Queued' | 'Running' | 'Finished';
export type Outcome = 'Succeeded' | 'Failed' | 'Cancelled' | 'TimedOut' | 'Indeterminate';
export type Effect = 'not_sent' | 'may_have_run' | 'response_observed';
export interface Run {
  parent_run: string;
  child_run: string;
  state: RunState;
  outcome: Outcome | null;
  effect: Effect;
  input_tokens: number | null;
  output_tokens: number | null;
  text: string;
  observed_at: string;
}
export const object = (value: unknown): value is Record<string, unknown> =>
  value !== null && typeof value === 'object' && !Array.isArray(value);
export const exactKeys = (value: Record<string, unknown>, names: readonly string[]) =>
  Object.keys(value).length === names.length && names.every((name) => Object.hasOwn(value, name));
export function instant(value: unknown): value is string {
  if (typeof value !== 'string' || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?Z$/.test(value)) return false;
  const date = new Date(value);
  return Number.isFinite(date.getTime()) && date.toISOString().slice(0, 19) === value.slice(0, 19);
}
const runID = (value: unknown): value is string => typeof value === 'string' &&
  /^run_[a-f0-9]{32}$/.test(value) && value !== `run_${'0'.repeat(32)}`;
const usage = (value: unknown): value is number | null => value === null ||
  (typeof value === 'number' && Number.isSafeInteger(value) && value >= 0);
const state = (value: unknown): value is RunState =>
  value === 'Created' || value === 'Queued' || value === 'Running' || value === 'Finished';
const outcome = (value: unknown): value is Outcome | null => value === null ||
  value === 'Succeeded' || value === 'Failed' || value === 'Cancelled' || value === 'TimedOut' || value === 'Indeterminate';
const effect = (value: unknown): value is Effect =>
  value === 'not_sent' || value === 'may_have_run' || value === 'response_observed';
export function decodeRun(value: unknown): Run {
  if (!object(value) || !exactKeys(value, ['version', 'code', 'run']) || value.version !== 1 || value.code !== 'OK' || !object(value.run)) throw Error('INVALID');
  const data = value.run;
  if (!exactKeys(data, ['parent_run', 'child_run', 'state', 'outcome', 'effect', 'input_tokens', 'output_tokens', 'text', 'observed_at']) ||
      !runID(data.parent_run) || !runID(data.child_run) || data.parent_run === data.child_run ||
      !state(data.state) || !outcome(data.outcome) || !effect(data.effect) ||
      !usage(data.input_tokens) || !usage(data.output_tokens) || typeof data.text !== 'string' ||
      new TextEncoder().encode(data.text).length > 16384 || !instant(data.observed_at)) throw Error('INVALID');
  if ((data.state === 'Finished') !== (data.outcome !== null) ||
      ((data.state === 'Created' || data.state === 'Queued') && data.effect !== 'not_sent') ||
      (data.state === 'Running' && data.effect !== 'may_have_run')) throw Error('INVALID');
  if (data.outcome === 'Succeeded' && (data.effect !== 'response_observed' || !data.text ||
      data.input_tokens === null || data.output_tokens === null || data.output_tokens > 256)) throw Error('INVALID');
  if (data.outcome !== 'Succeeded' && data.text !== '') throw Error('INVALID');
  return {
    parent_run: data.parent_run, child_run: data.child_run, state: data.state,
    outcome: data.outcome, effect: data.effect, input_tokens: data.input_tokens,
    output_tokens: data.output_tokens, text: data.text, observed_at: data.observed_at,
  };
}

// Bound depth and reject duplicate keys before JSON.parse can discard them.
export function strictJSON(text: string): unknown {
  let cursor = 0;
  const space = () => { while (/\s/.test(text[cursor] ?? '') && cursor < text.length) cursor++; };
  const string = (): string => {
    const start = cursor++;
    while (cursor < text.length) {
      const char = text[cursor++];
      if (char === '\\') cursor++;
      else if (char === '"') return JSON.parse(text.slice(start, cursor));
    }
    throw Error('INVALID');
  };
  const value = (depth: number): void => {
    if (depth > 16) throw Error('INVALID');
    space();
    if (text[cursor] === '{') {
      cursor++; space(); const seen = new Set<string>();
      if (text[cursor] === '}') { cursor++; return; }
      for (;;) {
        space(); if (text[cursor] !== '"') throw Error('INVALID');
        const key = string(); if (seen.has(key)) throw Error('INVALID'); seen.add(key);
        space(); if (text[cursor++] !== ':') throw Error('INVALID'); value(depth + 1); space();
        const delimiter = text[cursor++]; if (delimiter === '}') return;
        if (delimiter !== ',') throw Error('INVALID');
      }
    }
    if (text[cursor] === '[') {
      cursor++; space(); if (text[cursor] === ']') { cursor++; return; }
      for (;;) {
        value(depth + 1); space(); const delimiter = text[cursor++];
        if (delimiter === ']') return; if (delimiter !== ',') throw Error('INVALID');
      }
    }
    if (text[cursor] === '"') { string(); return; }
    const literal = /^(?:true|false|null|-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?)/.exec(text.slice(cursor));
    if (!literal) throw Error('INVALID'); cursor += literal[0].length;
  };
  value(0); space(); if (cursor !== text.length) throw Error('INVALID');
  return JSON.parse(text);
}
