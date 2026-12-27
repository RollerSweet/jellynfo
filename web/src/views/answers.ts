/* Questions the app answers by itself. Every answer is counted from the plays and opens the page that proves it. */
import { go, person, S, set, title, V } from '../lib/app.svelte';
import { peakOf, pv, rhythm, type Face } from '../lib/charts';
import { ago, cday, dayD, dt, fd, hh, hm, TODAY, vday, WDL, yday, YEAR } from '../lib/clock';
import { IC, SHAPE } from '../lib/icons';
import { ALBUMS, EPS, epTxt, LIVE, MOVIES, PEO, SES, SHOWS, START, TIT, titleOf, type Person, type Play, type Title } from '../lib/model';
import { mins, pick, sdt, stopTx } from '../lib/query';
import { cap, dur, gb, groupBy, hrs, list3, norm, num, pl, some, sum, uniq } from '../lib/words';
import { alike, binges, device, findT, lastA, lastTx, seenTx, toHistory, toLibrary } from './shared';

export type Group = 'Who' | 'When' | 'Movies' | 'Shows' | 'Server';
export interface Answer {
  q: string;
  a: string;
  s: string;
  g: Group;
  t?: Title;
  p?: Face;
  d?: string;
  go: () => void;
  w: string[];
}
interface Made {
  a: string;
  s?: string;
  t?: Title;
  p?: Person;
  d?: string;
  go: () => void;
}
type Maker = [g: Group, q: string, words: string, f: () => Made | null | undefined | false];

export const GROUPS: [Group, string][] = [
  ['Who', 'People'],
  ['When', 'Days and times'],
  ['Movies', 'Movies'],
  ['Shows', 'Shows and music'],
  ['Server', 'Server and storage'],
];

const best = <T>(l: T[], f: (x: T) => number) => l.reduce((x, z) => (f(z) > f(x) ? z : x));
const here = () => PEO.filter((p) => !p.gone);
const per = (f: (p: Person) => number | null) =>
  here()
    .map((p) => ({ p, v: f(p)! }))
    .filter((x) => x.v != null)
    .sort((a, b) => b.v - a.v);
const names = (l: Play[]) => list3(uniq(l.map((s) => s.P.n)));
const year = () => pick({ a: yday(YEAR, 0, 1), b: TODAY });
const days = (n: number) => pick({ a: TODAY - n + 1, b: TODAY });
const on = (d: number, x = {}) => toHistory({ range: 'd' + d, ...x });
const page = (n: string) => () => go(n);
const byT = (l: Play[]) => [...groupBy(l, (s) => s.T)].map(([t, x]) => ({ t, l: x, m: mins(x) }));
const past = (l: Play[]) => l.filter((s) => !s.live);
const names2 = (l: Title[], n = 3) =>
  l.length > n
    ? `${l
        .slice(0, n)
        .map((t) => t.n)
        .join(', ')} and ${num(l.length - n)} more`
    : list3(l.map((t) => t.n));
/* how far each person is in each show, with what the media server remembers */
const progress = () =>
  here().flatMap((p) =>
    [
      ...groupBy(
        p.ses.filter((s) => s.k === 'show' && !s.T.gone),
        (s) => s.T,
      ),
    ].map(([t, l]) => {
      const got = Math.min(t.eps, Math.max(new Set(l.filter((s) => s.ok).map((s) => s.e)).size, p.st.find((x) => x.T === t)?.n || 0));
      return { p, t, got, left: t.eps - got, last: l[0] };
    }),
  );
const finishRate = () => {
  const l = past(days(90)).filter((s) => s.k !== 'music' && !s.unk);
  return per((p) => {
    const m = l.filter((s) => s.P === p);
    return m.length > 9 ? (m.filter((s) => s.ok).length / m.length) * 100 : null;
  });
};

