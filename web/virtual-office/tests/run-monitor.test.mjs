import assert from 'node:assert/strict';
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { pathToFileURL } from 'node:url';
import ts from 'typescript';

const root = resolve(import.meta.dirname, '..');
const output = resolve(root, '.verification', `run-monitor-unit-${Date.now()}`);
mkdirSync(output, { recursive: true });
for (const name of ['model', 'client']) {
  const source = readFileSync(resolve(root, 'src/run-monitor', `${name}.ts`), 'utf8');
  const compiled = ts.transpileModule(source, { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ES2022 } }).outputText.replace("'./model'", "'./model.mjs'");
  writeFileSync(resolve(output, `${name}.mjs`), compiled);
}
const { decodeRun, strictJSON } = await import(pathToFileURL(resolve(output, 'model.mjs')).href);
const { pair, read } = await import(pathToFileURL(resolve(output, 'client.mjs')).href);
const base = { version: 1, code: 'OK', run: {
  parent_run: `run_${'1'.repeat(32)}`, child_run: `run_${'2'.repeat(32)}`, state: 'Finished',
  outcome: 'Succeeded', effect: 'response_observed', input_tokens: 39, output_tokens: 7,
  text: 'NEXORA_R1_READY', observed_at: new Date().toISOString(),
} };
let cases = 0;
const check = (name, fn) => { fn(); cases++; };
check('known successful observation', () => assert.equal(decodeRun(base).text, 'NEXORA_R1_READY'));
for (const [name, change] of [
  ['wrong version', v => { v.version = 2; }],
  ['extra target', v => { v.target = 'foreign'; }],
  ['array state coercion', v => { v.run.state = ['Finished']; }],
  ['identity collision', v => { v.run.child_run = v.run.parent_run; }],
  ['zero ID', v => { v.run.parent_run = `run_${'0'.repeat(32)}`; }],
  ['negative usage', v => { v.run.input_tokens = -1; }],
  ['unsafe usage', v => { v.run.input_tokens = Number.MAX_SAFE_INTEGER + 1; }],
  ['missing successful usage', v => { v.run.output_tokens = null; }],
  ['over output allowance', v => { v.run.output_tokens = 257; }],
  ['fabricated outcome', v => { v.run.outcome = null; }],
  ['oversized text', v => { v.run.text = 'x'.repeat(16385); }],
  ['bad timestamp', v => { v.run.observed_at = '2026-02-30T12:00:00Z'; }],
  ['unexpected token', v => { v.run.token = 'private'; }],
]) check(name, () => { const value = structuredClone(base); change(value); assert.throws(() => decodeRun(value)); });
check('unknown usage stays null', () => {
  const value = structuredClone(base); Object.assign(value.run, { outcome: 'Indeterminate', effect: 'may_have_run', text: '', input_tokens: null, output_tokens: null });
  assert.equal(decodeRun(value).input_tokens, null);
});
for (const text of ['{"code":1,"code":2}', '{"x":{"a":1,"a":2}}', '{"a":1,"\\u0061":2}', '[[[[[[[[[[[[[[[[[[0]]]]]]]]]]]]]]]]]]', '{} trailing']) check('strict JSON denial', () => assert.throws(() => strictJSON(text)));
check('valid nested JSON', () => assert.deepEqual(strictJSON('{"a":[1,true,null,"\\\""]}'), { a: [1, true, null, '"'] }));
const original = globalThis.fetch;
let last;
globalThis.fetch = async (path, options) => {
  last = { path, options };
  return new Response(JSON.stringify(base), { headers: { 'Content-Type': 'application/json' } });
};
try {
  assert.equal((await read('3'.repeat(64))).text, 'NEXORA_R1_READY');
  assert.equal(last.options.headers.Authorization, `Bearer ${'3'.repeat(64)}`);
  assert.equal(last.options.headers['X-Nexora-Monitor'], '1');
  assert.equal(last.options.credentials, 'omit'); assert.equal(last.options.cache, 'no-store'); assert.equal(last.options.redirect, 'error'); cases++;
  globalThis.fetch = async () => new Response(JSON.stringify({ version: 1, code: 'DENIED', run: null }), { status: 403, headers: { 'Content-Type': 'application/json' } });
  await assert.rejects(read('3'.repeat(64)), /DENIED/); cases++;
  globalThis.fetch = async () => new Response('{"version":1,"version":1,"code":"OK","run":null}', { headers: { 'Content-Type': 'application/json' } });
  await assert.rejects(read('3'.repeat(64))); cases++;
  globalThis.fetch = async () => new Response('x'.repeat(32769), { headers: { 'Content-Type': 'application/json' } });
  await assert.rejects(read('3'.repeat(64)), /INVALID/); cases++;
  globalThis.fetch = async () => new Response(JSON.stringify({ version: 1, code: 'PAIRED', session_token: '4'.repeat(64), expires_at: new Date(Date.now() + 300000).toISOString() }), { headers: { 'Content-Type': 'application/json' } });
  const session = await pair('5'.repeat(64)); assert.equal(session.token, '4'.repeat(64)); cases++;
  globalThis.fetch = async () => new Response(JSON.stringify({ version: 1, code: 'PAIRED', session_token: '4'.repeat(64), expires_at: new Date(Date.now() + 600000).toISOString() }), { headers: { 'Content-Type': 'application/json' } });
  await assert.rejects(pair('5'.repeat(64)), /INVALID/); cases++;
} finally { globalThis.fetch = original; }
writeFileSync(resolve(output, 'result.json'), JSON.stringify({ status: 'PASS', cases, scope: 'isolated DTO/client tests; injected fetch, no actual owner or model' }, null, 2));
console.log(`PASS ${cases} Run Monitor DTO/client cases`);
