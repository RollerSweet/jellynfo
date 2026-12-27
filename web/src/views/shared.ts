/* Pieces that several pages show. */
import { go, person, title } from '../lib/app.svelte';
import { ago, fd, hm, MOL, TODAY, wd, WDL, yday, YEAR } from '../lib/clock';
import { pv, SK, spark, type Face } from '../lib/charts';
import { CK, epTxt, KN, METH, PEO, SES, SRV, TIT, type Kind, type Person, type Play, type Title } from '../lib/model';
import { byK, FIL_ALL, finished, mins, sdt, stopTx, tipK, type Span } from '../lib/query';
import { cap, dur, gb, groupBy, hrs, lev, list3, norm, num, P, pl, R1, sum, tipT, uniq } from '../lib/words';

export const many = () => SRV.length > 1;

/* ---------- a title in words ---------- */
export const seenTx = (t: Title) => (!t.last ? 'Never played' : t.last.live ? 'Playing now' : cap(ago(t.last.end)));
export const lastTx = (t: Title) =>
  !t.last
    ? t.add
      ? `Never played, added ${ago(t.add)}`
      : 'Never played'
    : t.last.live
      ? `Playing now, ${t.last.P.n}`
      : `Last played ${ago(t.last.end)} by ${t.last.P.n}` + (t.plays ? `, ${pl(t.plays, 'play')} in all` : '');
export const typeTx = (t: Title) =>
  t.k === 'music' ? t.by || 'Album' : `${t.k === 'show' ? 'Show' : t.k === 'movie' ? 'Movie' : 'Other'}${t.y ? ', ' + t.y : ''}`;
export const quality = (t: Title) => [t.q, t.hdr, t.k === 'music' ? '' : t.codec].filter(Boolean).join(' ');
/* average bitrate in Mb/s, from size and length */
export const rate = (t: Title) => (t.len ? ((t.k === 'show' ? t.gb / (t.eps || 1) : t.gb) * 8000) / (t.len * 60) : 0);

/* a poster with what goes under it */
export const poster = (t: Title) => ({
  t,
  n: t.n,
  y: t.y ? String(t.y) : '',
  last: seenTx(t),
  by: t.last ? t.last.P.n : '',
  s: t.last ? `${t.last.live ? 'Playing now' : cap(ago(t.last.end))}, ${t.last.P.n}` : 'Never played',
  plays: t.plays ? pl(t.plays, 'play') : t.add ? `Added ${ago(t.add)}` : '',
  tip: tipT(
    t.n,
    t.last ? `|${t.last.live ? 'Playing now' : cap(ago(t.last.end))}|by ${t.last.P.n}` : '|Never|played',
    t.plays ? `|${pl(t.plays, 'play')}|by ${pl(t.who.length, 'person', 'people')}` : t.add ? `|Added|${ago(t.add)}` : '',
  ),
  go: () => title(t.i),
});

/* ---------- a play as a row ---------- */
export interface Row {
  key: string;
  ids: number[];
  all: Play[];
  t: Title;
  face: Face;
  n: string;
  sub: string;
  full: string;
  item: number;
  k: string;
  w: string;
  st: string;
  stl: string;
  ok: boolean;
  live: boolean;
  again: boolean;
  tm: string;
  end: string;
  dur: string;
  min: number;
  dev: string;
  di: string;
  meth: string;
  tc: boolean;
  why: string;
  away: boolean;
  rel: string;
  wh: string;
  day: number;
}
const whenTx = (s: Play, st = s.st) => (s.live ? `since ${hm(st)}` : TODAY - s.day < 2 ? hm(st) : `${sdt(s)}, ${hm(st)}`);

