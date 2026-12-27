/* What the search bar shows: a direct answer first, then titles, people, answers and pages. */
import { PAGES, S, go, person, set, title } from '../lib/app.svelte';
import { ago, fd, hm, NOW } from '../lib/clock';
import { pv, type Face } from '../lib/charts';
import { IC } from '../lib/icons';
import { GENRES, KN, MOVIES, PEO, SES, TIT, titleOf, fullName, type Kind, type Title } from '../lib/model';
import { FIL_ALL, mins, pick, span, whoW } from '../lib/query';
import { dur, gb, list3, norm, num, pl, sum, uniq } from '../lib/words';
import { find } from './answers';
import { ask, device, findT, lastTx, toHistory, toLibrary, typeTx, word } from './shared';

export interface Hit {
  key: string;
  t: string;
  s: string;
  e: string;
  go: () => void;
  po?: Title;
  av?: Face;
  d?: string;
  sm?: boolean;
}
export interface Section {
  h: string;
  l: Hit[];
}
export interface Episode {
  id: number;
  title: number;
  name: string;
  s: number | null;
  e: number | null;
  type: string;
}

const unit = (k: string) => (k === 'music' ? 'album' : k === 'show' ? 'show' : k === 'other' ? 'title' : 'movie');

export function results(more: Episode[], focus: () => void): Section[] {
  const q = S.sq.trim(),
    out: Section[] = [],
    seenKeys = new Set<string>();
  const add = (h: string, l: (Omit<Hit, 'key'> | null)[]) => {
    const x = l.filter(Boolean).map((y, i) => ({ ...y!, key: h + i }));
    if (x.length) out.push({ h, l: x });
  };
  const done = (f: () => void) => () => {
    set({ sq: '', sop: false, si: 0 });
    f();
  };
  const tR = (t: Title) => {
    seenKeys.add('t' + t.i);
    return { po: t, t: t.n, s: lastTx(t), e: typeTx(t), go: done(() => title(t.i)) };
  };
  if (!q) {
    const recent = uniq(
        SES.filter((s) => !s.live && !s.T.lost)
          .slice(0, 60)
          .map((s) => s.T),
      ).slice(0, 4),
      movie = SES.find((s) => s.k === 'movie')?.T.n,
      two = SES.find((s) => s.k === 'show')?.T.n,
      p = SES.find((s) => !s.live)?.P.n,
      genre = MOVIES.find((t) => t.g.length)?.g[0];
    const tries = [
      movie && `when was ${movie} last played`,
      two && `who watched ${two}`,
      p && `${p} last weekend`,
      'how many movies',
      genre && `${genre.toLowerCase()} movies`,
    ].filter(Boolean) as string[];
    add(
      'Try typing',
      tries.map((t) => ({
        d: IC.search,
        t,
        s: '',
        e: '',
        go: () => {
          set({ sq: t, si: 0, sop: true });
          focus();
        },
      })),
    );
    add('Just played', recent.map(tR));
    return out;
  }
  const nq = norm(q),
    a = ask(q),
    T = a.rest ? findT(a.rest, a.kind) : [],
    T2 = T.length ? T : findT(q, '', !!a.hit && !a.rest),
    hit = a.hit && (T.length || !a.rest || a.rest.length < 3),
    t0 = T[0],
    qw = (nq.match(/^(who|when|how often|how many times)\b/) || [])[1];
  const ans = () =>
    add(
      'Answers',
      find(q)
        .slice(0, 3)
        .map((x) => ({ d: IC.answers, t: x.q, s: x.a, e: 'Answer', go: done(() => (x.go ? x.go() : go('Answers', { ac: x.g }))) })),
    );
  /* a question about one title gets its answer straight away */
  const one = (t: string, s: string) => add('Best match', [{ sm: true, d: IC.answers, t, s, e: 'Answer', go: done(() => title(t0.i)) }]);
  const quiz =
    !t0 &&
    !a.who.length &&
    !a.range &&
    !a.never &&
    /\b(how|which|what|who|when|most|least|longest|biggest|busiest|oldest|latest|last)\b/.test(nq);
  if (quiz) ans();
  const seen = t0 ? PEO.filter((p) => t0.who.includes(p.i)).map((p) => p.n) : [],
    uns = PEO.filter((p) => !p.gone && t0 && !t0.who.includes(p.i)).map((p) => p.n);
  if (t0 && a.never)
    one(
      uns.length
        ? seen.length
          ? `${uns.length === 1 ? '1 person has' : uns.length + ' people have'} not watched ${t0.n}`
          : `Nobody has watched ${t0.n} yet`
        : `Everyone has watched ${t0.n}`,
      uns.length && seen.length ? list3(uns) : seen.length ? list3(seen) : t0.add ? `Added ${ago(t0.add)}` : '',
    );
  else if (t0 && !a.hit && qw) {
    const l = t0.last;
    if (!l) one(`${t0.n} was never played`, t0.add ? `Added ${ago(t0.add)}` : '');
    else if (qw === 'who') one(`${t0.n} was watched by ${uns.length ? pl(seen.length, 'person', 'people') : 'everyone'}`, list3(seen));
    else if (qw === 'when')
      one(
        l.live ? `${t0.n} is playing right now` : `${t0.n} was last played ${ago(l.end)}`,
        `${l.live ? '' : `${fd(l.day, 1)}, ${hm(l.st)}, `}${l.P.n}${l.D.i ? ` on ${device(l)}` : ''}`,
      );
    else
      one(
        `${t0.n} was played ${t0.plays === 1 ? 'once' : num(t0.plays) + ' times'}`,
        `By ${seen.length < 4 ? list3(seen) : seen.length + ' people'}${t0.mins ? `, ${dur(t0.mins)} in all` : ''}`,
      );
  } else if (a.never) {
    const k = (a.kind || 'movie') as Kind,
      n = TIT.filter((t) => t.k === k && !t.last);
    add('Best match', [
      {
        sm: true,
        d: IC.history,
        t: `${KN[k]} that were never played`,
        s: n.length ? `${pl(n.length, unit(k))}, ${gb(sum(n, (t) => t.gb))}` : 'None: everything has been played',
        e: 'Library',
        go: done(toLibrary({ lk: k, lb: 6 })),
      },
    ]);
  } else if (hit) {
    const f = {
        ...FIL_ALL,
        ...(a.range ? { range: a.range } : {}),
        who: a.who,
        kind: a.kind || 'all',
        st: a.st || 'all',
        meth: a.meth ?? -1,
        net: a.net ?? -1,
        dev: a.dev ?? -1,
        txt: T.length ? T[0].n : '',
      },
      r = span(f.range),
      l = pick({ a: r.a, b: r.b, kind: f.kind, who: f.who, st: f.st, meth: f.meth, net: f.net, dev: f.dev, txt: f.txt }),
      lt = l[0];
    const bits = [
      T.length ? T[0].n : a.kind ? KN[a.kind as Kind] : 'Everything',
      a.who.length ? whoW(a.who) : '',
      a.dev != null ? SES.find((s) => s.D.i === a.dev)?.D.n : '',
      a.st ? { left: 'stopped early', done: 'finished', again: 'watched again' }[a.st] : '',
      a.meth === 2 ? 'transcoded' : '',
      a.net === 1 ? 'away from home' : '',
      a.range ? word(r.t) : '',
    ].filter(Boolean);
    add('Best match', [
      {
        sm: true,
        d: IC.history,
        t: bits.join(', '),
        s: lt
          ? `${pl(l.length, 'play')}, ${dur(mins(l))}. Latest: ${fullName(lt)}, ${lt.P.n}, ${ago(lt.live ? NOW : lt.end)}`
          : `No plays${a.who.length ? ' by ' + whoW(a.who) : ''}${a.range ? ' ' + r.w : ''}`,
        e: 'History',
        go: done(toHistory(f)),
      },
    ]);
  }
  add('Titles', T2.slice(0, 5).map(tR));
  const gq = a.rest || nq,
    gk = (a.kind || 'movie') as Kind;
  if (gq.length > 2)
    add(
      'Genres',
      GENRES.filter((g) => norm(g).startsWith(gq))
        .slice(0, 2)
        .map((g) => {
          const l = TIT.filter((t) => t.k === gk && t.g.includes(g)),
            n = l.filter((t) => t.last).length;
          return l.length
            ? {
                d: IC.library,
                t: `${g} ${KN[gk].toLowerCase()}`,
                s: `${pl(l.length, unit(gk))}, ${n === l.length ? 'all played' : `${num(l.length - n)} never played`}`,
                e: 'Library',
                go: done(toLibrary({ lk: gk, lg: g })),
              }
            : null;
        }),
    );
  add(
    'People',
    PEO.filter((p) => a.who.includes(p.i) || norm(p.n).startsWith(nq))
      .slice(0, 3)
      .map((p) => ({
        av: pv(p),
        t: p.n,
        s: !p.last ? 'Has not watched anything yet' : p.last.live ? `Watching ${p.last.T.n} now` : `Last seen ${ago(p.last.end)}`,
        e: 'Person',
        go: done(() => person(p.i)),
      })),
  );
  add(
    'Episodes and songs',
    more.map((x) => {
      const t = titleOf(x.title);
      if (!t) return null;
      const last = t.ses.find((s) => s.e === x.id),
        no = x.type === 'episode' && x.s != null ? `S${x.s} E${x.e}` : '';
      return {
        po: t,
        t: x.name,
        s: [t.n, no, last ? `played ${ago(last.end)} by ${last.P.n}` : 'not played yet'].filter(Boolean).join(', '),
        e: x.type === 'episode' ? 'Episode' : 'Song',
        go: done(() => title(t.i)),
      };
    }),
  );
  if (!quiz) ans();
  add(
    'Pages',
    PAGES.filter(
      ([n, , d]) =>
        norm(n)
          .split(' ')
          .some((w) => w.startsWith(nq)) ||
        norm(n).startsWith(nq) ||
        (nq.length > 3 &&
          norm(d)
            .split(' ')
            .some((w) => w.startsWith(nq))),
    )
      .slice(0, 3)
      .map(([n, , d]) => ({ d: IC.go, t: n, s: d, e: 'Page', go: done(() => go(n)) })),
  );
  return out;
}
