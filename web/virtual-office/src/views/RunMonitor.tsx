import { useEffect, useRef, useState } from 'react';
import { pair, read } from '../run-monitor/client';
import type { Run } from '../run-monitor/model';
import '../styles/run-monitor.css';

const failure = (error: unknown) => {
  const code = error instanceof Error ? error.message : '';
  if (code === 'DENIED') return 'Read access denied. Protected data cleared.';
  if (code === 'EXPIRED') return 'Session expired. Protected data cleared.';
  if (code === 'INVALID') return 'Invalid response. Protected data cleared.';
  if (code === 'RATE_LIMITED') return 'Read limit reached. Protected data cleared.';
  return 'Backend unavailable. Protected data cleared.';
};
export function RunMonitor() {
  const [code, setCode] = useState('');
  const [session, setSession] = useState<{ token: string; expires: number } | null>(null);
  const [run, setRun] = useState<Run | null>(null);
  const [status, setStatus] = useState('Pairing required');
  const [busy, setBusy] = useState(false);
  const mounted = useRef(false);
  const pairing = useRef<AbortController | null>(null);
  useEffect(() => {
    mounted.current = true;
    const clear = () => {
      if (document.hidden || !navigator.onLine) {
        pairing.current?.abort(); setCode(''); setRun(null); setSession(null);
        setStatus('Page inactive. Protected data cleared.');
      }
    };
    document.addEventListener('visibilitychange', clear); window.addEventListener('offline', clear);
    return () => {
      mounted.current = false; pairing.current?.abort();
      document.removeEventListener('visibilitychange', clear); window.removeEventListener('offline', clear);
    };
  }, []);
  useEffect(() => {
    if (!session) return;
    let stopped = false;
    let timer: ReturnType<typeof setTimeout> | undefined;
    const controller = new AbortController();
    const clear = (message: string) => {
      stopped = true; controller.abort(); clearTimeout(timer);
      setRun(null); setSession(null); setStatus(message);
    };
    const observe = async () => {
      if (stopped) return;
      if (document.hidden || Date.now() >= session.expires) { clear('Session inactive or expired. Protected data cleared.'); return; }
      try {
        const value = await read(session.token, controller.signal);
        if (!stopped) { setRun(value); setStatus('Observed'); timer = setTimeout(observe, 5000); }
      } catch (error) { if (!stopped) clear(failure(error)); }
    };
    setStatus('Reading current backend observation');
    const expiry = setTimeout(() => clear('Session expired. Protected data cleared.'), Math.max(0, session.expires - Date.now()));
    void observe();
    return () => { stopped = true; controller.abort(); clearTimeout(timer); clearTimeout(expiry); };
  }, [session]);
  return <section className="run-monitor">
    <p className="eyebrow">ACTUAL RETAINED RUN · SYNTHETIC WORKLOAD</p>
    <h1 id="page-title" tabIndex={-1}>Run Monitor</h1>
    <p>Read-only backend observations. Observation time is not a lifecycle event timestamp.</p>
    <p role="status" aria-live="polite">{status}</p>
    {!session && <form onSubmit={async (event) => {
      event.preventDefault(); if (busy || document.hidden) return;
      setBusy(true); setRun(null);
      const controller = new AbortController(); pairing.current = controller;
      try {
        const next = await pair(code, controller.signal);
        if (mounted.current && !controller.signal.aborted) { setCode(''); setSession(next); }
      } catch (error) {
        if (mounted.current) { setCode(''); setStatus(failure(error)); }
      } finally { if (mounted.current) setBusy(false); }
    }}>
      <label htmlFor="run-pair">Owner-issued pairing code</label>
      <input id="run-pair" type="password" autoComplete="off" spellCheck={false} value={code} onChange={(event) => setCode(event.target.value)} required maxLength={64} minLength={64} />
      <button type="submit" disabled={busy}>{busy ? 'Pairing…' : 'Pair read-only session'}</button>
      <p>One short-lived session for the configured Run. No execution controls.</p>
    </form>}
    {run && <>
      <dl aria-label="Actual Run observation">
        <div><dt>Parent Run</dt><dd>{run.parent_run}</dd></div>
        <div><dt>Child Run</dt><dd>{run.child_run}</dd></div>
        <div><dt>Lifecycle</dt><dd>{run.state}</dd></div>
        <div><dt>Outcome</dt><dd>{run.outcome ?? 'Unknown'}</dd></div>
        <div><dt>Effect</dt><dd>{run.effect}</dd></div>
        <div><dt>Input tokens</dt><dd>{run.input_tokens ?? 'Unknown'}</dd></div>
        <div><dt>Output tokens</dt><dd>{run.output_tokens ?? 'Unknown'}</dd></div>
        <div><dt>Observed at</dt><dd><time dateTime={run.observed_at}>{new Date(run.observed_at).toLocaleString()}</time></dd></div>
      </dl>
      <h2>Observed output</h2><pre>{run.text || 'No output'}</pre>
    </>}
  </section>;
}
