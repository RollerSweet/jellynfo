/* The data every screen is counted from.
 *
 * The server sends the whole history once, as columns of numbers, one file per year. The browser keeps those files,
 * so opening Jellynfo again costs almost nothing, and every filter, chart and answer is worked out here, at once.
 *
 * Times are wall clock minutes (see clock.ts) and days are day numbers. */
import { get } from './api';
import { artFor } from './art';
import { DAY, NOW, setClock, TODAY, vday, wall, yday, YEAR } from './clock';
import { SHAPE } from './icons';
import { mainWhy } from './why';
import { groupBy, norm } from './words';

export type Kind = 'movie' | 'show' | 'music' | 'other';
export const KINDS: Kind[] = ['movie', 'show', 'music', 'other'];
export const KN: Record<Kind, string> = { movie: 'Movies', show: 'Shows', music: 'Music', other: 'Other' };
export const CK: Record<Kind, string> = { movie: 'm', show: 'h', music: 'u', other: 'o' };
export const METH = ['Direct play', 'Direct stream', 'Transcode'];

export interface Person {
  i: number;
  n: string;
  ini: string;
  bg: string;
  pic: string;
  sv: number;
  admin: boolean;
  gone: boolean;
  ses: Play[];
  st: State[];
  last: Play | null;
  done: Set<number>;
}
export interface Device {
  i: number;
  n: string;
  app: string;
  shape: string;
  ic: string;
}
/* what the media server itself remembers about one person and one title */
export interface State {
  P: Person;
  T: Title;
  n: number;
  c: number;
  l: number;
  f: boolean;
  r: number;
}
export interface Title {
  i: number;
  sv: number;
  k: Kind;
  n: string;
  nn: string;
  by: string;
  y: number;
  len: number; // minutes; of one episode for shows, of the whole album for music
  gb: number;
  add: number;
  newest: number;
  addD: number; // when it arrived: minutes, minutes of the newest file, day
  lib: number;
  img: string;
  g: string[];
  q: string;
  codec: string;
  hdr: string;
  eps: number;
  sea: number;
  score: number;
  gone: boolean;
  lost: boolean;
  art: string;
  ink: string; // stand-in poster
  ses: Play[];
  st: State[];
  last: Play | null;
  plays: number;
  mins: number;
  who: number[];
  fin: number;
  idle: number | null;
  epsSeen: number;
}
export interface Play {
  id: number;
  T: Title;
  P: Person;
  D: Device;
  dv: number;
  k: Kind; // dv is the number of the single device
  st: number;
  end: number;
  min: number;
  day: number;
  b: number; // start, end, minutes watched, viewing day, how far in percent
  e: number;
  se: number | null;
  ep: number | null;
  nm: string; // episode or track: id, season, number, name
  m: number;
  why: string;
  net: number;
  ok: number;
  again: number;
  live: number;
  paused: number;
  unk: number; // the length of the title is not known, so neither is how far it was watched
  known: number; // not a play Jellynfo saw, but one the media server remembers
  state: 'live' | 'done' | 'open' | 'drop' | 'none';
  i: number;
  L?: Live;
}
export interface Live {
  id: number;
  server: number;
  person: number;
  item: number;
  title: number;
  kind: Kind;
  name: string;
  top: string;
  season: number | null;
  episode: number | null;
  device: number;
  started: number;
  watched: number;
  position: number;
  marks?: [at: number, pos: number, on: number][];
  runtime: number;
  paused: boolean;
  method: 'direct' | 'remux' | 'transcode';
  reasons: string[] | null;
  away: boolean;
  again: boolean;
  ip?: string;
  at: number;
  stream: {
    container?: string;
    video?: string;
    width?: number;
    height?: number;
    hdr?: string;
    bitrate?: number;
    audio?: string;
    channels?: number;
    language?: string;
    subtitle?: string;
    version?: string;
    to?: {
      container?: string;
      video?: string;
      audio?: string;
      videoDirect?: boolean;
      audioDirect?: boolean;
      width?: number;
      height?: number;
      bitrate?: number;
      fps?: number;
      hardware?: string;
      done?: number;
    };
  };
}
export interface Library {
  id: number;
  server: number;
  name: string;
  kind: string;
  tracked: boolean;
  removed: boolean;
}
export interface Server {
  id: number;
  name: string;
  kind: 'jellyfin' | 'emby';
  version: string;
  url: string;
  online: boolean;
  problem?: string;
}

