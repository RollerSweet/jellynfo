/* What is on the screen: the page, its filters, and the address bar that mirrors them. */
import { BASE, get, post, put, url, whenSignedOut, whenUnsure } from './api';
import { iso, tick, TODAY, unIso } from './clock';
import { addPlay, load, ME, personOf, refresh, setLive, SRV, titleOf, type Live } from './model';

export const PAGES: [name: string, icon: string, about: string][] = [
  ['Overview', 'home', 'Tonight, totals and trends'],
  ['Live now', 'live', 'Every stream that is playing'],
  ['History', 'history', 'Who watched what, and when'],
  ['Library', 'library', 'Every movie, show and album, by last played'],
  ['People', 'people', 'One page per person'],
  ['Answers', 'answers', 'Common questions, already answered'],
  ['Insights', 'insights', 'Patterns in what you own and watch'],
  ['Playback', 'playback', 'Direct play, transcoding and devices'],
  ['Clean-up', 'clean', 'What you could remove, and the space it frees'],
  ['Rewind', 'rewind', 'A year in numbers'],
  ['Reports', 'doc', 'Your own page of numbers, to download or have sent'],
  ['Settings', 'settings', 'Servers, people, tasks, backups, alerts and accounts'],
  ['About', 'about', 'Version, server details and help'],
];
const PATH: Record<string, string> = {
  Overview: '',
  'Live now': 'live',
  History: 'history',
  Library: 'library',
  People: 'people',
  Answers: 'answers',
  Insights: 'insights',
  Playback: 'playback',
  'Clean-up': 'clean-up',
  Rewind: 'rewind',
  Reports: 'reports',
  Settings: 'settings',
  About: 'about',
  Title: 'title',
  Person: 'person',
};

/* the sentence filter, shared by Overview and History */
export const FIL = { kind: 'all', who: [] as number[], range: '30', dev: -1, st: 'all', meth: -1, net: -1, txt: '', lib: 0, long: 0 };
/* the choices on the Library page */
export const LIB = { lb: -1, lg: '', lw: '', lq: '', lt: '', ll: 0, ln: 42 };

const START = {
  ...FIL,
  ...LIB,
  screen: 'Overview',
  gate: 'boot' as 'boot' | 'signin' | 'password' | 'setup' | 'app' | 'down',
  theme: 'dark',
  pop: '',
  cm: 0,
  unit: 'h',
  topK: 'movie',
  gd: 0,
  hv: 'list',
  hn: 40,
  so: 'st',
  sd: -1,
  sel: null as null | number[],
  lk: 'movie',
  lv: 'grid',
  ls: 'last',
  t: 0,
  p: 0,
  tn: 12,
  sq: '',
  sop: false,
  si: 0,
  tbl: null as any,
  more: false,
  play: null as any,
  ac: 'All',
  aq: '',
  at: 0,
  cl: 12,
  cs: {} as Record<number, boolean>,
  ck: 'movie',
  cn: 12,
  pr: '30',
  ip: 0,
  pbr: '30',
  rp: 0,
  ry: 0,
  tab: '',
  rid: 0,
  srv: 0,
  arrange: false,
  from: '',
};
export const S = $state({ ...START });
/* goes up whenever the numbers may have changed; pages read it so that they count again */
export const V = $state({ n: 0, live: 0, sec: 0, online: true, wait: false, note: '', noteBad: false });
/* works something out again whenever the data changes */
export const fresh = <T>(f: () => T): T => (void V.n, f());