/* songs of one album in a row count as one line; everything else is a line of its own */
export function fold(l: Play[]): Play[][] {
  const out: Play[][] = [],
    open = new Map<number, Play[]>();
  for (const s of l) {
    const g = open.get(s.P.i),
      x = g?.[g.length - 1];
    if (g && x && s.k === 'music' && x.T === s.T && Math.abs(x.st - s.end) < 15) g.push(s);
    else {
      const n = [s];
      out.push(n);
      open.set(s.P.i, n);
    }
  }
  return out;
}
export function row(g: Play[]): Row {
  const s = g[0],
    f = g[g.length - 1],
    t = s.T,
    n = g.length,
    e = epTxt(s),
    m = sum(g, (x) => x.min),
    okN = g.filter((x) => x.ok).length,
    kn = g.filter((x) => !x.unk).length;
  const st = n < 2 || s.live ? stopTx(s) : !kn ? `Watched for ${dur(m)}` : okN === kn ? 'Finished' : `${okN} of ${kn} finished`;
  const name = n === 1 && s.k === 'music' && s.nm ? s.nm : t.n,
    tc = g.find((x) => x.m === 2) || s;
  return {
    key: g.map((x) => (x.live ? 'l' : '') + x.id).join('.'),
    ids: g.map((x) => x.id),
    all: g,
    t,
    face: pv(s.P),
    n: name,
    full: s.k === 'show' ? `${t.n} ${e}`.trim() : name,
    item: n === 1 && s.e ? s.e : t.i,
    day: s.day,
    sub:
      n > 1
        ? [pl(n, 'song'), t.by].filter(Boolean).join(', ')
        : s.k === 'show'
          ? [e, s.nm && s.nm !== e ? s.nm : ''].filter(Boolean).join(' · ')
          : s.k === 'music'
            ? [name === t.n ? '' : t.n, t.by].filter(Boolean).join(', ')
            : t.y
              ? String(t.y)
              : KN[s.k],
    k: CK[s.k],
    w: P(n > 1 && !s.live ? (okN / (kn || 1)) * 100 : s.b),
    st,
    stl: st[0].toLowerCase() + st.slice(1),
    ok: okN === n,
    live: !!s.live,
    again: !!s.again,
    tm: hm(f.st),
    end: s.live ? 'now' : hm(s.end),
    dur: dur(m),
    min: m,
    dev: s.D.n,
    di: s.D.ic,
    meth: METH[tc.m],
    tc: tc.m === 2,
    why: tc.why,
    away: !!s.net,
    rel: cap(s.live ? 'now' : ago(s.end)),
    wh: whenTx(s, f.st),
  };
}
export const rows = (l: Play[], n: number) =>
  fold(l.slice(0, n * 14))
    .slice(0, n)
    .map(row);

/* ---------- headline tiles ---------- */
export function tiles(r: Span, l: Play[], prev: Play[] | null, kind: string) {
  const n = r.n <= 45 ? r.n : 30,
    sz = r.n / n,
    at = (s: Play) => Math.min(Math.max(2, n) - 1, Math.max(0, Math.floor((s.day - r.a) / sz)));
  const ser = (f: (s: Play) => number) => {
    const v = Array(Math.max(2, n)).fill(0);
    for (const s of l) v[at(s)] += f(s);
    return spark(v);
  };
  const word = r.n === 1 ? 'the day before' : `the ${num(r.n)} days before`;
  const dl = (a: number, b: number) => {
    if (!prev || !b) return null;
    const d = Math.round(((a - b) / b) * 100);
    return { t: d ? `${d > 0 ? 'Up' : 'Down'} ${num(Math.abs(d))}% on ${word}` : `Same as ${word}` };
  };
  const by = (k: string, x: Play[]) => x.filter((s) => s.k === k),
    over = (x: Play[]) => x.filter((s) => !s.live && !s.unk).length,
    done = (x: Play[]) => x.filter((s) => s.ok).length,
    fp = (x: Play[]) => Math.round(finished(x)),
    T = mins(l);
  const out: any[] = [],
    tile = (lab: string, a: string, b: string, sub: string, d: any, sp: any, bar: string | null = null) =>
      out.push({ l: lab, a, b, sub, dl: d, sp, bar });
  tile(
    'Time watched',
    hrs(T),
    'h',
    l.length ? `${pl(l.length, 'play')} in all` : 'Nothing played',
    dl(T, prev ? mins(prev) : 0),
    ser((s) => s.min),
  );
  if (kind === 'all') {
    const m = by('movie', l),
      h = by('show', l);
    tile(
      'Movies played',
      num(m.length),
      '',
      `${num(uniq(m.map((s) => s.T)).length)} different movies`,
      dl(m.length, prev ? by('movie', prev).length : 0),
      ser((s) => +(s.k === 'movie')),
    );
    tile(
      'Episodes played',
      num(h.length),
      '',
      `across ${pl(uniq(h.map((s) => s.T)).length, 'show')}`,
      dl(h.length, prev ? by('show', prev).length : 0),
      ser((s) => +(s.k === 'show')),
    );
  } else {
    const [one, two] = {
        movie: ['Movies played', 'movies'],
        show: ['Episodes played', 'shows'],
        music: ['Songs played', 'albums'],
        other: ['Plays', 'titles'],
      }[kind],
      u = uniq(l.map((s) => s.T)).length,
      seen = new Set<Title>(),
      v = Array(Math.max(2, n)).fill(0),
      ag = l.filter((s) => s.again).length;
    tile(
      one,
      num(l.length),
      '',
      kind === 'music' ? `${num(ag)} repeat plays` : `${num(ag)} ${ag === 1 ? 'was a rewatch' : 'were rewatches'}`,
      dl(l.length, prev ? prev.length : 0),
      ser(() => 1),
    );
    for (let i = l.length - 1; i >= 0; i--)
      if (!seen.has(l[i].T)) {
        seen.add(l[i].T);
        v[at(l[i])]++;
      }
    tile(
      'Different ' + two,
      num(u),
      '',
      l.length ? `${R1(Math.round((l.length / (u || 1)) * 10) / 10)} plays each on average` : 'Nothing played',
      dl(u, prev ? uniq(prev.map((s) => s.T)).length : 0),
      spark(v),
    );
  }
  const d = prev && over(prev) ? fp(l) - fp(prev) : 0;
  tile(
    'Watched to the end',
    String(fp(l)),
    '%',
    l.length ? `${num(over(l) - done(l))} stopped early` : 'Nothing played',
    prev && over(prev) ? { t: d ? `${d > 0 ? 'Up' : 'Down'} ${Math.abs(d)} points on ${word}` : `Same as ${word}` } : null,
    null,
    P(fp(l)),
  );
  return out;
}

