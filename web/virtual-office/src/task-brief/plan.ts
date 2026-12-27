import { exportBrief, strictJSON, validateBrief, type Brief } from './model';
export interface Step {
    id: string;
    goal: string;
    role: string;
    deliverable: string;
    dependsOn: string[];
    acceptanceIDs: string[];
    verification: string;
}
export interface Plan {
    schemaVersion: 1;
    summary: string;
    steps: Step[];
    assumptions: string[];
    openQuestions: string[];
    risks: string[];
}
export interface Envelope {
    envelopeVersion: 1;
    sourceBrief: Brief;
    sourceBriefCanonical: string;
    sourceBriefSha256: string;
    plan: Plan;
    provenance: Record<string, string | number>;
    disposition: {
        completion: 'proposed';
        effect: 'response_observed';
    };
}
const obj = (v: unknown): v is Record<string, unknown> => !!v && typeof v === 'object' && !Array.isArray(v);
function exact(v: unknown, names: string[]): asserts v is Record<string, unknown> { if (!obj(v) || Object.keys(v).length !== names.length || !names.every(k => Object.hasOwn(v, k)))
    throw Error('Plan: unexpected fields.'); }
function text(v: unknown, max: number): asserts v is string { if (typeof v !== 'string' || !v.trim() || [...v].length > max || /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/u.test(v))
    throw Error('Plan: invalid text.'); }
function strings(v: unknown, max: number): asserts v is string[] { if (!Array.isArray(v) || v.length > max)
    throw Error('Plan: invalid list.'); v.forEach(x => text(x, 300)); }
export function validatePlan(v: unknown, brief: Brief): Plan {
    exact(v, ['schemaVersion', 'summary', 'steps', 'assumptions', 'openQuestions', 'risks']);
    if (v.schemaVersion !== 1)
        throw Error('Plan: unknown version.');
    text(v.summary, 500);
    if (!Array.isArray(v.steps) || v.steps.length < 1 || v.steps.length > 8)
        throw Error('Plan: expected 1–8 steps.');
    const earlier = new Set<string>();
    const covered = new Set<string>();
    const allowed = new Set(brief.acceptance.map(a => a.id));
    const steps: Step[] = v.steps.map((s: unknown, index: number) => { exact(s, ['id', 'goal', 'role', 'deliverable', 'dependsOn', 'acceptanceIDs', 'verification']); if (s.id !== `S${String(index + 1).padStart(2, '0')}`)
        throw Error('Plan: sequential IDs required.'); text(s.goal, 300); text(s.deliverable, 300); text(s.verification, 300); if (typeof s.role !== 'string' || !['planner', 'architect', 'frontend', 'backend', 'qa', 'security'].includes(s.role))
        throw Error('Plan: invalid role.'); strings(s.dependsOn, 7); strings(s.acceptanceIDs, 20); if (new Set(s.dependsOn).size !== s.dependsOn.length || s.dependsOn.some(id => !earlier.has(id)))
        throw Error('Plan: invalid dependency DAG.'); if (!s.acceptanceIDs.length || new Set(s.acceptanceIDs).size !== s.acceptanceIDs.length || s.acceptanceIDs.some(id => !allowed.has(id)))
        throw Error('Plan: invalid acceptance references.'); s.acceptanceIDs.forEach(id => covered.add(id)); earlier.add(s.id); return { id: s.id, goal: s.goal, role: s.role, deliverable: s.deliverable, dependsOn: [...s.dependsOn], acceptanceIDs: [...s.acceptanceIDs], verification: s.verification }; });
    if (covered.size !== allowed.size)
        throw Error('Plan: incomplete acceptance coverage.');
    strings(v.assumptions, 8);
    strings(v.openQuestions, 8);
    strings(v.risks, 8);
    return { schemaVersion: 1, summary: v.summary, steps, assumptions: [...v.assumptions], openQuestions: [...v.openQuestions], risks: [...v.risks] };
}
export async function importPlan(bytes: Uint8Array, current: Brief): Promise<Envelope> {
    if (bytes.byteLength > 96 * 1024)
        throw Error('Plan: file exceeds 96 KiB.');
    const raw = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(bytes);
    const v: unknown = strictJSON(raw, 8);
    exact(v, ['envelopeVersion', 'sourceBrief', 'sourceBriefCanonical', 'sourceBriefSha256', 'plan', 'provenance', 'disposition']);
    if (v.envelopeVersion !== 1)
        throw Error('Plan: unknown envelope version.');
    const source = validateBrief(v.sourceBrief);
    const canonical = exportBrief(source);
    if (v.sourceBriefCanonical !== canonical || canonical !== exportBrief(current))
        throw Error('Plan: source Brief does not match current canonical document.');
    const hash = [...new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(canonical)))].map(n => n.toString(16).padStart(2, '0')).join('');
    if (v.sourceBriefSha256 !== hash)
        throw Error('Plan: diagnostic source digest mismatch.');
    exact(v.provenance, ['model', 'manifestDigest', 'promptVersion', 'promptSha256', 'schemaVersion', 'schemaSha256', 'sourceTreeSha256', 'slot', 'inputTokens', 'outputTokens']);
    const p = v.provenance;
    if (p.model !== 'qwen2.5-coder:1.5b' || p.manifestDigest !== 'd7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668' || (typeof p.promptVersion !== 'string' || !['plan-m1-prompt/1','plan-m1-prompt/2'].includes(p.promptVersion)) || p.schemaVersion !== 'plan-m1-plan/1' || typeof p.slot !== 'string' || !['Q01', 'Q02', 'Q03', 'Q04', 'Q05', 'D01'].includes(p.slot))
        throw Error('Plan: unknown provenance configuration.');
    for (const k of ['promptSha256', 'schemaSha256', 'sourceTreeSha256'])
        if (typeof p[k] !== 'string' || !/^[a-f0-9]{64}$/.test(p[k] as string))
            throw Error('Plan: invalid provenance digest.');
    for (const [k, max] of [['inputTokens', 6144], ['outputTokens', 2048]] as const)
        if (!Number.isSafeInteger(p[k]) || Number(p[k]) < 0 || Number(p[k]) > max)
            throw Error('Plan: invalid observed usage.');
    exact(v.disposition, ['completion', 'effect']);
    if (v.disposition.completion !== 'proposed' || v.disposition.effect !== 'response_observed')
        throw Error('Plan: invalid disposition.');
    return { envelopeVersion: 1, sourceBrief: source, sourceBriefCanonical: canonical, sourceBriefSha256: hash, plan: validatePlan(v.plan, source), provenance: { model: p.model, manifestDigest: p.manifestDigest, promptVersion: p.promptVersion, promptSha256: String(p.promptSha256), schemaVersion: p.schemaVersion, schemaSha256: String(p.schemaSha256), sourceTreeSha256: String(p.sourceTreeSha256), slot: p.slot, inputTokens: Number(p.inputTokens), outputTokens: Number(p.outputTokens) }, disposition: { completion: 'proposed', effect: 'response_observed' } };
}
