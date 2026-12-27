/* Patterns: what is owned against what is watched, by whom, how far and how soon. */
import { S, table } from '../lib/app.svelte';
import { pv, stack, type Bucket } from '../lib/charts';
import { ago, DAY, dayD, fd, fds, hm, MO, MOL, TODAY, wall, yday, YEAR } from '../lib/clock';
import { files, kindOfLib, type Part } from '../lib/files.svelte';
import { CK, epTxt, FIRST, KINDS, KN, MOVIES, personOf, START, type Kind, type Person, type Title } from '../lib/model';
import { pick } from '../lib/query';
import { cap, dur, gb, groupBy, nice, num, P, pl, R1, sum, tipT } from '../lib/words';
import type { Line } from '../ui/Plot.svelte';
import { binges, toHistory, toLibrary } from './shared';

const pc = (v: number) => Math.round(v) + '%';
const NICE: Record<string, string> = {
  'Science Fiction': 'sci-fi',
  'Sci-Fi & Fantasy': 'sci-fi and fantasy',
  Thriller: 'thrillers',
  Family: 'family movies',
  Mystery: 'mysteries',
  Documentary: 'documentaries',
  War: 'war movies',
  Western: 'westerns',
  Music: 'music films',
  Musical: 'musicals',
};
const word = (g: string) => NICE[g] || g.toLowerCase();
export const who = () => personOf(S.ip);
const ids = () => (who() ? [S.ip] : []);
const mine = () => pick({ a: FIRST, b: TODAY, who: ids() });
const ticks = (ns: { st: number; top: number }, f: (v: number) => string) => {
  const o = [];
  for (let v = 0; v <= ns.top + 1e-9; v += ns.st) o.push({ y: P((v / ns.top) * 100), lab: f(R1(v)) });
  return o;
};
/* the last time one person, or anyone, played a title; 0 when seen without a date, null when never */
const seen = (t: Title, p?: Person) => {
  if (!p) return t.last ? t.last.day : null;
  const s = t.ses.find((x) => x.P === p),
    x = t.st.find((y) => y.P === p);
  return s ? s.day : x?.l ? Math.floor(x.l / DAY) : t.who.includes(p.i) ? 0 : null;
};

/* what you own against what you watch */
export function owned() {
  const m = mine().filter((s) => s.k === 'movie'),
    n = MOVIES.length || 1,
    G = new Map<string, { o: number; w: number }>();
  const at = (g: string) => G.get(g) || G.set(g, { o: 0, w: 0 }).get(g)!;
  for (const t of MOVIES) for (const g of t.g) at(g).o += 100 / n;
  for (const s of m) for (const g of s.T.g) at(g).w += 100 / m.length;
  const l = [...G]
    .map(([g, x]) => ({ g, ...x, d: x.w - x.o }))
    .filter((x) => x.o > 3 || x.w > 3)
    .sort((a, b) => b.o - a.o)
    .slice(0, 14)
    .sort((a, b) => b.d - a.d);
  if (l.length < 3 || m.length < 5) return null;
  const ns = nice(Math.max(...l.map((x) => Math.max(x.o, x.w))), 4),
    up = l[0],
    dn = l[l.length - 1];
  return {
    up,
    dn,
    t: ticks(ns, (v) => v + '%').map((k) => ({ x: k.y, lab: k.lab })),
    s: `${up.g} is ${pc(up.o)} of the movies but ${pc(up.w)} of the plays`,
    rows: l.map((x) => ({
      n: x.g,
      o: P((x.o / ns.top) * 100),
      w: P((x.w / ns.top) * 100),
      l: P((Math.min(x.o, x.w) / ns.top) * 100),
      r: P((Math.abs(x.d) / ns.top) * 100),
      cls: x.d > 0 ? 'up' : 'dn',
      v: Math.round(x.d) === 0 ? 'Even' : (x.d > 0 ? '+' : '−') + Math.abs(Math.round(x.d)),
      tip: tipT(x.g, `|${pc(x.o)}|of the movies you own`, `|${pc(x.w)}|of the movie plays`),
      al: `${x.g}: ${pc(x.o)} of the movies, ${pc(x.w)} of the plays`,
      go: toLibrary({ lg: x.g }),
    })),
    tb: {
      head: ['Genre', 'Share of movies', 'Share of plays'],
      rows: l.map((x) => [x.g, pc(x.o), pc(x.w)]),
      note: 'A movie with two genres counts for both',
    },
  };
}
export function heading() {
  const p = who(),
    l = mine(),
    g = owned(),
    clear = g && g.up.d >= 1.5 && g.dn.d <= -1.5;
  return {
    h1: !l.length
      ? p
        ? `${p.n} has not watched anything yet`
        : 'Nothing has been watched yet'
      : clear
        ? p
          ? `${p.n} goes for ${word(g.up.g)}, not for ${word(g.dn.g)}`
          : `You own more ${word(g.dn.g)} than you watch`
        : p
          ? `What ${p.n} watches`
          : 'What you own, and what you watch',
    s: l.length ? `Counted from ${pl(l.length, 'play')} since ${fd(l[l.length - 1].day, 1)}` : '',
  };
}

