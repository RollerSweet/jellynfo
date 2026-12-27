/* What could go: large titles nobody has played for a while. Only a list; files are removed in the media server. */
import { S, set, table } from '../lib/app.svelte';
import { ago, TODAY, vday } from '../lib/clock';
import { MOVIES, OTHERS, PEO, SHOWS, type Title } from '../lib/model';
import { cap, gb, nice, num, P, pl, R1, sum, tipT, uniq } from '../lib/words';
import { quality, seenTx } from './shared';

const MOST = 600; // dots in the chart
const M = 30.4;
/* days since a title was last played, or since something of it arrived when nobody ever played it */
export const wait = (t: Title) => t.idle ?? (t.newest || t.add ? Math.max(0, TODAY - vday(t.newest || t.add)) : 9999);
const addedTx = (t: Title) => (t.add ? `added ${ago(t.newest || t.add)}` : 'no date');
const pool = () => (S.ck === 'show' ? SHOWS : S.ck === 'other' ? OTHERS : MOVIES);
export const kinds = (): [string, string][] => [
  ['movie', 'Movies'],
  ['show', 'Shows'],
  ...(OTHERS.length ? ([['other', 'Other']] as [string, string][]) : []),
];
const size = (l: Title[]) => sum(l, (t) => t.gb);
const on = (t: Title) => !!S.cs[t.i];
const toggle = (t: Title) => () => set({ cs: { ...S.cs, [t.i]: !S.cs[t.i] } });
const some = (l: Title[], yes: boolean) => () => set({ cs: { ...S.cs, ...Object.fromEntries(l.map((t) => [t.i, yes])) } });
/* did anybody get through the whole show? */
const reached = (t: Title) =>
  PEO.some(
    (p) => Math.max(t.st.find((x) => x.P === p)?.n || 0, new Set(t.ses.filter((s) => s.P === p && s.ok).map((s) => s.e)).size) >= t.eps,
  );

