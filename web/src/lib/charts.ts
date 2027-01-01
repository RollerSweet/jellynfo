/* Turns plays into columns, lines and lanes. Nothing here draws; the components in ui/ do. */
import {
  DAY,
  H24,
  dayD,
  dt,
  fd,
  fds,
  hh,
  hm,
  hSpan,
  iso,
  MO,
  MOL,
  NOW,
  pad,
  SIX,
  TODAY,
  vday,
  wd,
  WD,
  wo,
  WS,
  WDL,
  WEEK,
  yday,
  upTo,
} from './clock';
import { CK, epTxt, FIRST, KINDS, KN, PEO, type Kind, type Person, type Play } from './model';
import { mins, pick, stopTx, zero, methTx, type Filter, type Span } from './query';
import { cap, dur, hrs, nice, P, pl, R1, sum, tipT, uniq } from './words';

export type Go = () => void;
/* key, class, label: one part of a stacked column */
export type Seg = [key: string, cls: string, label: string];
export const SK = (l?: Play[]): Seg[] =>
  KINDS.filter((k) => k !== 'other' || !l || l.some((s) => s.k === 'other')).map((k) => [k, CK[k], KN[k]]);

export interface Bucket {
  t: string;
  x: string;
  a?: number;
  b?: number;
  v?: string;
  o?: Record<string, number>;
  go?: Go;
  sel?: boolean;
  more?: string[];
  lab?: string;
}

/* stacked columns: buckets in, heights, ticks and tooltips out */
/* On a phone only labels with enough room between them stay. Years come first. */
function marks(l: { x: number; lab: string }[]) {
  const year = (b: { lab: string }) => +/\d{4}$/.test(b.lab),
    keep: number[] = [];
  for (const b of [...l].sort((a, b) => year(b) - year(a))) if (keep.every((x) => Math.abs(x - b.x) >= 15)) keep.push(b.x);
  return l.map((b) => ({ x: P(b.x), lab: b.lab, mi: !keep.includes(b.x) }));
}
export function stack(
  bk: Bucket[],
  o: {
    f: (v: number) => string;
    k?: Seg[];
    ns?: { st: number; top: number };
    min?: number;
    n?: number;
    whole?: boolean;
    tw?: string;
    nw?: string;
    tl?: (v: number) => string;
    avg?: number;
    al?: string;
    th?: string;
  },
) {
  const K = o.k || SK(),
    f = o.f,
    tot = (b: Bucket) => sum(K, (k) => b.o![k[0]] || 0),
    ns = o.ns || nice(Math.max(...bk.map(tot), o.min || 1), o.n || 4, o.whole);
  const cols = bk.map((b) => {
    const T = tot(b),
      has = K.filter((k) => b.o![k[0]] > 0);
    let top = -1;
    K.forEach((k, i) => b.o![k[0]] > 0 && (top = i));
    return {
      cls: (T ? '' : 'no') + (b.sel ? ' sel' : ''),
      al: `${b.t}: ${T ? f(T) : 'nothing'}`,
      go: b.go,
      t: b.t,
      tip: tipT(
        b.t,
        has.length === 1 && K.length > 1 ? '' : `|${T ? f(T) : 'Nothing'}|${T ? o.tw || 'in total' : o.nw || 'played'}`,
        ...(K.length > 1 ? has.map((k) => `${k[1]}|${f(b.o![k[0]])}|${k[2]}`) : []),
        ...(b.more || []),
      ),
      seg: K.map((k, i) => ({
        c: b.o![k[0]] > 0 ? k[1] + (i === top ? ' t' : '') : 'z',
        h: P(((b.o![k[0]] || 0) / ns.top) * 100),
      })).reverse(),
    };
  });
  const ticks: { y: string; lab: string }[] = [];
  for (let v = 0; v <= ns.top + 1e-9; v += ns.st) ticks.push({ y: P((v / ns.top) * 100), lab: o.tl ? o.tl(v) : String(R1(v)) });
  return {
    cols,
    ticks,
    ns,
    tot,
    f,
    k: K,
    xt: marks(bk.map((b, i) => ({ x: ((i + 0.5) / bk.length) * 100, lab: b.x })).filter((b) => b.lab)),
    avg: o.avg ? { y: P((o.avg / ns.top) * 100), lab: o.al || '' } : null,
    best: bk.reduce((a, b) => (tot(b) > tot(a) ? b : a), bk[0]),
    tb: {
      head: [o.th || 'Period', ...K.map((k) => k[2]), ...(K.length > 1 ? ['Total'] : [])],
      rows: bk.map((b) => [b.t, ...K.map((k) => (b.o![k[0]] ? f(b.o![k[0]]) : '–')), ...(K.length > 1 ? [tot(b) ? f(tot(b)) : '–'] : [])]),
    },
  };
}
export type Stack = ReturnType<typeof stack>;