export function peopleBars(l: Play[], who: number[]) {
  const by = groupBy(l, (s) => s.P),
    r = PEO.filter((p) => (!who.length || who.includes(p.i)) && !(p.gone && !by.has(p)))
      .map((p) => {
        const m = by.get(p) || [],
          o = byK(m);
        return { p, o, t: sum(Object.values(o), (x) => x), n: m.length };
      })
      .sort((a, b) => b.t - a.t || (b.p.last?.st || 0) - (a.p.last?.st || 0)),
    mx = Math.max(1, ...r.map((x) => x.t)),
    K = SK(l);
  return {
    rows: r.slice(0, 12).map((x) => {
      const has = K.filter((k) => x.o[k[0] as Kind] > 0),
        last = has[has.length - 1];
      return {
        ...pv(x.p),
        t: x.t ? hrs(x.t) + ' h' : '–',
        none: !x.t,
        nt: x.p.last ? `Seen ${ago(x.p.last.end)}` : 'Never seen',
        seg: K.map((k) => ({ c: k[1], w: P((x.o[k[0] as Kind] / mx) * 100), x: !x.o[k[0] as Kind] ? 'z' : k === last ? 't' : '' })),
        tip: tipT(x.p.n, `|${x.t ? dur(x.t) : 'Nothing'}|${x.t ? 'in ' + pl(x.n, 'play') : 'watched'}`, ...tipK(x.o)),
        al: `${x.p.n}, ${dur(x.t)}`,
        go: () => person(x.p.i),
      };
    }),
    more: Math.max(0, r.length - 12),
    tb: {
      head: ['Person', ...K.map((k) => k[2]), 'Total', 'Plays'],
      rows: r.map((x) => [x.p.n, ...K.map((k) => (x.o[k[0] as Kind] ? dur(x.o[k[0] as Kind]) : '–')), dur(x.t), num(x.n)]),
    },
  };
}

/* the most watched titles in a set of plays */
export function topT(l: Play[], k: string, n: number) {
  const r = [
      ...groupBy(
        l.filter((s) => s.k === k),
        (s) => s.T,
      ),
    ]
      .map(([t, s]) => ({ t, s, m: mins(s), w: uniq(s.map((x) => x.P.n)) }))
      .sort((a, b) => b.m - a.m),
    mx = r.length ? r[0].m : 1,
    w = k === 'show' ? 'episode' : k === 'music' ? 'song' : 'play',
    many = uniq(l.map((x) => x.P)).length > 1;
  return {
    rows: r.slice(0, n).map((x) => ({
      a: x.t,
      n: x.t.n,
      s: pl(x.s.length, w) + (!many ? '' : x.w.length > 2 ? `, ${x.w.length} people` : `, ${list3(x.w)}`),
      v: hrs(x.m) + ' h',
      w: P((x.m / mx) * 100),
      k: CK[k as Kind],
    })),
    tb: { head: ['Title', 'Plays', 'People', 'Time'], rows: r.map((x) => [x.t.n, num(x.s.length), list3(x.w), dur(x.m)]) },
    raw: r,
  };
}