/* how often a movie is finished, by length */
export function lengths() {
  const dn = mine().filter((s) => s.k === 'movie' && !s.live && !s.unk && s.T.len),
    LB: [number, number, string][] = [
      [0, 90, '< 1 h 30'],
      [90, 105, '1 h 30'],
      [105, 120, '1 h 45'],
      [120, 135, '2 h'],
      [135, 150, '2 h 15'],
      [150, 165, '2 h 30'],
      [165, 9999, '2 h 45 up'],
    ];
  const v = LB.map(([a, b, x]) => {
    const m = dn.filter((s) => s.T.len >= a && s.T.len < b);
    return {
      x,
      n: m.length,
      v: m.length > 2 ? (m.filter((s) => s.ok).length / m.length) * 100 : null,
      t: a ? (b > 900 ? `${dur(a)} and longer` : `${dur(a)} to ${dur(b - 1)}`) : 'Under 1 h 30 m',
    };
  });
  const k = v.filter((x) => x.v != null),
    a = k[0],
    b = k[k.length - 1];
  if (k.length < 2) return null;
  return {
    b: v.map((x) => ({
      x: x.x,
      v: x.v == null ? '–' : pc(x.v),
      h: x.v == null ? '0' : P(x.v * 0.86),
      cls: 'm',
      tip: tipT(x.t, x.v == null ? '|Too few plays|to tell' : `|${pc(x.v)}|watched to the end`, `|${pl(x.n, 'play')}|`),
    })),
    s: `${pc(a.v!)} for the shortest movies, ${pc(b.v!)} for the longest`,
    tb: { head: ['Length', 'Finished', 'Plays'], rows: v.map((x) => [x.t, x.v == null ? '–' : pc(x.v), num(x.n)]) },
  };
}
/* where the unfinished ones stop */
export function stops() {
  const l = mine().filter((s) => s.k === 'movie' && !s.live && !s.unk && !s.ok),
    n = Array(9).fill(0) as number[];
  if (l.length < 4) return null;
  for (const s of l) n[Math.min(8, Math.floor(s.b / 10))]++;
  const mx = Math.max(...n),
    so = l.map((s) => s.b).sort((a, b) => a - b),
    md = so[Math.floor(so.length / 2)];
  return {
    b: n.map((x, i) => ({
      x: `${i * 10}%`,
      v: x ? String(x) : '',
      h: P((x / mx) * 86),
      cls: 'm',
      tip: tipT(
        `Stopped at ${i * 10} to ${i * 10 + 9}%`,
        `|${x ? pl(x, 'play') : 'Nothing'}|${x ? pc((x / l.length) * 100) + ' of all early stops' : ''}`,
      ),
    })),
    s: `Half of the ${num(l.length)} early stops come before the ${Math.round(md)}% mark`,
    tb: { head: ['Point in the movie', 'Stopped there'], rows: n.map((x, i) => [`${i * 10} to ${i * 10 + 9}%`, num(x)]) },
  };
}