/* the column size that suits a period: hours, days, weeks, months or years */
export function buckets(r: Span, step = r.n === 1 ? 0 : r.n <= 45 ? 1 : r.n <= 200 ? 7 : r.n <= 2600 ? 30 : 365) {
  const bk: Bucket[] = [],
    first = SIX / 60;
  let ix: (s: Play) => number;
  if (!step) {
    for (let i = 0; i < 24; i++) {
      const h = (i + first) % 24;
      bk.push({ t: hSpan(h), x: i % 3 ? '' : hh(h) });
    }
    ix = (s) => (dt(s.st).getUTCHours() - first + 24) % 24;
  } else if (step < 30) {
    /* weeks start where the calendar week starts */
    const a0 = step === 7 ? r.a - wo(r.a) : r.a;
    for (let a = a0; a <= r.b; a += step) {
      const a1 = Math.max(a, r.a),
        b = Math.min(a + step - 1, r.b),
        d = dayD(a1),
        sh = fds(a1).replace(/ \d{4}$/, '');
      bk.push({
        a: a1,
        b,
        t: step === 1 ? (a === TODAY ? 'Today' : fd(a)) : a1 === b ? fd(b) : `${fds(a1)} to ${fds(b)}`,
        v: step === 1 ? 'd' + a : 'w' + a,
        x:
          step === 1
            ? a === TODAY
              ? 'Today'
              : r.n <= 10
                ? WD[wd(a)]
                : wd(a) === WS && TODAY - a > 2
                  ? sh
                  : ''
            : d.getUTCDate() <= 7 && a1 === a
              ? MO[d.getUTCMonth()]
              : '',
      });
    }
    ix = (s) => Math.floor((s.day - a0) / step);
  } else if (step < 365) {
    let y = dayD(r.a).getUTCFullYear(),
      m = dayD(r.a).getUTCMonth();
    const y0 = y,
      m0 = m,
      few = r.n <= 400,
      many = r.n > 1200;
    for (; yday(y, m, 1) <= r.b; m === 11 ? ((m = 0), y++) : m++)
      bk.push({
        a: Math.max(r.a, yday(y, m, 1)),
        b: Math.min(r.b, yday(y, m + 1, 0)),
        t: MOL[m] + ' ' + y,
        x: few ? MO[m] : many ? (m ? '' : String(y)) : m % 3 ? '' : MO[m] + (m ? '' : ' ' + y),
        v: 'm' + y + pad(m + 1),
      });
    ix = (s) => {
      const d = dayD(s.day);
      return (d.getUTCFullYear() - y0) * 12 + d.getUTCMonth() - m0;
    };
  } else {
    const y0 = dayD(r.a).getUTCFullYear(),
      y1 = dayD(r.b).getUTCFullYear();
    for (let y = y0; y <= y1; y++)
      bk.push({ a: Math.max(r.a, yday(y, 0, 1)), b: Math.min(r.b, yday(y, 11, 31)), t: String(y), x: String(y), v: 'y' + y });
    ix = (s) => dayD(s.day).getUTCFullYear() - y0;
  }
  return { bk, ix, step, word: !step ? 'hour' : step === 1 ? 'day' : step === 7 ? 'week' : step < 365 ? 'month' : 'year' };
}