export function clean() {
  const show = S.ck === 'show',
    all = pool(),
    w = show ? 'show' : S.ck === 'other' ? 'title' : 'movie',
    lim = S.cl * M,
    hit = all.filter((t) => wait(t) >= lim).sort((a, b) => b.gb - a.gb),
    chosen = all.filter(on),
    tot = size(all) || 1;
  const drawn = all.length > MOST ? [...all].sort((a, b) => b.gb - a.gb).slice(0, MOST) : all,
    played = drawn.filter((t) => t.last),
    never = drawn.filter((t) => !t.last).sort((a, b) => b.add - a.add),
    ns = nice(Math.max(...all.map((t) => t.gb), 1), 4),
    top = 24;
  const dot = (t: Title, x: number) => ({
    i: t.i,
    x: P(x),
    y: P((t.gb / ns.top) * 100),
    cls: on(t) ? 'ch' : wait(t) >= lim ? 'hit' : '',
    on: on(t),
    go: toggle(t),
    al: `${t.n}, ${gb(t.gb)}, ${seenTx(t)}`,
    tip: tipT(
      t.n,
      `|${gb(t.gb)}|${quality(t)}`,
      t.last ? `|${cap(t.last.live ? 'playing now' : ago(t.last.end))}|by ${t.last.P.n}` : `|Never played|${addedTx(t)}`,
      `|${on(t) ? 'Chosen' : 'Not chosen'}|click to ${on(t) ? 'leave out' : 'choose'}`,
    ),
  });
  const ticks = [];
  for (let v = 0; v <= ns.top + 1e-9; v += ns.st) ticks.push({ y: P((v / ns.top) * 100), lab: v ? num(R1(v)) + ' GB' : '0' });
  const quick: [string, string, (t: Title) => boolean][] = [
    ['Nobody ever played it', 'Added more than 6 months ago', (t) => !t.last && wait(t) > 182],
    show
      ? ['Nobody reached the end', 'Started, but no one has seen every episode', (t) => !!t.last && wait(t) > 60 && !reached(t)]
      : ['People give up on it', 'Finished in fewer than 6 of 10 plays', (t) => t.ses.length > 2 && t.fin < 0.6],
    ['Big and quiet', `Over ${show ? 60 : 40} GB, not played for 6 months`, (t) => t.gb > (show ? 60 : 40) && wait(t) > 182],
    [
      '4K, but gets converted',
      'Half its plays or more are transcoded',
      (t) => t.q === '4K' && t.ses.length > 1 && t.ses.filter((s) => s.m === 2).length / t.ses.length >= 0.5,
    ],
  ];
  const rows = [...hit, ...chosen.filter((t) => !hit.includes(t))],
    every = hit.length > 0 && hit.every(on);
  return {
    w: kinds().find((k) => k[0] === S.ck)?.[1] || 'Movies',
    empty: !all.length,
    h1: !all.length
      ? 'Nothing to clean up here'
      : hit.length
        ? `${pl(hit.length, w)} not played for ${pl(S.cl, 'month')} take${hit.length === 1 ? 's' : ''} up ${gb(size(hit))}`
        : `No ${w} has gone unplayed for ${pl(S.cl, 'month')}`,
    months: pl(S.cl, 'month'),
    share: `${Math.round((size(hit) / tot) * 100)}% of the space your ${w}s use`,
    cut: P((S.cl / top) * 100),
    ticks,
    less: all.length > MOST ? `The ${MOST} largest are drawn. ` : '',
    d: played.map((t) => dot(t, Math.min(99, (wait(t) / M / top) * 100))),
    n: never.map((t, i) => dot(t, 6 + ((i + 0.5) / never.length) * 88)),
    x: [0, 3, 6, 9, 12, 15, 18, 21, 24].map((m) => ({ x: P((m / top) * 100), lab: !m ? 'Now' : m === top ? '24 months' : String(m) })),
    quick: quick.map(([n, s, f]) => {
      const l = all.filter(f),
        a = l.length > 0 && l.every(on);
      return {
        n,
        s,
        c: pl(l.length, w),
        g: gb(size(l)),
        off: !l.length,
        on: a,
        b: a ? 'Chosen' : l.length ? 'Choose these' : 'None',
        go: some(l, !a),
      };
    }),
    rows: rows.slice(0, S.cn).map((t) => ({
      t,
      m: [t.y || '', quality(t)].filter(Boolean).join(', '),
      gb: gb(t.gb),
      gw: P((t.gb / ns.top) * 100),
      ls: t.last ? cap(t.last.live ? 'now' : ago(t.last.end)) : 'Never',
      by: t.last ? `by ${t.last.P.n}` : addedTx(t),
      pn: num(t.plays),
      fin: !t.ses.length
        ? '–'
        : show
          ? Math.round((uniq(t.ses.filter((s) => s.ok).map((s) => s.e)).length / (t.eps || 1)) * 100) + '%'
          : `${num(t.ses.filter((s) => s.ok).length)} of ${num(t.ses.length)}`,
      on: on(t),
      go: toggle(t),
    })),
    fh: show ? 'Episodes seen' : 'Finished',
    more: Math.max(0, rows.length - S.cn),
    hasH: hit.length > 0,
    allT: every ? 'Choose none' : `Choose all ${num(hit.length)}`,
    allGo: some(hit, !every),
    c: chosen.length,
    cA: pl(chosen.length, w),
    cB: `${gb(size(chosen))} would be freed`,
    clear: () => set({ cs: {} }),
    list: table(`${pl(chosen.length, w)} to remove, ${gb(size(chosen))}`, {
      head: ['Title', 'Size', 'Quality', 'Last played', 'Plays'],
      rows: [...chosen]
        .sort((a, b) => b.gb - a.gb)
        .map((t) => [t.n, gb(t.gb), quality(t), t.last ? ago(t.last.end) : 'Never', num(t.plays)]),
      note: 'Remove these in your media server. Jellynfo only reads your library and never deletes files.',
    }),
    tb: {
      head: ['Title', 'Size', 'Last played'],
      rows: [...all]
        .sort((a, b) => wait(b) - wait(a))
        .slice(0, 1000)
        .map((t) => [t.n, gb(t.gb), t.last ? ago(t.last.end) : `Never, ${addedTx(t)}`]),
    },
  };
}
