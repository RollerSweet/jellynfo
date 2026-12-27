/* Periods and filters. Every screen picks its plays here, so numbers always agree with each other. */
import { cday, fd, fds, iso, MOL, TODAY, unIso, wd, WE, yday, YEAR } from './clock';
import { CK, FIRST, forget, KINDS, KN, METH, personOf, SES, START, YEARS, type Kind, type Play } from './model';
import { dur, list3, norm, pc, sum } from './words';

export interface Span {
  v: string;
  a: number;
  b: number;
  w: string;
  t: string;
  n: number;
}

/* Codes for a period: "30" days, "0" today, "1" yesterday, "we0" and "we" weekends, "y2026", "m202612", "w…" a week, "d…" a day,
 * "c2026-01-05_2026-02-01" from and to, and "all". Gives the first day, the last day and the words for it. */
export function span(v: string): Span {
  const sat = TODAY - ((wd(TODAY) - WE + 7) % 7),
    k = v[0];
  let r: [number, number, string, string];
  if (v === '0') r = [TODAY, TODAY, 'today', 'Today'];
  else if (v === '1') r = [TODAY - 1, TODAY - 1, 'yesterday', 'Yesterday'];
  else if (v === 'we') r = [sat - 7, sat - 6, 'last weekend', 'Last weekend'];
  else if (v === 'we0') r = [sat, sat + 1, 'this weekend', 'This weekend'];
  else if (v === 'all') r = [FIRST, TODAY, START < TODAY ? `since ${fds(START, 1)}` : 'so far', 'All time'];
  else if (k === 'y') {
    const y = +v.slice(1);
    r = [yday(y, 0, 1), yday(y, 11, 31), y === YEAR ? 'this year' : 'in ' + y, y === YEAR ? 'This year' : String(y)];
  } else if (k === 'm') {
    const y = +v.slice(1, 5),
      m = +v.slice(5) - 1,
      t = MOL[m] + (y !== YEAR ? ' ' + y : '');
    r = [yday(y, m, 1), yday(y, m + 1, 0), 'in ' + t, t];
  } else if (k === 'w') {
    const a = +v.slice(1),
      z = Math.min(TODAY, a + 6);
    r = [a, a + 6, `from ${fds(a)} to ${fds(z)}`, `${fds(a)} to ${fds(z)}`];
  } else if (k === 'd') r = [+v.slice(1), +v.slice(1), 'on ' + fd(+v.slice(1)), fd(+v.slice(1))];
  else if (k === 'c') {
    const [a, b] = v.slice(1).split('_').map(unIso);
    r = [
      Math.min(a, b),
      Math.max(a, b),
      `from ${fds(Math.min(a, b))} to ${fds(Math.max(a, b))}`,
      `${fds(Math.min(a, b))} to ${fds(Math.max(a, b))}`,
    ];
  } else r = [TODAY - +v + 1, TODAY, `in the last ${v} days`, `Last ${v} days`];
  const a = Math.max(r[0], FIRST),
    b = Math.min(r[1], TODAY);
  return { v, a, b, w: r[2], t: r[3], n: Math.max(1, b - a + 1) };
}
export const custom = (a: number, b: number) => (a === b ? 'd' + a : `c${iso(a)}_${iso(b)}`);
/* is there a full period of the same length before this one to compare with? */
export const before = (r: Span) => (r.v !== 'all' && r.v[0] !== 'y' && r.a - r.n >= START ? { a: r.a - r.n, b: r.a - 1 } : null);

export interface Filter {
  a: number;
  b: number;
  kind?: string;
  who?: number[];
  dev?: number;
  st?: string;
  meth?: number;
  net?: number;
  txt?: string;
  lib?: number;
  long?: number;
  srv?: number;
}
const MEMO = new Map<string, Play[]>();
forget(() => MEMO.clear());

const stOk = (s: Play, st?: string) =>
  !st ||
  st === 'all' ||
  (st === 'done'
    ? s.state === 'done'
    : st === 'left'
      ? s.state === 'open' || s.state === 'drop'
      : st === 'open'
        ? s.state === 'open'
        : st === 'again'
          ? !!s.again
          : true);

/* the plays from day a to day b that match; newest first */
export function pick(f: Filter): Play[] {
  const key = JSON.stringify(f);
  let l = MEMO.get(key);
  if (l) return l;
  const q = norm(f.txt || ''),
    who = f.who?.length ? new Set(f.who) : null,
    kind = f.kind && f.kind !== 'all' ? f.kind : '',
    dev = f.dev ?? -1,
    meth = f.meth ?? -1,
    net = f.net ?? -1;
  l = [];
  for (const s of SES) {
    if (s.day > f.b || s.day < f.a) continue;
    if (kind && s.k !== kind) continue;
    if (who && !who.has(s.P.i)) continue;
    if (dev >= 0 && s.D.i !== dev) continue;
    if (meth >= 0 && s.m !== meth) continue;
    if (net >= 0 && s.net !== net) continue;
    if (f.lib && s.T.lib !== f.lib) continue;
    if (f.long && s.min < f.long) continue;
    if (!stOk(s, f.st)) continue;
    if (q && !s.T.nn.includes(q) && !(s.nm && norm(s.nm).includes(q))) continue;
    l.push(s);
  }
  if (MEMO.size > 120) MEMO.clear();
  MEMO.set(key, l);
  return l;
}

export const KW: Record<string, string> = { all: 'everything', movie: 'movies', show: 'shows', music: 'music', other: 'other things' };
export const mins = (l: Play[]) => sum(l, (s) => s.min);
export type ByKind = Record<Kind, number>;
export const zero = (): ByKind => ({ movie: 0, show: 0, music: 0, other: 0 });
export const byK = (l: Play[]) => {
  const o = zero();
  for (const s of l) o[s.k] += s.min;
  return o;
};
export const whoW = (who: number[]) =>
  !who.length ? 'everyone' : who.length > 2 ? who.length + ' people' : list3(who.map((i) => personOf(i)?.n || 'someone'));
export const tipK = (o: ByKind) => KINDS.map((k) => (o[k] ? `${CK[k]}|${dur(o[k])}|${KN[k]}` : ''));
export const stopTx = (s: Play) =>
  s.live
    ? s.paused
      ? 'Paused'
      : s.k === 'music'
        ? 'Playing now'
        : 'Watching now'
    : s.ok
      ? 'Finished'
      : s.unk
        ? `Watched for ${dur(s.min)}`
        : `Stopped at ${pc(s.b)}`;
/* share of plays that reached the end, in percent; plays of unknown length are left out */
export const finished = (l: Play[]) => {
  const k = l.filter((s) => !s.live && !s.unk);
  return k.length ? (k.filter((s) => s.ok).length / k.length) * 100 : 0;
};
export const methTx = (s: Play) => METH[s.m];
/* "on Sat 26 Dec" uses the calendar day; a play at 01:30 is not on the evening's date */
export const sdt = (s: Play, y?: any) => fd(cday(s.st), y);
export const years = () => YEARS;
/* every filter of History at rest, over the whole history */
export const FIL_ALL = { kind: 'all', who: [] as number[], range: 'all', dev: -1, st: 'all', meth: -1, net: -1, txt: '', lib: 0, long: 0 };