/* which choices belong to which page, and therefore into its address */
const KEYS: Record<string, (keyof typeof START)[]> = {
  Overview: ['kind', 'who', 'range', 'unit', 'topK', 'gd'],
  History: ['kind', 'who', 'range', 'dev', 'st', 'meth', 'net', 'txt', 'lib', 'long', 'hv', 'gd', 'so', 'sd'],
  Library: ['lk', 'lv', 'ls', 'lb', 'lg', 'lw', 'lq', 'lt', 'll'],
  Person: ['pr', 'topK'],
  Answers: ['ac', 'at'],
  Insights: ['ip'],
  Playback: ['pbr'],
  'Clean-up': ['ck', 'cl'],
  Rewind: ['rp', 'ry'],
};
const NAME: Record<string, string> = {
  who: 'by',
  range: 'when',
  dev: 'device',
  st: 'result',
  meth: 'playback',
  net: 'away',
  txt: 'title',
  long: 'longer',
  hv: 'view',
  gd: 'day',
  so: 'sort',
  sd: 'up',
  lk: 'type',
  lv: 'view',
  ls: 'sort',
  lb: 'age',
  lg: 'genre',
  lw: 'seen',
  lq: 'quality',
  lt: 'title',
  ll: 'library',
  pr: 'when',
  ac: 'group',
  at: 'title',
  ip: 'person',
  pbr: 'when',
  ck: 'type',
  cl: 'months',
  rp: 'person',
  ry: 'year',
  topK: 'top',
  lib: 'library',
};
const out = (k: string, v: any) =>
  k === 'gd' ? iso(v) : k === 'range' && /^[dw]\d+$/.test(v) ? v[0] + iso(+v.slice(1)) : Array.isArray(v) ? v.join('.') : String(v);
const back = (k: string, v: string) => {
  const d = (START as any)[k];
  if (k === 'gd') return /^\d{4}-\d\d-\d\d$/.test(v) ? Math.min(TODAY, unIso(v)) : TODAY;
  if (k === 'range')
    return /^[dw]\d{4}-\d\d-\d\d$/.test(v)
      ? v[0] + unIso(v.slice(1))
      : /^(\d{1,4}|we0?|all|y\d{4}|m\d{6}|c\d{4}-\d\d-\d\d_\d{4}-\d\d-\d\d)$/.test(v)
        ? v
        : d;
  if (Array.isArray(d))
    return v
      .split('.')
      .map(Number)
      .filter((x) => x > 0);
  return typeof d === 'number' ? (isNaN(+v) ? d : +v) : v;
};
const standard = (k: string) => (k === 'gd' ? TODAY : (START as any)[k]);

