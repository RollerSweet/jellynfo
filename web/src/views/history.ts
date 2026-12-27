/* History: a list, a day or a week */
import { save } from '../lib/api';
import { FIL, S, set, table, to } from '../lib/app.svelte';
import { columns, guide, pv, sittings } from '../lib/charts';
import { dayD, dt, fd, fds, hm, TODAY, WD, wd, wo, YEAR, upTo } from '../lib/clock';
import { CK, epTxt, FIRST, KN, libOf, METH, PEO, type Play } from '../lib/model';
import { mins, pick, sdt, span, stopTx } from '../lib/query';
import { cap, dur, groupBy, hrs, num, pl, tipT, uniq } from '../lib/words';
import { current } from './filter';
import { fold, row, word } from './shared';

const day0 = (d: number) => (d === TODAY ? 'Today' : d === TODAY - 1 ? 'Yesterday' : fd(d));
export const presets = () =>
  (
    [
      ['Last night', { range: '1' }],
      ['Last weekend', { range: 'we' }],
      ['Movies this year', { kind: 'movie', range: 'y' + YEAR }],
      ['Still in progress', { st: 'open', range: '30' }],
      ['Stopped early', { st: 'left', range: '90' }],
      ['Watched again', { st: 'again', range: '90' }],
      ['Transcoded', { meth: 2, range: '30' }],
      ['Away from home', { net: 1, range: '30' }],
    ] as [string, any][]
  ).map(([l, o]) => {
    const f: any = { ...FIL, ...o },
      on = S.hv === 'list' && Object.keys(FIL).every((k) => JSON.stringify(f[k]) === JSON.stringify((S as any)[k]));
    return { l, on, go: () => set({ ...(on ? FIL : f), hn: 40, hv: 'list', pop: '', sel: null }) };
  });
export const view = (hv: string) =>
  set({ hv, sel: null, ...(S.hv === 'list' && hv !== 'list' ? { gd: Math.min(TODAY, span(S.range).b) } : {}) });

