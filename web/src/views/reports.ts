/* Reports people put together themselves. The server works out the numbers; here they become charts and tables. */
import { stack } from '../lib/charts';
import { DAY, fd, fds, hh, hm, MO, MOL, WDL, wall, WEEK, YEAR } from '../lib/clock';
import { dur, gb, nice, num, P, R1, tipT } from '../lib/words';
import { unIso } from '../lib/clock';
import type { Line } from '../ui/Plot.svelte';

export interface Field {
  key: string;
  name: string;
  kind: string;
}
export interface Dataset {
  key: string;
  name: string;
  columns: Field[];
  groups: Field[] | null;
  measures: Field[] | null;
}
export interface Filter {
  people?: number[];
  libraries?: number[];
  kinds?: string[];
  methods?: string[];
  state?: string;
  place?: string;
}
export interface Block {
  type: string;
  title?: string;
  text?: string;
  data?: string;
  by?: string;
  measure?: string;
  shape?: string;
  columns?: string[];
  sort?: string;
  up?: boolean;
  limit?: number;
  filter: Filter;
}
export interface Spec {
  title: string;
  range: { kind: string; days?: number; from?: string; to?: string };
  blocks: Block[];
}
export interface Report {
  id: number;
  name: string;
  spec: Spec;
  shared: boolean;
  updated: number;
}
export interface Out {
  type: string;
  title?: string;
  text?: string;
  shape?: string;
  kind?: string;
  by?: string;
  name?: string;
  value?: any;
  shown?: string;
  columns?: Field[];
  rows?: any[][];
  posters?: { id: number; name: string; hours: number; plays: number }[];
  problem?: string;
}

export const RANGES: [string, string][] = [
  ['days:7', 'The last 7 days'],
  ['days:30', 'The last 30 days'],
  ['days:90', 'The last 90 days'],
  ['days:365', 'The last 12 months'],
  ['week', 'Last week'],
  ['month', 'Last month'],
  ['year', 'This year'],
  ['all', 'Everything'],
  ['dates', 'From … to …'],
];
export const rangeKey = (r: Spec['range']) => (r.kind === 'days' ? 'days:' + (r.days || 30) : r.kind);
export const rangeTx = (r: Spec['range']) =>
  r.kind === 'dates' && r.from && r.to
    ? `${fds(unIso(r.from), 1)} to ${fds(unIso(r.to), 1)}`
    : r.kind === 'days' && !RANGES.some((x) => x[0] === rangeKey(r))
      ? `The last ${r.days} days`
      : RANGES.find((x) => x[0] === rangeKey(r))?.[1] || '';
export const TYPES: [string, string, string][] = [
  ['number', 'Number', 'steps'],
  ['chart', 'Chart', 'insights'],
  ['table', 'Table', 'table'],
  ['posters', 'Posters', 'film'],
  ['heading', 'Heading', 'list'],
  ['text', 'Text', 'doc'],
];
export const partsTx = (s: Spec) =>
  TYPES.map(([t, n]) => [s.blocks.filter((b) => b.type === t).length, n.toLowerCase()] as [number, string])
    .filter(([c, n]) => c && n !== 'heading' && n !== 'text')
    .map(([c, n]) => `${c} ${c === 1 || n === 'posters' ? n : n + 's'}`)
    .join(', ') || 'Empty';

