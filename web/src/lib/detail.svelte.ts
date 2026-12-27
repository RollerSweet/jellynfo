/* What only one page needs: the full record of a title with its episodes or songs. Asked for when it is shown, then kept. */
import { get } from './api';
import { ME } from './model';

export interface Part {
  id: number;
  s: number | null;
  e: number | null;
  n: string;
  l: number;
  z: number;
  a: number;
  q: string;
  gone: boolean;
  seen: number[];
  plays: number;
  last: number | null;
}
export interface Detail {
  title: any;
  parts: Part[];
  error?: string;
}

const kept = new Map<string, Detail | null>(),
  latest = new Map<number, Detail>();
const more = $state({ n: 0 });

/* gives what is known now, and asks for the rest; whoever reads it is counted again when that arrives */
export function detail(id: number): Detail | null {
  void more.n;
  if (!(id > 0)) return null;
  const key = `${id}|${ME.versions.titles}|${ME.versions.states}`,
    x = kept.get(key);
  if (x) return x;
  if (x === undefined) {
    kept.set(key, null);
    get<Detail>('api/title/' + id)
      .then((d) => {
        kept.set(key, d);
        latest.set(id, d);
      })
      .catch((e) => kept.set(key, { title: {}, parts: [], error: e.message }))
      .finally(() => more.n++);
  }
  return latest.get(id) || null;
}
export const forgetDetail = (id: number) => {
  for (const k of kept.keys()) if (k.startsWith(id + '|')) kept.delete(k);
  more.n++;
};
/* the episodes in order, specials left out */
export const episodes = (d: Detail | null) => (d ? d.parts.filter((p) => !p.gone && p.s !== 0) : []);
export const epName = (p: { s: number | null; e: number | null }, seasons: number) =>
  p.s != null && (seasons > 1 || p.s > 1) ? `S${p.s} E${p.e ?? '?'}` : `E${p.e ?? '?'}`;
