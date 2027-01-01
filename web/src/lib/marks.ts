// When a play was paused, went on or skipped, and where the title was then.

/* time, second of the title, 1 playing or 0 stopped. The server counts the time in unix seconds, the guide in minutes on its own clock. */
export type Mark = [at: number, pos: number, on: number];
export interface Part {
  name: string; // the episode, when a block holds more than one
  marks: Mark[];
}

const line = (parts: Part[]) => parts.flatMap((p) => p.marks.map((m) => ({ name: p.name, at: m[0], pos: m[1], on: !!m[2] }))).sort((a, b) => a.at - b.at);

/* The stretches between from and to in which something played. A pause shorter
   than `short` is not worth a cut. Without marks the whole stretch counts. */
export function playing(parts: Part[], from: number, to: number, short = 1) {
  const out: [number, number][] = [];
  let at = from,
    since: number | null = null;
  const cut = (end: number) => {
    const a = Math.max(from, since!),
      b = Math.min(to, end);
    since = null;
    if (b - a < short) return;
    if (a > at) out.push([at, a]);
    at = b;
  };
  for (const m of line(parts)) {
    if (!m.on) since ??= m.at;
    else if (since !== null) cut(m.at);
  }
  if (since !== null) cut(to);
  if (to > at) out.push([at, to]);
  return out.length ? out : ([[from, from]] as [number, number][]);
}

/* the rest of the stretch: paused */
export function paused(parts: Part[], from: number, to: number, short = 1) {
  const out: [number, number][] = [];
  let at = from;
  for (const [a, b] of [...playing(parts, from, to, short), [to, to]]) {
    if (a > at) out.push([at, a]);
    at = Math.max(at, b);
  }
  return out;
}

/* where the title was at time t, and whether it moved */
export function momentAt(parts: Part[], t: number) {
  const m = line(parts).findLast((x) => x.at <= t);
  return m ? { name: m.name, pos: m.on ? m.pos + (t - m.at) * 60 : m.pos, on: m.on } : null;
}

export const clock = (sec: number) => {
  const s = Math.floor(sec),
    h = Math.floor(s / 3600),
    m = Math.floor(s / 60) % 60,
    two = (n: number) => String(n).padStart(2, '0');
  return `${h ? `${h}:${two(m)}` : m}:${two(s % 60)}`;
};