export function address(): string {
  const p =
      S.screen === 'Title'
        ? `title/${S.t}`
        : S.screen === 'Person'
          ? `person/${S.p}`
          : S.screen === 'Settings' && S.tab
            ? `settings/${S.tab}`
            : S.screen === 'Reports' && S.rid
              ? `reports/${S.rid}`
              : PATH[S.screen] || '',
    q: string[] = [];
  for (const k of KEYS[S.screen] || []) {
    const v = (S as any)[k];
    if (k === 'gd' && S.screen === 'History' && S.hv === 'list') continue;
    if (out(k, v) !== out(k, standard(k))) q.push(`${NAME[k] || k}=${encodeURIComponent(out(k, v))}`);
  }
  return `${BASE}/${p}` + (q.length ? '?' + q.join('&') : '');
}
/* reads the page and its choices from the address bar */
export function readAddress() {
  const parts = location.pathname.slice(BASE.length).replace(/^\//, '').split('/'),
    q = new URLSearchParams(location.search);
  const screen = Object.keys(PATH).find((k) => PATH[k] === parts[0]) || 'Overview',
    o: any = { screen, pop: '', tbl: null, play: null, more: false, sop: false, sel: null };
  if (screen === 'Title') {
    o.t = +parts[1] || 0;
    o.tn = 12;
  }
  if (screen === 'Person') o.p = +parts[1] || 0;
  if (screen === 'Settings') o.tab = parts[1] || '';
  if (screen === 'Reports') o.rid = +parts[1] || 0;
  for (const k of KEYS[screen] || []) {
    const v = q.get(NAME[k] || k);
    o[k] = v == null ? standard(k) : back(k, v);
  }
  Object.assign(S, o);
}

let main: HTMLElement | null = null;
export const setMain = (el: HTMLElement | null) => (main = el);
const top = () => {
  if (main) main.scrollTop = 0;
};
let write = 0;
/* changes something on this page; the address follows */
export function set(o: Partial<typeof START>) {
  Object.assign(S, o);
  clearTimeout(write);
  write = window.setTimeout(() => {
    const a = address();
    if (S.gate === 'app' && a !== location.pathname + location.search) history.replaceState(history.state, '', a);
  }, 120);
}
const here = () => (S.screen === 'Title' ? titleOf(S.t)?.n || 'Back' : S.screen === 'Person' ? personOf(S.p)?.n || 'Back' : S.screen);
/* opens a page; the browser's back button returns to exactly this one */
export function go(screen: string, o: any = {}) {
  clearTimeout(write);
  history.replaceState({ ...history.state, y: main?.scrollTop || 0 }, '', address());
  const from = here();
  if (screen === 'History' && !o.keep) Object.assign(S, { ...FIL, kind: S.kind, who: S.who, range: S.range, hn: 40 });
  delete o.keep;
  if (screen === 'Settings' && !('tab' in o)) o.tab = '';
  if (screen === 'Reports' && !('rid' in o)) o.rid = 0;
  Object.assign(S, o, { screen, pop: '', sop: false, more: false, tbl: null, play: null, sel: null, from });
  history.pushState({ from }, '', address());
  requestAnimationFrame(top);
}
export const title = (i: number) => go('Title', { t: i, tn: 12 });
export const person = (i: number) => go('Person', { p: i, pr: '30' });
export const goBack = () => (history.state?.from ? history.back() : go(S.screen === 'Person' ? 'People' : 'Library'));
export const table = (name: string, tb: { head: string[]; rows: any[][]; note?: string }) => () => (S.tbl = { title: name, ...tb });
export const to = { title, person };
/* links inside the app open without loading everything again; new tabs and downloads work as usual */
export function follow(e: MouseEvent) {
  if (e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
  const a = (e.target as Element).closest?.('a');
  if (!a || a.target || a.hasAttribute('download') || a.origin !== location.origin) return;
  const path = a.pathname.slice(BASE.length);
  if (/^\/(api|go|img)\//.test(path)) return;
  e.preventDefault();
  clearTimeout(write);
  history.replaceState({ ...history.state, y: main?.scrollTop || 0 }, '', address());
  const from = here();
  history.pushState({ from }, '', a.pathname + a.search);
  readAddress();
  S.from = from;
  requestAnimationFrame(top);
}
export const closeAll = () => Object.assign(S, { pop: '', sop: false, more: false });

/* a short message at the bottom of the screen */
let noteOff = 0;
export function say(text: string, bad = false) {
  V.note = text;
  V.noteBad = bad;
  clearTimeout(noteOff);
  noteOff = window.setTimeout(() => (V.note = ''), bad ? 9000 : 4500);
}

/* ---------- looks ---------- */
export function setTheme(t: string, keep = true) {
  S.theme = t;
  const dark = t === 'dark' || (t === 'auto' && matchMedia('(prefers-color-scheme: dark)').matches);
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  document.querySelector('meta[name=theme-color]')?.setAttribute('content', dark ? '#0a1a15' : '#eaf0ec');
  try {
    localStorage.setItem('jellynfo-theme', t);
  } catch {
    /* private windows may refuse; the choice is still kept with the account */
  }
  if (keep && ME) savePrefs({ theme: t });
}
export const isDark = () => (void S.theme, document.documentElement.dataset.theme !== 'light');
export function savePrefs(o: any) {
  ME.account.prefs = { ...ME.account.prefs, ...o };
  V.n++;
  put('api/me/prefs', ME.account.prefs).catch((e) => say(e.message, true));
}
export const isAdmin = () => (void V.n, !!ME?.account.admin);
export const prefs = () => ME?.account.prefs || {};

/* ---------- start, and staying up to date ---------- */

export const START_INFO = $state({ name: '', first: false, servers: [] as { id: number; name: string; kind: string }[] });
/* running tasks, as the server reports them; the Settings page shows them */
export const TASKS = $state({ last: null as any, n: 0 });

export async function boot() {
  try {
    const x = await get('api/start');
    Object.assign(START_INFO, { name: x.name || '', first: !!x.first, servers: x.servers || [] });
    if (!x.signedIn) {
      sweep();
      return (S.gate = 'signin');
    }
    if (x.choosePassword) return (S.gate = 'password');
    await load();
    const p = ME.account.prefs;
    if (p.theme && p.theme !== S.theme) setTheme(p.theme, false);
    S.gd = TODAY;
    V.n++;
    if (ME.account.admin && !ME.settings.setUp) return (S.gate = 'setup');
    readAddress();
    history.replaceState(history.state, '', address());
    S.gate = 'app';
    listen();
  } catch (e) {
    V.note = '';
    S.gate = 'down';
    START_INFO.name = e.message;
    setTimeout(() => S.gate === 'down' && boot(), 4000);
  }
}
/* leaves nothing behind: a fresh page, and the browser drops its copies of the history. Nobody waits for that, it can take a while. */
export async function signOut() {
  await post('api/signout');
  sessionStorage.setItem('jellynfo-sweep', '1');
  location.href = document.baseURI;
}
function sweep() {
  if (!sessionStorage.getItem('jellynfo-sweep')) return;
  sessionStorage.removeItem('jellynfo-sweep');
  post('api/forget').catch(() => {});
}
/* The password, asked again before a sensitive change. Two changes at once share one question. */
export const ASK = $state({ open: false });
let answer = (_: boolean) => {},
  asking: Promise<boolean> | null = null;
whenUnsure(() => {
  ASK.open = true;
  return (asking ||= new Promise<boolean>((done) => (answer = done)));
});
export const answered = (ok: boolean) => {
  ASK.open = false;
  asking = null;
  answer(ok);
};

whenSignedOut(() => {
  ears?.close();
  if (S.gate === 'app' || S.gate === 'setup') S.gate = 'signin';
});

let ears: EventSource | null = null,
  soon = 0,
  lost = false;
const reload = () => {
  clearTimeout(soon);
  soon = window.setTimeout(async () => {
    try {
      if (await load()) V.n++;
    } catch {
      /* the event stream reports a lost connection */
    }
  }, 400);
};
export const reloadNow = async () => {
  await load();
  V.n++;
};
function listen() {
  ears?.close();
  ears = new EventSource(url('api/events'));
  const on = (n: string, f: (x: any) => void) => ears!.addEventListener(n, (e) => f(JSON.parse((e as MessageEvent).data)));
  ears.onopen = () => {
    V.online = true;
    if (lost) reload();
    lost = false;
  };
  ears.onerror = () => {
    lost = true;
    V.online = false;
    /* the browser gives up after an error answer, for example when the server restarts behind a proxy */
    if (ears?.readyState === EventSource.CLOSED) setTimeout(listen, 5000);
  };
  on('live', (l: Live[]) => {
    if (setLive(l)) V.n++;
    V.live++;
  });
  on('play', (p) => {
    addPlay(p);
    V.n++;
  });
  on('task', (t) => {
    TASKS.last = t;
    TASKS.n++;
  });
  on('server', (s) => {
    const x = SRV.find((v) => v.id === s.id);
    if (x) Object.assign(x, { online: s.online, problem: s.problem });
    V.live++;
  });
  on('changed', reload);
  on('signin', () => location.reload());
}

let minute = 0;
setInterval(() => {
  if (S.gate !== 'app' || document.hidden) return;
  V.sec++;
  const m = Math.floor(Date.now() / 60000);
  if (m === minute) return;
  minute = m;
  const was = TODAY;
  if (tick() && S.gd === was) S.gd = TODAY;
  refresh();
  V.n++;
}, 1000);
document.addEventListener('visibilitychange', () => !document.hidden && S.gate === 'app' && reload());
window.addEventListener('popstate', () => {
  if (S.gate !== 'app') return;
  readAddress();
  S.from = history.state?.from || '';
  const y = history.state?.y || 0;
  requestAnimationFrame(() => requestAnimationFrame(() => main && (main.scrollTop = y)));
});