export let ME: any = null; // the answer of /api/me
export let TIT: Title[] = [];
export let PEO: Person[] = [];
export let DEV: Device[] = []; // the same name with the same app counts as one
export let DEVS: Device[] = []; // every single one
export let SES: Play[] = []; // newest first, the live ones included
export let LIVE: Play[] = [];
export let LIBS: Library[] = [];
export let SRV: Server[] = [];
export let MOVIES: Title[] = [];
export let SHOWS: Title[] = [];
export let ALBUMS: Title[] = [];
export let OTHERS: Title[] = [];
export let EPS = 0;
export let START = 0; // the day of the first play
export let FIRST = 0; // the first day the screens go back to: START, but at least 30 days
export let YEARS: number[] = [];
export let GENRES: string[] = [];

const TM = new Map<number, Title>(),
  PM = new Map<number, Person>(),
  DM = new Map<number, Device>();
export const titleOf = (id: number) => TM.get(id);
export const personOf = (id: number) => PM.get(id);
/* titles that were deleted from the server and are still remembered */
export const titlesGone = (lib: number) => [...TM.values()].filter((t) => t.gone && !t.lost && t.lib === lib).length;
export const libOf = (id: number) => LIBS.find((l) => l.id === id);
export const kindsHere = () => (OTHERS.length || SES.some((s) => s.k === 'other') ? KINDS : KINDS.slice(0, 3));

const NODEV: Device = { i: 0, n: 'Unknown device', app: '', shape: 'tv', ic: SHAPE.tv };
/* avatar colors: quiet tints that dark text reads well on */
const TINT = [
  '#d9c3a5',
  '#a9bfd1',
  '#d3b3c4',
  '#b7c79f',
  '#e0b89a',
  '#c9c6bd',
  '#e6d27d',
  '#b8aed0',
  '#a7cfc0',
  '#e2aeb0',
  '#c0d0e6',
  '#d6d3a0',
];

/* ---------- loading ---------- */

const raw = {
  titles: null as any,
  states: null as any,
  years: new Map<string, any>(),
  v: { titles: '', states: '', years: {} as Record<string, string> },
};
let PAST: Play[] = [];
let only = 0; // one server, when there are several and one was picked

export function pickServer(id: number) {
  only = id;
  build();
}

/* asks what changed and fetches only that; true when something did */
export async function load(): Promise<boolean> {
  const me = await get('api/me'),
    v = me.versions,
    jobs: Promise<any>[] = [],
    q = (x: string) => '?v=' + encodeURIComponent(x);
  if (v.titles !== raw.v.titles) jobs.push(get('api/data/titles' + q(v.titles)).then((x) => (raw.titles = x)));
  if (v.states !== raw.v.states) jobs.push(get('api/data/states' + q(v.states)).then((x) => (raw.states = x)));
  for (const y of raw.years.keys()) if (!v.years[y]) raw.years.delete(y);
  for (const y in v.years)
    if (v.years[y] !== raw.v.years[y] || !raw.years.has(y))
      jobs.push(get(`api/data/plays/${y}${q(v.years[y])}`).then((x) => raw.years.set(y, x)));
  await Promise.all(jobs);
  const same =
    !jobs.length &&
    ME &&
    JSON.stringify([ME.people, ME.devices, ME.libraries, ME.servers, ME.settings, ME.account]) ===
      JSON.stringify([me.people, me.devices, me.libraries, me.servers, me.settings, me.account]);
  raw.v = v;
  ME = me;
  if (same) return setLive(me.live);
  build();
  return true;
}

/* a play that was just saved, sent by the server as one-row columns */
export function addPlay(c: any) {
  const y = String(new Date(c.s[0] * 1000).getUTCFullYear()),
    all = raw.years.get(y);
  if (!all) {
    raw.years.set(y, c);
  } else {
    const at = all.id.indexOf(c.id[0]);
    for (const k of ['id', 's', 'e', 'w', 't', 'i', 'p', 'd', 'm', 'c', 'f', 'k'])
      if (at < 0) all[k].push(c[k][0]);
      else all[k][at] = c[k][0];
    Object.assign(all.why, c.why);
    Object.assign(all.lost, c.lost);
    Object.assign(all.eps, c.eps);
  }
  build();
}

