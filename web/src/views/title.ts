/* One movie, show or album: when it was played last, by whom, how far they got, and the file behind it. */
import { S } from '../lib/app.svelte';
import { pv } from '../lib/charts';
import { ago, cday, dayD, fd, fds, hm, MO, TODAY, wall, yday, upTo } from '../lib/clock';
import { episodes, epName, type Detail } from '../lib/detail.svelte';
import { CK, epTxt, FIRST, libOf, PEO, personOf, TIT, titleOf, type Person, type Play, type Title } from '../lib/model';
import { mins, stopTx } from '../lib/query';
import { cap, dur, gb, groupBy, list3, mb, num, P, pl, R1, tipT, uniq } from '../lib/words';
import type { Line } from '../ui/Plot.svelte';
import { codec, res, sound } from './live';
import { lastA, poster, rate, rows, toHistory } from './shared';

export const current = () => titleOf(S.t);
export const word = (t: Title) => (t.k === 'show' ? 'episode' : t.k === 'music' ? 'song' : 'play');

export function head(t: Title, d: Detail | null) {
  const nd = t.ses.filter((s) => !s.live && !s.unk),
    again = t.ses.filter((s) => s.again).length,
    x = d?.title || {},
    everyone = PEO.filter((p) => !p.gone || t.who.includes(p.i)).length;
  return {
    n: t.n,
    ...lastA(t),
    over: (x.overview || '') as string,
    fav: t.st.filter((s) => s.f).map((s) => s.P.n),
    meta: [
      t.k === 'music' ? t.by : '',
      t.y ? String(t.y) : '',
      t.k === 'show'
        ? `${pl(t.sea || 1, 'season')}, ${pl(t.eps, 'episode')}`
        : t.k === 'music'
          ? `${pl(t.eps, 'song')}, ${dur(t.len)}`
          : t.len
            ? dur(t.len)
            : '',
      t.g.slice(0, 4).join(', '),
      x.rating || '',
      x.score ? `${R1(x.score)} of 10` : '',
    ]
      .filter(Boolean)
      .join(' · '),
    links: [
      x.imdb && ['IMDb', `https://www.imdb.com/title/${x.imdb}/`],
      x.tmdb && t.k !== 'music' && ['TMDB', `https://www.themoviedb.org/${t.k === 'show' ? 'tv' : 'movie'}/${x.tmdb}`],
      x.tvdb && t.k === 'show' && ['TVDB', `https://www.thetvdb.com/dereferrer/series/${x.tvdb}`],
    ].filter(Boolean) as [string, string][],
    st: t.last
      ? ([
          ['Plays', num(t.plays)],
          ['People', everyone > 1 ? `${num(t.who.length)} of ${num(everyone)}` : num(t.who.length)],
          ['Time watched', t.mins ? dur(t.mins) : '–'],
          ['Finished', nd.length ? Math.round((nd.filter((s) => s.ok).length / nd.length) * 100) + '%' : '–'],
          [t.k === 'music' ? 'On repeat' : 'Watched again', num(again)],
        ] as [string, string][])
      : [],
    undated: Math.max(0, t.plays - t.ses.length),
    back: S.from || 'Library',
  };
}

