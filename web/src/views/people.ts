/* Everyone at a glance, and one page per person. */
import { S } from '../lib/app.svelte';
import { dial, pv, spark, yearCal } from '../lib/charts';
import { ago, hm, TODAY, YEAR } from '../lib/clock';
import { detail, episodes, epName } from '../lib/detail.svelte';
import { CK, epTxt, inYear, kindsHere, KN, PEO, personOf, TIT, YEARS, type Kind, type Person, type Play, type Title } from '../lib/model';
import { before, byK, mins, pick, sdt, span, tipK } from '../lib/query';
import { cap, dur, groupBy, hrs, list3, num, P, pl, tipT } from '../lib/words';
import { alike, device, genres, rows, tiles, toHistory, topT } from './shared';

export const here = () => PEO.filter((p) => !p.gone || p.ses.length);
const nowTx = (p: Person) => {
  const s = p.last;
  return !s
    ? 'Has not watched anything yet'
    : s.live
      ? `${s.paused ? 'Paused' : s.k === 'music' ? 'Playing' : 'Watching'} ${s.T.n}`
      : `Last seen ${ago(s.end)}`;
};
const weeks = (l: Play[], n: number) => {
  const v = Array(n).fill(0);
  for (const s of l) {
    const w = n - 1 - Math.floor((TODAY - s.day) / 7);
    if (w < 0) break;
    v[Math.min(n - 1, w)] += s.min;
  }
  return v;
};

export function everyone(most: number) {
  const list = here(),
    l30 = groupBy(pick({ a: TODAY - 29, b: TODAY }), (s) => s.P),
    wk = list.filter((p) => p.last && TODAY - p.last.day <= 7).length;
  const cards = list
    .map((p) => {
      const m = l30.get(p) || [],
        o = byK(m),
        T = mins(m) || 1,
        g = genres(p.ses.slice(0, 1500))[0],
        top = topT(m, o.movie > o.show ? 'movie' : o.show || !o.music ? 'show' : 'music', 1).raw[0];
      return {
        ...pv(p),
        now: p.gone ? 'No longer on the server' : nowTx(p),
        live: !!p.last?.live,
        h: hrs(mins(m)),
        t: mins(m),
        end: p.last?.end || 0,
        seg: kindsHere().map((k) => ({ c: CK[k], w: P((o[k] / T) * 100) })),
        sp: spark(weeks(p.ses, 26)),
        g: g ? g[0] : '–',
        top: top ? top.t.n : 'Nothing this month',
        tip: m.length ? tipT(`${p.n}, last 30 days`, ...tipK(o)) : '',
      };
    })
    .sort((a, b) => b.t - a.t || b.end - a.end);
  return {
    h1:
      list.length === 1
        ? list[0].n
        : wk
          ? `${num(wk)} of ${pl(list.length, 'person', 'people')} watched something this week`
          : 'Nobody watched anything this week',
    cards: cards.slice(0, most),
    more: Math.max(0, cards.length - most),
    n: list.length,
  };
}