/* this year against last year, running total */
export function twoYears(): (Line & { s: string }) | null {
  const add = (y: number) => {
    const a = yday(y, 0, 1),
      v = Array(366).fill(0) as number[];
    for (const s of pick({ a, b: yday(y, 11, 31), who: ids() })) v[s.day - a] += s.min / 60;
    let t = 0;
    return v.map((x) => (t += x));
  };
  const a = add(YEAR - 1),
    b = add(YEAR),
    n = TODAY - yday(YEAR, 0, 1),
    two = a[365] > 0,
    late = START > yday(YEAR - 1, 0, 8);
  if (!b[n] && !two) return null;
  const ns = nice(Math.max(a[365], b[n], 1) * 1.02, 4),
    X = (d: number) => R1((d / 365) * 100),
    Y = (v: number) => R1(100 - (v / ns.top) * 100),
    df = b[n] - a[n];
  const line = (v: number[], to: number) => {
    const o = [];
    for (let d = 0; d < to; d += 4) o.push(`${X(d)},${Y(v[d])}`);
    o.push(`${X(to)},${Y(v[to])}`);
    return o.join('L');
  };
  let e1 = Y(b[n]),
    e0 = Y(a[365]);
  if (two && Math.abs(e1 - e0) < 15) {
    const m = (e1 + e0) / 2,
      k = e1 < e0 ? -7.5 : 7.5;
    e1 = m + k;
    e0 = m - k;
  }
  return {
    ticks: ticks(ns, (v) => (v ? num(v) + 'h' : '0')),
    paths: [
      ...(two ? [{ cls: 'l5', d: 'M' + line(a, 365) }] : []),
      { cls: 'f6', d: `M0,100L${line(b, n)}L${X(n)},100Z` },
      { cls: 'l6', d: 'M' + line(b, n) },
    ],
    x: MO.map((m, i) => ({ x: P(X(yday(YEAR, i, 1) - yday(YEAR, 0, 1))), lab: i % 2 ? '' : m })),
    hot: Array.from({ length: 52 }, (_, w) => {
      const d = Math.min(365, w * 7 + 3);
      return {
        tip: tipT(
          `Up to ${fds(yday(YEAR, 0, 1) + d).replace(/ \d{4}$/, '')}`,
          d <= n ? `|${num(b[d])} h|this year` : '',
          two ? `|${num(a[d])} h|last year` : '',
        ),
      };
    }),
    ends: [
      { x: '100%', y: P(e1), a: String(YEAR), b: num(b[n]) + ' h so far', cls: '' },
      ...(two ? [{ x: '100%', y: P(e0), a: String(YEAR - 1), b: num(a[365]) + ' h', cls: 'mu' }] : []),
    ],
    s: !two
      ? 'Hours watched, running total'
      : (Math.abs(df) < 5
          ? 'Level with the same day last year'
          : `${num(Math.abs(df))} hours ${df > 0 ? 'more' : 'less'} than by the same day last year`) +
        (late ? `, which counts from ${fds(START)} only` : ''),
    tb: {
      head: ['Up to the end of', String(YEAR), ...(two ? [String(YEAR - 1)] : [])],
      rows: MOL.map((m, i) => {
        const d = yday(YEAR, i + 1, 0) - yday(YEAR, 0, 1),
          was = yday(YEAR, i, 1) - yday(YEAR, 0, 1) > n;
        return [m, was ? '–' : d <= n ? num(b[d]) + ' h' : num(b[n]) + ' h so far', ...(two ? [num(a[d]) + ' h'] : [])];
      }),
    },
  };
}

/* the longest sittings */
export function longest() {
  const l = binges(mine())
      .filter((x) => x.n > 1)
      .slice(0, 6),
    mx = l.length ? l[0].m : 1;
  return l.map((x) => ({
    key: `${x.p.i}.${x.t.i}.${x.day}`,
    p: pv(x.p),
    t: x.t.n,
    s: `${who() ? '' : x.p.n + ', '}${pl(x.n, 'episode')}, ${fd(x.day)}`,
    v: dur(x.m),
    e: [...x.l].reverse().map((s) => P((s.min / mx) * 100)),
    tip: tipT(
      x.t.n,
      `|${pl(x.n, 'episode')}|${epTxt(x.l[x.l.length - 1])} to ${epTxt(x.l[0])}`,
      `|${hm(x.l[x.l.length - 1].st)} to ${hm(x.l[0].end)}|${fd(x.day)}`,
    ),
    go: toHistory({ range: 'd' + x.day, who: [x.p.i] }),
  }));
}