/* ---------- who has seen it, and how far they got ---------- */
const NEVER = -1;
export function who(t: Title, d: Detail | null) {
  const eps = episodes(d),
    show = t.k === 'show',
    music = t.k === 'music',
    at = new Map(eps.map((p, i) => [p.id, i])),
    seasons = [...groupBy(eps, (p) => p.s)].map(([s, l]) => ({ s, n: l.length }));
  const list = PEO.filter((p) => !p.gone || t.who.includes(p.i))
    .map((p) => {
      const m = t.ses.filter((s) => s.P === p),
        st = t.st.find((s) => s.P === p),
        lt = m[0] as Play | undefined,
        last = Math.max(lt ? lt.end : 0, st?.l || 0),
        o = {
          ...pv(p),
          k: CK[t.k],
          fav: !!st?.f,
          none: false,
          seg: [] as { w: string; lab: string; r: { w: string; cls: string }[] }[],
          w: '0%',
        };
      const none = !m.length && !st?.n && !st?.c && !st?.r;
      if (show || (music && eps.length)) {
        /* 2 finished, 1 started; from what the server remembers and from the plays */
        const got: number[] = eps.map((e) => (e.seen.includes(p.i) ? 2 : 0));
        for (const s of m) {
          const i = at.get(s.e);
          if (i != null) got[i] = Math.max(got[i], s.ok ? 2 : 1);
        }
        const n = got.filter((x) => x === 2).length || (eps.length ? 0 : st?.n || 0),
          all = eps.length || t.eps;
        let i = 0;
        const seg = seasons.map((x) => {
          const run: { x: number; n: number }[] = [];
          for (let e = 0; e < x.n; e++, i++) {
            const q = run[run.length - 1];
            if (q && q.x === got[i]) q.n++;
            else run.push({ x: got[i], n: 1 });
          }
          return {
            w: P((x.n / all) * 100),
            lab: x.s == null ? '' : `S${x.s}`,
            r: run.map((q) => ({ w: P((q.n / x.n) * 100), cls: ['', music ? 'up' : 'hp', CK[t.k]][q.x] })),
          };
        });
        if (!n && none) return { ...o, none: true, seg, a: show ? 'Not started' : 'Not played', b: '', so: NEVER };
        const from = lt ? at.get(lt.e) : undefined,
          next = eps.length ? got.findIndex((x, j) => x < 2 && j >= (from ?? 0)) : -1,
          nx = next >= 0 ? next : got.findIndex((x) => x < 2);
        const b = music
          ? last
            ? ago(last)
            : ''
          : lt?.live
            ? `Watching ${epTxt(lt) || 'it'} now`
            : lt && !lt.ok && !lt.unk && epTxt(lt)
              ? `Stopped in ${epTxt(lt)}, ${ago(lt.end)}`
              : n < all && nx >= 0 && last
                ? `Next is ${epName(eps[nx], t.sea)}. Last seen ${ago(last)}`
                : last
                  ? `${n >= all ? 'Finished' : 'Last seen'} ${ago(last)}`
                  : '';
        return {
          ...o,
          seg,
          a: n >= all ? (music ? `All ${pl(all, 'song')}` : `Finished, all ${num(all)}`) : `${num(n)} of ${num(all)}`,
          b,
          so: n * 1e6 + last / 1e3,
        };
      }
      if (none) return { ...o, none: true, a: music ? 'Not played' : 'Not seen', b: '', so: NEVER };
      const f = m.filter((s) => s.ok).length,
        far = Math.max(0, st?.n ? 100 : st?.r || 0, ...m.map((s) => s.b)),
        times = Math.max(f, st?.n ? st.c : 0);
      return {
        ...o,
        w: P(Math.min(100, far)),
        a: lt?.live
          ? lt.paused
            ? 'Paused'
            : 'Watching now'
          : f || st?.n
            ? times > 1
              ? `Finished ${times} times`
              : 'Finished'
            : !far && m.some((s) => s.unk)
              ? music
                ? 'Played'
                : 'Watched'
              : `Got to ${Math.round(far)}%`,
        b: lt?.live ? (times ? `finished ${pl(times, 'time')} before` : 'for the first time') : last ? ago(last) : 'some time ago',
        so: Math.max(f, +!!st?.n) * 200 + far + last / 1e9,
      };
    })
    .sort((a, b) => b.so - a.so);
  const no = list.filter((w) => w.none).map((w) => w.n),
    started = music ? 'played' : 'started';
  return {
    list,
    t: !t.last
      ? ''
      : list.length < 2
        ? ''
        : !no.length
          ? `Everyone has ${started} it`
          : no.length > 3
            ? `${num(list.length - no.length)} of ${num(list.length)} people have ${started} it`
            : `Everyone but ${list3(no)}`,
  };
}

