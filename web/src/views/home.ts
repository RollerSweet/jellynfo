/* Overview */
import { S, set, table } from '../lib/app.svelte';
import { columns, guide, peakOf, rhythm } from '../lib/charts';
import { ago, fd, hm, NOW, TODAY } from '../lib/clock';
import {
  ALBUMS,
  CK,
  EPS,
  epTxt,
  kindsHere,
  KN,
  LIVE,
  MOVIES,
  OTHERS,
  PEO,
  SES,
  SHOWS,
  START,
  TIT,
  fullName,
  type Kind,
  type Title,
} from '../lib/model';
import { before, FIL_ALL, mins, pick, sdt, span } from '../lib/query';
import { cap, dur, gb, groupBy, list3, num, P, pl, sum, uniq } from '../lib/words';
import { device, openBucket, peopleBars, poster, rows, tiles, toHistory, toLibrary, topT, genres } from './shared';
import { go, person, title, to } from '../lib/app.svelte';
import { pv } from '../lib/charts';

const leftMin = (s: any) => Math.max(0, (s.L.runtime - s.L.position) / 60);
/* who is watching right now */
export function nowCards() {
  return LIVE.map((s) => {
    const left = leftMin(s);
    return {
      s,
      id: s.id,
      t: s.T,
      face: pv(s.P),
      n: s.k === 'music' && s.nm ? s.nm : s.T.n,
      sub: s.k === 'show' ? epTxt(s) : s.k === 'music' ? s.T.by : '',
      dev: s.D.n,
      k: CK[s.k],
      w: P(s.b),
      item: s.e || s.T.i,
      left: s.paused ? 'Paused' : left ? `Ends ${hm(NOW + left)}` : '',
      al: `${s.P.n} is ${s.k === 'music' ? 'playing' : 'watching'} ${fullName(s)}`,
    };
  });
}
export function nowHead() {
  const act = LIVE.filter((s) => !s.paused),
    n = act.length,
    off = LIVE.filter((s) => s.paused),
    names = uniq(act.map((s) => s.P.n)),
    music = act.every((s) => s.k === 'music');
  return {
    h1: names.length
      ? `${names.length === 1 ? names[0] + ' is' : names.length + ' people are'} ${music ? 'listening' : 'watching'} right now`
      : 'Nobody is watching right now',
    sub: [
      names.length > 1 ? list3(names) + '.' : '',
      off.length ? `${list3(uniq(off.map((s) => s.P.n)))} ${uniq(off.map((s) => s.P.n)).length > 1 ? 'have' : 'has'} paused.` : '',
      !n && !off.length && SES.length ? `Last played: ${fullName(SES[0])} by ${SES[0].P.n}, ${ago(SES[0].end)}.` : '',
    ]
      .filter(Boolean)
      .join(' '),
  };
}
const base = () => ({ kind: S.kind, who: S.who });
const period = () => {
  const r = span(S.range),
    l = pick({ a: r.a, b: r.b, ...base() }),
    p = before(r);
  return { r, l, prev: p ? pick({ ...p, ...base() }) : null };
};
export function evening() {
  const g = guide(S.gd, {}, to);
  return {
    ...g,
    prev: () => set({ gd: S.gd - 1 }),
    next: () => set({ gd: Math.min(TODAY, S.gd + 1) }),
    today: () => set({ gd: TODAY }),
    all: toHistory({ range: 'd' + S.gd }),
    tb: g.tb,
  };
}
export const headline = () => {
  const { r, l, prev } = period();
  return tiles(r, l, prev, S.kind);
};
export function amounts() {
  const { r, l } = period(),
    days = columns(l, r, S.unit as 'h' | 'n', openBucket({ kind: S.kind, who: S.who }));
  return {
    days,
    name: S.unit === 'h' ? `Hours watched per ${days.word}` : `Plays per ${days.word}`,
    sub: l.length ? `${days.best.t} was the biggest ${days.word}, with ${days.f(days.tot(days.best))}` : 'Nothing played in this period',
  };
}
export function most() {
  const { l } = period(),
    k = S.kind === 'all' ? S.topK : S.kind;
  return { k, free: S.kind === 'all', ...topT(l, k, 6), name: 'Most watched ' + KN[k as Kind].toLowerCase() };
}
/* seen by the most different people, whatever the time spent */
export function popular() {
  const { l } = period(),
    k = S.kind === 'all' ? S.topK : S.kind;
  const r = [
      ...groupBy(
        l.filter((s) => s.k === k),
        (s) => s.T,
      ),
    ]
      .map(([t, s]) => ({ t, w: uniq(s.map((x) => x.P.n)), n: s.length }))
      .sort((a, b) => b.w.length - a.w.length || b.n - a.n),
    mx = r[0]?.w.length || 1;
  return {
    rows: r
      .slice(0, 6)
      .map((x) => ({
        a: x.t,
        n: x.t.n,
        s: list3(x.w.length > 3 ? [...x.w.slice(0, 2), `${x.w.length - 2} more`] : x.w),
        v: pl(x.w.length, 'person', 'people'),
        w: P((x.w.length / mx) * 100),
        k: CK[k as Kind],
      })),
    tb: { head: ['Title', 'People', 'Plays'], rows: r.map((x) => [x.t.n, list3(x.w), num(x.n)]) },
  };
}
export const when = () => rhythm(period().l);
export const who = () => peopleBars(period().l, S.who);
export function taste() {
  const g = genres(period().l),
    mx = g[0]?.[1] || 1;
  return {
    rows: g
      .slice(0, 8)
      .map(([n, m]) => ({ n, w: P((m / mx) * 100), v: dur(m), go: toLibrary({ lg: n, lk: S.kind === 'show' ? 'show' : 'movie' }) })),
    tb: { head: ['Genre', 'Watched'], rows: g.map(([n, m]) => [n, dur(m)]) },
  };
}
export const latest = () => rows(SES.filter((s) => !s.live).slice(0, 200), 7);
export const added = () =>
  [...TIT]
    .filter((t) => t.newest)
    .sort((a, b) => b.newest - a.newest)
    .slice(0, 14)
    .map((t) => ({ ...poster(t), s: `Added ${ago(t.newest)}` }));