/* movies by decade: seen this year, seen before, never */
export function decades() {
  const p = who(),
    by = [
      ...groupBy(
        MOVIES.filter((t) => t.y),
        (t) => Math.floor(t.y / 10) * 10,
      ),
    ].sort((a, b) => a[0] - b[0]);
  if (by.length < 2) return null;
  const bk: (Bucket & { o: Record<string, number> })[] = by.map(([d, m]) => {
    const o = { a: 0, b: 0, c: 0 },
      plays = (t: Title) => (p ? t.ses.filter((s) => s.P === p).length : t.plays);
    for (const t of m) {
      const x = seen(t, p);
      o[x == null ? 'c' : x >= yday(YEAR, 0, 1) ? 'a' : 'b']++;
    }
    const last = (t: Title) => {
      const x = seen(t, p);
      return x == null ? 'Never' : !x ? 'Played' : cap(ago(x * DAY + 720));
    };
    return {
      o,
      t: `Movies from the ${d}s`,
      x: `${String(d).slice(2)}s`,
      go: table(`Movies from the ${d}s`, {
        head: ['Movie', 'Year', 'Plays', 'Last played'],
        rows: [...m].sort((x, y) => (seen(y, p) ?? -1) - (seen(x, p) ?? -1)).map((t) => [t.n, t.y, plays(t), last(t)]),
      }),
    };
  });
  const v = stack(bk, {
    k: [
      ['a', 'p1', 'Played this year'],
      ['b', 'p2', 'Played before that'],
      ['c', 'p3', 'Never played'],
    ],
    f: (x) => pl(x, 'movie'),
    th: 'Decade',
    n: 5,
    tw: 'in the library',
    whole: true,
  });
  const w = bk
    .map((x) => ({ x: x.t.replace('Movies from the ', ''), n: v.tot(x), v: (x.o.c / v.tot(x)) * 100 }))
    .filter((x) => x.n > 7)
    .sort((a, b) => b.v - a.v)[0];
  return {
    v,
    s: w && w.v >= 1 ? `${pc(w.v)} of the ${w.x} movies were never played${p ? ' by ' + p.n : ''}` : 'Every decade has been played',
  };
}

/* library size, month by month, by the date each file was added */
export function growth(): (Line & { s: string; k: Kind[] }) | null {
  const f = files();
  if (!f) return null;
  const by = new Map<number, Record<Kind, number>>(),
    n = new Map<number, number>();
  for (const g of f.growth) {
    const k = kindOfLib(g.lib);
    if (!k) continue;
    const o = by.get(g.m) || by.set(g.m, { movie: 0, show: 0, music: 0, other: 0 }).get(g.m)!;
    o[k] += g.z / 1e9;
    n.set(g.m, (n.get(g.m) || 0) + g.n);
  }
  const ms = [...by].sort((a, b) => a[0] - b[0]).slice(-25),
    last = ms[ms.length - 1];
  if (ms.length < 3) return null;
  const all = (o: Record<Kind, number>) => sum(KINDS, (k) => o[k]),
    K = KINDS.filter((k) => last[1][k] > all(last[1]) * 0.002),
    tera = all(last[1]) > 2000,
    one = tera ? 1000 : 1,
    ns = nice((all(last[1]) / one) * 1.02, 4),
    u = tera ? ' TB' : ' GB',
    N = ms.length - 1;
  const X = (i: number) => R1((i / N) * 100),
    Y = (v: number) => R1(100 - (v / one / ns.top) * 100),
    day = (m: number) => Math.min(TODAY, Math.floor(wall(m) / DAY) - 1);
  const line = (upto: number) => ms.map(([, o], i) => `${X(i)},${Y(sum(K.slice(0, upto), (k) => o[k]))}`);
  const y0 = [...ms].reverse().find(([m]) => day(m) < yday(YEAR, 0, 1)),
    grew = all(last[1]) - (y0 ? all(y0[1]) : 0);
  return {
    k: K,
    ticks: ticks(ns, (v) => (v ? num(v) + u : '0')),
    paths: [
      ...K.map((k, j) => ({ cls: 'fs ' + CK[k], d: `M${line(j + 1).join('L')}L${j ? line(j).reverse().join('L') : '100,100L0,100'}Z` })),
      ...K.slice(0, -1).map((_, j) => ({ cls: 'gp1', d: 'M' + line(j + 1).join('L') })),
    ],
    x: ms
      .map(([m], i) => ({ i, d: dayD(day(m)) }))
      .filter((x) => x.i % 6 === 0 && x.i < N)
      .map((x) => ({ x: P(X(x.i)), lab: MO[x.d.getUTCMonth()] + (x.i % 12 === 0 ? ' ' + x.d.getUTCFullYear() : '') })),
    hot: ms.map(([m, o]) => ({
      tip: tipT(day(m) === TODAY ? 'Today' : fds(day(m), 1), `|${gb(all(o))}|in total`, ...K.map((k) => `${CK[k]}|${gb(o[k])}|${KN[k]}`)),
    })),
    ends: [],
    s: `${gb(grew)} added this year, ${gb(all(last[1]))} in all`,
    tb: {
      head: ['Date', ...K.map((k) => KN[k]), 'Total', 'Files'],
      rows: ms.map(([m, o]) => [day(m) === TODAY ? 'Today' : fds(day(m), 1), ...K.map((k) => gb(o[k])), gb(all(o)), num(n.get(m) || 0)]),
      note: 'Going by the date each file was added. Files that were removed since are not counted.',
    },
  };
}