/* ---------- every play, by person, over up to two years ---------- */
/* plays only days apart would hide each other: keep a dot's width between them, unless there are too many */
function nudge<T extends { v: number }>(l: T[], gap = 1.2) {
  if (l.length > 14) return l;
  let p = -9;
  for (const o of [...l].reverse()) p = o.v = Math.max(o.v, p + gap);
  p = 100 + gap;
  for (const o of l) p = o.v = Math.min(o.v, p - gap);
  return l;
}
export function lanes(t: Title, most: number) {
  const a = Math.max(FIRST, TODAY - 730),
    n = Math.max(1, TODAY - a),
    X = (d: number) => ((Math.max(a, d) - a) / n) * 100,
    l = t.ses.filter((s) => s.day >= a),
    days = t.k !== 'movie',
    ticks: { x: string; lab: string }[] = [];
  let y = dayD(a).getUTCFullYear(),
    m = dayD(a).getUTCMonth();
  const every = n > 420 ? 3 : n > 200 ? 2 : 1;
  if (n > 75)
    for (m++; yday(y, m, 1) < TODAY; m++) {
      if (m > 11) {
        m -= 12;
        y++;
      }
      if (m % every === 0 && X(yday(y, m, 1)) < 98) ticks.push({ x: P(X(yday(y, m, 1))), lab: MO[m] + (m ? '' : ' ' + y) });
    }
  else for (let d = a; d < TODAY - 2; d += 7) ticks.push({ x: P(X(d)), lab: fds(d) });
  const all = [...groupBy(l, (s) => s.P)].sort((p, q) => q[1].length - p[1].length);
  return {
    ticks,
    more: Math.max(0, all.length - most),
    since: fds(a, 1),
    days,
    older: t.ses.length - l.length,
    rows: all.slice(0, most).map(([p, x]) => ({
      ...pv(p),
      c: num(x.length),
      d: days
        ? [...groupBy(x, (s) => s.day)].map(([day, q]) => ({
            x: P(X(day)),
            cls: 'tk ' + CK[t.k],
            tip: tipT(
              `${p.n}, ${fd(day, 1)}`,
              `|${pl(q.length, word(t))}|${t.k === 'show' ? spanOf(q) : ''}`,
              `|${dur(mins(q))}|${t.k === 'show' ? 'watched' : 'played'}`,
            ),
          }))
        : nudge(x.map((s) => ({ v: X(s.day), s }))).map(({ v, s }) => ({
            x: P(v),
            cls: 'dt ' + CK[t.k] + (s.live ? ' lv1' : s.ok || s.unk ? '' : ' op1'),
            tip: tipT(
              `${p.n}, ${fd(cday(s.st), 1)}`,
              `|${upTo(hm(s.st), s.live ? 'now' : hm(s.end))}|`,
              `|${stopTx(s)}|${s.D.i ? 'on ' + s.D.n : ''}`,
            ),
          })),
    })),
    tb: {
      head: ['Date', 'Start', 'Who', t.k === 'movie' ? 'Result' : cap(word(t)), 'Watched', 'Device'],
      rows: t.ses
        .slice(0, 500)
        .map((s) => [
          fd(cday(s.st), 1),
          hm(s.st),
          s.P.n,
          t.k === 'movie' ? stopTx(s) : [epTxt(s) || s.nm, stopTx(s)].filter(Boolean).join(', '),
          dur(s.min),
          s.D.n,
        ]),
      note: t.ses.length > 500 ? `The newest 500 of ${num(t.ses.length)}` : undefined,
    },
  };
}
const spanOf = (q: Play[]) => (q.length > 1 ? `${epTxt(q[q.length - 1])} to ${epTxt(q[0])}` : epTxt(q[0]));

