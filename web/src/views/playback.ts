/* How videos reached the screen, why some had to be converted, and on what. */
import { S, set } from '../lib/app.svelte';
import { buckets, peakOf, pv, stack, type Seg } from '../lib/charts';
import { ago, cday, fd, hm } from '../lib/clock';
import { SHAPE } from '../lib/icons';
import { CK, SES, type Play } from '../lib/model';
import { mins, pick, span } from '../lib/query';
import { cap, groupBy, hrs, list3, num, P, pl, tipT, uniq } from '../lib/words';
import { WHY } from '../lib/why';
import { device, quality, toHistory } from './shared';

export const MK: Seg[] = [
  ['a', 'k1', 'Direct play'],
  ['b', 'k2', 'Direct stream'],
  ['c', 'k3', 'Transcoded'],
];
export const periods = (): [string, string][] => [
  ['30', '30 days'],
  ['90', '90 days'],
  ['365', '12 months'],
  ['all', 'All time'],
];
export const setPeriod = (v: string) => set({ pbr: v });
const pc = (v: number) => Math.round(v) + '%';
const share = (a: number, b: number) => (a / (b || 1)) * 100;
const most = <K>(l: Play[], f: (s: Play) => K) => [...groupBy(l, f)].sort((a, b) => b[1].length - a[1].length)[0];
const fixOf = (label: string) => Object.values(WHY).find((w) => w[1] === label)?.[2] || '';

const base = () => {
  const r = span(S.pbr),
    all = pick({ a: r.a, b: r.b }),
    l = all.filter((s) => s.k !== 'music');
  return { r, all, l, tr: l.filter((s) => s.m === 2) };
};
const open = (o: any = {}) => toHistory({ range: S.pbr, ...o });

export function summary() {
  const { r, all, l, tr } = base(),
    n = l.length,
    plain = l.filter((s) => !s.m).length,
    aw = all.filter((s) => s.net),
    dv = most(tr, (s) => s.D),
    ap = most(aw, (s) => s.P),
    top = peakOf(all);
  return {
    h1: !n ? 'No videos were played in this period' : `${pc(share(n - tr.length, n))} of video plays needed no transcoding`,
    sub: n
      ? `Transcoding makes the server convert the video while it plays, which costs power and picture quality. It happened ${pl(tr.length, 'time')} ${r.w}.`
      : '',
    k: [
      {
        l: 'Played as it is',
        a: String(Math.round(share(plain, n))),
        b: '%',
        sub: `${num(plain)} of ${pl(n, 'video play')}`,
        bar: P(share(plain, n)),
      },
      {
        l: 'Transcoded',
        a: num(tr.length),
        b: '',
        sub: dv ? `${pc(share(dv[1].length, tr.length))} of them on ${device(dv[1][0])}` : 'None',
        bar: P(share(tr.length, n)),
      },
      {
        l: 'Most streams at once',
        a: String(top.n),
        b: '',
        sub: top.n ? `${fd(cday(top.at))} at ${hm(top.at)}` : 'Nothing played',
        who: uniq(top.l.map((s) => s.P))
          .slice(0, 8)
          .map(pv),
      },
      {
        l: 'Away from home',
        a: String(Math.round(share(mins(aw), mins(all)))),
        b: '%',
        sub: ap ? `${hrs(mins(aw))} h, mostly ${ap[0].n}` : 'Nothing',
        bar: P(share(mins(aw), mins(all))),
      },
    ],
  };
}