const ALL: Maker[] = [
  [
    'Who',
    'Who is watching right now?',
    'what is playing now on live streams currently',
    () => {
      const l = LIVE.filter((s) => !s.paused);
      return {
        a: l.length ? names(l) : 'Nobody',
        s: l.length ? list3(uniq(l.map((s) => s.T.n))) : LIVE.length ? `${pl(LIVE.length, 'stream')} on pause` : 'Nothing is playing',
        d: IC.people,
        go: page('Live now'),
      };
    },
  ],
  [
    'Who',
    'Who has watched something today?',
    'today',
    () => {
      const l = pick({ a: TODAY, b: TODAY }),
        w = uniq([...l].reverse().map((s) => s.P)),
        n = here().length;
      return {
        a: !w.length ? 'Nobody yet' : w.length >= n && n > 1 ? `Everyone, all ${n}` : `${w.length} of ${pl(n, 'person', 'people')}`,
        s: w.length ? list3(w.map((p) => p.n)) : 'The day starts in the early morning',
        d: IC.people,
        go: on(TODAY),
      };
    },
  ],
  [
    'Who',
    'Who has not been around lately?',
    'inactive quiet missing',
    () => {
      const l = here().filter((p) => p.last),
        never = here().filter((p) => !p.last);
      if (l.length < 2) return;
      const p = best(l, (x) => TODAY - x.last!.day),
        s = p.last!;
      return TODAY - s.day < 3
        ? never.length
          ? { a: some(never.map((x) => x.n)), s: 'Nothing watched so far', d: IC.people, go: page('People') }
          : { a: 'Everyone was here in the last days', d: IC.people, go: page('People') }
        : { a: `${p.n}, last here ${ago(s.end)}`, s: `${sdt(s)}: ${s.T.n} ${epTxt(s)}`.trim(), p, go: () => person(p.i) };
    },
  ],
  [
    'Who',
    'Who watches the most?',
    'top user active',
    () => {
      const l = days(30),
        m = per((p) => mins(l.filter((s) => s.P === p)));
      return (
        m[0]?.v > 0 && {
          a: `${m[0].p.n}, ${hrs(m[0].v)} h in 30 days`,
          s: m[1]?.v > 0 ? `${m[1].p.n} is next with ${hrs(m[1].v)} h` : '',
          p: m[0].p,
          go: () => person(m[0].p.i),
        }
      );
    },
  ],
  [
    'Who',
    'Who finishes what they start?',
    'complete',
    () => {
      const r = finishRate()[0];
      return (
        r && {
          a: `${r.p.n}, ${Math.round(r.v)}% of the time`,
          s: 'Movies and episodes, last 90 days',
          p: r.p,
          go: toHistory({ who: [r.p.i], range: '90', st: 'done' }),
        }
      );
    },
  ],
  [
    'Who',
    'Who gives up most often?',
    'abandon quit stop',
    () => {
      const l = finishRate(),
        r = l[l.length - 1],
        s = r && days(90).find((x) => x.P === r.p && !x.ok && !x.unk && !x.live && x.k !== 'music');
      return (
        l.length > 1 &&
        s && {
          a: `${r.p.n} leaves ${Math.round(100 - r.v)}% unfinished`,
          s: `Latest: ${s.T.n}, ${stopTx(s).toLowerCase()}`,
          p: r.p,
          go: toHistory({ who: [r.p.i], range: '90', st: 'left' }),
        }
      );
    },
  ],
  [
    'Who',
    'Who stays up the latest?',
    'night late',
    () => {
      const l = days(90),
        n = per((p) => {
          const m = l.filter((s) => s.P === p),
            t = mins(m);
          return t > 300 ? (sum(m, (s) => (dt(s.end).getUTCHours() >= 23 || dt(s.end).getUTCHours() < 5 ? s.min : 0)) / t) * 100 : null;
        });
      return (
        n[0]?.v >= 1 && {
          a: `${n[0].p.n}, ${Math.round(n[0].v)}% ends after ${hh(23)}`,
          s: n[1]?.v >= 1 ? `${n[1].p.n} is next with ${Math.round(n[1].v)}%` : '',
          p: n[0].p,
          go: () => person(n[0].p.i),
        }
      );
    },
  ],
  [
    'Who',
    'Who has seen the most movies?',
    'count',
    () => {
      const m = per((p) => MOVIES.filter((t) => p.done.has(t.i)).length),
        z = m[m.length - 1];
      return (
        m[0]?.v > 0 && {
          a: `${m[0].p.n}, ${num(m[0].v)} of ${num(MOVIES.length)}`,
          s: m.length > 1 ? `${z.p.n} has seen the fewest: ${num(z.v)}` : '',
          p: m[0].p,
          go: toLibrary({ lw: 'p' + m[0].p.i }),
        }
      );
    },
  ],
  [
    'Who',
    'Whose taste is the most alike?',
    'similar same common',
    () => {
      const l = here().filter((p) => p.done.size > 2);
      let top: { a: Person; b: Person; n: number; j: number } | null = null;
      l.forEach((a, i) =>
        l.slice(i + 1).forEach((b) => {
          const x = alike(a, b);
          if (x.n > 1 && (!top || x.j > top.j)) top = { a, b, ...x };
        }),
      );
      const t = top as { a: Person; b: Person; n: number } | null;
      return t && { a: `${t.a.n} and ${t.b.n}`, s: `${pl(t.n, 'title')} that both have finished`, p: t.a, go: page('People') };
    },
  ],

  [
    'When',
    'When was a movie last played?',
    'latest film',
    () => {
      const live = LIVE.find((s) => s.k === 'movie'),
        seen = SES.find((s) => s.k === 'movie' && !s.live),
        known = MOVIES.filter((t) => t.last?.known),
        k = known.length ? best(known, (t) => t.last!.end).last! : null,
        m = k && (!seen || k.end > seen.end) ? k : seen;
      if (!live && !m) return;
      return {
        a: live ? `Right now: ${live.T.n}` : `${cap(ago(m!.end))}: ${m!.T.n}`,
        s: live
          ? m
            ? `Before that ${m.T.n}, ${ago(m.end)}, by ${m.P.n}`
            : `By ${live.P.n}`
          : `By ${m!.P.n}${m!.D.i ? `, on ${device(m!)}` : ''}`,
        t: (live || m)!.T,
        go: toHistory({ kind: 'movie', range: '30' }),
      };
    },
  ],
  [
    'When',
    'How much was watched this year?',
    'time hours total',
    () => {
      const y = year(),
        n = TODAY - Math.max(START, yday(YEAR, 0, 1)) + 1;
      return (
        y.length > 0 && {
          a: `${hrs(mins(y))} hours`,
          s: `${dur(mins(y) / n)} a day on average, in ${pl(y.length, 'play')}`,
          d: IC.cal,
          go: page('Rewind'),
        }
      );
    },
  ],
  [
    'When',
    'What was the biggest day this year?',
    'record most day',
    () => {
      const l = [...groupBy(year(), (s) => s.day)].map(([d, x]) => ({ d, m: mins(x), l: x }));
      if (l.length < 3) return;
      const b = best(l, (x) => x.m);
      return {
        a: b.d === TODAY ? `Today, ${hrs(b.m)} h so far` : `${fd(b.d)}, ${hrs(b.m)} h`,
        s: `${pl(b.l.length, 'play')} by ${pl(uniq(b.l.map((s) => s.P)).length, 'person', 'people')}`,
        d: IC.cal,
        go: on(b.d),
      };
    },
  ],
  [
    'When',
    'When is the server busiest?',
    'peak time hour',
    () => {
      const r = rhythm(days(90));
      return r.any && { a: `${WDL[r.bd]}s around ${hh(r.bh)}`, s: 'Going by the last 90 days', d: IC.clock, go: page('Overview') };
    },
  ],
  [
    'When',
    'Which day of the week is the quietest?',
    'weekday calm',
    () => {
      const n = Math.min(90, TODAY - START + 1) / 7;
      if (n < 4) return;
      const r = rhythm(days(90)),
        lo = r.dtot.indexOf(Math.min(...r.dtot)),
        hi = r.dtot.indexOf(Math.max(...r.dtot));
      return (
        r.any && {
          a: `${WDL[r.order[lo]]}, ${hrs(r.dtot[lo] / n)} h on average`,
          s: `${WDL[r.order[hi]]} is the busiest with ${hrs(r.dtot[hi] / n)} h`,
          d: IC.clock,
          go: page('Overview'),
        }
      );
    },
  ],
  [
    'When',
    'What was the longest quiet spell this year?',
    'nobody gap maintenance update restart',
    () => {
      const l = [...year()].sort((a, b) => a.st - b.st);
      if (l.length < 10) return;
      let end = l[0].end,
        gap = [0, 0, 0];
      for (const s of l) {
        if (s.st - end > gap[0]) gap = [s.st - end, end, s.st];
        end = Math.max(end, s.end);
      }
      return {
        a: dur(gap[0]),
        s: `From ${fd(cday(gap[1]))}, ${hm(gap[1])} to ${fd(cday(gap[2]))}, ${hm(gap[2])}`,
        d: IC.clock,
        go: on(vday(gap[1])),
      };
    },
  ],
  [
    'When',
    'When did the most streams run at once?',
    'concurrent simultaneous',
    () => {
      const p = peakOf(days(90));
      return (
        p.n > 1 && {
          a: `${p.n} together on ${fd(cday(p.at))}`,
          s: `At ${hm(p.at)}: ${names(p.l)}`,
          d: IC.live,
          go: on(vday(p.at), { hv: 'day', gd: vday(p.at) }),
        }
      );
    },
  ],
  [
    'When',
    'What was playing a year ago today?',
    'last year same day',
    () => {
      const x = dayD(TODAY),
        d = yday(x.getUTCFullYear() - 1, x.getUTCMonth(), x.getUTCDate());
      if (d < START) return;
      const l = pick({ a: d, b: d }),
        t = byT(l).sort((a, b) => b.m - a.m);
      return {
        a: t.length ? `${t[0].t.n}, ${dur(t[0].m)}` : 'Nothing at all',
        s: t.length ? `${hrs(mins(l))} h in all, across ${pl(t.length, 'title')}` : fd(d, 1),
        ...(t.length ? { t: t[0].t } : { d: IC.cal }),
        go: on(d),
      };
    },
  ],
  [
    'When',
    'What was playing on Christmas Day?',
    '25 december xmas',
    () => {
      const d = yday(YEAR, 11, 25) <= TODAY ? yday(YEAR, 11, 25) : yday(YEAR - 1, 11, 25),
        l = d < START ? [] : pick({ a: d, b: d }),
        t = byT(l).sort((a, b) => b.m - a.m);
      return (
        t.length > 0 && {
          a: `${t[0].t.n}, ${dur(t[0].m)}`,
          s: `${hrs(mins(l))} h in all, across ${pl(t.length, 'title')}`,
          t: t[0].t,
          go: on(d),
        }
      );
    },
  ],

  [
    'Movies',
    'How many movies are there?',
    'count number total films',
    () => {
      const n = MOVIES.filter((t) => t.last).length;
      return (
        MOVIES.length > 0 && {
          a: `${pl(MOVIES.length, 'movie')}, ${gb(sum(MOVIES, (t) => t.gb))}`,
          s:
            n === MOVIES.length
              ? 'All of them were played at least once'
              : `${num(n)} were played at least once, ${num(MOVIES.length - n)} never`,
          d: IC.film,
          go: toLibrary(),
        }
      );
    },
  ],
  [
    'Movies',
    'How many movies were watched this year?',
    'count number',
    () => {
      const l = year().filter((s) => s.k === 'movie');
      return (
        MOVIES.length > 0 && {
          a: l.length ? pl(uniq(l.map((s) => s.T)).length, 'different movie') : 'None yet',
          s: l.length ? `Played ${pl(l.length, 'time')}, for ${hrs(mins(l))} hours` : '',
          d: IC.film,
          go: toHistory({ kind: 'movie', range: 'y' + YEAR }),
        }
      );
    },
  ],
  [
    'Movies',
    'Which movie was played most this year?',
    'popular favourite top',
    () => {
      const x = byT(year().filter((s) => s.k === 'movie')).sort((a, b) => b.l.length - a.l.length || b.m - a.m)[0];
      return (
        x?.l.length > 1 && {
          a: `${x.t.n}, ${pl(x.l.length, 'time')}`,
          s: `By ${pl(uniq(x.l.map((s) => s.P)).length, 'person', 'people')}`,
          t: x.t,
          go: () => title(x.t.i),
        }
      );
    },
  ],
  [
    'Movies',
    'Which movie has waited the longest?',
    'oldest forgotten last played',
    () => {
      const l = MOVIES.filter((t) => t.last);
      if (l.length < 3) return;
      const t = best(l, (x) => x.idle!),
        s = t.last!;
      return {
        a: `${t.n}, ${ago(s.end).replace(' ago', '')}`,
        s: `Last played by ${s.P.n} on ${sdt(s, 1)}`,
        t,
        go: toLibrary({ ls: 'old' }),
      };
    },
  ],
  [
    'Movies',
    'Which movies has nobody played?',
    'never unwatched unplayed',
    () => {
      const l = MOVIES.filter((t) => !t.last);
      return (
        MOVIES.length > 0 && {
          a: l.length ? `${pl(l.length, 'movie')}, ${gb(sum(l, (t) => t.gb))}` : 'None',
          s: l.length ? names2(l) : 'Every movie was played at least once',
          d: IC.film,
          go: toLibrary({ lb: 6 }),
        }
      );
    },
  ],
  [
    'Movies',
    'Which movie do people give up on?',
    'abandon quit stop unfinished',
    () => {
      const x = MOVIES.map((t) => ({ t, l: past(t.ses).filter((s) => !s.unk) }))
        .filter((y) => y.l.length > 3)
        .map((y) => ({ t: y.t, n: y.l.length, d: y.l.filter((s) => s.ok).length }))
        .sort((a, b) => a.d / a.n - b.d / b.n)[0];
      return (
        x &&
        x.d < x.n && {
          a: x.t.n,
          s: x.d ? `Finished only ${num(x.d)} of ${num(x.n)} times` : `Started ${num(x.n)} times, never finished`,
          t: x.t,
          go: () => title(x.t.i),
        }
      );
    },
  ],
  [
    'Movies',
    'What has everyone seen?',
    'all people together',
    () => {
      const w = here().filter((p) => p.done.size),
        l = MOVIES.filter((t) => w.every((p) => p.done.has(t.i)));
      return (
        w.length > 1 && {
          a: l.length ? `${pl(l.length, 'movie')}, by all ${w.length}` : 'Nothing yet',
          s: l.length ? names2(l) : `No movie was finished by all ${w.length} people`,
          d: IC.people,
          go: page('People'),
        }
      );
    },
  ],
  [
    'Movies',
    'What gets watched again and again?',
    'rewatch repeat',
    () => {
      const l = [
        ...groupBy(
          SES.filter((s) => s.k === 'movie' && s.ok),
          (s) => s.P.i + '_' + s.T.i,
        ).values(),
      ].sort((a, b) => b.length - a.length)[0];
      return (
        l?.length > 2 && {
          a: `${l[0].T.n}, ${pl(l.length, 'time')}`,
          s: `All by ${l[0].P.n}, since ${fd(l[l.length - 1].day, 1)}`,
          t: l[0].T,
          go: toHistory({ st: 'again', kind: 'movie' }),
        }
      );
    },
  ],
  [
    'Movies',
    'What is new, and has it been watched?',
    'recently added latest',
    () => {
      const l = MOVIES.filter((t) => t.add && TODAY - t.addD <= 60).sort((a, b) => b.add - a.add),
        u = l.filter((t) => !t.last);
      return (
        l.length > 0 && {
          a: `${pl(l.length, 'movie')} added in 60 days`,
          s: u.length ? `${num(u.length)} not played yet: ${names2(u, 2)}` : 'All of them have been played already',
          t: l[0],
          go: toLibrary({ ls: 'added' }),
        }
      );
    },
  ],
  [
    'Movies',
    'How long to get through the unplayed ones?',
    'backlog time',
    () => {
      const m = sum(
          MOVIES.filter((t) => !t.last),
          (t) => t.len,
        ),
        pace = mins(days(30).filter((s) => s.k === 'movie')) / 30,
        w = Math.round(m / pace / 7);
      return (
        m > 60 && {
          a: `${hrs(m)} hours`,
          s:
            pace > 1
              ? `About ${w < 9 ? pl(Math.max(1, w), 'week') : w < 104 ? pl(Math.round(w / 4.35), 'month') : pl(Math.round(w / 52), 'year')} at the pace of the last 30 days`
              : 'No movie was played in the last 30 days',
          d: IC.clock,
          go: toLibrary({ lb: 6 }),
        }
      );
    },
  ],

  [
    'Shows',
    'Which show is on the most right now?',
    'popular series binge',
    () => {
      const x = byT(days(30).filter((s) => s.k === 'show')).sort((a, b) => b.m - a.m)[0];
      return x && { a: `${x.t.n}, ${hrs(x.m)} h in 30 days`, s: `Watched by ${names(x.l)}`, t: x.t, go: () => title(x.t.i) };
    },
  ],
  [
    'Shows',
    'Who is about to finish a show?',
    'progress nearly almost',
    () => {
      const x = progress()
        .filter((y) => y.left > 0 && y.got && y.left <= Math.max(3, y.t.eps * 0.25) && TODAY - y.last.day < 45)
        .sort((a, b) => a.left / a.t.eps - b.left / b.t.eps)[0];
      return (
        x && {
          a: `${x.p.n}, ${pl(x.left, 'episode')} left`,
          s: `${x.t.n}, last watched ${ago(x.last.end)}`,
          t: x.t,
          go: () => title(x.t.i),
        }
      );
    },
  ],
  [
    'Shows',
    'Which show was finished last?',
    'complete ended',
    () => {
      const l = progress()
        .filter((y) => !y.left && y.t.eps > 1)
        .map((y) => ({ ...y, s: y.last.ok ? y.last : y.p.ses.find((s) => s.T === y.t && s.ok) }))
        .filter((y) => y.s);
      if (!l.length) return;
      const x = best(l, (y) => y.s!.end);
      return { a: `${x.t.n}, by ${x.p.n}`, s: `All ${num(x.t.eps)} episodes, the latest ${ago(x.s!.end)}`, t: x.t, go: () => title(x.t.i) };
    },
  ],
  [
    'Shows',
    'What was started and then dropped?',
    'abandon unfinished quit',
    () => {
      const l = progress()
          .filter((y) => y.left > 0 && y.got / y.t.eps < 0.9 && TODAY - y.last.day > 60)
          .sort((a, b) => b.last.end - a.last.end),
        x = l[0];
      return (
        x && {
          a: `${pl(l.length, 'time')} so far`,
          s: `Latest: ${x.t.n}, left at ${epTxt(x.last) || x.last.nm} by ${x.p.n}`,
          t: x.t,
          go: () => title(x.t.i),
        }
      );
    },
  ],
  [
    'Shows',
    'What was the longest binge this year?',
    'marathon',
    () => {
      const b = binges(year())[0];
      return (
        b?.n > 1 && {
          a: `${pl(b.n, 'episode')} of ${b.t.n}`,
          s: `${b.p.n}, ${fd(b.day)}, ${dur(b.m)}`,
          t: b.t,
          go: on(b.day, { who: [b.p.i] }),
        }
      );
    },
  ],
  [
    'Shows',
    'How many episodes are there?',
    'count number series',
    () => {
      const n = sum(SHOWS, (t) => t.epsSeen);
      return (
        EPS > 0 && {
          a: `${num(EPS)} in ${pl(SHOWS.length, 'show')}`,
          s: `${num(n)} were played, ${num(EPS - n)} never`,
          d: IC.film,
          go: toLibrary({ lk: 'show' }),
        }
      );
    },
  ],
  [
    'Shows',
    'Which album was played the most this year?',
    'music song record',
    () => {
      const x = byT(year().filter((s) => s.k === 'music')).sort((a, b) => b.m - a.m)[0];
      return (
        x && {
          a: `${x.t.n}, ${dur(x.m)}`,
          s: [x.t.by, `${pl(x.l.length, 'song')} played`].filter(Boolean).join(', '),
          t: x.t,
          go: () => title(x.t.i),
        }
      );
    },
  ],
  [
    'Shows',
    'Which artist is played the most?',
    'music band singer',
    () => {
      const l = [
        ...groupBy(
          SES.filter((s) => s.k === 'music' && s.T.by),
          (s) => s.T.by,
        ),
      ]
        .map(([n, x]) => ({ n, l: x, m: mins(x) }))
        .sort((a, b) => b.m - a.m);
      return (
        ALBUMS.length > 1 &&
        l.length > 1 && {
          a: `${l[0].n}, ${dur(l[0].m)}`,
          s: `${l[1].n} is next with ${dur(l[1].m)}`,
          t: l[0].l[0].T,
          go: toHistory({ kind: 'music' }),
        }
      );
    },
  ],

  [
    'Server',
    'Is anything transcoding right now?',
    'cpu buffering slow convert',
    () => {
      const l = LIVE.filter((s) => s.m === 2);
      return {
        a: l.length ? `Yes, ${l.length} of ${pl(LIVE.length, 'stream')}` : 'No, nothing is',
        s: l.length ? `${l[0].T.n}: ${l[0].why.toLowerCase()}` : LIVE.length ? 'Every stream plays as it is' : 'Nothing is playing',
        d: IC.live,
        go: page('Live now'),
      };
    },
  ],
  [
    'Server',
    'Which device is used the most?',
    'client app tv',
    () => {
      const l = [
        ...groupBy(
          days(30).filter((s) => s.D.i),
          (s) => s.D,
        ),
      ]
        .map(([d, x]) => ({ d, m: mins(x), s: x[0] }))
        .sort((a, b) => b.m - a.m);
      return (
        l[0] && {
          a: `${l[0].d.n}, ${hrs(l[0].m)} h`,
          s: 'In the last 30 days.' + (l[1] ? ` Then ${device(l[1].s)}, ${hrs(l[1].m)} h` : ''),
          d: l[0].d.ic || SHAPE.tv,
          go: page('Playback'),
        }
      );
    },
  ],
  [
    'Server',
    'How much is watched away from home?',
    'remote outside internet',
    () => {
      const l = days(30),
        a = l.filter((s) => s.net),
        w = [...groupBy(a, (s) => s.P)].sort((x, y) => mins(y[1]) - mins(x[1]))[0];
      return (
        l.length > 0 && {
          a: a.length ? `${Math.max(1, Math.round((mins(a) / (mins(l) || 1)) * 100))}% of the time` : 'Nothing',
          s: a.length ? `${hrs(mins(a))} h in 30 days, mostly by ${w[0].n}` : 'All plays of the last 30 days were at home',
          d: IC.globe,
          go: toHistory({ net: 1, range: '30' }),
        }
      );
    },
  ],
  [
    'Server',
    'Which title causes the most transcoding?',
    'convert file cpu',
    () => {
      const x = byT(days(90).filter((s) => s.m === 2)).sort((a, b) => b.l.length - a.l.length)[0];
      return x && { a: `${x.t.n}, ${pl(x.l.length, 'time')}`, s: `In 90 days. ${x.l[0].why}`, t: x.t, go: page('Playback') };
    },
  ],
  [
    'Server',
    'Why does the server convert videos?',
    'transcoding reason cause cpu',
    () => {
      const l = days(90).filter((s) => s.m === 2),
        x = [...groupBy(l, (s) => s.why)].sort((a, b) => b[1].length - a[1].length)[0];
      return (
        x && {
          a: x[0],
          s: `${Math.round((x[1].length / l.length) * 100)}% of ${pl(l.length, 'conversion')} in 90 days`,
          d: IC.playback,
          go: page('Playback'),
        }
      );
    },
  ],
  [
    'Server',
    'How big is the library?',
    'size storage space disk',
    () => {
      const z = sum(TIT, (t) => t.gb),
        n = sum(
          MOVIES.filter((t) => !t.last),
          (t) => t.gb,
        );
      return (
        z > 0 && {
          a: gb(z),
          s: n ? `${gb(n)} of it are movies nobody has played` : 'Every movie in it has been played',
          d: IC.disk,
          go: page('Clean-up'),
        }
      );
    },
  ],
  [
    'Server',
    'What is the biggest movie file?',
    'size storage space disk large',
    () => {
      const l = MOVIES.filter((t) => t.gb);
      if (!l.length) return;
      const t = best(l, (x) => x.gb);
      return { a: `${t.n}, ${gb(t.gb)}`, s: seenTx(t) + (t.last ? `, ${t.last.P.n}` : ''), t, go: toLibrary({ ls: 'size' }) };
    },
  ],
];