const n = (data: string, measure: string, title = '', filter: Filter = {}): Block => ({ type: 'number', data, measure, title, filter });
const c = (title: string, data: string, by: string, measure: string, shape = 'bars', o: Partial<Block> = {}): Block => ({
  type: 'chart',
  title,
  data,
  by,
  measure,
  shape,
  filter: {},
  ...o,
});
const t = (title: string, data: string, columns: string[], o: Partial<Block> = {}): Block => ({
  type: 'table',
  title,
  data,
  columns,
  filter: {},
  ...o,
});
/* starting points, so that nobody begins with an empty page */
export const TEMPLATES: { name: string; about: string; spec: Spec }[] = [
  {
    name: 'Month in review',
    about: 'Totals, days, top titles and people',
    spec: {
      title: 'Month in review',
      range: { kind: 'month' },
      blocks: [
        n('plays', 'hours'),
        n('plays', 'plays'),
        n('plays', 'people'),
        n('plays', 'titles'),
        c('Hours per day', 'plays', 'day', 'hours', 'columns'),
        { type: 'posters', title: 'Most watched', limit: 6, filter: {} },
        c('Who watched most', 'plays', 'person', 'hours'),
        c('By weekday', 'plays', 'weekday', 'hours', 'columns'),
      ],
    },
  },
  {
    name: 'Playback health',
    about: 'What gets transcoded, why and where',
    spec: {
      title: 'Playback health',
      range: { kind: 'days', days: 30 },
      blocks: [
        n('plays', 'transcoded', 'Transcoded'),
        n('plays', 'plays', 'Away from home', { place: 'away' }),
        c('Why', 'plays', 'reason', 'plays', 'bars', { filter: { methods: ['transcode'] } }),
        c('On which device', 'plays', 'device', 'plays', 'bars', { filter: { methods: ['transcode'] } }),
        c('Share per month', 'plays', 'month', 'transcoded', 'line'),
        t('The latest', 'plays', ['started', 'person', 'title', 'device', 'why'], { limit: 20, filter: { methods: ['transcode'] } }),
      ],
    },
  },
  {
    name: 'What we own',
    about: 'Size, quality and genres of the library',
    spec: {
      title: 'What we own',
      range: { kind: 'all' },
      blocks: [
        n('titles', 'titles'),
        n('titles', 'files'),
        n('titles', 'size'),
        n('titles', 'unplayed'),
        c('Size by picture', 'titles', 'picture', 'size'),
        c('Titles by genre', 'titles', 'genre', 'titles', 'bars', { limit: 12 }),
        c('Added per month', 'titles', 'added', 'titles', 'columns'),
        t('The largest', 'titles', ['name', 'year', 'size', 'picture', 'last'], { sort: 'size', limit: 15 }),
      ],
    },
  },
  {
    name: 'Everyone at a glance',
    about: 'One line per person',
    spec: {
      title: 'Everyone at a glance',
      range: { kind: 'days', days: 30 },
      blocks: [
        t('', 'people', ['name', 'hours', 'plays', 'movies', 'episodes', 'finished', 'last'], { sort: 'hours', limit: 50 }),
        c('Hours per week', 'plays', 'week', 'hours', 'columns'),
      ],
    },
  },
];

/* one value, written out */
export function write(kind: string | undefined, v: any): string {
  if (v == null || v === '') return '–';
  if (kind === 'yes') return v ? 'Yes' : 'No';
  if (kind === 'hours') return dur(v * 60);
  if (kind === 'bytes') return gb(v / 1e9);
  if (kind === 'percent') return Math.round(v) + '%';
  if (kind === 'number') return num(R1(+v));
  if (kind === 'day') return fds(Math.floor(wall(v) / DAY), 1);
  if (kind === 'time') return `${fd(Math.floor(wall(v) / DAY))}, ${hm(wall(v))}`;
  return String(v);
}
/* the name of a group: long for tips and tables, short under a chart */
function group(by: string | undefined, v: any): [string, string] {
  if (by === 'date') return [fd(unIso(v)), fds(unIso(v))];
  if (by === 'month') {
    const y = +v.slice(0, 4),
      m = +v.slice(5, 7) - 1;
    return [`${MOL[m]} ${y}`, MO[m] + (y !== YEAR && !m ? ' ' + y : '')];
  }
  if (by === 'hour') return [`${hh(+v)} to ${hh((+v + 1) % 24)}`, hh(+v)];
  if (by === 'weekday') return [WDL[+v % 7], WDL[+v % 7].slice(0, 3)];
  return [String(v ?? 'Unknown') || 'Unknown', String(v ?? 'Unknown') || 'Unknown'];
}
const short = (kind: string | undefined) => (v: number) =>
  !v ? '0' : kind === 'hours' ? `${num(R1(v))} h` : kind === 'percent' ? `${R1(v)}%` : kind === 'bytes' ? gb(v / 1e9) : num(R1(v));

