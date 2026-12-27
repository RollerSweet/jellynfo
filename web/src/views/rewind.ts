/* A year in numbers, for everyone or for one person. */
import { S, set } from '../lib/app.svelte';
import { pv } from '../lib/charts';
import { DAY, dt, fd, fds, hh, hm, MO, MOL, TODAY, yday, YEAR } from '../lib/clock';
import { CK, KINDS, KN, PEO, personOf, SES, START, YEARS, type Kind, type Person, type Play, type Title } from '../lib/model';
import { finished, mins, pick } from '../lib/query';
import { dur, groupBy, hrs, nice, num, P, pl, R1, sum, tipT, uniq } from '../lib/words';
import { binges, toHistory, topT } from './shared';

const TAU = 2 * Math.PI;
export const who = () => personOf(S.rp);
export const year = () => (YEARS.includes(S.ry) ? S.ry : YEAR);
const from = () => yday(year(), 0, 1);
const plays = (p = who()) => pick({ a: from(), b: yday(year(), 11, 31), who: p ? [p.i] : [] });
const hour = (s: Play) => dt(s.st).getUTCHours();
const open = (o: any = {}) => toHistory({ who: who() ? [S.rp] : [], range: 'y' + year(), ...o });
export const pickYear = (y: number) => set({ ry: y === YEAR ? 0 : y });
export const pickWho = (i: number) => set({ rp: i });

export function head() {
  const p = who(),
    y = year(),
    l = plays(),
    T = mins(l),
    d = Math.round(T / 1440),
    late = START > from() + 6;
  return {
    h1: !l.length ? `Nothing was watched in ${y}` : p ? `${p.n} watched ${hrs(T)} hours in ${y}` : `${hrs(T)} hours watched in ${y}`,
    none: !l.length,
    s: `${late ? `Counted from ${fds(START)}` : y === YEAR ? `${p ? p.n + "'s" : 'The'} year so far, from 1 January to today` : `All of ${y}`}.${d > 1 ? ` That is ${num(d)} days and nights without a break.` : ''}`,
  };
}

/* the three big numbers beside the ring */
export function big() {
  const l = plays(),
    make = (k: Kind, one: string, many: string, by: 'n' | 'm', different: (u: number) => string) => {
      const m = l.filter((s) => s.k === k),
        r = [...groupBy(m, (s) => s.T)]
          .map(([t, x]) => ({ t, n: x.length, m: mins(x) }))
          .sort((a, b) => (by === 'm' ? b.m - a.m : b.n - a.n || b.m - a.m)),
        t = r[0];
      return {
        k: CK[k],
        big: num(m.length),
        lab: m.length === 1 ? one : many,
        sub: m.length ? `${different(r.length)}, ${hrs(mins(m))} hours` : 'Nothing this year',
        t: t?.t as Title | undefined,
        tl: by === 'm' ? 'Most watched' : 'Most played',
        ts: !t ? '' : by === 'm' ? hrs(t.m) + ' hours' : pl(t.n, 'play'),
      };
    };
  return [
    make('movie', 'movie played', 'movies played', 'n', (u) => `${num(u)} different ones`),
    make('show', 'episode played', 'episodes played', 'm', (u) => `from ${pl(u, 'show')}`),
    make('music', 'song played', 'songs played', 'n', (u) => `from ${pl(u, 'album')}`),
  ];
}