const hash = (s: string) => {
  let h = 2166136261;
  for (let i = 0; i < s.length; i++) h = Math.imul(h ^ s.charCodeAt(i), 16777619);
  return h >>> 0;
};
const initials = (n: string) => {
  const w = n
    .trim()
    .split(/[\s._-]+/)
    .filter(Boolean)
    .map((x) => Array.from(x.replace(/^['"(]+/, ''))[0] || '');
  return ((w[0] || '?') + (w.length > 1 ? w[w.length - 1] : '')).toUpperCase();
};
const blank = (o: Partial<Title>): Title => {
  const t = {
    i: 0,
    sv: 0,
    k: 'movie',
    n: '',
    nn: '',
    by: '',
    y: 0,
    len: 0,
    gb: 0,
    add: 0,
    newest: 0,
    addD: 0,
    lib: 0,
    img: '',
    g: [],
    q: '',
    codec: '',
    hdr: '',
    eps: 1,
    sea: 0,
    score: 0,
    gone: false,
    lost: false,
    art: '',
    ink: '',
    ses: [],
    st: [],
    last: null,
    plays: 0,
    mins: 0,
    who: [],
    fin: 0,
    idle: null,
    epsSeen: 0,
    ...o,
  } as Title;
  t.nn = norm(t.n);
  const a = artFor(hash(t.n), t.k);
  t.art = a.art;
  t.ink = a.ink;
  return t;
};
/* a title that is no longer in the library, or never could be matched: known by its name only */
function lostTitle(name: string, k: Kind) {
  const id = -1 - hash(k + name);
  let t = TM.get(id);
  if (!t) TM.set(id, (t = blank({ i: id, k, n: name || 'Unknown title', lost: true, gone: true })));
  return t;
}

function build() {
  const me = ME,
    ok = (sv: number) => !only || only === sv;
  let first = me.now;
  for (const c of raw.years.values()) if (c.s.length) first = Math.min(first, c.s[0]);
  setClock({
    zone: me.settings.timeZone,
    dayStart: me.settings.dayStart,
    weekStart: me.settings.weekStart,
    weekend: me.settings.weekend,
    clock24: me.settings.clock24,
    first,
    serverNow: me.now,
  });
  TM.clear();
  PM.clear();
  DM.clear();
  SRV = me.servers;
  LIBS = me.libraries.filter((l: Library) => ok(l.server));
  DEVS = me.devices.map((d: any) => ({
    i: d.id,
    n: d.name || d.client || 'Unknown device',
    app: d.client,
    shape: d.shape,
    ic: SHAPE[d.shape] || SHAPE.tv,
  }));
  // a browser that forgets its data comes back as a new device, over and over
  const same = groupBy(DEVS, (d) => [d.n, d.app, d.shape].join('|'));
  DEV = [...same.values()].map((l) => l[0]);
  for (const l of same.values()) for (const d of l) DM.set(d.i, l[0]);
  const names = me.people.map((p: any) => p.name);
  PEO = me.people
    .filter((p: any) => p.tracked && ok(p.server))
    .map((p: any, i: number): Person => {
      const twin = names.indexOf(p.name) !== names.lastIndexOf(p.name),
        sv = SRV.find((s) => s.id === p.server);
      return {
        i: p.id,
        n: twin && sv ? `${p.name} (${sv.name})` : p.name,
        ini: initials(p.name),
        bg: TINT[i % TINT.length],
        pic: p.img ? `img/person/${p.id}?v=${p.img}` : '',
        sv: p.server,
        admin: p.admin,
        gone: p.removed,
        ses: [],
        st: [],
        last: null,
        done: new Set(),
      };
    });
  for (const p of PEO) PM.set(p.i, p);

  const c = raw.titles,
    G: string[] = c.genres;
  TIT = [];
  for (let j = 0; j < c.id.length; j++) {
    if (!ok(c.sv[j])) continue;
    const k = KINDS[c.k[j]],
      dated = /^(.+?)\s*\((\d{4})\)$/.exec(c.n[j]),
      add = c.a[j] ? wall(c.a[j]) : 0;
    const t = blank({
      i: c.id[j],
      sv: c.sv[j],
      k,
      n: dated ? dated[1] : c.n[j],
      by: c.by[j] || '',
      y: c.y[j] || (dated ? +dated[2] : 0),
      len: (c.l[j] || 0) / 60,
      gb: (c.z[j] || 0) / 1e9,
      add,
      addD: add ? vday(add) : 0,
      newest: c.na[j] ? wall(c.na[j]) : add,
      lib: c.lib[j],
      img: c.img[j] || '',
      g: (c.g[j] || []).map((x: number) => G[x]),
      q: c.q[j] || '',
      codec: c.vc[j] || '',
      hdr: c.h[j] || '',
      eps: c.f[j],
      sea: c.sn[j],
      score: c.sc[j],
      gone: c.rm[j] > 0,
    });
    TM.set(t.i, t);
    if (!t.gone) TIT.push(t);
  }
  GENRES = G;

  PAST = [];
  const E = new Map<number, [number | null, number | null, string]>();
  for (const y of raw.years.values()) for (const id in y.eps) E.set(+id, y.eps[id]);
  for (const y of [...raw.years.keys()].sort()) {
    const a = raw.years.get(y);
    for (let j = 0; j < a.id.length; j++) {
      const p = PM.get(a.p[j]);
      if (!p) continue;
      const k = KINDS[a.k[j]],
        gone = a.t[j] ? null : a.lost[a.id[j]],
        T = (a.t[j] && TM.get(a.t[j])) || lostTitle(gone ? gone[0] || gone[1] : '', k),
        st = wall(a.s[j]),
        f = a.f[j],
        x = a.i[j] ? E.get(a.i[j]) : null,
        w = a.why[a.id[j]];
      PAST.push({
        id: a.id[j],
        T,
        P: p,
        D: DM.get(a.d[j]) || NODEV,
        dv: a.d[j],
        k,
        st,
        end: st + a.e[j] / 60,
        min: a.w[j] / 60,
        day: vday(st),
        b: Math.min(100, a.c[j]),
        e: a.i[j],
        se: x ? x[0] : null,
        ep: x ? x[1] : null,
        nm: x ? x[2] : gone && gone[0] ? gone[1] : '',
        m: a.m[j],
        why: a.m[j] === 2 ? mainWhy(w ? w.split('|') : [])[1] : '',
        net: f & 4 ? 1 : 0,
        unk: f & 8 ? 1 : 0,
        ok: f & 1,
        again: f & 2 ? 1 : 0,
        live: 0,
        paused: 0,
        known: 0,
        state: 'drop',
        i: 0,
      });
    }
  }
  PAST.sort((a, b) => b.st - a.st);

  const s = raw.states;
  for (let j = 0; j < s.t.length; j++) {
    const T = TM.get(s.t[j]),
      p = PM.get(s.p[j]);
    if (!T || !p || !(s.n[j] || s.c[j] || s.l[j] || s.f[j] || s.r[j])) continue;
    const x: State = { P: p, T, n: s.n[j], c: s.c[j], l: s.l[j] ? wall(s.l[j]) : 0, f: !!s.f[j], r: s.r[j] };
    T.st.push(x);
    p.st.push(x);
  }
  MOVIES = TIT.filter((t) => t.k === 'movie');
  SHOWS = TIT.filter((t) => t.k === 'show');
  ALBUMS = TIT.filter((t) => t.k === 'music');
  OTHERS = TIT.filter((t) => t.k === 'other');
  EPS = SHOWS.reduce((a, t) => a + t.eps, 0);
  sig = '';
  setLive(me.live);
}

/* ---------- what is playing now ---------- */

let sig = '';
const METHOD = { direct: 0, remux: 1, transcode: 2 };

function livePlay(l: Live): Play | null {
  const P = PM.get(l.person);
  if (!P) return null;
  const T = (l.title && TM.get(l.title)) || lostTitle(l.top || l.name, l.kind),
    st = wall(l.started),
    m = METHOD[l.method] ?? 0;
  return {
    id: l.id,
    T,
    P,
    D: DM.get(l.device) || NODEV,
    dv: l.device,
    k: l.kind,
    st,
    end: NOW,
    min: l.watched / 60,
    day: vday(st),
    b: l.runtime ? Math.min(100, (l.position / l.runtime) * 100) : 0,
    e: l.item !== l.title ? l.item : 0,
    se: l.season,
    ep: l.episode,
    nm: l.item !== l.title ? l.name : '',
    m,
    why: m === 2 ? mainWhy(l.reasons || [])[1] : '',
    net: l.away ? 1 : 0,
    unk: l.runtime ? 0 : 1,
    ok: 0,
    again: l.again ? 1 : 0,
    live: 1,
    paused: l.paused ? 1 : 0,
    known: 0,
    state: 'live',
    i: 0,
    L: l,
  };
}

/* takes the list of live streams; true when one started, stopped, paused or changed how it plays */
export function setLive(list: Live[]): boolean {
  ME.live = list;
  LIVE = (list || [])
    .map(livePlay)
    .filter(Boolean)
    .sort((a, b) => a.P.i - b.P.i || b.st - a.st);
  const now = JSON.stringify(LIVE.map((s) => [s.id, s.paused, s.m, s.T.i, s.D.i, s.L!.marks?.length]));
  if (now === sig) return false;
  sig = now;
  link();
  return true;
}

/* once a minute: live streams grow, and "now" moves on */
export const refresh = () => {
  setLive(ME.live);
  link();
};

const NONE: Partial<Play> = {
  id: 0,
  D: NODEV,
  dv: 0,
  min: 0,
  e: 0,
  se: null,
  ep: null,
  nm: '',
  m: 0,
  why: '',
  net: 0,
  unk: 0,
  again: 0,
  live: 0,
  paused: 0,
  known: 1,
  state: 'done',
  i: -1,
};
const known = (x: State): Play =>
  ({ ...NONE, T: x.T, P: x.P, k: x.T.k, st: x.l, end: x.l, day: vday(x.l), b: x.n ? 100 : x.r, ok: x.n ? 1 : 0 }) as Play;

/* ties plays, titles and people together and counts what the screens keep asking for */
function link() {
  SES = [...LIVE.slice().sort((a, b) => b.st - a.st), ...PAST];
  for (const t of TM.values()) t.ses = [];
  for (const p of PEO) {
    p.ses = [];
    p.done = new Set();
  }
  const newest = new Set<string>();
  SES.forEach((s, i) => {
    s.i = i;
    const k = s.P.i + '_' + s.T.i,
      first = !newest.has(k);
    if (first) newest.add(k);
    s.state = s.live ? 'live' : s.ok ? 'done' : s.unk ? 'none' : first && NOW - s.st < 14 * DAY ? 'open' : 'drop';
    s.T.ses.push(s);
    s.P.ses.push(s);
    if (s.ok && s.k !== 'music') s.P.done.add(s.T.i);
  });
  /* the server also remembers what was watched before Jellynfo was there, or while it was off */
  const better = (a: Play | null, x: State) => x.l > 0 && (!a || x.l > a.end + 10);
  for (const t of TM.values()) {
    let last: Play | null = t.ses[0] || null,
      extra = 0;
    const who = new Set(t.ses.map((s) => s.P.i)),
      mine = new Map<number, number>(),
      seen = new Set<number>();
    for (const s of t.ses) {
      mine.set(s.P.i, (mine.get(s.P.i) || 0) + 1);
      if (s.e) seen.add(s.e);
    }
    let most = 0;
    for (const x of t.st) {
      if (x.n || x.c || x.l) who.add(x.P.i);
      extra += Math.max(0, x.c - (mine.get(x.P.i) || 0));
      most = Math.max(most, x.n);
      if (x.n && t.k !== 'music') x.P.done.add(t.i);
      if (better(last, x) && !(last && last.live)) last = known(x);
    }
    t.last = last;
    t.plays = t.ses.length + extra;
    t.mins = t.ses.reduce((a, x) => a + x.min, 0);
    t.who = [...who];
    const past = t.ses.filter((s) => !s.live && !s.unk).length;
    t.fin = past ? t.ses.filter((s) => s.ok).length / past : 0;
    t.idle = last ? Math.max(0, TODAY - last.day) : null;
    t.epsSeen = Math.min(t.eps, Math.max(seen.size, most));
  }
  for (const p of PEO) {
    let last: Play | null = p.ses[0] || null;
    for (const x of p.st) if (better(last, x) && !(last && last.live)) last = known(x);
    p.last = last;
  }
  START = SES.length ? SES.reduce((a, s) => Math.min(a, s.day), TODAY) : TODAY;
  FIRST = Math.min(START, TODAY - 29);
  YEARS = [];
  for (let y = new Date(START * 864e5).getUTCFullYear(); y <= YEAR; y++) YEARS.push(y);
  for (const f of onChange) f();
}
/* counts that are kept until the data changes */
const onChange: (() => void)[] = [];
export const forget = (f: () => void) => onChange.push(f);

/* "S2 E5", "E5" for a single season, the name of a song */
export const epTxt = (s: Play) => {
  if (s.k !== 'show' || (s.se == null && s.ep == null)) return '';
  if (s.se === 0) return s.ep != null ? `Special ${s.ep}` : 'Special';
  const e = s.ep != null ? `E${s.ep}` : '';
  return s.se != null && (s.T.sea > 1 || s.se > 1 || !e) ? `S${s.se} ${e}`.trim() : e;
};
export const fullName = (s: Play) => (s.k === 'show' ? `${s.T.n} ${epTxt(s)}`.trim() : s.k === 'music' && s.nm ? s.nm : s.T.n);
export const inYear = (y: number): [number, number] => [yday(y, 0, 1), Math.min(TODAY, yday(y, 11, 31))];
