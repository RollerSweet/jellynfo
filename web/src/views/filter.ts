/* The filter written as a sentence: "Showing everything watched by everyone in the last 30 days". */
import { FIL, S, set } from '../lib/app.svelte';
import { pv } from '../lib/charts';
import { dayD, fd, fds, iso, MOL, pad, TODAY, unIso, WD, wd, WEEK, wo, yday, YEAR } from '../lib/clock';
import { CK, DEV, FIRST, kindsHere, KN, LIBS, libOf, PEO, SES, START, YEARS } from '../lib/model';
import { custom, KW, mins, pick, span, whoW, type Filter } from '../lib/query';
import { cap, dur, num, tipT } from '../lib/words';
import { device } from './shared';

export const STATES: Record<string, string> = {
  all: 'finished or not',
  done: 'finished',
  left: 'stopped early',
  open: 'still in progress',
  again: 'watched again',
};
const WAYS: [string, number, number][] = [
  ['Played any way', -1, -1],
  ['Played directly', 0, -1],
  ['Direct streamed', 1, -1],
  ['Transcoded', 2, -1],
  ['Away from home', -1, 1],
];
const LONG: [number, string, string][] = [
  [0, 'any length', 'Any length'],
  [5, 'at least 5 minutes', 'At least 5 minutes'],
  [20, 'at least 20 minutes', 'At least 20 minutes'],
  [60, 'at least 1 hour', 'At least 1 hour'],
  [120, 'at least 2 hours', 'At least 2 hours'],
  [240, 'at least 4 hours', 'At least 4 hours'],
];

/* the filter as History and Overview use it */
export const current = (): Omit<Filter, 'a' | 'b'> => ({
  kind: S.kind,
  who: S.who,
  dev: S.dev,
  st: S.st,
  meth: S.meth,
  net: S.net,
  txt: S.txt,
  lib: S.lib,
  long: S.long,
});
export const dirty = () => (Object.keys(FIL) as (keyof typeof FIL)[]).some((k) => JSON.stringify(FIL[k]) !== JSON.stringify(S[k]));
export const resetAll = () => set({ ...FIL, who: [], pop: '', hn: 40, sel: null });

export function sentence() {
  const r = span(S.range),
    dv = S.screen === 'History' && S.hv !== 'list',
    mon = S.gd - wo(S.gd),
    week = S.hv === 'week';
  const range = !dv
    ? r.w
    : week
      ? 'in the week of ' + fds(mon)
      : S.gd === TODAY
        ? 'today'
        : S.gd === TODAY - 1
          ? 'yesterday'
          : 'on ' + fd(S.gd);
  const one = S.dev >= 0 ? SES.find((s) => s.D.i === S.dev) : null,
    way = WAYS.find((x) => x[1] === S.meth && x[2] === S.net) || WAYS[0];
  return {
    dv,
    kind: KW[S.kind],
    who: whoW(S.who),
    range,
    dev: S.dev < 0 ? 'any device' : one ? device(one) : 'one device',
    st: STATES[S.st],
    way: way[0].replace(/^./, (x) => x.toLowerCase()),
    lib: S.lib ? libOf(S.lib)?.name || 'one library' : 'any library',
    long: (LONG.find((x) => x[0] === S.long) || [0, `at least ${S.long} min`])[1],
    dirty: dirty(),
    libs: LIBS.filter((l) => l.tracked && !l.removed).length > 1,
  };
}
const area = () => {
  if (S.screen !== 'History' || S.hv === 'list') return span(S.range);
  const mon = S.gd - wo(S.gd);
  return S.hv === 'week' ? { a: mon, b: mon + 6 } : { a: S.gd, b: S.gd };
};
const count = (o: any) => {
  const r = area(),
    more = S.screen === 'History' ? current() : { kind: S.kind, who: S.who };
  return num(pick({ a: r.a, b: r.b, ...more, ...o }).length);
};
const use = (o: any) => () => set({ ...o, pop: '', hn: 40, sel: null });
export interface Choice {
  l: string;
  n: string;
  on: boolean;
  go: () => void;
  d?: string;
  k?: string;
}

export const kinds = (): Choice[] =>
  ['all', ...kindsHere()].map((k) => ({
    l: k === 'all' ? 'Everything' : KN[k],
    k: k === 'all' ? '' : CK[k],
    on: S.kind === k,
    n: count({ kind: k }),
    go: use({ kind: k }),
  }));
