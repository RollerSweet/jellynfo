/* Library: every title, by when it was last played */
import { LIB, S, set } from '../lib/app.svelte';
import { ago, fds, TODAY } from '../lib/clock';
import { ALBUMS, EPS, libOf, LIBS, MOVIES, OTHERS, PEO, personOf, SHOWS, type Title } from '../lib/model';
import { pv } from '../lib/charts';
import { cap, dur, gb, groupBy, norm, num, pl, sum } from '../lib/words';
import { poster, quality } from './shared';

export const AGE: [string, number, number][] = [
  ['This week', 0, 7],
  ['This month', 8, 30],
  ['1 to 3 months', 31, 91],
  ['3 to 6 months', 92, 182],
  ['6 to 12 months', 183, 365],
  ['Over a year ago', 366, 1e9],
  ['Never', -1, -1],
];
export const ageOf = (t: Title) => (t.idle == null ? 6 : AGE.findIndex((a) => t.idle! >= a[1] && t.idle! <= a[2]));
export const pool = (k: string) => ({ movie: MOVIES, show: SHOWS, music: ALBUMS, other: OTHERS })[k] || MOVIES;
export const one = (k: string) => ({ movie: 'movie', show: 'show', music: 'album', other: 'title' })[k] || 'title';
const BIG = 1e9;
export const SORTS: Record<string, [string, (a: Title, b: Title) => number]> = {
  last: ['most recent plays first', (a, b) => (b.last?.end ?? -BIG) - (a.last?.end ?? -BIG) || b.add - a.add],
  old: ['longest wait first', (a, b) => (b.idle ?? BIG) - (a.idle ?? BIG) || a.add - b.add],
  plays: ['most played first', (a, b) => b.plays - a.plays || b.mins - a.mins],
  time: ['most hours watched first', (a, b) => b.mins - a.mins],
  added: ['newest additions first', (a, b) => b.newest - a.newest],
  name: ['A to Z', (a, b) => (a.nn < b.nn ? -1 : a.nn > b.nn ? 1 : 0)],
  size: ['largest first', (a, b) => b.gb - a.gb],
  year: ['newest releases first', (a, b) => b.y - a.y],
  score: ['best rated first', (a, b) => b.score - a.score],
};
export const clear = () => set({ ...LIB, pop: '' });
const use = (o: any) => () => set({ ...o, pop: '', ln: 42 });
const opt = (l: string, on: boolean, go: () => void, n?: number) => ({ l, on, go, n: n == null ? '' : num(n) });

