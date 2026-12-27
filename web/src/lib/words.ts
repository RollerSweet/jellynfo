/* Numbers and words. */

export const R1 = (x: number) => Math.round(x * 100) / 100;
export const P = (x: number) => R1(x || 0) + '%';
export const cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s);
export const low = (s: string) => (s ? s[0].toLowerCase() + s.slice(1) : s);
export const num = (n: number) => Math.round(n || 0).toLocaleString('en-US');
export const pl = (n: number, w: string, ws?: string) => num(n) + ' ' + (n === 1 ? w : ws || w + 's');
export const sum = <T>(l: T[], f: (x: T) => number) => {
  let s = 0;
  for (const x of l) s += f(x);
  return s;
};
export const uniq = <T>(l: T[]) => [...new Set(l)];
export function groupBy<T, K>(l: T[], f: (x: T) => K) {
  const m = new Map<K, T[]>();
  for (const x of l) {
    const k = f(x),
      a = m.get(k);
    if (a) a.push(x);
    else m.set(k, [x]);
  }
  return m;
}
/* a, b and c */
export const list3 = (l: string[]) => (l.length < 2 ? l.join('') : l.slice(0, -1).join(', ') + ' and ' + l[l.length - 1]);
/* a, b and 4 more */
export const some = (l: string[], n = 3) => (l.length <= n + 1 ? list3(l) : l.slice(0, n).join(', ') + ` and ${l.length - n} more`);

export const dur = (m: number) => {
  m = Math.round(m || 0);
  const h = Math.floor(m / 60),
    r = m % 60;
  return m < 60 ? m + ' min' : num(h) + ' h' + (r && h < 100 ? ' ' + String(r).padStart(2, '0') + ' m' : '');
};
/* hours as a number: 7.5, 42, 1,280 */
export const hrs = (m: number) => {
  const h = (m || 0) / 60;
  return h >= 100 ? num(h) : h.toFixed(1).replace(/\.0$/, '');
};
export const gb = (g: number) => {
  if (!g) return '0 GB';
  if (g >= 1000) return (g / 1000).toFixed(g >= 1e5 ? 0 : 1) + ' TB';
  if (g >= 9.95) return Math.round(g) + ' GB';
  if (g >= 0.995) return g.toFixed(1).replace(/\.0$/, '') + ' GB';
  return Math.max(1, Math.round(g * 1000)) + ' MB';
};
/* music has less than one Mb/s */
export const mb = (v: number) =>
  v > 0 && v < 0.95 ? `${Math.max(1, Math.round(v * 1000))} kb/s` : (v < 10 ? Math.round(v * 10) / 10 : Math.round(v)) + ' Mb/s';
export const pc = (v: number) => Math.round(v || 0) + '%';

export const norm = (s: string) =>
  (s || '')
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .replace(/[\u2018\u2019]/g, "'")
    .replace(/[^\p{L}\p{N}' ]+/gu, ' ')
    .replace(/\s+/g, ' ')
    .trim();

/* a round axis: its step and its top */
export const nice = (mx: number, n = 4, whole = false) => {
  const raw = (mx || 1) / n,
    p = 10 ** Math.floor(Math.log10(raw));
  let st = [1, 2, 2.5, 5, 10].find((k) => k * p >= raw * 0.999)! * p;
  if (whole) st = Math.max(1, Math.ceil(st));
  return { st, top: Math.max(st, Math.ceil((mx || 0) / st - 1e-9) * st) };
};
export const steps = (ns: { st: number; top: number }, f: (v: number) => string) => {
  const o: { y: string; lab: string }[] = [];
  for (let v = 0; v <= ns.top + 1e-9; v += ns.st) o.push({ y: P((v / ns.top) * 100), lab: f(R1(v)) });
  return o;
};

/* tooltip text: the first line is the heading, then "swatch|value|label" */
export const tipT = (h: string, ...rows: (string | false | null | undefined)[]) => [h, ...rows.filter(Boolean)].join('\n');

/* how far two words are apart, for typos */
export const lev = (a: string, b: string) => {
  let p = Array.from({ length: b.length + 1 }, (_, i) => i);
  for (let i = 1; i <= a.length; i++) {
    const q = [i];
    for (let j = 1; j <= b.length; j++) q[j] = Math.min(q[j - 1] + 1, p[j] + 1, p[j - 1] + (a[i - 1] === b[j - 1] ? 0 : 1));
    p = q;
  }
  return p[b.length];
};