export function methods() {
  const { r, l } = base(),
    { bk, ix, word } = buckets(r);
  for (const b of bk) {
    b.o = { a: 0, b: 0, c: 0 };
    b.go = open(b.v ? { range: b.v } : {});
  }
  for (const s of l) bk[ix(s)] && bk[ix(s)].o!['abc'[s.m]]++;
  return {
    v: stack(bk, { k: MK, f: (v) => pl(v, 'play'), min: 4, whole: true, th: cap(word) }),
    s: l.length ? `Per ${word}. Movies and shows only, since music is nearly always sent as it is` : 'Nothing played',
  };
}
/* how many streams ran together, at most, in each period */
export function together() {
  const { r, all } = base(),
    { bk, ix, word } = buckets(r),
    by: Play[][] = bk.map(() => []);
  for (const s of all) by[ix(s)]?.push(s);
  const pk = bk.map((b, i) => ({ b, p: peakOf(by[i]) })),
    hi = Math.max(...pk.map((x) => x.p.n)),
    top = Math.max(3, hi),
    st = Math.max(1, Math.ceil(top / 6)),
    T = Math.ceil(top / st) * st;
  const v = stack(
    pk.map(({ b, p }) => ({
      t: b.t,
      x: b.x,
      o: { a: p.n },
      more: p.n > 1 ? [`|${hm(p.at)}|${list3(uniq(p.l.map((s) => s.P.n)))}`] : [],
      go: open(b.v ? { range: b.v } : {}),
    })),
    { k: [['a', 'k0', 'Most at once']], f: (x) => pl(x, 'stream'), tw: 'at once', ns: { st, top: T }, th: cap(word) },
  );
  return {
    v: {
      ...v,
      cols: v.cols.map((c, i) => ({
        ...c,
        u: pk[i].p.l
          .map((s) => CK[s.k])
          .sort()
          .reverse()
          .map((k) => ({ c: k, h: `calc(${P(100 / T)} - 2px)` })),
      })),
    },
    s: hi ? `Never more than ${hi} at the same time ${r.w}. Each block is one stream` : 'Nothing played',
  };
}
export function reasons() {
  const { tr } = base(),
    l = [...groupBy(tr, (s) => s.why)].map(([w, x]) => ({ w, x })).sort((a, b) => b.x.length - a.x.length),
    mx = l.length ? l[0].x.length : 1;
  return {
    l: l
      .slice(0, 7)
      .map((x) => ({
        n: x.w,
        v: num(x.x.length),
        w: P((x.x.length / mx) * 100),
        f: fixOf(x.w),
        tip: tipT(
          x.w,
          `|${pl(x.x.length, 'play')}|${pc(share(x.x.length, tr.length))} of all transcoding`,
          `|${most(x.x, (s) => s.D)[0].n}|is where it happens most`,
        ),
      })),
    tb: {
      head: ['Reason', 'Plays', 'What helps'],
      rows: l.map((x) => [x.w, num(x.x.length), fixOf(x.w)]),
      note: 'When a play had several reasons, the one that costs the most is counted',
    },
  };
}
/* devices, or the apps on them */
export function devices(by: 'device' | 'app', most1: number) {
  const { all } = base(),
    l = [...groupBy(all, (s) => (by === 'app' ? s.D.app || 'Unknown app' : s.D))]
      .map(([d, x]) => {
        const k = [0, 1, 2].map((m) => x.filter((s) => s.m === m).length),
          D = x[0].D,
          n = x.length;
        return {
          key: by === 'app' ? String(d) : D.i,
          n: by === 'app' ? String(d) : D.n,
          sub: by === 'app' ? pl(uniq(x.map((s) => s.D)).length, 'device') : D.app,
          ic: D.ic || SHAPE.tv,
          c: n,
          plays: num(n),
          time: hrs(mins(x)) + ' h',
          who: uniq(x.map((s) => s.P))
            .slice(0, 5)
            .map(pv),
          a: P(share(k[0], n)),
          b: P(share(k[1], n)),
          t: P(share(k[2], n)),
          bz: !k[1],
          tz: !k[2],
          tc: k[2] ? pc(share(k[2], n)) : 'None',
          last: x[0].live ? 'Playing now' : cap(ago(x[0].end)),
          tip: tipT(
            by === 'app' ? String(d) : D.n,
            `k1|${pl(k[0], 'play')}|as it is`,
            k[1] ? `k2|${pl(k[1], 'play')}|direct stream` : '',
            k[2] ? `k3|${pl(k[2], 'play')}|transcoded` : '',
          ),
          go: by === 'app' ? null : open({ dev: D.i }),
          row: [by === 'app' ? String(d) : D.n, by === 'app' ? '' : D.app, num(n), hrs(mins(x)) + ' h', num(k[0]), num(k[1]), num(k[2])],
        };
      })
      .sort((a, b) => b.c - a.c);
  return {
    l: l.slice(0, most1),
    more: Math.max(0, l.length - most1),
    n: l.length,
    tb: {
      head: [by === 'app' ? 'App' : 'Device', by === 'app' ? '' : 'App', 'Plays', 'Time', 'Direct play', 'Direct stream', 'Transcoded'],
      rows: l.map((x) => x.row),
    },
  };
}
export function titles() {
  const { l, tr } = base(),
    n = groupBy(l, (s) => s.T);
  return {
    l: [...groupBy(tr, (s) => s.T)]
      .sort((a, b) => b[1].length - a[1].length)
      .slice(0, 6)
      .map(([t, x]) => ({
        a: t,
        n: t.n,
        s: [quality(t), x[0].why].filter(Boolean).join('. '),
        v: `${num(x.length)} of ${num(n.get(t)!.length)}`,
      })),
    see: open({ meth: 2 }),
  };
}
export const any = () => SES.length > 0;
