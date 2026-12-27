/* Talking to the server. Every address is relative to where Jellynfo is served from. */

export const BASE = new URL(document.baseURI).pathname.replace(/\/+$/, '');

export class Problem extends Error {
  constructor(
    message: string,
    readonly status = 0,
    readonly code = '',
  ) {
    super(message);
  }
}

let onSignedOut = () => {};
export const whenSignedOut = (f: () => void) => (onSignedOut = f);

/* sensitive changes want the password again; the app puts the question on the screen */
let onUnsure = async () => false;
export const whenUnsure = (f: () => Promise<boolean>) => (onUnsure = f);

async function send(method: string, path: string, body?: BodyInit, type?: string, asked = false): Promise<Response> {
  let r: Response;
  try {
    r = await fetch(`${BASE}/${path.replace(/^\//, '')}`, {
      method,
      body,
      headers: type ? { 'Content-Type': type } : undefined,
      credentials: 'same-origin',
    });
  } catch {
    throw new Problem('Jellynfo does not answer. Check that it is running and that you are connected.');
  }
  if (r.ok) return r;
  let msg = '',
    code = '';
  try {
    const x = await r.json();
    msg = x.error || '';
    code = x.code || '';
  } catch {
    /* not an answer from Jellynfo itself, for example from a proxy in front of it */
  }
  if (r.status === 401 && code === 'signin') onSignedOut();
  if (code === 'confirm' && !asked) {
    if (await onUnsure()) return send(method, path, body, type, true);
    msg = 'Cancelled. This needs your password.';
  }
  throw new Problem(msg || `The server answered with an error (${r.status}).`, r.status, code);
}

export async function call<T = any>(method: string, path: string, data?: unknown): Promise<T> {
  const r = await send(
    method,
    path,
    data === undefined ? undefined : JSON.stringify(data),
    data === undefined ? undefined : 'application/json',
  );
  return r.status === 204 ? (undefined as T) : r.json();
}
export const get = <T = any>(path: string) => call<T>('GET', path);
export const post = <T = any>(path: string, data: unknown = {}) => call<T>('POST', path, data);
export const put = <T = any>(path: string, data: unknown = {}) => call<T>('PUT', path, data);
export const patch = <T = any>(path: string, data: unknown = {}) => call<T>('PATCH', path, data);
export const del = <T = any>(path: string) => call<T>('DELETE', path);
export const upload = async (path: string, file: File) => (await send('POST', path, file, 'application/octet-stream')).json();
export const url = (path: string) => `${BASE}/${path.replace(/^\//, '')}`;

export function download(name: string, link: string) {
  const a = document.createElement('a');
  a.href = link;
  a.download = name;
  a.click();
}
/* hands a file made here to the browser's downloads */
export function save(name: string, data: BlobPart, type: string) {
  const link = URL.createObjectURL(new Blob([data], { type }));
  download(name, link);
  setTimeout(() => URL.revokeObjectURL(link), 60000);
}
