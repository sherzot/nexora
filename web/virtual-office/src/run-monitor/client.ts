import { decodeRun, exactKeys, instant, object, strictJSON } from './model';

const errors = new Set(['DENIED', 'EXPIRED', 'UNAVAILABLE', 'INVALID', 'RATE_LIMITED']);
async function request(path: string, token: string | undefined, body?: string, external?: AbortSignal): Promise<unknown> {
  const controller = new AbortController();
  const cancel = () => controller.abort();
  if (external?.aborted) cancel();
  external?.addEventListener('abort', cancel, { once: true });
  const timeout = setTimeout(cancel, 3000);
  try {
    const response = await fetch(path, {
      method: body ? 'POST' : 'GET', headers: {
        'X-Nexora-Monitor': '1', ...(token ? { Authorization: `Bearer ${token}` } : {}),
        ...(body ? { 'Content-Type': 'application/json' } : {}),
      }, body, signal: controller.signal, cache: 'no-store', credentials: 'omit', redirect: 'error',
    });
    if (!response.headers.get('Content-Type')?.startsWith('application/json') || !response.body) throw Error('INVALID');
    const reader = response.body.getReader();
    const chunks: Uint8Array[] = []; let length = 0;
    try {
      for (;;) {
        const chunk = await reader.read(); if (chunk.done) break;
        length += chunk.value.length;
        if (length > 32768) { await reader.cancel(); throw Error('INVALID'); }
        chunks.push(chunk.value);
      }
    } finally { reader.releaseLock(); }
    const bytes = new Uint8Array(length); let offset = 0;
    for (const chunk of chunks) { bytes.set(chunk, offset); offset += chunk.length; }
    const data = strictJSON(new TextDecoder('utf-8', { fatal: true }).decode(bytes));
    if (!response.ok) {
      if (!object(data) || !exactKeys(data, ['version', 'code', 'run']) || data.version !== 1 || data.run !== null ||
          typeof data.code !== 'string' || !errors.has(data.code)) throw Error('INVALID');
      throw Error(data.code);
    }
    return data;
  } catch (error) {
    if (error instanceof Error && errors.has(error.message)) throw error;
    throw Error('UNAVAILABLE');
  } finally {
    clearTimeout(timeout); external?.removeEventListener('abort', cancel);
  }
}
export async function pair(code: string, signal?: AbortSignal): Promise<{ token: string; expires: number }> {
  if (!/^[a-f0-9]{64}$/.test(code) || /^0+$/.test(code)) throw Error('INVALID');
  const data = await request('/api/pair', undefined, JSON.stringify({ pairing_code: code }), signal);
  if (!object(data) || !exactKeys(data, ['version', 'code', 'session_token', 'expires_at']) || data.version !== 1 || data.code !== 'PAIRED' ||
      typeof data.session_token !== 'string' || !/^[a-f0-9]{64}$/.test(data.session_token) || /^0+$/.test(data.session_token) || !instant(data.expires_at)) throw Error('INVALID');
  const expires = Date.parse(data.expires_at);
  if (expires <= Date.now() || expires - Date.now() > 305000) throw Error('INVALID');
  return { token: data.session_token, expires };
}
export async function read(token: string, signal?: AbortSignal) {
  return decodeRun(await request('/api/run', token, undefined, signal));
}