export function chart(o: Out) {
  const f = (v: number) => write(o.kind, v),
    name = o.name || '',
    order = o.by === 'weekday' ? WEEK() : null;
  let l = (o.rows || []).map(([g, v]) => ({ g, t: group(o.by, g)[0], x: group(o.by, g)[1], v: +v || 0 }));
  if (order) l = l.sort((a, b) => order.indexOf(+a.g % 7) - order.indexOf(+b.g % 7));
  const tb = { head: ['', name], rows: l.map((x) => [x.t, f(x.v)]) };
  if (o.shape === 'bars') {
    const mx = Math.max(...l.map((x) => x.v), 1e-9);
    return { bars: l.map((x) => ({ n: x.t, w: P((x.v / mx) * 100), t: f(x.v), tip: tipT(x.t, `|${f(x.v)}|${name}`) })), tb };
  }
  /* bytes get round steps in gigabytes */
  const unit = o.kind === 'bytes' ? 1e9 : 1,
    top = Math.max(...l.map((x) => x.v / unit), o.kind === 'percent' ? 10 : 1),
    n0 = nice(top, 4, o.kind === 'number'),
    ns = { st: n0.st * unit, top: n0.top * unit },
    N = l.length,
    step = Math.max(1, Math.ceil(N / (o.by === 'hour' ? 8 : o.by === 'weekday' ? 7 : 6)));
  const lab = (i: number) => (i % step ? '' : l[i].x);
  if (o.shape === 'line' && N > 1) {
    const X = (i: number) => R1((i / (N - 1)) * 100),
      Y = (v: number) => R1(100 - (v / ns.top) * 100),
      d = l.map((x, i) => `${X(i)},${Y(x.v)}`).join('L'),
      ticks = [];
    for (let v = 0; v <= ns.top + 1e-6; v += ns.st) ticks.push({ y: P((v / ns.top) * 100), lab: short(o.kind)(v) });
    const line: Line = {
      ticks,
      paths: [
        { cls: 'f6', d: `M0,100L${d}L100,100Z` },
        { cls: 'l6', d: 'M' + d },
      ],
      x: l.map((_, i) => ({ x: P(X(i)), lab: lab(i) })).filter((x) => x.lab),
      hot: l.map((x) => ({ tip: tipT(x.t, `|${f(x.v)}|${name}`) })),
      tb,
    };
    return { line, tb };
  }
  return {
    cols: stack(
      l.map((x, i) => ({ t: x.t, x: lab(i), o: { a: x.v } })),
      { k: [['a', 'k0', name]], f, ns, tl: short(o.kind), tw: name.toLowerCase(), th: '' },
    ),
    tb,
  };
}
export const sheet = (o: Out) => ({
  head: (o.columns || []).map((x) => x.name),
  kinds: (o.columns || []).map((x) => x.kind),
  rows: (o.rows || []).map((r) => r.map((v, i) => write(o.columns![i].kind, v))),
});
export const rightAlign = (kind: string) => ['number', 'hours', 'bytes', 'percent', 'plain'].includes(kind);
export const madeTx = (made: string) => {
  const m = wall(Date.parse(made) / 1000);
  return `${fd(Math.floor(m / DAY))}, ${hm(m)}`;
};
/* how wide each part is, in twelfths: numbers share a line, charts stand in pairs, nothing leaves a hole */
export function widths(l: Out[]): number[] {
  const kind = (o?: Out) => (!o ? '' : o.type === 'number' && !o.problem ? 'n' : o.type === 'chart' ? 'c' : 'w'),
    out: number[] = [];
  for (let i = 0; i < l.length;) {
    const k = kind(l[i]);
    let n = 1;
    while (kind(l[i + n]) === k) n++;
    const per = k === 'n' ? (n % 4 === 1 && n > 1 ? 3 : 4) : 2;
    for (let j = 0; j < n; j++) {
      const row = Math.min(per, n - Math.floor(j / per) * per);
      out.push(k === 'w' ? 12 : 12 / row);
    }
    i += n;
  }
  return out;
}
/* a complete, valid part to start from */
export function blank(type: string): Block {
  if (type === 'chart') return c('', 'plays', 'person', 'hours', 'bars');
  if (type === 'table') return t('', 'plays', ['started', 'person', 'title', 'percent'], { limit: 20 });
  if (type === 'number') return n('plays', 'hours');
  if (type === 'posters') return { type, title: 'Most watched', limit: 6, filter: {} };
  return { type, title: '', text: '', filter: {} };
}
