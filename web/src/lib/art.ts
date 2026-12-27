/* Posters for titles that have no picture in Jellyfin: layered, hard-edged gradients, chosen by the name so they never change. */
const PAL = [
  '2b1408 c8642b f6c27a 7a2f12',
  '05060f 1a2140 e9e2cf c98a4b',
  '03110a 0b2a19 4be08c 0f5c36',
  'f2b8c6 e98aa6 7a1f45 fbe6d8',
  '0d2136 2f6a8f d7eef5 7fb7d1',
  '160a2b 5b1a6e ff7db4 31c5dc',
  '0d0d0f 2a2a2e ded9ce b3261e',
  '0e2417 2f6b43 e4ecc0 86b55a',
  '04263a 0c6a86 f3e7c9 f26b4a',
  '3a1030 d9503f ffd08a 7c1f4f',
  'f0b93b d98a1f 2a1c12 b8402a',
  'bfe6d2 7cc7ad 123f3a f28f6b',
  '6e0d12 c7252b f7e3cf 2a0507',
  'f1e6d0 e2cfa6 2c3a36 c4502e',
  '1c1440 4b3a9a f2cfec f4a259',
  '1b222b 56677a e8eef3 e07b39',
  '120607 4a0d10 ec6a5c f0d9c6',
  'a9d8f0 5aa5d6 0f2f4d ef6f53',
  'ffe27a f7c23e 33235f ef5d4e',
  '06302f 0f5f5a f9ae6c f4e4c4',
  'dfe9ee b5cbd8 213a4d c3423f',
  '2a0f24 6b2550 f6c0b0 d94f70',
  '23240f 6f6f2f f1e7b8 c9772e',
  '0a1f6b 2f5ae0 f5f1e4 ffb02e',
].map((p) => p.split(' ').map((c) => '#' + c));
const O = '#0000',
  G = (...a: string[]) => a.join(',');