export const whos = () =>
  PEO.filter((p) => p.ses.length || S.who.includes(p.i) || PEO.length < 13).map((p) => ({
    ...pv(p),
    on: S.who.includes(p.i),
    c: count({ who: [p.i] }),
    go: () => set({ who: S.who.includes(p.i) ? S.who.filter((x) => x !== p.i) : [...S.who, p.i].sort((a, b) => a - b), hn: 40, sel: null }),
  }));
export const everyone = use({ who: [] });
export function devs(): Choice[] {
  const n = new Map<number, number>();
  for (const s of SES) n.set(s.D.i, (n.get(s.D.i) || 0) + 1);
  const l = DEV.filter((d) => n.has(d.i))
    .sort((a, b) => n.get(b.i)! - n.get(a.i)!)
    .slice(0, 14);
  return [
    { l: 'Any device', on: S.dev < 0, n: count({ dev: -1 }), go: use({ dev: -1 }) },
    ...l.map((d) => ({ l: d.n, d: d.ic, on: S.dev === d.i, n: count({ dev: d.i }), go: use({ dev: d.i }) })),
  ];
}
export const states = (): Choice[] =>
  Object.keys(STATES).map((k) => ({ l: cap(STATES[k]), on: S.st === k, n: count({ st: k }), go: use({ st: k }) }));
export const ways = (): Choice[] =>
  WAYS.map(([l, m, n]) => ({ l, on: S.meth === m && S.net === n, n: count({ meth: m, net: n }), go: use({ meth: m, net: n }) }));
export const libs = (): Choice[] => [
  { l: 'Any library', on: !S.lib, n: count({ lib: 0 }), go: use({ lib: 0 }) },
  ...LIBS.filter((l) => l.tracked && !l.removed).map((l) => ({
    l: l.name,
    on: S.lib === l.id,
    n: count({ lib: l.id }),
    go: use({ lib: l.id }),
  })),
];
export const longs = (): Choice[] => LONG.map(([m, , l]) => ({ l, on: S.long === m, n: count({ long: m }), go: use({ long: m }) }));

/* a period too long for the Day or Week view opens the list instead */
const useRange = (k: string) => () => {
  const x = span(k),
    dv = S.screen === 'History' && S.hv !== 'list';
  set({ range: k, pop: '', hn: 40, sel: null, ...(!dv ? {} : x.n <= (S.hv === 'week' ? 7 : 1) ? { gd: x.b } : { hv: 'list' }) });
};
export function periods() {
  const dv = S.screen === 'History' && S.hv !== 'list',
    codes = [
      '0',
      '1',
      'we',
      '7',
      '30',
      '90',
      'y' + YEAR,
      ...YEARS.filter((y) => y < YEAR)
        .slice(-3)
        .reverse()
        .map((y) => 'y' + y),
      'all',
    ];
  const first = yday(dayD(TODAY).getUTCFullYear(), dayD(TODAY).getUTCMonth() - S.cm, 1),
    f = dayD(first),
    yy = f.getUTCFullYear(),
    mm = f.getUTCMonth(),
    n = yday(yy, mm + 1, 0) - first + 1;
  const t = Array(n).fill(0);
  for (const s of pick({ a: first, b: first + n - 1, kind: S.kind, who: S.who })) t[s.day - first] += s.min;
  const mx = Math.max(...t, 1),
    low = Math.min(START, FIRST),
    r = span(S.range);
  return {
    list: codes.map((k) => ({ l: span(k).t, on: S.range === k && !dv, go: useRange(k) })),
    a: iso(r.a),
    b: iso(r.b),
    min: iso(low),
    max: iso(TODAY),
    pick: (a: string, b: string) => a && b && useRange(custom(Math.min(unIso(a), unIso(b)), Math.max(unIso(a), unIso(b))))(),
    cal: {
      name: MOL[mm] + ' ' + yy,
      whole: useRange('m' + yy + pad(mm + 1)),
      prev: () => set({ cm: S.cm + 1 }),
      next: () => set({ cm: S.cm - 1 }),
      noNext: S.cm === 0,
      noPrev: first <= low,
      names: WEEK().map((w) => WD[w][0]),
      pad: Array(wo(first)).fill(0),
      days: t.map((x, i) => {
        const d = first + i,
          off = d > TODAY || d < low;
        return {
          d: i + 1,
          off,
          cls:
            (off ? 'q0' : 'q' + (x ? Math.max(1, Math.ceil(Math.sqrt(x / mx) * 6)) : 0)) +
            ((dv ? S.gd === d : S.range === 'd' + d) ? ' on' : ''),
          tip: tipT(fd(d), x ? `|${dur(x)}|watched` : '|Nothing|played'),
          go: useRange('d' + d),
        };
      }),
    },
  };
}
export { mins, wd };
