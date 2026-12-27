/* Time.
 * Everything is counted in minutes on the wall clock of the chosen time zone, kept as if that clock were UTC.
 * That makes days, weeks and hours simple sums. A "viewing day" starts at the hour set in Settings (06:00),
 * so a movie that ends at 01:30 still belongs to the evening before. */

export const DAY = 1440;
export const WD = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
export const WDL = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
export const MO = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
export const MOL = [
  'January',
  'February',
  'March',
  'April',
  'May',
  'June',
  'July',
  'August',
  'September',
  'October',
  'November',
  'December',
];

export let ZONE = 'UTC';
export let SIX = 360; // the minute at which a viewing day starts
export let WS = 1; // first day of the week, 0 is Sunday
export let WE = 6; // first day of the weekend
export let H24 = true;
export let NOW = 0;
export let TODAY = 0;
export let YEAR = 2000;

/* The moments at which the time zone changes its distance to UTC, and that distance in seconds from then on. */
let jumps: number[] = [-Infinity];
let offs: number[] = [0];
let skew = 0; // the server's clock minus this device's clock

function zoneOffset(f: Intl.DateTimeFormat, sec: number) {
  const o: Record<string, number> = {};
  for (const p of f.formatToParts(sec * 1000)) if (p.type !== 'literal') o[p.type] = +p.value;
  return Date.UTC(o.year, o.month - 1, o.day, o.hour, o.minute, o.second) / 1000 - sec;
}

export function setClock(o: {
  zone: string;
  dayStart: number;
  weekStart: number;
  weekend: number;
  clock24: boolean;
  first: number;
  serverNow?: number;
}) {
  SIX = (o.dayStart ?? 6) * 60;
  WS = o.weekStart ?? 1;
  WE = o.weekend ?? 6;
  H24 = o.clock24 !== false;
  if (o.serverNow) skew = Math.round(o.serverNow - Date.now() / 1000);
  if (Math.abs(skew) < 3) skew = 0;
  let f: Intl.DateTimeFormat;
  const part = {
    year: 'numeric',
    month: 'numeric',
    day: 'numeric',
    hour: 'numeric',
    minute: 'numeric',
    second: 'numeric',
    hourCycle: 'h23',
  } as const;
  try {
    f = new Intl.DateTimeFormat('en-US', { timeZone: o.zone || undefined, ...part });
  } catch {
    f = new Intl.DateTimeFormat('en-US', part);
  }
  ZONE = f.resolvedOptions().timeZone;
  const end = Date.now() / 1000 + 400 * 86400,
    step = 14 * 86400;
  let at = Math.floor(o.first) - step,
    was = zoneOffset(f, at);
  jumps = [-Infinity];
  offs = [was];
  for (; at < end; at += step) {
    const next = zoneOffset(f, at + step);
    if (next === was) continue;
    let lo = at,
      hi = at + step;
    while (hi - lo > 1) {
      const mid = Math.floor((lo + hi) / 2);
      if (zoneOffset(f, mid) === was) lo = mid;
      else hi = mid;
    }
    jumps.push(hi);
    offs.push(next);
    was = next;
  }
  tick();
}

export function wall(sec: number) {
  let lo = 0,
    hi = jumps.length - 1;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (jumps[mid] <= sec) lo = mid;
    else hi = mid - 1;
  }
  return (sec + offs[lo]) / 60;
}

/* the other way round: a wall clock minute back to a real moment */
export function moment(min: number) {
  let s = min * 60 - offs[offs.length - 1];
  for (let i = 0; i < 2; i++) s = min * 60 - (wall(s) * 60 - s);
  return s;
}

/* moves "now" forward; true when a new viewing day has begun */
export function tick() {
  NOW = wall(Date.now() / 1000 + skew);
  const d = vday(NOW),
    fresh = d !== TODAY;
  TODAY = d;
  YEAR = dayD(d).getUTCFullYear();
  return fresh;
}

export const vday = (m: number) => Math.floor((m - SIX) / DAY);
export const dt = (m: number) => new Date(m * 6e4);
export const pad = (n: number) => String(n).padStart(2, '0');
export const dayD = (d: number) => new Date(d * 864e5);
export const wd = (d: number) => dayD(d).getUTCDay();
export const yday = (y: number, m: number, d: number) => Date.UTC(y, m, d) / 864e5;
/* days since the week began */
export const wo = (d: number) => (wd(d) - WS + 7) % 7;
/* weekday numbers in the order the week runs */
export const WEEK = () => Array.from({ length: 7 }, (_, i) => (WS + i) % 7);

/* 18:05, or 6:05 PM */
export const hm = (m: number) => {
  const d = dt(m),
    h = d.getUTCHours(),
    n = pad(d.getUTCMinutes());
  return H24 ? `${pad(h)}:${n}` : `${h % 12 || 12}:${n} ${h < 12 ? 'AM' : 'PM'}`;
};
/* a whole hour, for axes: 18:00, or 6 PM */
export const hh = (h: number) => (H24 ? `${pad(h % 24)}:00` : `${h % 12 || 12} ${h % 24 < 12 ? 'AM' : 'PM'}`);
/* "6:05 to 7:10 PM": the half of the day is only said once when it is the same */
export const upTo = (a: string, b: string) => `${/M$/.test(b) && a.slice(-3) === b.slice(-3) ? a.slice(0, -3) : a} to ${b}`;
export const hSpan = (h: number, n = 1) => upTo(hh(h), hh((h + n) % 24));

/* Sat 26 Dec, with the year when it is not this one */
export const fd = (d: number, y?: any) => {
  const x = dayD(d);
  return (
    `${WD[x.getUTCDay()]} ${x.getUTCDate()} ${MO[x.getUTCMonth()]}` + (y || x.getUTCFullYear() !== YEAR ? ' ' + x.getUTCFullYear() : '')
  );
};
/* 26 Dec, for a day */
export const fds = (d: number, y?: any) => {
  const x = dayD(d);
  return `${x.getUTCDate()} ${MO[x.getUTCMonth()]}` + (y || x.getUTCFullYear() !== YEAR ? ' ' + x.getUTCFullYear() : '');
};
export const iso = (d: number) => dayD(d).toISOString().slice(0, 10);
export const unIso = (s: string) => {
  const [y, m, d] = s.split('-').map(Number);
  return yday(y, m - 1, d);
};

/* the calendar day on which something started, which can differ from its viewing day after midnight */
export const cday = (m: number) => Math.floor(m / DAY);

export const ago = (m: number) => {
  const g = NOW - m,
    d = TODAY - vday(m);
  if (g < 2) return 'just now';
  if (g < 60) return Math.round(g) + '\u00a0min ago';
  if (d <= 0) return Math.round(g / 60) + '\u00a0h ago';
  if (d === 1) return 'yesterday';
  if (d < 14) return d + '\u00a0days ago';
  if (d < 60) return Math.round(d / 7) + '\u00a0weeks ago';
  if (d < 700) return Math.round(d / 30.4) + '\u00a0months ago';
  return Math.round(d / 365.25) + '\u00a0years ago';
};