/* ---------- list ---------- */
export const COLS: [k: string, n: string, w: string][] = [
  ['st', 'When', '15%'],
  ['t', 'What', '26%'],
  ['p', 'Who', '11%'],
  ['b', 'How far', '14%'],
  ['min', 'Watched for', '9%'],
  ['d', 'On', '14%'],
  ['m', 'Playback', '11%'],
];
const BY: Record<string, (s: Play) => string | number> = {
  st: (s) => s.st,
  t: (s) => s.T.nn,
  p: (s) => s.P.n,
  b: (s) => s.b,
  min: (s) => s.min,
  d: (s) => s.D.n,
  m: (s) => s.m,
};
export const sortBy = (k: string) => set(S.so === k ? { sd: -S.sd, hn: 40 } : { so: k, sd: ['t', 'p', 'd'].includes(k) ? 1 : -1, hn: 40 });
export const matches = () => {
  const r = span(S.range);
  return pick({ a: r.a, b: r.b, ...current() });
};
export function list() {
  const l = matches(),
    g = BY[S.so] || BY.st,
    byDay = S.so === 'st',
    r = span(S.range);
  const so = byDay
    ? S.sd < 0
      ? l
      : [...l].reverse()
    : [...l].sort((a, b) => {
        const x = g(a),
          y = g(b);
        return (x < y ? -1 : x > y ? 1 : 0) * S.sd || b.st - a.st;
      });
  /* songs of one album are one row while the list runs by time */
  const all = byDay ? fold(S.sd < 0 ? so.slice(0, S.hn * 14) : so.slice(0, S.hn * 14).reverse()) : so.slice(0, S.hn + 1).map((s) => [s]),
    sets = byDay && S.sd > 0 ? all.reverse() : all,
    cut = sets.slice(0, S.hn),
    used = cut.reduce((n, x) => n + x.length, 0);
  const cnt = byDay ? groupBy(l, (s) => s.day) : null;
  let pd: number | null = null;
  const rows = cut.map((x) => {
    const s = x[0],
      nd = byDay && s.day !== pd,
      d = nd ? cnt!.get(s.day)! : null,
      v = row(x);
    pd = s.day;
    return {
      ...v,
      s,
      sd: nd,
      cls: byDay ? (nd ? 'nd' : 'sm0') : 'nd',
      dl: day0(s.day),
      dn: d ? `${pl(d.length, 'play')}, ${dur(mins(d))}` : '',
      tx: upTo(v.tm, v.end),
      date: byDay ? '' : `${fd(s.day)}`,
    };
  });
  const strip = columns(l, r, 'h', (b) => (b.v ? set({ range: b.v, hn: 40, sel: null }) : set({ hv: 'day', gd: r.a })));
  return {
    n: l.length,
    rows,
    strip,
    more: Math.max(0, l.length - used),
    sumA: l.length ? `${pl(l.length, 'play')}, ${dur(mins(l))}` : 'No plays match',
    sumB: l.length
      ? `${pl(uniq(l.map((s) => s.T)).length, 'title')}, ${pl(uniq(l.map((s) => s.P)).length, 'person', 'people')}, ${word(r.t)}`
      : 'Change a filter, or reset them all',
    hint: strip.word === 'hour' ? 'Click an hour to see this day person by person' : `Click a ${strip.word} to look closer`,
    tb: {
      head: ['Date', 'Start', 'Who', 'What', 'Result', 'Watched', 'Device', 'Playback'],
      rows: so
        .slice(0, 200)
        .map((s) => [sdt(s, 1), hm(s.st), s.P.n, `${s.T.n} ${epTxt(s) || s.nm}`.trim(), stopTx(s), dur(s.min), s.D.n, METH[s.m]]),
      note: l.length > 200 ? 'First 200 rows' : '',
    },
  };
}
/* what the list shows, as a file for a spreadsheet */
export function csv() {
  /* a spreadsheet would run a cell that starts like a formula */
  const cell = (x: string | number) => {
    let v = String(x);
    if (/^[=+\-@\t\r]/.test(v) && !/^-?\d+(\.\d+)?$/.test(v)) v = "'" + v;
    return /[",\n\r]/.test(v) ? `"${v.replace(/"/g, '""')}"` : v;
  };
  const day = (m: number) => dt(m).toISOString().slice(0, 16).replace('T', ' ');
  const head = [
    'Started',
    'Ended',
    'Person',
    'Title',
    'Season',
    'Episode',
    'Name',
    'Type',
    'Library',
    'Minutes watched',
    'Percent',
    'Result',
    'Playback',
    'Why transcoded',
    'Device',
    'App',
    'Away from home',
  ];
  const lines = matches().map((s) =>
    [
      day(s.st),
      s.live ? '' : day(s.end),
      s.P.n,
      s.T.n,
      s.se ?? '',
      s.ep ?? '',
      s.nm,
      KN[s.k],
      libOf(s.T.lib)?.name || '',
      Math.round(s.min),
      Math.round(s.b),
      stopTx(s),
      METH[s.m],
      s.why,
      s.D.n,
      s.D.app,
      s.net ? 'yes' : 'no',
    ]
      .map(cell)
      .join(','),
  );
  save('jellynfo-history.csv', '\ufeff' + [head.join(','), ...lines].join('\r\n') + '\r\n', 'text/csv');
}

/* ---------- one day ---------- */
export function day() {
  const g = guide(S.gd, current(), to);
  return { ...g, prev: () => set({ gd: S.gd - 1 }), next: () => set({ gd: Math.min(TODAY, S.gd + 1) }) };
}

/* ---------- one week ---------- */
export function week() {
  const mon = S.gd - wo(S.gd),
    l = pick({ a: mon, b: mon + 6, ...current() }),
    by = groupBy(l, (s) => s.P.i + '_' + s.day);
  const days = Array.from({ length: 7 }, (_, i) => {
    const d = mon + i,
      m = mins(l.filter((s) => s.day === d));
    return {
      d,
      n: WD[wd(d)],
      dt: String(dayD(d).getUTCDate()),
      cls: d === TODAY ? 'td' : d > TODAY ? 'ft' : '',
      off: d > TODAY || d < FIRST,
      t: m ? hrs(m) + ' h' : '',
      go: () => set({ hv: 'day', gd: d }),
    };
  });
  const shown = PEO.filter((p) => (!S.who.length || S.who.includes(p.i)) && (PEO.length < 13 || l.some((s) => s.P === p)));
  const rows = shown.map((p) => {
    const m = mins(l.filter((s) => s.P === p));
    return {
      ...pv(p),
      go: () => to.person(p.i),
      t: m ? dur(m) : 'Nothing',
      c: days.map((x) => {
        const g = [...groupBy(by.get(p.i + '_' + x.d) || [], (s) => s.T)]
          .map(([t, s]) => ({ t, s }))
          .sort((a, b) => a.s[a.s.length - 1].st - b.s[b.s.length - 1].st);
        return {
          cls: x.cls,
          d: x.d,
          i: g
            .slice(0, 3)
            .map(({ t, s }) => ({
              key: t.i,
              n: t.n + (s.length > 1 && t.k !== 'music' ? ` ×${s.length}` : ''),
              k: CK[t.k] + (s.some((y) => y.ok || y.live || y.unk) ? '' : ' op'),
              tip: tipT(
                t.n,
                `|${p.n}|${x.n} ${x.dt}`,
                `|${hm(s[s.length - 1].st)}|${s.length > 1 ? 'first start, ' + pl(s.length, t.k === 'show' ? 'episode' : t.k === 'music' ? 'song' : 'play') : 'start'}`,
                `|${dur(mins(s))}|${s.length === 1 ? stopTx(s[0]).toLowerCase() : 'in all'}`,
              ),
              go: () => to.title(t.i),
            })),
          more: g.length > 3 ? { n: `${g.length - 3} more`, go: () => set({ hv: 'day', gd: x.d }) } : null,
        };
      }),
    };
  });
  return {
    days,
    rows,
    name: `${fds(mon)} to ${fds(mon + 6)}`,
    sum: l.length ? `${dur(mins(l))} in ${pl(l.length, 'play')}` : 'Nothing was played',
    last: mon + 6 >= TODAY,
    first: mon <= FIRST,
    prev: () => set({ gd: Math.max(FIRST, S.gd - 7) }),
    next: () => set({ gd: Math.min(TODAY, S.gd + 7) }),
    tb: {
      head: ['Who', ...days.map((d) => d.n + ' ' + d.dt)],
      rows: shown.map((p) => [p.n, ...days.map((d) => uniq((by.get(p.i + '_' + d.d) || []).map((s) => s.T.n)).join(', ') || '–')]),
    },
  };
}
export { cap, num, sittings, table };