/* days from arriving in the library to the first play */
export function firstPlay(): (Line & { s: string }) | null {
  const p = who();
  for (const H of [180, 90, 30]) {
    const l = MOVIES.filter((t) => t.add && t.addD <= TODAY - H && t.addD >= START).map((t) => {
      const s = [...t.ses].reverse().find((x) => (!p || x.P === p) && x.day >= t.addD);
      return s ? s.day - t.addD : Infinity;
    });
    if (l.length < 6) continue;
    const by = (d: number) => (l.filter((x) => x <= d).length / l.length) * 100,
      half = Array.from({ length: H + 1 }, (_, d) => d).find((d) => by(d) >= 50),
      line = Array.from({ length: 61 }, (_, i) => `${R1((i / 60) * 100)},${R1(100 - by((i * H) / 60))}`);
    return {
      ticks: [0, 25, 50, 75, 100].map((v) => ({ y: P(v), lab: v + (v ? '%' : '') })),
      paths: [
        { cls: 'fs m lo', d: `M0,100L${line.join('L')}L100,100Z` },
        { cls: 'l6 mm', d: 'M' + line.join('L') },
      ],
      x: [0, 1, 2, 3].map((i) => ({ x: P((i / 3) * 100), lab: !i ? 'Added' : i === 3 ? H + ' days' : String((H / 3) * i) })),
      ends: [],
      hot: Array.from({ length: 30 }, (_, i) => ({
        tip: tipT(`Within ${pl(Math.round(((i + 0.5) * H) / 30), 'day')}`, `|${pc(by(Math.round(((i + 0.5) * H) / 30)))}|had been played`),
      })),
      s:
        half != null
          ? `Half of new movies are played ${half ? 'within ' + pl(half, 'day') : 'on the day they arrive'}`
          : `${pc(by(H))} are played within ${H} days`,
      tb: {
        head: ['Days in the library', 'Played by then'],
        rows: [1, 7, 14, 30, 60, 90, 120, 180].filter((d) => d <= H).map((d) => [String(d), pc(by(d))]),
        note: `Counted from ${pl(l.length, 'movie')} that have been here for at least ${H} days`,
      },
    };
  }
  return null;
}

/* what the files are made of */
export const PARTS: [
  keyof Pick<import('../lib/files.svelte').Files, 'picture' | 'video' | 'hdr' | 'audio' | 'container'>,
  string,
  string,
][] = [
  ['picture', 'Picture', 'Resolution'],
  ['video', 'Video', 'Video format'],
  ['hdr', 'HDR', 'Brightness range'],
  ['audio', 'Sound', 'Sound format'],
  ['container', 'File', 'File type'],
];
export function made(part: (typeof PARTS)[number][0]) {
  const f = files();
  if (!f) return null;
  const by = new Map<string, { n: number; z: number }>();
  for (const x of f[part] as Part[]) {
    const k = kindOfLib(x.lib);
    if (!k || (k === 'music' && part !== 'audio')) continue;
    const o = by.get(x.k || 'Unknown') || by.set(x.k || 'Unknown', { n: 0, z: 0 }).get(x.k || 'Unknown')!;
    o.n += x.n;
    o.z += x.z / 1e9;
  }
  const l = [...by].sort((a, b) => b[1].n - a[1].n),
    n = sum(l, (x) => x[1].n) || 1,
    mx = l.length ? l[0][1].n : 1,
    name = (k: string) => (part === 'container' ? k.toUpperCase() : k);
  return {
    l: l
      .slice(0, 8)
      .map(([k, x]) => ({
        n: name(k),
        w: P((x.n / mx) * 100),
        t: pc((x.n / n) * 100),
        tip: tipT(name(k), `|${pl(x.n, 'file')}|${pc((x.n / n) * 100)} of all`, x.z ? `|${gb(x.z)}|` : ''),
        go: part === 'picture' ? toLibrary({ lq: k }) : undefined,
      })),
    s: l.length ? `${name(l[0][0])} is the most common, ${pc((l[0][1].n / n) * 100)} of ${pl(n, 'file')}` : 'No details yet',
    tb: { head: ['Kind', 'Files', 'Share', 'Size'], rows: l.map(([k, x]) => [name(k), num(x.n), pc((x.n / n) * 100), gb(x.z)]) },
  };
}
