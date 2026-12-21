import { useEffect, useRef, useState } from 'react';
import { byteLimit, emptyBrief, exportBrief, importBrief, validateBrief, type Brief } from '../task-brief/model';
import '../styles/task-brief.css';

export function TaskBrief() {
  const [draft, setDraft] = useState(emptyBrief);
  const [dirty, setDirty] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [busy, setBusy] = useState(false);
  const errors = useRef<HTMLParagraphElement>(null);
  const revision = useRef(0);
  const mounted = useRef(true);
  useEffect(() => { mounted.current = true; return () => { mounted.current = false; }; }, []);
  useEffect(() => { if (error) errors.current?.focus(); }, [error]);
  useEffect(() => {
    const guard = (e: BeforeUnloadEvent) => { if (dirty) { e.preventDefault(); e.returnValue = ''; } };
    window.addEventListener('beforeunload', guard); return () => window.removeEventListener('beforeunload', guard);
  }, [dirty]);
  const change = (next: Brief) => { revision.current++; setDraft(next); setDirty(true); setError(''); setNotice(''); };
  const fail = (e: unknown) => setError(e instanceof Error ? e.message : 'Document operation failed.');
  let valid = false;
  try { validateBrief(draft); valid = true; } catch { /* Editing incomplete documents is allowed. */ }
  const replace = () => !dirty || window.confirm('Replace this unsaved draft? Export first to keep your work.');
  const download = () => {
    try {
      const bytes = exportBrief(draft); const url = URL.createObjectURL(new Blob([bytes], { type: 'application/json' }));
      const link = document.createElement('a'); link.href = url; link.download = 'nexora-task-brief-v1.json'; link.click();
      window.setTimeout(() => URL.revokeObjectURL(url), 1000); setError(''); setNotice('Export requested. Keep the downloaded file; this page does not save your draft.');
    } catch (e) { fail(e); }
  };
  const load = async (file: File | undefined) => {
    if (!file || busy) return;
    const start = revision.current; setBusy(true); setError(''); setNotice('');
    try {
      if (file.size > byteLimit) throw Error('Import: file exceeds 64 KiB.');
      const next = importBrief(new Uint8Array(await file.arrayBuffer()));
      if (!mounted.current || start !== revision.current) return;
      if (!replace()) return;
      revision.current++; setDraft(next); setDirty(true); setNotice('Imported locally. Export to keep subsequent edits.');
    } catch (e) { if (mounted.current) fail(e); }
    finally { if (mounted.current) setBusy(false); }
  };
  const lines = (key: 'inScope' | 'outOfScope' | 'constraints', label: string) => <label>{label}<textarea aria-label={label} value={draft[key].join('\n')} onChange={e => change({ ...draft, [key]: e.target.value === '' && key === 'constraints' ? [] : e.target.value.split('\n') })} /><small>One item per line, maximum 20 items; 500 characters each.</small></label>;
  return <section className="task-brief">
    <h1 id="page-title" tabIndex={-1}>Task Brief</h1>
    <p>Human-authored engineering request · Local document only · No execution approval</p>
    <p role="note">No autosave or server storage. Reload or leaving this page loses this draft. Export before leaving. Do not enter secrets.</p>
    <p role="status">{valid ? 'Meets document rules — not approved for execution.' : 'Incomplete or invalid document — review fields before export.'}</p>
    {error && <p className="brief-error" role="alert" tabIndex={-1} ref={errors}>{error}</p>}
    {notice && <p role="status">{notice}</p>}
    <div className="brief-actions">
      <button type="button" onClick={download}>Validate and export</button>
      <label>Import JSON<input type="file" accept=".json,application/json" disabled={busy} onChange={e => { const file = e.target.files?.[0]; e.target.value = ''; void load(file); }} /></label>
      <button type="button" disabled={busy} onClick={() => { if (replace()) { revision.current++; setDraft(emptyBrief()); setDirty(false); setError(''); setNotice('Draft reset.'); } }}>Reset draft</button>
    </div>
    <div className="brief-editor">
      <label>Title<input aria-label="Title" value={draft.title} onChange={e => change({ ...draft, title: e.target.value })} /><small>1–160 Unicode characters.</small></label>
      <label>Objective<textarea aria-label="Objective" value={draft.objective} onChange={e => change({ ...draft, objective: e.target.value })} /><small>1–4000 Unicode characters.</small></label>
      {lines('inScope', 'In scope')}{lines('outOfScope', 'Out of scope')}{lines('constraints', 'Constraints (optional)')}
      <fieldset><legend>Acceptance criteria</legend>{draft.acceptance.map((a, index) => <fieldset key={a.id}><legend>{a.id}</legend>
        <label>Criterion {a.id}<textarea value={a.criterion} onChange={e => change({ ...draft, acceptance: draft.acceptance.map((item, i) => i === index ? { ...item, criterion: e.target.value } : item) })} /></label>
        <label>Verification {a.id}<textarea value={a.verification} onChange={e => change({ ...draft, acceptance: draft.acceptance.map((item, i) => i === index ? { ...item, verification: e.target.value } : item) })} /></label>
        <small>Each field: 1–500 Unicode characters.</small>
        <button type="button" disabled={draft.acceptance.length === 1} onClick={() => change({ ...draft, acceptance: draft.acceptance.filter((_, i) => i !== index) })}>Remove {a.id}</button>
      </fieldset>)}<button type="button" disabled={draft.acceptance.length >= 20} onClick={() => { const id = Array.from({ length: 20 }, (_, i) => `AC-${String(i + 1).padStart(2, '0')}`).find(id => !draft.acceptance.some(a => a.id === id)); if (id) change({ ...draft, acceptance: [...draft.acceptance, { id, criterion: '', verification: '' }] }); }}>Add criterion</button></fieldset>
    </div>
    <section aria-label="Brief preview"><h2>Document preview</h2><p>Literal draft content; validation does not grant authority.</p><pre>{JSON.stringify(draft, null, 2)}</pre></section>
  </section>;
}