/* a ring with one bar per day */
export function ring() {
  const y = year(),
    Y0 = from(),
    N = yday(y, 11, 31) - Y0 + 1,
    n = Math.min(TODAY - Y0 + 1, N),
    l = plays(),
    K = KINDS.filter((k) => l.some((s) => s.k === k)),
    D = Array.from({ length: N }, () => K.map(() => 0));
  for (const s of l) if (D[s.day - Y0]) D[s.day - Y0][K.indexOf(s.k)] += s.min / 60;
  const tot = D.map((d) => sum(d, (x) => x)),
    mx = Math.max(...tot, 0.5),
    RA = 116,
    RB = 284,
    rr = (v: number) => RA + ((RB - RA) * v) / mx,
    pt = (r: number, a: number) => `${(300 + r * Math.sin(a)).toFixed(1)},${(300 - r * Math.cos(a)).toFixed(1)}`;
  const bars = K.map((k, j) => ({
    k,
    c: CK[k],
    d:
      D.map((d, i) => {
        if (!d[j]) return '';
        const b = sum(d.slice(0, j), (x) => x),
          r0 = rr(b) + (b ? 0.8 : 0),
          r1 = rr(b + d[j]),
          a0 = (i / N) * TAU + 0.0021,
          a1 = ((i + 1) / N) * TAU - 0.0021;
        return r1 > r0 ? `M${pt(r0, a0)}L${pt(r1, a0)}L${pt(r1, a1)}L${pt(r0, a1)}Z` : '';
      }).join('') || 'M0,0',
  }));
  const weeks = Array.from({ length: 52 }, (_, w) => {
    const d0 = w * 7,
      d1 = w === 51 ? N : d0 + 7,
      a0 = (d0 / N) * TAU,
      a1 = (d1 / N) * TAU,
      o = K.map((_, j) => sum(D.slice(d0, d1), (d) => d[j])),
      t = sum(o, (x) => x),
      f = d0 < n;
    return {
      d: `M${pt(RA - 6, a0)}L${pt(RB + 6, a0)}A${RB + 6},${RB + 6} 0 0 1 ${pt(RB + 6, a1)}L${pt(RA - 6, a1)}A${RA - 6},${RA - 6} 0 0 0 ${pt(RA - 6, a0)}Z`,
      go: f
        ? open({
            range: `c${new Date((Y0 + d0) * 864e5).toISOString().slice(0, 10)}_${new Date(Math.min(TODAY, Y0 + d1 - 1) * 864e5).toISOString().slice(0, 10)}`,
          })
        : undefined,
      tip: f
        ? tipT(
            `${fds(Y0 + d0)} to ${fds(Math.min(TODAY, Y0 + d1 - 1))}`,
            `|${t ? dur(t * 60) : 'Nothing'}|${t ? 'in total' : 'watched'}`,
            ...o.map((v, j) => (v ? `${CK[K[j]]}|${dur(v * 60)}|${KN[K[j]]}` : '')),
          )
        : '',
    };
  });
  const ns = nice(mx, 3),
    rings = [];
  for (let v = ns.st; v < mx; v += ns.st)
    rings.push({
      d: `M300,${R1(300 - rr(v))}A${R1(rr(v))},${R1(rr(v))} 0 1 1 299.9,${R1(300 - rr(v))}`,
      y: R1(300 - rr(v) + 4),
      lab: `${R1(v)} h`,
    });
  const T = mins(l),
    best = tot.indexOf(Math.max(...tot)),
    p = who(),
    at = (i: number) => yday(y, i, 1) - Y0;
  return {
    bars,
    weeks,
    rings,
    big: hrs(T),
    avg: `${dur(T / Math.max(1, n - Math.max(0, START - Y0)))} a day`,
    k: K.map((k) => [k, CK[k], KN[k]] as [string, string, string]),
    months: MO.map((m, i) => ({
      m,
      x: R1(300 + 304 * Math.sin(((at(i) + 15) / N) * TAU)),
      y: R1(300 - 304 * Math.cos(((at(i) + 15) / N) * TAU) + 5),
      t: `M${pt(RA - 12, (at(i) / N) * TAU)}L${pt(RA - 5, (at(i) / N) * TAU)}`,
    })),
    s: l.length
      ? `One bar per day, ${p ? 'for ' + p.n : PEO.length > 1 ? `all ${PEO.length} people together` : 'for everyone'}. The longest is ${fd(Y0 + best)}`
      : 'One bar per day',
    tb: {
      head: ['Month', ...K.map((k) => KN[k]), 'Total'],
      rows: MOL.map((m, i) => {
        const o = K.map((_, j) => sum(D.slice(at(i), i === 11 ? N : at(i + 1)), (d) => d[j]));
        return [m, ...o.map((v) => (v ? hrs(v * 60) + ' h' : '–')), hrs(sum(o, (x) => x) * 60) + ' h'];
      }),
    },
  };
}