/* who shares whose taste; the ten people with the longest lists */
export function taste() {
  const all = here().filter((p) => p.done.size),
    ord = [...all]
      .sort((a, b) => b.done.size - a.done.size)
      .slice(0, 10)
      .sort((a, b) => PEO.indexOf(a) - PEO.indexOf(b));
  if (ord.length < 3) return null;
  const pairs = ord.flatMap((a, i) => ord.slice(i + 1).map((b) => ({ a, b, ...alike(a, b) }))),
    mx = Math.max(0.0001, ...pairs.map((p) => p.j)),
    best = pairs.reduce((a, b) => (b.j > a.j ? b : a)),
    few = pairs.reduce((a, b) => (b.j < a.j ? b : a));
  return {
    n: ord.length,
    heads: ord.map(pv),
    left: all.length - ord.length,
    t: best.n
      ? `${best.a.n} and ${best.b.n} have the most in common${few !== best ? `, ${few.a.n} and ${few.b.n} the least` : ''}`
      : 'Nobody has finished the same title yet',
    rows: ord.map((a) => ({
      ...pv(a),
      c: ord.map((b) => {
        if (a === b) return { n: '', cls: 'self', tip: tipT(a.n, `|${a.done.size}|titles finished`) };
        const x = alike(a, b);
        return {
          n: String(x.n),
          cls: 'q' + Math.min(6, Math.round((x.j / mx) * 6)),
          tip: tipT(
            `${a.n} and ${b.n}`,
            `|${x.n}|titles both have finished`,
            `|${Math.round(x.j * 100)}%|of everything either has finished`,
          ),
        };
      }),
    })),
    tb: { head: ['', ...ord.map((p) => p.n)], rows: ord.map((a) => [a.n, ...ord.map((b) => (a === b ? '–' : String(alike(a, b).n)))]) },
  };
}
/* the titles most people have finished */
export function common() {
  const list = PEO.filter((p) => !p.gone && p.done.size),
    l = TIT.filter((t) => t.k === 'movie' || t.k === 'show')
      .map((t) => ({ t, w: list.filter((p) => p.done.has(t.i)) }))
      .filter((x) => x.w.length > 1)
      .sort((a, b) => b.w.length - a.w.length || b.t.plays - a.t.plays)
      .slice(0, 7);
  return l.map(({ t, w }) => ({
    t,
    n: t.n,
    w: w.slice(0, 6).map(pv),
    mw: Math.max(0, w.length - 6),
    s:
      w.length === list.length
        ? 'Everyone'
        : list.length - w.length > 3
          ? `${w.length} people`
          : `All but ${list3(list.filter((p) => !w.includes(p)).map((p) => p.n))}`,
  }));
}

/* ---------- one person ---------- */
export const current = () => personOf(S.p);
export const range = () => span(S.pr);
export const periods = (): [string, string][] => [
  ['30', '30 days'],
  ['90', '90 days'],
  ['y' + YEAR, 'This year'],
  ['all', 'All time'],
];
const theirs = (p: Person) => {
  const r = range(),
    b = before(r);
  return { r, l: pick({ a: r.a, b: r.b, who: [p.i] }), prev: b ? pick({ ...b, who: [p.i] }) : null };
};

export function head(p: Person) {
  const L = p.last,
    twin = here()
      .filter((x) => x !== p)
      .map((x) => ({ x, ...alike(p, x) }))
      .sort((a, b) => b.j - a.j)[0],
    e = L ? epTxt(L) : '';
  return {
    ...pv(p),
    back: S.from || 'People',
    gone: p.gone,
    admin: p.admin,
    h: !L
      ? 'Has not watched anything yet'
      : L.live
        ? `${L.paused ? 'Paused' : L.k === 'music' ? 'Playing' : 'Watching'} ${L.T.n}${e ? ' ' + e : ''} right now`
        : `Last seen ${ago(L.end)}, ${L.k === 'music' ? 'playing' : 'watching'} ${L.T.n}`,
    s: [
      !L ? '' : L.live ? `On ${device(L)} since ${hm(L.st)}.` : `${sdt(L)}${L.D.i ? `, on ${device(L)}` : ''}.`,
      twin?.n ? `Most like ${twin.x.n}, with ${pl(twin.n, 'title')} in common.` : '',
    ]
      .filter(Boolean)
      .join(' '),
    all: toHistory({ who: [p.i], range: '90' }),
  };
}
export const numbers = (p: Person) => {
  const { r, l, prev } = theirs(p);
  return tiles(r, l, prev, 'all');
};
export function year(p: Person, y: number) {
  const [a, b] = inYear(y),
    v = yearCal(pick({ a, b, who: [p.i] }), y);
  return {
    v,
    y,
    years: YEARS,
    t: `Something on ${num(v.act)} of ${pl(v.n, 'day')}${y === YEAR ? ' so far' : ''}${v.br > 1 ? `, longest run ${pl(v.br, 'day')} in a row` : ''}`,
    open: (d: number) => toHistory({ who: [p.i], range: 'd' + d })(),
  };
}
export const clock = (p: Person) => dial(theirs(p).l);
export function taste1(p: Person) {
  const { r, l } = theirs(p),
    g = genres(l),
    mx = g.length ? g[0][1] : 1;
  return {
    l: g.slice(0, 7).map(([n, m]) => ({ n, w: P((m / mx) * 100), t: hrs(m) + ' h', tip: tipT(n, `|${dur(m)}|${r.w}`) })),
    tb: { head: ['Genre', 'Time'], rows: g.map(([n, m]) => [n, dur(m)]), note: 'A title with two genres counts for both' },
  };
}
export function devices(p: Person) {
  const l = [...groupBy(theirs(p).l, (s) => s.D)].map(([d, x]) => ({ d, m: mins(x), n: x.length })).sort((a, b) => b.m - a.m),
    mx = l.length ? l[0].m : 1;
  return l
    .slice(0, 7)
    .map((x) => ({
      i: x.d.i,
      n: l.some((y) => y.d !== x.d && y.d.n === x.d.n) && x.d.app ? `${x.d.n}, ${x.d.app}` : x.d.n,
      ic: x.d.ic,
      w: P((x.m / mx) * 100),
      t: hrs(x.m) + ' h',
      tip: tipT(x.d.n, `|${dur(x.m)}|in ${pl(x.n, 'play')}`, x.d.app ? `|${x.d.app}|` : ''),
    }));
}
export const top = (p: Person) => topT(theirs(p).l, S.topK, 6);
export const kinds = () => kindsHere().map((k) => [k, KN[k]] as [string, string]);
export const latest = (p: Person) => rows(p.ses, 9);
export const favourites = (p: Person) =>
  p.st
    .filter((x) => x.f && !x.T.gone)
    .map((x) => ({ t: x.T, n: x.T.n, s: x.T.last ? cap(ago(x.T.last.end)) : 'Never played' }))
    .slice(0, 14);