/* ---------- matching a typed question ---------- */
const STOP = new Set(
  'the a an is are was were has have what which who when how many much does do did it to of on in at and by for there be been most'.split(
    ' ',
  ),
);
const SAME: Record<string, string> = {
  watch: 'play',
  watched: 'play',
  watching: 'play',
  seen: 'play',
  see: 'play',
  viewed: 'play',
  views: 'play',
  film: 'movie',
  films: 'movie',
  series: 'show',
  space: 'big',
  size: 'big',
  storage: 'big',
  transcode: 'transcod',
};
const stem = (w: string) => SAME[w] || (w.length > 4 ? w.replace(/(ing|ed|es|s)$/, '') : w);

let memo: { n: number; l: Answer[] } | null = null;
export function all(): Answer[] {
  const n = V.n;
  if (memo?.n === n) return memo.l;
  const l: Answer[] = [];
  for (const [g, q, words, f] of ALL) {
    try {
      const m = f();
      if (m)
        l.push({
          g,
          q,
          a: m.a,
          s: m.s || '',
          t: m.t,
          p: m.p && pv(m.p),
          d: m.d,
          go: m.go,
          w: norm(q + ' ' + words)
            .split(' ')
            .map(stem),
        });
    } catch (e) {
      /* one answer that can't be worked out must not take the page with it */
      console.warn('No answer for: ' + q, e);
    }
  }
  memo = { n, l };
  return l;
}
export function find(q: string): Answer[] {
  const every = norm(q).split(' ').filter(Boolean),
    w = every.filter((x) => !STOP.has(x)).map(stem),
    l = all();
  if (!w.length) return l.filter((x) => norm(x.q).startsWith(norm(q)));
  return l
    .map((x, i) => ({
      x,
      i,
      n: w.filter((k) => x.w.some((z) => z === k || (k.length > 3 && (z.startsWith(k) || (k.startsWith(z) && z.length > 3))))).length,
      m: every.filter((k) => x.w.includes(stem(k))).length,
    }))
    .filter((r) => r.n && r.n >= Math.ceil(w.length * 0.6))
    .sort((a, b) => b.n - a.n || b.m - a.m || a.i - b.i)
    .map((r) => r.x);
}