/* ---------- where people stop ---------- */
export function curve(t: Title, d: Detail | null): (Line & { h: string; t: string }) | null {
  const nd = t.ses.filter((s) => !s.live && !s.unk),
    line = (p: [number, number][], cls: string) => {
      const s = p.map(([x, y]) => `${R1(x)},${R1(100 - y)}`).join('L');
      return [
        { cls: 'af ' + cls, d: `M0,100L${s}L100,100Z` },
        { cls: 'al ' + cls, d: 'M' + s },
      ];
    };
  const ticks = [0, 25, 50, 75, 100].map((y) => ({ y: P(y), lab: y + '%' }));
  if ((t.k === 'movie' || t.k === 'other') && nd.length > 2 && t.len > 1) {
    const N = nd.length,
      pt: number[] = [],
      early = nd
        .filter((s) => !s.ok)
        .map((s) => s.b)
        .sort((a, b) => a - b),
      md = early[Math.floor(early.length / 2)] || 0,
      at = (x: number) => dur((x / 100) * t.len);
    for (let x = 0; x <= 100; x += 2) pt.push((nd.filter((s) => s.ok || s.b >= x).length / N) * 100);
    return {
      t: 'How long people stay',
      h: early.length
        ? `${early.length} of ${N} plays stopped early${early.length > 1 ? `, half of them before ${at(md)}` : `, at ${at(md)}`}`
        : `All ${N} plays reached the end`,
      ticks,
      paths: line(
        pt.map((y, i) => [i * 2, y]),
        CK[t.k],
      ),
      x: [0, 25, 50, 75, 100].map((x) => ({ x: P(x), lab: x ? at(x) : 'Start' })),
      hot: Array.from({ length: 25 }, (_, i) => ({
        tip: tipT(`At ${at(i * 4 + 2)}`, `|${Math.round(pt[i * 2 + 1])}%|of plays still running`),
      })),
      tb: {
        head: ['Point in the movie', 'Still watching'],
        rows: [0, 10, 20, 30, 40, 50, 60, 70, 80, 90].map((x) => [x ? at(x) : 'Start', Math.round(pt[x / 2]) + '%']),
      },
    };
  }
  const eps = episodes(d);
  if (t.k !== 'show' || eps.length < 3) return null;
  const at = new Map(eps.map((p, i) => [p.id, i])),
    far = new Map<number, number>();
  eps.forEach((e, i) => e.seen.forEach((p) => far.set(p, Math.max(far.get(p) ?? -1, i))));
  for (const s of nd) if (s.ok && at.has(s.e)) far.set(s.P.i, Math.max(far.get(s.P.i) ?? -1, at.get(s.e)!));
  const N = far.size,
    cnt = eps.map((_, i) => [...far.values()].filter((x) => x >= i).length),
    k = Math.max(1, Math.ceil(eps.length / 40)),
    name = (i: number) => epName(eps[i], t.sea);
  if (N < 2) return null;
  const end = cnt[cnt.length - 1];
  let ac = 0;
  return {
    t: 'How many people reach each episode',
    h:
      end === N
        ? `All ${N} people who started reached the end`
        : end
          ? `${end} of ${N} people reached the end`
          : `Nobody has reached the end yet; the furthest is ${name(cnt.lastIndexOf(cnt.filter(Boolean).pop() || 0))}`,
    ticks: niceTicks(N),
    paths: line(
      cnt.map((y, i) => [(i / (eps.length - 1)) * 100, (y / N) * 100]),
      'h',
    ),
    x: thin(
      [...groupBy(eps, (e) => e.s)].map(([s, l]) => {
        const x = ac / eps.length;
        ac += l.length;
        return { v: x * 100, lab: t.sea > 1 && s != null ? 'S' + s : 'E1' };
      }),
      7,
    ),
    hot: Array.from({ length: Math.ceil(eps.length / k) }, (_, i) => ({
      tip: tipT(
        `${name(Math.min(eps.length - 1, i * k))} ${eps[Math.min(eps.length - 1, i * k)].n}`,
        `|${cnt[Math.min(eps.length - 1, i * k)]} of ${N}|people got this far`,
      ),
    })),
    tb: { head: ['Episode', 'Name', 'People who got this far'], rows: cnt.map((y, i) => [name(i), eps[i].n, num(y)]) },
  };
}
const niceTicks = (n: number) => {
  const st = n <= 4 ? 1 : n <= 10 ? 2 : Math.ceil(n / 4),
    o: { y: string; lab: string }[] = [];
  for (let v = 0; v <= n; v += st) o.push({ y: P((v / n) * 100), lab: String(v) });
  return o;
};
/* labels closer than "gap" percent would run into each other */
const thin = (l: { v: number; lab: string }[], gap: number) => {
  let p = -99;
  return l.filter((x) => (x.v - p < gap ? false : ((p = x.v), true))).map((x) => ({ x: P(x.v), lab: x.lab }));
};