/* hours or plays per day, week or month */
export function columns(l: Play[], r: Span, unit: 'h' | 'n', go: (b: Bucket) => void) {
  const { bk, ix, step, word } = buckets(r),
    n = unit === 'n',
    f = (v: number) => (n ? pl(v, 'play') : dur(v * 60)),
    K = SK(l);
  for (const b of bk) {
    b.o = zero();
    b.go = () => go(b);
  }
  for (const s of l) {
    const b = bk[ix(s)];
    if (b) b.o![s.k] += n ? 1 : s.min / 60;
  }
  const tot = (b: Bucket) => sum(K, (k) => b.o![k[0]]),
    full = bk.filter((b) => step < 7 || b.b! - b.a! + 1 >= (step === 7 ? 7 : step < 365 ? 28 : 360)),
    av = sum(full, tot) / (full.length || 1);
  return {
    ...stack(bk, {
      f,
      k: K,
      min: n ? 2 : 0.5,
      whole: n,
      tl: (v) => (v ? R1(v) + (n ? '' : 'h') : '0'),
      th: cap(word),
      avg: bk.length > 3 ? av : 0,
      al: `Average ${word}, ` + (n ? pl(Math.round(av), 'play') : dur(av * 60)),
    }),
    word,
  };
}

/* how many streams ran at the same time, in steps of a few minutes */
export function atOnce(l: Play[], a: number, b: number, step: number) {
  const n = Math.ceil((b - a) / step),
    v = Array.from({ length: n }, zero);
  for (const s of l)
    for (let i = Math.max(0, Math.floor((s.st - a) / step)); i < n && a + i * step < s.end; i++) if (a + (i + 1) * step > s.st) v[i][s.k]++;
  return v;
}
/* the most streams that ran together in a set of plays, and when */
export function peakOf(l: Play[]) {
  const ev: [number, number, Play][] = l
    .flatMap(
      (s) =>
        [
          [s.st, 1, s],
          [Math.max(s.end, s.st + 0.02), -1, s],
        ] as [number, number, Play][],
    )
    .sort((a, b) => a[0] - b[0] || a[1] - b[1]);
  let best = 0,
    at = 0,
    who: Play[] = [];
  const on = new Set<Play>();
  for (const [m, d, s] of ev) {
    if (d > 0) on.add(s);
    else on.delete(s);
    if (on.size > best) {
      best = on.size;
      at = m;
      who = [...on];
    }
  }
  return { n: best, at, l: who };
}
/* a small line with its area, for tiles */
export function spark(v: number[]) {
  const mx = Math.max(...v, 1),
    n = v.length - 1 || 1,
    p = v.map((y, i) => `${R1((i / n) * 100)},${R1(38 - (y / mx) * 34)}`);
  return { d: 'M' + p.join('L'), ar: `M0,40L${p.join('L')}L100,40Z` };
}
/* minutes spread over the clock hours they ran through */
export function spread(l: Play[], add: (hour: number, weekday: number, m: number) => void) {
  for (const s of l) {
    const len = s.end - s.st,
      k = len > 0 ? s.min / len : 0;
    if (!k) {
      const d = dt(s.st);
      add(d.getUTCHours(), d.getUTCDay(), s.min);
      continue;
    }
    for (let a = s.st; a < s.end;) {
      const nx = Math.min(s.end, (Math.floor(a / 60) + 1) * 60),
        d = dt(a);
      add(d.getUTCHours(), d.getUTCDay(), (nx - a) * k);
      a = nx;
    }
  }
}
/* weekday by hour */
export function rhythm(l: Play[]) {
  const W1 = WEEK(),
    g = W1.map(() => Array(24).fill(0) as number[]);
  spread(l, (h, w, m) => (g[(w - WS + 7) % 7][h] += m));
  const mx = Math.max(...g.flat()),
    ht = Array.from({ length: 24 }, (_, h) => sum(g, (r) => r[h])),
    dtot = g.map((r) => sum(r, (x) => x)),
    mh = Math.max(1, ...ht),
    md = Math.max(1, ...dtot);
  let bd = 0,
    bh = 0;
  g.forEach((r, d) =>
    r.forEach((v, h) => {
      if (v > g[bd][bh]) {
        bd = d;
        bh = h;
      }
    }),
  );
  return {
    top: ht.map((v, h) => ({ h: P((v / mh) * 100), tip: tipT(`${hSpan(h)}, every day`, `|${dur(v)}|watched`) })),
    rows: g.map((r, d) => ({
      n: WD[W1[d]],
      w: Math.round((dtot[d] / md) * 38) + 'px',
      t: hrs(dtot[d]) + 'h',
      c: r.map((v, h) => ({
        cls: 'c' + (v ? Math.max(1, Math.ceil((v / mx) ** 0.72 * 6)) : 0),
        tip: tipT(`${WDL[W1[d]]}, ${hSpan(h)}`, v ? `|${dur(v)}|watched` : '|Nothing|played'),
      })),
    })),
    peak: mx > 0 ? `Busiest: ${WDL[W1[bd]]} around ${hh(bh)}` : 'Nothing played',
    bd: W1[bd],
    bh,
    any: mx > 0,
    dtot,
    order: W1,
    tb: {
      head: ['Day', ...Array.from({ length: 24 }, (_, h) => pad(h))],
      rows: g.map((r, d) => [WD[W1[d]], ...r.map((v) => (v ? hrs(v) : '–'))]),
      note: 'Hours watched, by hour of the day',
    },
  };
}
export type Rhythm = ReturnType<typeof rhythm>;