/* the most played movie of every month */
export function months() {
  const y = year(),
    l = plays().filter((s) => s.k === 'movie');
  return MOL.map((m, i) => {
    const a = yday(y, i, 1),
      b = yday(y, i + 1, 0),
      r = [
        ...groupBy(
          l.filter((s) => s.day >= a && s.day <= b),
          (s) => s.T,
        ),
      ]
        .map(([t, x]) => ({ t, n: x.length, m: mins(x) }))
        .sort((c, d) => d.n - c.n || d.m - c.m)[0];
    return { m, t: r?.t, s: r ? pl(r.n, 'play') : a > TODAY ? '' : 'No movie' };
  });
}

export function records() {
  const p = who(),
    Y0 = from(),
    l = plays(),
    by = new Map<number, number>(),
    end = Math.min(TODAY, yday(year(), 11, 31));
  if (!l.length) return [];
  for (const s of l) by.set(s.day, (by.get(s.day) || 0) + s.min);
  const [bd, bm] = [...by].reduce((a, b) => (b[1] > a[1] ? b : a));
  let run = 0,
    br = 0,
    be = 0;
  for (let d = Y0; d <= end; d++) {
    run = by.has(d) ? run + 1 : 0;
    if (run > br) {
      br = run;
      be = d;
    }
  }
  const past = l.filter((s) => !s.live),
    late = past.length ? past.reduce((a, b) => (b.end - b.day * DAY > a.end - a.day * DAY ? b : a)) : null,
    seen = new Set<Title>();
  let fresh = 0;
  for (let i = SES.length - 1; i >= 0; i--) {
    const s = SES[i];
    if ((p && s.P !== p) || seen.has(s.T)) continue;
    seen.add(s.T);
    if (s.day >= Y0 && s.day <= end) fresh++;
  }
  const u = uniq(l.map((s) => s.T)).length;
  return [
    { l: 'Biggest day', a: fd(bd), b: `${dur(bm)} in ${pl(l.filter((s) => s.day === bd).length, 'play')}`, go: open({ range: 'd' + bd }) },
    {
      l: 'Longest streak',
      a: pl(br, 'day'),
      b: br > 1 ? `${fds(be - br + 1)} to ${fds(be)}, something every day` : fd(be),
      go: open(
        br > 1
          ? { range: `c${new Date((be - br + 1) * 864e5).toISOString().slice(0, 10)}_${new Date(be * 864e5).toISOString().slice(0, 10)}` }
          : { range: 'd' + be },
      ),
    },
    ...(late
      ? [
          {
            l: 'Latest night',
            a: hm(late.end),
            b: `${p ? '' : late.P.n + ', '}${late.T.n}, ${fd(late.day)}`,
            go: open({ range: 'd' + late.day, who: [late.P.i] }),
          },
        ]
      : []),
    START < Y0
      ? { l: 'Played for the first time', a: pl(fresh, 'title'), b: `out of ${num(u)} played this year`, go: open() }
      : { l: 'Different titles', a: num(u), b: `in ${pl(l.length, 'play')}`, go: open() },
  ];
}

