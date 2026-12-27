import assert from 'node:assert/strict';
import { test } from 'node:test';
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import ts from 'typescript';
const transpile = file => ts.transpileModule(readFileSync(new URL(file, import.meta.url),'utf8'),{compilerOptions:{target:ts.ScriptTarget.ES2022,module:ts.ModuleKind.ES2022}}).outputText;
const url = code => 'data:text/javascript;base64,'+Buffer.from(code).toString('base64');
const modelURL = url(transpile('../src/task-brief/model.ts'));
const { exportBrief } = await import(modelURL);
const { importPlan } = await import(url(transpile('../src/task-brief/plan.ts').replace("'./model'",JSON.stringify(modelURL))));
const brief = {schemaVersion:1,title:'Plan',objective:'Build keyboard form',inScope:['Form'],outOfScope:['Execution'],acceptance:[{id:'AC-01',criterion:'Keyboard usable',verification:'Keyboard test'}],constraints:[]};
const make = () => { const canonical=exportBrief(brief);return {envelopeVersion:1,sourceBrief:structuredClone(brief),sourceBriefCanonical:canonical,sourceBriefSha256:createHash('sha256').update(canonical).digest('hex'),plan:{schemaVersion:1,summary:'Implement form',steps:[{id:'S01',goal:'Build',role:'frontend',deliverable:'Form',dependsOn:[],acceptanceIDs:['AC-01'],verification:'Keyboard test'}],assumptions:[],openQuestions:[],risks:[]},provenance:{model:'qwen2.5-coder:1.5b',manifestDigest:'d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668',promptVersion:'plan-m1-prompt/1',promptSha256:'a'.repeat(64),schemaVersion:'plan-m1-plan/1',schemaSha256:'b'.repeat(64),sourceTreeSha256:'c'.repeat(64),slot:'D01',inputTokens:100,outputTokens:100},disposition:{completion:'proposed',effect:'response_observed'}};};
const bytes = value => new TextEncoder().encode(JSON.stringify(value));
test('valid proposed package round trips without source mutation',async()=>{const v=make();assert.deepEqual(await importPlan(bytes(v),brief),v);});
for(const [name,change]of [
 ['stale full source',v=>v.sourceBrief.objective='Changed'],['canonical whitespace',v=>v.sourceBriefCanonical+=' '],['digest only substitution',v=>v.sourceBriefSha256='0'.repeat(64)],['cycle',v=>v.plan.steps[0].dependsOn=['S01']],['unknown acceptance',v=>v.plan.steps[0].acceptanceIDs=['AC-02']],['coverage missing',v=>v.plan.steps[0].acceptanceIDs=[]],['extra executable field',v=>v.plan.steps[0].command='sh'],['role',v=>v.plan.steps[0].role='executor'],['negative usage',v=>v.provenance.inputTokens=-1],['unknown usage',v=>v.provenance.outputTokens=null],['over usage',v=>v.provenance.outputTokens=2049],['approval',v=>v.disposition.completion='approved'],['model substitution',v=>v.provenance.model='other'],['unknown slot',v=>v.provenance.slot='D02'],['lone surrogate',v=>v.plan.summary='\ud800'],
])test(`reject ${name}`,async()=>{const v=make();change(v);await assert.rejects(importPlan(bytes(v),brief));});
test('duplicate keys reject before overwrite',async()=>{const raw=JSON.stringify(make()).replace('"envelopeVersion":1','"envelopeVersion":1,"envelopeVersion":1');await assert.rejects(importPlan(new TextEncoder().encode(raw),brief));});
test('invalid UTF8 and oversized file reject',async()=>{await assert.rejects(importPlan(new Uint8Array([255]),brief));await assert.rejects(importPlan(new Uint8Array(96*1024+1),brief));});