/* a 24-hour dial: one wedge per hour, midnight at the top */
export function dial(l: Play[]) {
  const v = Array(24).fill(0) as number[];
  spread(l, (h, _, m) => (v[h] += m));
  const mx = Math.max(...v, 1e-6),
    pt = (r: number, a: number) => `${R1(150 + r * Math.sin(a))},${R1(150 - r * Math.cos(a))}`;
  const seg = (r0: number, r1: number, h: number) => {
    const g = 0.022,
      a = (h / 24) * 2 * Math.PI + g,
      b = ((h + 1) / 24) * 2 * Math.PI - g;
    return `M${pt(r0, a)}L${pt(r1, a)}A${r1},${r1} 0 0 1 ${pt(r1, b)}L${pt(r0, b)}A${r0},${r0} 0 0 0 ${pt(r0, a)}Z`;
  };
  const T = sum(v, (x) => x);
  let bs = 0,
    bh = 0;
  for (let h = 0; h < 24; h++) {
    const s = v[h] + v[(h + 1) % 24] + v[(h + 2) % 24];
    if (s > bs) {
      bs = s;
      bh = h;
    }
  }
  return {
    w: v.map((x, h) => ({
      d: seg(54, 54 + Math.max(2, Math.sqrt(x / mx) * 76), h),
      cls: T && x === mx ? 'pk' : x ? '' : 'z0',
      bg: seg(54, 130, h),
      tip: tipT(hSpan(h), x ? `|${dur(x)}|${Math.round((x / T) * 100)}% of the time` : '|Nothing|watched'),
    })),
    a: T ? hh(bh) : '–',
    b: T ? `to ${hh((bh + 3) % 24)}` : '',
    t: T ? `${Math.round((bs / T) * 100)}% of viewing falls between ${hh(bh)} and ${hh((bh + 3) % 24)}` : 'Nothing watched in this period',
    tb: { head: ['Hour', 'Watched'], rows: v.map((x, h) => [hh(h), x ? dur(x) : '–']) },
    lab: [hh(0), hh(6), hh(12), hh(18)],
  };
}

/* one square per day of a year, weeks as columns */
export function yearCal(l: Play[], y: number) {
  const a = yday(y, 0, 1),
    z = yday(y, 11, 31),
    off = wo(a),
    weeks = Math.ceil((z - a + 1 + off) / 7),
    t = new Map<number, number>(),
    n = new Map<number, number>();
  for (const s of l) {
    t.set(s.day, (t.get(s.day) || 0) + s.min);
    n.set(s.day, (n.get(s.day) || 0) + 1);
  }
  const mx = Math.max(1, ...t.values()),
    days: { d?: number; cls: string; tip: string }[] = [];
  for (let i = 0; i < off; i++) days.push({ cls: 'vd', tip: '' });
  let act = 0,
    run = 0,
    br = 0;
  for (let d = a; d <= z; d++) {
    const x = t.get(d) || 0;
    if (d <= TODAY) {
      if (x) {
        act++;
        run++;
        br = Math.max(br, run);
      } else run = 0;
    }
    days.push({
      d,
      cls: d > TODAY ? 'vf' : 'c' + (x ? Math.max(1, Math.ceil(Math.sqrt(x / mx) * 6)) : 0),
      tip: d > TODAY ? '' : tipT(fd(d, 1), x ? `|${dur(x)}|in ${pl(n.get(d)!, 'play')}` : '|Nothing|watched'),
    });
  }
  return {
    days,
    mo: MO.map((m, i) => ({ m, x: P(((yday(y, i, 1) - a + off) / 7 / weeks) * 100) })),
    act,
    br,
    n: Math.min(TODAY, z) - a + 1,
    weeks,
    names: WEEK().map((w, i) => (i % 2 ? '' : WD[w])),
  };
}