/* ---------- taste ---------- */
export const alike = (a: Person, b: Person) => {
  let n = 0;
  for (const x of a.done) if (b.done.has(x)) n++;
  return { n, j: n / (a.done.size + b.done.size - n || 1) };
};
export const genres = (l: Play[]) => {
  const g: Record<string, number> = {};
  for (const s of l) if (s.k === 'movie' || s.k === 'show') for (const x of s.T.g) g[x] = (g[x] || 0) + s.min;
  return Object.entries(g).sort((a, b) => b[1] - a[1]);
};
/* one evening of one person with one show */
export const binges = (l: Play[]) =>
  [
    ...groupBy(
      l.filter((s) => s.k === 'show'),
      (s) => s.P.i + '_' + s.T.i + '_' + s.day,
    ),
  ]
    .map(([, x]) => ({ p: x[0].P, t: x[0].T, day: x[0].day, n: uniq(x.map((s) => s.e || s.id)).length, m: mins(x), l: x }))
    .sort((a, b) => b.m - a.m);

/* "when was it last played?", in words */
export function lastA(t: Title): { a: string; b: string } {
  const L = t.last,
    live = t.ses.filter((s) => s.live),
    past = t.ses.find((s) => !s.live),
    it = t.k === 'music' ? 'playing' : 'watching';
  if (!L)
    return {
      a: 'Nobody has played this yet',
      b: t.add ? `It was added ${ago(t.add)}, on ${fd(t.addD, 1)}${t.gb ? `, and takes up ${gb(t.gb)}` : ''}.` : '',
    };
  if (live.length)
    return {
      a: `${list3(uniq(live.map((s) => s.P.n)))} ${live.length > 1 ? 'are' : 'is'} ${it} it right now`,
      b: past
        ? `Before that it was last played ${ago(past.end)} by ${past.P.n}.`
        : t.plays > live.length
          ? ''
          : 'This is the first time anyone has played it.',
    };
  if (L.known)
    return {
      a: `Last played ${ago(L.end)} by ${L.P.n}`,
      b: `${sdt(L)} at ${hm(L.st)}. ${SRV.length ? 'Your media server' : 'The server'} remembers this date; Jellynfo did not see the play itself.`,
    };
  const e = epTxt(L) || (t.k === 'music' ? L.nm : '');
  return {
    a: `Last played ${ago(L.end)} by ${L.P.n}`,
    b: `${sdt(L)} from ${hm(L.st)} to ${hm(L.end)}${L.D.i ? `, on ${device(L)}` : ''}. ${e ? e + ', ' + stopTx(L).toLowerCase() : stopTx(L)}.`,
  };
}
/* "the living room TV", but names such as "Omar's iPad" stay as they are */
export const device = (s: Play) =>
  /^(living|bed|kitchen|den|kids|office|guest|attic|basement|dining|play|family|media|tv|laptop|phone|tablet)/i.test(s.D.n)
    ? 'the ' + s.D.n[0].toLowerCase() + s.D.n.slice(1)
    : s.D.n;

/* ---------- finding titles ---------- */
export function findT(q: string, k = '', strict = false): Title[] {
  q = norm(q);
  if (!q) return [];
  const pool = k ? TIT.filter((t) => t.k === k) : TIT;
  let r: [Title, number][] = [];
  for (const t of pool) {
    const n = t.nn,
      s =
        n === q
          ? 200
          : n.startsWith(q)
            ? 120
            : (' ' + n).includes(' ' + q)
              ? 80
              : n.includes(q)
                ? 50
                : t.by && norm(t.by).includes(q)
                  ? 40
                  : 0;
    if (s) r.push([t, s]);
  }
  if (!r.length && q.length > 3 && !strict) {
    const most = Math.max(1, Math.floor(q.length / 4));
    for (const t of pool) {
      const d = Math.min(
        lev(q, t.nn),
        lev(q, t.nn.slice(0, q.length)),
        ...t.nn
          .split(' ')
          .filter((w) => w.length > 3 && Math.abs(w.length - q.length) <= most)
          .map((w) => lev(q, w)),
      );
      if (d <= most) r.push([t, 30 - d]);
    }
  }
  return r.sort((a, b) => b[1] + Math.log1p(b[0].plays) - a[1] - Math.log1p(a[0].plays)).map((x) => x[0]);
}

/* ---------- questions ---------- */
export interface Asked {
  who: number[];
  rest: string;
  hit: number;
  range?: string;
  st?: string;
  meth?: number;
  net?: number;
  dev?: number;
  never?: number;
  kind?: string;
}
const FILLER =
  'who|what|which|when|where|was|were|is|are|did|does|do|have|has|had|been|the|a|an|by|in|on|at|of|to|my|our|we|i|me|show|find|list|all|any|time|times|last|latest|played|play|plays|watched|watch|watching|see|seen|saw|everything|history|how|many|much|often|there|most|ever|yet|still';