/* ---------- the file ---------- */
export function file(t: Title, d: Detail | null) {
  const x = d?.title || {},
    n = (m: number) => num(t.ses.filter((s) => s.m === m).length),
    l: [string, string | false][] = [
      [
        'Quality',
        t.k === 'music' ? codec(x.audio || t.codec) : [t.q || res(x.width, x.height), t.hdr, codec(t.codec)].filter(Boolean).join(' '),
      ],
      ['Size', t.gb ? gb(t.gb) : ''],
      [t.k === 'show' ? 'Size of an episode' : '', t.k === 'show' && t.gb ? gb(t.gb / (t.eps || 1)) : ''],
      ['Bitrate', x.bitrate ? mb(x.bitrate / 1e6) : t.gb && t.len ? mb(rate(t)) : ''],
      [t.k === 'show' ? 'Episode length' : 'Length', t.len ? dur(t.len) : ''],
      ['Sound', t.k !== 'music' && x.audio ? [codec(x.audio), sound(x.channels)].filter(Boolean).join(' ') : ''],
      ['Languages', langs(x.audio_langs)],
      ['Subtitles', langs(x.sub_langs)],
      ['File type', x.container ? String(x.container).split(',')[0].toUpperCase() : ''],
      ['Versions', x.versions > 1 ? num(x.versions) : ''],
      ['Added', t.add ? fd(t.addD, 1) : ''],
      ['Library', libOf(t.lib)?.name || x.library || ''],
      ['Studio', (x.studios || []).slice(0, 2).join(', ')],
    ];
  if (t.ses.length) l.push(['Direct play', n(0)], ['Direct stream', n(1)], ['Transcoded', n(2)]);
  return { l: l.filter((y) => y[0] && y[1]) as [string, string][], path: (x.path || '') as string };
}
let names: Intl.DisplayNames | null = null;
export const langs = (l?: string[]) => {
  try {
    names ||= new Intl.DisplayNames('en', { type: 'language' });
  } catch {
    /* very old browsers show the code itself */
  }
  const o = uniq(
    (l || [])
      .filter((c) => c && c !== 'und')
      .map((c) => {
        try {
          return names?.of(c) || c;
        } catch {
          return c;
        }
      }),
  );
  return o.length > 4 ? `${o.slice(0, 3).join(', ')} and ${o.length - 3} more` : o.join(', ');
};

/* ---------- episodes and songs ---------- */
export function parts(t: Title, d: Detail | null, season: number | null, most: number) {
  const all = (d?.parts || []).filter((p) => !p.gone || p.plays),
    seasons = [...groupBy(all, (p) => p.s)].map(([s, l]) => ({
      s,
      n: l.length,
      lab: s === 0 ? 'Specials' : s == null ? 'Other' : `Season ${s}`,
    })),
    on = seasons.find((x) => x.s === season) || seasons.find((x) => x.s !== 0) || seasons[0],
    mine = all.filter((p) => !on || p.s === on.s);
  const discs = t.k === 'music' && seasons.length > 1,
    list = discs ? all : mine;
  return {
    seasons: t.k === 'music' ? [] : seasons,
    on: on?.s ?? null,
    n: list.length,
    more: Math.max(0, list.length - most),
    rows: list.slice(0, most).map((p) => {
      const who = p.seen.map(personOf).filter(Boolean) as Person[],
        last = p.last ? wall(p.last) : 0,
        clean = tidy(p.n, t.n);
      return {
        id: p.id,
        no: p.e == null ? '' : String(p.e),
        n: clean || (t.k === 'show' ? `Episode ${p.e ?? ''}` : p.n),
        s: [p.l ? dur(p.l / 60) : '', p.q, p.z ? gb(p.z / 1e9) : '', p.gone ? 'no longer on the server' : ''].filter(Boolean).join(', '),
        who: who.slice(0, 6).map(pv),
        mw: Math.max(0, who.length - 6),
        names: who.length ? list3(who.map((x) => x.n)) : 'Nobody',
        plays: p.plays ? pl(p.plays, 'play') : '',
        last: last ? cap(ago(last)) : who.length ? 'Seen before' : 'Not yet',
        gone: p.gone,
      };
    }),
  };
}
/* files without a proper name repeat the show and the number */
const tidy = (n: string, show: string) => {
  const x = n.replace(/^.*?\bS\d+\s?E\d+\b[\s.:_-]*/i, '');
  return x === n && n.toLowerCase() === show.toLowerCase() ? '' : x;
};

export const plays = (t: Title) => ({
  rows: rows(t.ses, S.tn),
  more: t.ses.length > S.tn && rows(t.ses, S.tn + 1).length > S.tn,
  all: toHistory({ txt: t.n }),
});

/* titles of the same sort that have waited longest */
export function similar(t: Title) {
  if (!t.g.length) return { t: '', l: [] };
  const l = TIT.filter((x) => x.k === t.k && x !== t && x.g.some((g) => t.g.includes(g)))
    .map((x) => ({ x, s: x.g.filter((g) => t.g.includes(g)).length * 400 + Math.min(1200, x.idle ?? 800) }))
    .sort((a, b) => b.s - a.s)
    .slice(0, 7);
  return {
    t: `More ${t.g[0].toLowerCase()} that has been waiting`,
    l: l.map(({ x }) => {
      const p = poster(x);
      return { t: x, n: x.n, s: p.last };
    }),
  };
}