/* what they left open, or the next episode in line */
export interface Next {
  t: Title;
  w: string;
  a: string;
  b: string;
  k: string;
  id: number;
}
export function pickUp(p: Person): Next[] {
  const seen = new Set<Title>(),
    out: Next[] = [];
  for (const s of p.ses) {
    if (TODAY - s.day > 75 || out.length > 5) break;
    if (seen.has(s.T) || s.k === 'music' || s.T.lost || s.T.gone) continue;
    seen.add(s.T);
    if (s.live) continue;
    const t = s.T,
      left = (m: number) => dur(m * (1 - s.b / 100)),
      base = { t, k: CK[t.k as Kind], b: ago(s.end) };
    if (t.k !== 'show') {
      if (!s.ok && !s.unk)
        out.push({ ...base, w: P(s.b), a: `${Math.round(s.b)}% watched${t.len ? `, ${left(t.len)} left` : ''}`, id: t.i });
      continue;
    }
    const eps = episodes(detail(t.i)),
      at = eps.findIndex((e) => e.id === s.e),
      n = eps.length || t.eps,
      got = new Set(p.ses.filter((x) => x.T === t && x.ok).map((x) => x.e));
    if (!s.ok && !s.unk) {
      out.push({
        ...base,
        w: P((((at < 0 ? got.size : at) + s.b / 100) / n) * 100),
        a: t.len ? `${left(at < 0 ? t.len : eps[at].l / 60)} left of ${epTxt(s) || s.nm}` : `Stopped in ${epTxt(s) || s.nm}`,
        id: s.e || t.i,
      });
      continue;
    }
    if (!eps.length) {
      if (got.size < n) out.push({ ...base, w: P((got.size / n) * 100), a: `${num(got.size)} of ${num(n)} episodes`, id: t.i });
      continue;
    }
    const nx = eps.findIndex((e, i) => i > at && !got.has(e.id) && !e.seen.includes(p.i));
    if (nx >= 0)
      out.push({
        ...base,
        w: P((nx / n) * 100),
        a: `Next is ${epName(eps[nx], t.sea)}${eps[nx].n ? ', ' + eps[nx].n : ''}`,
        id: eps[nx].id,
      });
  }
  return out.slice(0, 5);
}