const box = (c: string, x: number, y: number, w: number, h: number) => `linear-gradient(${c},${c}) ${x}% ${y}%/${w}% ${h}% no-repeat`;
type Colors = string[];
const ART: Record<string, (c: Colors) => string> = {
  sun: ([a, b, m, k]) =>
    G(
      `radial-gradient(90% 26% at 14% 100%,${k} 99%,${O})`,
      `radial-gradient(110% 36% at 92% 104%,color-mix(in oklab,${k} 55%,${b}) 99%,${O})`,
      `radial-gradient(circle at 50% 58%,${m} 0 24%,${O} 24.6%)`,
    ),
  orbit: ([a, b, m, k]) =>
    G(
      `radial-gradient(58% 8% at 50% 61%,${O} 84%,${m} 86% 97%,${O} 99%)`,
      `radial-gradient(circle at 50% 61%,${k} 0 20%,${O} 20.6%)`,
      `radial-gradient(circle at 82% 34%,${m} 0 1.4%,${O} 1.8%)`,
      `radial-gradient(circle at 16% 84%,${m} 0 1%,${O} 1.4%)`,
    ),
  eclipse: ([a, b, m]) =>
    G(`radial-gradient(circle at 50% 62%,${a} 0 22%,${m} 22.6% 25%,color-mix(in oklab,${m} 40%,${O}) 25.4%,${O} 46%)`),
  rings: ([a, b, m, k]) =>
    G(
      `radial-gradient(circle at 50% 66%,${k} 0 7%,${O} 7.5%)`,
      `radial-gradient(circle at 50% 66%,${O} 0 46%,${a} 46.5%)`,
      `repeating-radial-gradient(circle at 50% 66%,${m} 0 1.6%,${O} 2% 6.4%)`,
    ),
  rays: ([a, b, m, k]) =>
    G(
      `radial-gradient(circle at 50% 74%,${m} 0 15%,${O} 15.5%)`,
      `linear-gradient(${a} 26%,${O} 44%)`,
      `repeating-conic-gradient(from 3deg at 50% 74%,${k} 0 7.5deg,${O} 7.5deg 15deg)`,
    ),
  city: ([a, b, m, k]) =>
    G(box(k, 4, 100, 17, 40), box(m, 25, 100, 14, 56), box(k, 50, 100, 19, 47), box(m, 74, 100, 12, 34), box(k, 98, 100, 16, 61)),
  windows: ([a, b, m, k]) =>
    G(
      `linear-gradient(${a} 32%,${O} 32%)`,
      `repeating-linear-gradient(90deg,${b} 0 7%,${O} 7% 20%)`,
      `repeating-linear-gradient(0deg,${b} 0 4%,${O} 4% 11.5%)`,
      box(k, 54.02, 70.81, 13, 7.5),
      `linear-gradient(${m},${m})`,
    ),
  peaks: ([a, b, m, k]) =>
    G(
      `conic-gradient(from 140deg at 50% 0,${k} 80deg,${O} 0) 4% 100%/86% 34% no-repeat`,
      `conic-gradient(from 146deg at 50% 0,${m} 68deg,${O} 0) 80% 100%/100% 58% no-repeat`,
    ),
  waves: ([a, b, m, k]) =>
    G(
      box(k, 0, 100, 100, 14),
      `radial-gradient(50% 100% at 50% 100%,${k} 96%,${O}) 0 86.5%/25% 8% repeat-x`,
      box(m, 0, 80, 100, 14),
      `radial-gradient(50% 100% at 50% 100%,${m} 96%,${O}) 9% 69%/29% 9% repeat-x`,
      `radial-gradient(circle at 74% 44%,${k} 0 8%,${O} 8.5%)`,
    ),
  stripes: ([a, b, m, k]) =>
    G(
      `linear-gradient(${a} 30%,${O} 30%)`,
      `radial-gradient(circle at 50% 65%,${m} 0 21%,${O} 21.5%)`,
      `repeating-linear-gradient(128deg,${k} 0 5%,${O} 5% 11%)`,
    ),
  road: ([a, b, m, k]) =>
    G(
      `repeating-linear-gradient(0deg,${m} 0 9%,${O} 9% 18%) 50% 100%/3% 46% no-repeat`,
      `conic-gradient(from 152deg at 50% 50%,${k} 56deg,${O} 0)`,
      `radial-gradient(circle at 50% 50%,${m} 0 11%,${O} 11.5%)`,
    ),
  moon: ([a, b, m, k]) =>
    G(
      box(k, 0, 100, 100, 13),
      `radial-gradient(circle at 59% 50%,color-mix(in oklab,${a} 58%,${b}) 0 18.5%,${O} 19%)`,
      `radial-gradient(circle at 50% 54%,${m} 0 22%,${O} 22.5%)`,
    ),
  rain: ([a, b, m, k]) =>
    G(
      `linear-gradient(${a} 30%,${O} 72%)`,
      `repeating-linear-gradient(90deg,${a} 0 4%,${O} 4% 10%)`,
      `repeating-linear-gradient(0deg,${m} 0 2%,${k} 2% 9%,${m} 9% 10%,${k} 10% 17%)`,
    ),
  split: ([a, b, m, k]) =>
    G(
      `radial-gradient(circle at 50% 100%,${k} 0 46%,${O} 46.6%) 0 47%/100% 36% no-repeat`,
      `radial-gradient(circle at 50% 0,${a} 0 46%,${m} 46.6%) 0 100%/100% 36% no-repeat`,
    ),
  bars: ([a, b, m, k]) =>
    G(
      box(m, 6, 100, 8, 34),
      box(m, 21, 100, 8, 52),
      box(k, 36, 100, 8, 64),
      box(m, 50, 100, 8, 44),
      box(m, 65, 100, 8, 58),
      box(m, 80, 100, 8, 28),
      box(m, 95, 100, 8, 40),
    ),
  dots: ([a, b, m, k]) =>
    G(
      `linear-gradient(${a} 30%,${O} 64%)`,
      `radial-gradient(circle at 70% 70%,${k} 0 17%,${O} 17.5%)`,
      `radial-gradient(circle,${m} 30%,${O} 33%) 0 0/16.66% 11.11%`,
    ),
  door: ([a, b, m, k]) =>
    G(
      `linear-gradient(${m},${m}) 50% 86%/30% 44% no-repeat`,
      `conic-gradient(from 150deg at 50% 62%,color-mix(in oklab,${m} 34%,${O}) 60deg,${O} 0)`,
      box(k, 0, 100, 100, 14),
    ),
  arch: ([a, b, m, k]) =>
    G(
      `radial-gradient(circle at 50% 100%,${b} 0 16%,${m} 16.4% 26%,${b} 26.4% 31%,${k} 31.4% 41%,${b} 41.4% 45%,${m} 45.4% 52%,${O} 52.5%)`,
    ),
  hal: ([a, b, m, k]) => G(`radial-gradient(circle at 50% 62%,${m} 0 2.4%,${k} 3% 10%,${a} 10.5% 20%,${m} 20.5% 22%,${O} 22.5%)`),
  hills: ([a, b, m, k]) =>
    G(
      `radial-gradient(80% 30% at 82% 102%,${m} 99%,${O})`,
      `radial-gradient(100% 40% at 10% 104%,${k} 99%,${O})`,
      `radial-gradient(circle at 70% 46%,${m} 0 9%,${O} 9.5%)`,
    ),
  comet: ([a, b, m, k]) =>
    G(
      `radial-gradient(circle at 30% 74%,${m} 0 6%,${O} 6.5%)`,
      `conic-gradient(from 29deg at 30% 74%,color-mix(in oklab,${m} 70%,${O}) 12deg,${O} 0)`,
      box(k, 0, 100, 100, 11),
    ),
};
const MOTIFS = Object.keys(ART);

/* the same number always gives the same poster */
export function artFor(h: number, kind: string) {
  const list = kind === 'music' ? ['waves', 'rings', 'bars', 'dots', 'stripes', 'arch'] : MOTIFS,
    c = PAL[(h >>> 7) % PAL.length];
  return { art: ART[list[h % list.length]](c) + `,linear-gradient(${c[0]},${c[1]})`, ink: c[2] };
}