/* plain-language search: takes people, types, dates and results out of a sentence; what is left is a title */
export function ask(q: string): Asked {
  const o: Asked = { who: [], rest: ' ' + norm(q) + ' ', hit: 0 };
  const eat = (re: RegExp) => {
    const m = o.rest.match(re);
    if (m) {
      o.rest = o.rest.replace(re, ' ');
      o.hit++;
    }
    return m;
  };
  if (TIT.some((t) => t.nn === norm(q))) return { ...o, rest: norm(q) };
  const esc = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
  for (const p of [...PEO].sort((a, b) => b.n.length - a.n.length))
    if (norm(p.n) && eat(new RegExp(` ${esc(norm(p.n))}('s)?(?= )`))) o.who.push(p.i);
  const T: [RegExp, string][] = [
    [/ (today|tonight)(?= )/, '0'],
    [/ (yesterday|last night)(?= )/, '1'],
    [/ last weekend(?= )/, 'we'],
    [/ (this )?weekend(?= )/, 'we0'],
    [/ (last|past|this) (7 days|week)(?= )/, '7'],
    [/ (last|past|this) (30 days|month)(?= )/, '30'],
    [/ (last|past) (90 days|3 months|three months)(?= )/, '90'],
    [/ this year(?= )/, 'y' + YEAR],
    [/ last year(?= )/, 'y' + (YEAR - 1)],
  ];
  for (const [re, v] of T) if (!o.range && eat(re)) o.range = v;
  if (!o.range) {
    const y = eat(/ (in )?(20[012]\d)(?= )/);
    if (y) o.range = 'y' + y[2];
  }
  const xmas = !o.range && eat(/ christmas( day)?(?= )/);
  if (xmas) o.range = 'd' + (yday(YEAR, 11, 25) <= TODAY ? yday(YEAR, 11, 25) : yday(YEAR - 1, 11, 25));
  if (!o.range)
    MOL.forEach((m, i) => {
      if (o.range || !eat(new RegExp(` (in )?${m.toLowerCase()}(?= )`))) return;
      const y = yday(YEAR, i, 1) <= TODAY ? YEAR : YEAR - 1;
      o.range = 'm' + y + String(i + 1).padStart(2, '0');
    });
  if (!o.range)
    WDL.forEach((w, i) => {
      if (!o.range && eat(new RegExp(` (on |last )?${w.toLowerCase()}(?= )`))) o.range = 'd' + (TODAY - ((wd(TODAY) - i + 7) % 7 || 7));
    });
  if (eat(/ (unfinished|abandoned|stopped|gave up( on)?|not finished|in progress)(?= )/)) o.st = 'left';
  else if (eat(/ (finished|completed)(?= )/)) o.st = 'done';
  else if (eat(/ (rewatch\w*|again|twice)(?= )/)) o.st = 'again';
  if (eat(/ (transcod\w*|buffering)(?= )/)) o.meth = 2;
  if (eat(/ (remote(ly)?|away( from home)?|outside|not at home)(?= )/)) o.net = 1;
  for (const s of uniq(SES.slice(0, 4000).map((x) => x.D)))
    if (o.dev == null && norm(s.n).length > 2 && eat(new RegExp(` (on (the )?)?${esc(norm(s.n))}(?= )`))) o.dev = s.i;
  if (eat(/ (never|not|hasn't|haven't|didn't) (been )?(played|play|watched|watch|seen|see)(?= )/)) o.never = 1;
  if (eat(/ (movies?|films?)(?= )/)) o.kind = 'movie';
  else if (eat(/ (shows?|series|episodes?|tv)(?= )/)) o.kind = 'show';
  else if (eat(/ (music|albums?|songs?)(?= )/)) o.kind = 'music';
  const f = new RegExp(` (${FILLER})(?= )`, 'g');
  o.rest = norm(o.rest.replace(f, ' ').replace(f, ' '));
  return o;
}

/* ways into the other pages */
export const toHistory = (o: any) => () => go('History', { ...FIL_ALL, ...o, keep: 1, hn: 40, hv: o.hv || 'list' });
export const toLibrary =
  (o: any = {}) =>
  () =>
    go('Library', { lk: 'movie', lb: -1, lg: '', lw: '', lq: '', lt: '', ll: 0, ln: 42, ls: 'last', ...o });
/* a click on a column shows exactly those plays */
export const openBucket =
  (extra: any = {}) =>
  (b: { v?: string }) =>
    b.v ? toHistory({ ...extra, range: b.v })() : toHistory(extra)();
/* "Last 30 days" inside a sentence; names of days and months keep their capital */
export const word = (t: string) =>
  t.toLowerCase().replace(/\b(mon|tue|wed|thu|fri|sat|sun|jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec)/g, cap);