const wordCls = (n: string) => {
  const l = Math.max(...n.split(/[\s-]+/).map((w) => w.length));
  return l > 11 ? ' lw13' : l > 10 ? ' lw11' : l > 9 ? ' lw10' : l > 7 ? ' lw9' : l > 5 ? ' lw7' : '';
};
export const pv = (p: Person) => ({ i: p.i, n: p.n, ini: p.ini, bg: p.bg, pic: p.pic });
export type Face = ReturnType<typeof pv>;

/* songs of one album, or episodes of one show, played right after each other become one block */
export interface Sitting {
  s: Play;
  f: Play;
  l: Play;
  st: number;
  end: number;
  n: number;
  min: number;
  cuts: number[];
  all: Play[];
}
export function sittings(asc: Play[], gap = 14, kinds: Kind[] = ['show', 'music']) {
  const out: Sitting[] = [],
    open = new Map<number, Sitting>();
  for (const s of asc) {
    const q = open.get(s.P.i);
    if (q && q.l.T === s.T && kinds.includes(s.k) && s.st - q.end < gap) {
      q.cuts.push(s.st);
      q.end = Math.max(q.end, s.end);
      q.n++;
      q.l = s;
      q.min += s.min;
      q.all.push(s);
    } else {
      const x = { s, f: s, l: s, st: s.st, end: s.end, n: 1, min: s.min, cuts: [], all: [s] };
      out.push(x);
      open.set(s.P.i, x);
    }
  }
  return out;
}