/* ---------- the page ---------- */
export function list() {
  const l = all(),
    G = (k: Group) => ({ h: GROUPS.find((g) => g[0] === k)![1], l: l.filter((x) => x.g === k) }),
    one = S.ac === 'All' ? null : G(S.ac as Group),
    half = one ? Math.ceil(one.l.length / 2) : 0;
  const tabs: [string, string, number][] = [
    ['All', 'All', l.length],
    ...GROUPS.map(([k, h]) => [k, h, l.filter((x) => x.g === k).length] as [string, string, number]),
  ];
  return {
    tabs: tabs.filter((t) => t[2]),
    cols: (one
      ? [[{ h: one.h, l: one.l.slice(0, half) }], [{ h: '', l: one.l.slice(half) }]]
      : [
          [G('Who'), G('Shows'), G('Server')],
          [G('Movies'), G('When')],
        ]
    ).map((c) => c.filter((g) => g.l.length)),
  };
}
const start = () => SES.find((s) => s.k === 'movie' && !s.live && !s.T.lost)?.T || TIT.find((t) => t.last) || TIT[0];
/* "When was … last played?" */
export function lead() {
  const t = titleOf(S.at) || start();
  if (!t) return null;
  const seen = PEO.filter((p) => t.who.includes(p.i)),
    no = here().filter((p) => !t.who.includes(p.i)),
    top = (k: string, n: number) =>
      TIT.filter((x) => x.k === k && x.plays)
        .sort((a, b) => b.plays - a.plays)
        .slice(0, n);
  const when = (p: Person) => {
    const s = t.ses.find((x) => x.P === p),
      x = t.st.find((y) => y.P === p),
      end = Math.max(s?.end || 0, x?.l || 0);
    return { ...pv(p), end: s?.live ? Infinity : end, s: s?.live ? 'now' : end ? ago(end) : '' };
  };
  return {
    t,
    ...lastA(t),
    cnt: t.plays ? `${pl(t.plays, 'play')} by ${pl(t.who.length, 'person', 'people')}` : 'No plays',
    seen: seen
      .map(when)
      .sort((a, b) => b.end - a.end)
      .slice(0, 12),
    more: Math.max(0, seen.length - 12),
    no: no.slice(0, 12).map(pv),
    moreNo: Math.max(0, no.length - 12),
    tries: [...top('movie', 3), ...top('show', 2), ...top('music', 1)],
    ask: (i: number) => set({ at: i, aq: '', pop: '' }),
  };
}
export const matches = (q: string) =>
  (q.trim() ? findT(q) : [...TIT].sort((a, b) => b.plays - a.plays)).slice(0, 7).map((t) => ({ t, s: lastTx(t) }));
