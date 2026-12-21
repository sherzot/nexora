import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import ts from 'typescript';
const code = ts.transpileModule(readFileSync(new URL('../src/task-brief/model.ts', import.meta.url), 'utf8'), { compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ES2022 } }).outputText;
const { importBrief, exportBrief, validateBrief, emptyBrief } = await import('data:text/javascript;base64,' + Buffer.from(code).toString('base64'));
const encode = value => new TextEncoder().encode(typeof value === 'string' ? value : JSON.stringify(value));
const good = () => ({ schemaVersion: 1, title: 'O‘zbek 日本語 Русский', objective: 'Build a keyboard-accessible brief\nLiteral <script>alert(1)</script>', inScope: ['Editor'], outOfScope: ['Execution'], acceptance: [{ id: 'AC-01', criterion: 'Preserve literal text', verification: 'Export and compare bytes' }], constraints: [] });
test('Unicode, line breaks and markup round trip deterministically without aliases', () => {
 const a = good();const b = importBrief(encode(a)); assert.deepEqual(b,a); assert.equal(exportBrief(b),exportBrief(importBrief(encode(exportBrief(b)))));b.inScope.push('New');assert.equal(a.inScope.length,1);
});
test('empty draft does not validate', () => assert.throws(() => validateBrief(emptyBrief()), /Title/));
for (const [name, mutate] of [
 ['missing title', a => delete a.title], ['extra key', a => a.owner='root'], ['version',a=>a.schemaVersion=2], ['array object',a=>a.acceptance[0]=[]],
 ['whitespace',a=>a.objective=' \n'], ['long title',a=>a.title='x'.repeat(161)], ['long objective',a=>a.objective='x'.repeat(4001)],
 ['wrong type',a=>a.inScope='one'], ['empty scope',a=>a.inScope=[]], ['blank scope',a=>a.inScope=['']], ['long item',a=>a.constraints=['x'.repeat(501)]],
 ['too many items',a=>a.inScope=Array(21).fill('x')], ['no criteria',a=>a.acceptance=[]], ['too many criteria',a=>a.acceptance=Array(21).fill(a.acceptance[0])],
 ['duplicate ID',a=>a.acceptance.push({...a.acceptance[0]})], ['bad ID',a=>a.acceptance[0].id='AC-21'], ['empty criterion',a=>a.acceptance[0].criterion=''],
 ['long verification',a=>a.acceptance[0].verification='x'.repeat(501)], ['criterion extra',a=>a.acceptance[0].token='secret'], ['lone surrogate',a=>a.title='\ud800'],
]) test(`reject ${name}`,()=>{const a=good();mutate(a);assert.throws(()=>importBrief(encode(a)));});
for(const [name,value] of [
 ['duplicate keys','{"title":"a","title":"b"}'], ['escaped duplicate','{"title":"a","ti\\u0074le":"b"}'],
 ['nested duplicate','{"acceptance":[{"id":"AC-01","id":"AC-02"}]}'], ['trailing',JSON.stringify(good())+' null'],
 ['trailing comma','{"schemaVersion":1,}'], ['invalid escape','"\\q"'], ['deep', '['.repeat(10)+'0'+']'.repeat(10)],
 ['non JSON whitespace','\u00a0'+JSON.stringify(good())], ['BOM','\ufeff'+JSON.stringify(good())], ['oversize',' '.repeat(65537)],
]) test(`reject JSON ${name}`,()=>assert.throws(()=>importBrief(encode(value))));
test('invalid UTF-8 rejects rather than replacing characters',()=>assert.throws(()=>importBrief(new Uint8Array([0xc3,0x28])),/UTF-8/));
test('code point bounds allow astral characters',()=>{const a=good();a.title='😀'.repeat(160);assert.equal(validateBrief(a).title,a.title);a.title+='😀';assert.throws(()=>validateBrief(a));});
test('export byte size rejects valid fields whose combined encoding is oversized',()=>{const a=good();a.inScope=Array(20).fill('😀'.repeat(500));a.outOfScope=Array(20).fill('😀'.repeat(500));assert.throws(()=>exportBrief(a),/64 KiB/);});