export function library() {
  const all = pool(S.lk),
    w = one(S.lk),
    who = +S.lw.slice(1),
    q = norm(S.lt);
  const base = all.filter(
    (t) =>
      (!S.lg || t.g.includes(S.lg)) &&
      (!S.lq || t.q === S.lq) &&
      (!S.ll || t.lib === S.ll) &&
      (!S.lw || (S.lw === 'none' ? !t.last && !t.who.length : S.lw[0] === 'p' ? t.who.includes(who) : !t.who.includes(who))) &&
      (!q || t.nn.includes(q) || (!!t.by && norm(t.by).includes(q))),
  );
  const b = AGE.map(([l], i) => ({ l, i, t: [] as Title[] }));
  for (const t of base) b[ageOf(t)].t.push(t);
  for (const x of b) x.t.sort((a, z) => (z.last?.end ?? z.add) - (a.last?.end ?? a.add));
  const list = S.lb < 0 ? base : b[S.lb].t,
    sorted = [...list].sort((SORTS[S.ls] || SORTS.last)[1]),
    cut = sorted.slice(0, S.ln),
    seen = all.filter((t) => t.last).length;
  const tab = (k: string, l: string, s: string) => ({ k, n: num(pool(k).length), l, s, go: () => set({ ...LIB, lk: k, pop: '' }) });
  const tabs = [
    tab('movie', 'Movies', gb(sum(MOVIES, (t) => t.gb))),
    tab('show', 'Shows', `${num(EPS)} episodes, ${gb(sum(SHOWS, (t) => t.gb))}`),
    tab('music', 'Albums', gb(sum(ALBUMS, (t) => t.gb))),
  ];
  if (OTHERS.length) tabs.push(tab('other', 'Other', gb(sum(OTHERS, (t) => t.gb))));
  return {
    w,
    tabs,
    h1:
      S.lk === 'movie'
        ? `${pl(all.length, 'movie')}, ${num(seen)} of them watched at least once`
        : S.lk === 'show'
          ? `${pl(all.length, 'show')}, ${pl(EPS, 'episode')}`
          : S.lk === 'music'
            ? `${pl(all.length, 'album')}, ${num(seen)} of them played`
            : pl(all.length, 'title'),
    wall: b.map((x) => ({
      l: x.l,
      i: x.i,
      n: x.t.length,
      cls: S.lb === x.i ? 'on' : S.lb >= 0 ? 'dim' : '',
      go: () => set({ lb: S.lb === x.i ? -1 : x.i, ln: 42 }),
      al: `${x.l}: ${pl(x.t.length, w)}`,
      p: x.t.slice(0, 84).map(poster),
      more: x.t.length - 84,
    })),
    noun: { movie: 'movies', show: 'shows', music: 'albums', other: 'titles' }[S.lk],
    genre: S.lg ? S.lg.toLowerCase() : 'any genre',
    qual: S.lq || 'any quality',
    libs: LIBS.filter((l) => l.tracked && !l.removed && all.some((t) => t.lib === l.id)).length > 1,
    lib: S.ll ? libOf(S.ll)?.name || 'one library' : 'any library',
    who: !S.lw
      ? 'played or not'
      : S.lw === 'none'
        ? 'played by no one yet'
        : `${S.lw[0] === 'p' ? 'played by' : 'not yet played by'} ${personOf(who)?.n || 'someone'}`,
    sort: (SORTS[S.ls] || SORTS.last)[0],
    dirty: S.lb >= 0 || !!S.lg || !!S.lq || !!S.lw || !!S.lt || !!S.ll,
    count: pl(list.length, w) + (S.lb >= 0 ? `, ${S.lb === 6 ? 'never played' : 'last played: ' + AGE[S.lb][0].toLowerCase()}` : ''),
    size: gb(sum(list, (t) => t.gb)),
    none: !list.length,
    more: list.length - cut.length,
    cards:
      S.lv === 'grid'
        ? cut.map((t) => {
            const p = poster(t);
            return {
              t,
              n: t.n,
              s: p.s,
              y:
                t.k === 'music'
                  ? t.by
                  : t.k === 'show'
                    ? [t.y || '', t.sea ? pl(t.sea, 'season') : ''].filter(Boolean).join(', ')
                    : [t.y || '', t.q].filter(Boolean).join(', '),
              plays: p.plays,
            };
          })
        : [],
    rows:
      S.lv === 'table'
        ? cut.map((t) => ({
            ...poster(t),
            m: t.k === 'music' ? t.by : t.y ? String(t.y) : '',
            g: t.g.join(', '),
            len: t.k === 'show' ? pl(t.eps, 'episode') : t.len ? dur(t.len) : '–',
            q: quality(t) || '–',
            gb: t.gb ? gb(t.gb) : '',
            pn: num(t.plays),
            who: t.who
              .map(personOf)
              .filter(Boolean)
              .slice(0, 5)
              .map((p) => pv(p!)),
            mw: Math.max(0, t.who.length - 5),
            names: t.who.map((i) => personOf(i)?.n || 'Someone who was removed').join(', '),
            add: t.add ? fds(t.addD, 1) : '',
          }))
        : [],
    tb: {
      head: ['Last played', 'How many', 'Titles'],
      rows: b.map((x) => [
        x.l,
        num(x.t.length),
        x.t
          .slice(0, 60)
          .map((t) => t.n)
          .join(', ') + (x.t.length > 60 ? ` and ${x.t.length - 60} more` : ''),
      ]),
    },
  };
}
export const genreList = () => {
  const l = [
    ...groupBy(
      pool(S.lk).flatMap((t) => t.g),
      (g) => g,
    ),
  ]
    .map(([g, x]) => [g, x.length] as [string, number])
    .sort((a, b) => b[1] - a[1]);
  return [opt('Any genre', !S.lg, use({ lg: '' })), ...l.map(([g, n]) => opt(g, S.lg === g, use({ lg: g }), n))];
};
export const qualities = () => {
  const l = [
    ...groupBy(
      pool(S.lk).filter((t) => t.q),
      (t) => t.q,
    ),
  ]
    .map(([g, x]) => [g, x.length] as [string, number])
    .sort((a, b) => b[1] - a[1]);
  return [opt('Any quality', !S.lq, use({ lq: '' })), ...l.map(([g, n]) => opt(g, S.lq === g, use({ lq: g }), n))];
};
export const shelves = () => [
  opt('Any library', !S.ll, use({ ll: 0 })),
  ...LIBS.filter((l) => l.tracked && !l.removed)
    .map((l) => ({ l, n: pool(S.lk).filter((t) => t.lib === l.id).length }))
    .filter((x) => x.n)
    .map((x) => opt(x.l.name, S.ll === x.l.id, use({ ll: x.l.id }), x.n)),
];
export const by = () => [
  opt('Played or not', !S.lw, use({ lw: '' })),
  opt('No one yet', S.lw === 'none', use({ lw: 'none' })),
  ...PEO.filter((p) => !p.gone).map((p) => opt(p.n, S.lw === 'p' + p.i, use({ lw: 'p' + p.i }))),
];
export const notBy = () => PEO.filter((p) => !p.gone).map((p) => opt(p.n, S.lw === 'n' + p.i, use({ lw: 'n' + p.i })));
export const sorts = () =>
  Object.keys(SORTS)
    .filter((k) => k !== 'score' || pool(S.lk).some((t) => t.score))
    .map((k) => opt(cap(SORTS[k][0]), S.ls === k, use({ ls: k })));
export { ago, TODAY };