export function peak() {
  const { r, l } = period(),
    p = peakOf(l);
  return {
    n: p.n,
    r,
    text: p.n ? `${fd(p.l[0].day)} at ${hm(p.at)}: ${list3(uniq(p.l.map((s) => s.P.n)))}` : 'Nothing was played',
    go: () => p.n && go('History', { ...FIL_ALL, keep: 1, hv: 'day', gd: p.l[0].day }),
  };
}
export function shelves() {
  const cnt = (name: string, list: Title[], k: string) => {
    const w = list.filter((t) => t.last).length;
    return {
      n: num(list.length),
      l: name,
      s: !list.length ? 'None yet' : w === list.length ? 'All played at least once' : `${num(w)} played, ${num(list.length - w)} never`,
      w: P(list.length ? (w / list.length) * 100 : 0),
      go: toLibrary({ lk: k }),
    };
  };
  const seen = sum(SHOWS, (t) => t.epsSeen),
    out = [cnt('Movies', MOVIES, 'movie'), cnt('Shows', SHOWS, 'show')];
  if (EPS)
    out.push({
      n: num(EPS),
      l: 'Episodes',
      s: seen >= EPS ? 'All played at least once' : `${num(seen)} played, ${num(EPS - seen)} never`,
      w: P((seen / EPS) * 100),
      go: toLibrary({ lk: 'show' }),
    });
  if (ALBUMS.length) out.push(cnt('Albums', ALBUMS, 'music'));
  if (OTHERS.length) out.push(cnt('Other', OTHERS, 'other'));
  return { list: out.filter((x) => x.n !== '0'), size: gb(sum(TIT, (t) => t.gb)) };
}
/* a few things worth knowing, each only when there is something to say */
export function facts() {
  const out: { a: string; b: string; g: string; go: () => void }[] = [],
    never = MOVIES.filter((t) => !t.last),
    old = MOVIES.filter((t) => t.last).sort((a, b) => (b.idle || 0) - (a.idle || 0))[0];
  if (never.length)
    out.push({
      a: `${pl(never.length, 'movie has', 'movies have')} never been played`,
      b: `Together they take up ${gb(sum(never, (t) => t.gb))}`,
      g: 'See them',
      go: toLibrary({ lb: 6 }),
    });
  const quiet = PEO.filter((p) => p.last && !p.gone)
    .map((p) => ({ p, d: TODAY - p.last!.day }))
    .sort((a, b) => b.d - a.d)[0];
  if (quiet && quiet.d > 3)
    out.push({
      a: `${quiet.p.n} hasn't watched anything for ${pl(quiet.d, 'day')}`,
      b: `Last seen ${sdt(quiet.p.last!)}, watching ${quiet.p.last!.T.n}`,
      g: `Open ${quiet.p.n}`,
      go: () => person(quiet.p.i),
    });
  if (old && (old.idle || 0) > 60)
    out.push({
      a: `${old.n} was last played ${ago(old.last!.end)}`,
      b: 'No other movie that has been played has waited longer',
      g: 'See its history',
      go: () => title(old.i),
    });
  const tr = pick({ a: TODAY - 29, b: TODAY, meth: 2 }),
    dv = [...groupBy(tr, (s) => s.D)].sort((a, b) => b[1].length - a[1].length)[0];
  if (dv && tr.length > 2)
    out.push({
      a: `${cap(device(dv[1][0]))} causes ${Math.round((dv[1].length / tr.length) * 100)}% of all transcoding`,
      b: `${pl(dv[1].length, 'play')} in the last 30 days`,
      g: 'See why',
      go: () => go('Playback'),
    });
  const l = SES.filter((s) => !s.live),
    m = mins(l);
  if (out.length < 4 && l.length > 5)
    out.push({
      a: `${dur(m)} watched since ${fd(START, 1)}`,
      b: `${pl(l.length, 'play')} by ${pl(uniq(l.map((s) => s.P)).length, 'person', 'people')}`,
      g: 'See the year',
      go: () => go('Rewind'),
    });
  return out.slice(0, 4);
}
export const topKinds = () => kindsHere().map((k) => [k, KN[k]] as [string, string]);
export { table };