/* the guide: one lane per person for one viewing day */
export function guide(day: number, o: Omit<Filter, 'a' | 'b'>, to: { title: (i: number) => void; person: (i: number) => void }) {
  const l = pick({ ...o, a: day, b: day }),
    base = day * DAY,
    isT = day === TODAY,
    now = NOW - base,
    w0 = SIX,
    w1 = SIX + DAY,
    left = (s: Play) => Math.max(0, (s.L!.runtime - s.L!.position) / 60);
  /* from the first play to the last, and at least the evening; today also up to this minute */
  let a = Math.min(...l.map((s) => s.st - base), w0 + 13 * 60, isT ? now - 50 : w1),
    b = Math.max(...l.map((s) => (s.live && !s.paused ? NOW + left(s) : s.end) - base), w0 + 17 * 60, isT ? now : 0);
  a = Math.max(w0, Math.floor((a - 10) / 60) * 60);
  b = Math.min(w1 + 60, Math.ceil((b + 10) / 60) * 60);
  if (b - a < 720) a = Math.max(w0, b - 720);
  if (b - a < 720) b = a + 720;
  const X = (m: number) => ((m - base - a) / (b - a)) * 100;
  const shown = PEO.filter((p) => (!o.who?.length || o.who.includes(p.i)) && (!p.gone || l.some((s) => s.P === p)));
  /* with many people, those who watched come first and the idle ones are left out */
  const list = shown.length > 12 ? shown.filter((p) => l.some((s) => s.P === p)) : shown;
  const lanes = list.map((p) => {
    const mine = l.filter((s) => s.P === p).sort((x, y) => x.st - y.st);
    const blocks = sittings(mine).map((q) => {
      const s = q.l,
        t = s.T,
        live = !!s.live,
        x0 = X(q.st),
        x1 = X(live ? NOW : q.end),
        off = !s.ok && !s.unk && !live,
        w = Math.max(0.35, x1 - x0),
        span = q.n > 1 ? (s.k === 'show' ? `${epTxt(q.f)} to ${epTxt(s)}` : pl(q.n, 'song')) : epTxt(s) || s.nm;
      return {
        cls: CK[s.k] + (off ? ' op' : '') + (live ? ' lv' : '') + wordCls(t.n),
        x0,
        wd: w,
        from: q.st,
        to: live ? NOW : q.end,
        n: t.n,
        cuts: s.k === 'show' ? q.cuts : [],
        /* what is needed to leave out the pauses and to tell the place in the title */
        parts: q.all.map((y) => ({ id: y.id, name: q.n > 1 ? epTxt(y) || y.nm : '', known: y.b > 0, marks: y.L?.marks, live: !!y.live })),
        sub:
          s.k === 'show'
            ? span
            : s.k === 'music'
              ? q.n > 1
                ? `${t.by ? t.by + ', ' : ''}${span}`
                : t.by || span
              : live
                ? `${Math.round(s.b)}% in`
                : off
                  ? stopTx(s)
                  : upTo(hm(q.st), hm(q.end)),
        tip: tipT(
          t.n,
          `|${p.n}|${live ? (s.paused ? 'paused' : 'watching now') : stopTx(s).toLowerCase()}`,
          `|${upTo(hm(q.st), live ? 'now' : hm(q.end))}|${dur(q.min)}`,
          span && s.k !== 'movie' ? `|${span}|${q.n > 1 && s.k === 'show' ? pl(q.n, 'episode') : ''}` : '',
          `|${s.D.n}|${methTx(s).toLowerCase()}`,
        ),
        al: `${p.n}: ${t.n}, ${upTo(hm(q.st), live ? 'now' : hm(q.end))}, ${stopTx(s)}`,
        go: () => to.title(t.i),
      };
    });
    const lv = mine.filter((s) => s.live && !s.paused).pop(),
      tot = mins(mine),
      prev = p.last && p.last.day < day ? p.last : p.ses.find((s) => s.day < day),
      far = !tot && prev && day - prev.day > 1;
    return {
      ...pv(p),
      pre: far ? 'Last seen ' : '',
      sub: tot ? dur(tot) : far ? (day === TODAY ? agoDays(day - prev.day) : fd(prev.day)) : 'Nothing',
      blocks,
      tot,
      go: () => to.person(p.i),
      ghost: lv && left(lv) > 0 ? [{ x: P(X(NOW)), w: P(Math.min(X(NOW + left(lv)), 100) - X(NOW)), cls: CK[lv.k] }] : [],
    };
  });
  const st = (b - a) / 60 > 13 ? 3 : 2,
    hours: { x: string; lab: string }[] = [];
  for (let h = Math.ceil(a / 60); h <= b / 60; h++) {
    const x = ((h * 60 - a) / (b - a)) * 100;
    if (h % st === 0 && !(isT && Math.abs(x - ((now - a) / (b - a)) * 100) < (H24 ? 5.6 : 7.4)) && x < 99.5 && x > 2.4)
      hours.push({ x: P(x), lab: hh(h % 24) });
  }
  return {
    lanes,
    hours,
    now: isT ? [{ x: P(((now - a) / (b - a)) * 100), lab: hm(NOW) }] : [],
    name: isT ? 'Today' : day === TODAY - 1 ? 'Yesterday' : fd(day),
    date: fd(day),
    iso: iso(day),
    hidden: shown.length - list.length,
    sum: l.length ? `${dur(mins(l))} across ${pl(uniq(l.map((s) => s.T)).length, 'title')}` : 'Nothing was played',
    empty: !l.length,
    last: isT,
    first: day <= FIRST,
    other: l.some((s) => s.k === 'other'),
    tb: {
      head: ['Start', 'Who', 'What', 'Watched', 'Result', 'Device'],
      rows: [...l]
        .sort((x, y) => x.st - y.st)
        .map((s) => [hm(s.st), s.P.n, `${s.T.n} ${epTxt(s) || s.nm}`.trim(), dur(s.min), stopTx(s), s.D.n]),
    },
  };
}
export type Guide = ReturnType<typeof guide>;
const agoDays = (d: number) =>
  d === 1
    ? 'yesterday'
    : d < 14
      ? d + ' days ago'
      : d < 60
        ? Math.round(d / 7) + ' weeks ago'
        : d < 700
          ? Math.round(d / 30.4) + ' months ago'
          : Math.round(d / 365.25) + ' years ago';
export { vday };