/* one award each: whoever leads gets it, and nobody gets two while others have none */
export function awards() {
  const part = (l: Play[], f: (s: Play) => any) => Math.round((sum(l, (s) => (f(s) ? s.min : 0)) / (mins(l) || 1)) * 100);
  const A: [string, (l: Play[]) => number, (v: number, l: Play[]) => string, number][] = [
    ['Night owl', (l) => part(l, (s) => hour(s) >= 22 || hour(s) < 5), (v) => `${v}% of it started after ${hh(22)}`, 5],
    ['Early bird', (l) => part(l, (s) => hour(s) >= 5 && hour(s) < 12), (v) => `${v}% of it started before noon`, 5],
    [
      'Movie buff',
      (l) => uniq(l.filter((s) => s.k === 'movie' && s.ok).map((s) => s.T)).length,
      (v) => `${v} different movies finished`,
      2,
    ],
    [
      'Binge champion',
      (l) => {
        const b = binges(l)[0];
        return b && b.n > 1 ? Math.round(b.m) : 0;
      },
      (_, l) => {
        const b = binges(l)[0];
        return `${pl(b.n, 'episode')} of ${b.t.n} in one day`;
      },
      1,
    ],
    ['On the road', (l) => part(l, (s) => s.net), (v) => `${v}% watched away from home`, 5],
    ['On repeat', (l) => part(l, (s) => s.again), (v) => `${v}% of it seen before`, 5],
    ['House DJ', (l) => Math.round(mins(l.filter((s) => s.k === 'music'))), (v) => `${hrs(v)} hours of music`, 30],
    ['Sees it through', (l) => (l.length > 9 ? Math.round(finished(l)) : 0), (v) => `${v}% of everything finished`, 50],
  ];
  const list = PEO.map((p) => ({ p, l: plays(p) })).filter((x) => x.l.length > 4);
  if (list.length < 2) return { l: [], all: false };
  const all: { a: number; p: number; v: number; rk: number; lead: number }[] = [];
  A.forEach((a, i) => {
    const v = list.map((x) => a[1](x.l)),
      so = [...v].sort((x, y) => y - x);
    v.forEach((x, p) => x >= a[3] && all.push({ a: i, p, v: x, rk: so.indexOf(x), lead: x / (so[so.indexOf(x) + 1] || x * 0.5 || 1) }));
  });
  const got = new Map<number, (typeof all)[number]>(),
    has = new Set<number>();
  for (const x of all.sort((a, b) => a.rk - b.rk || b.lead - a.lead))
    if (!got.has(x.a) && !has.has(x.p) && x.rk < 4) {
      got.set(x.a, x);
      has.add(x.p);
    }
  return {
    all: has.size === list.length,
    l: A.map((a, i) => ({ a, x: got.get(i) }))
      .filter((x) => x.x)
      .map(({ a, x }) => ({ ...pv(list[x!.p].p), a: a[0], s: a[2](x!.v, list[x!.p].l) })),
  };
}

/* where one person stands among the others */
export function standing(p: Person) {
  const all = PEO.map((q) => ({ q, l: plays(q) })).filter((x) => x.l.length || x.q === p),
    M: [string, (l: Play[]) => number, (v: number) => string][] = [
      ['Hours watched', mins, (v) => hrs(v) + ' h'],
      ['Different movies', (l) => uniq(l.filter((s) => s.k === 'movie').map((s) => s.T)).length, num],
      ['Episodes', (l) => l.filter((s) => s.k === 'show').length, num],
      ['Watched to the end', (l) => finished(l), (v) => Math.round(v) + '%'],
      [
        `Started after ${hh(22)}`,
        (l) => (sum(l, (s) => (hour(s) >= 22 || hour(s) < 5 ? s.min : 0)) / (mins(l) || 1)) * 100,
        (v) => Math.round(v) + '%',
      ],
      ['Seen before', (l) => (l.filter((s) => s.again).length / (l.length || 1)) * 100, (v) => Math.round(v) + '%'],
    ];
  const th = (n: number) =>
    n + (n % 10 === 1 && n !== 11 ? 'st' : n % 10 === 2 && n !== 12 ? 'nd' : n % 10 === 3 && n !== 13 ? 'rd' : 'th');
  return all.length < 2
    ? []
    : M.map(([n, f, g]) => {
        const v = all.map((x) => f(x.l)),
          i = all.findIndex((x) => x.q === p),
          me = v[i],
          m = Math.max(...v, 1);
        return {
          n,
          v: g(me),
          r: `${th(v.filter((x) => x > me).length + 1)} of ${all.length}`,
          w: P((me / m) * 100),
          o: v.filter((_, j) => j !== i).map((x) => P((x / m) * 100)),
          tip: tipT(
            n,
            ...[...v.keys()]
              .sort((a, b) => v[b] - v[a])
              .slice(0, 5)
              .map((j) => `|${g(v[j])}|${all[j].q.n}`),
          ),
        };
      });
}
export const five = () =>
  (
    [
      ['Top movies', 'movie'],
      ['Top shows', 'show'],
      ['Top albums', 'music'],
    ] as [string, string][]
  )
    .map(([h, k]) => {
      const t = topT(plays(), k, 5);
      return { h, k, rows: who() ? t.rows.map((r) => ({ ...r, s: r.s.replace(/, .*$/, '') })) : t.rows, tb: t.tb };
    })
    .filter((x) => x.rows.length || x.k !== 'music');
