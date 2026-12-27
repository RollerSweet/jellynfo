/* Draws a QR code: bytes only, error correction M, up to version 14. Enough for the link that sets up an authenticator app. */

/* data codewords and blocks of level M: [check codewords per block, blocks of the first size, their data, blocks of the second size] */
const SIZE: [number, number, number, number][] = [
  [10, 1, 16, 0],
  [16, 1, 28, 0],
  [26, 1, 44, 0],
  [18, 2, 32, 0],
  [24, 2, 43, 0],
  [16, 4, 27, 0],
  [18, 4, 31, 0],
  [22, 2, 38, 2],
  [22, 3, 36, 2],
  [26, 4, 43, 1],
  [30, 1, 50, 4],
  [22, 6, 36, 2],
  [22, 8, 37, 1],
  [24, 4, 40, 5],
];
const ALIGN = [
  [],
  [6, 18],
  [6, 22],
  [6, 26],
  [6, 30],
  [6, 34],
  [6, 22, 38],
  [6, 24, 42],
  [6, 26, 46],
  [6, 28, 50],
  [6, 30, 54],
  [6, 32, 58],
  [6, 34, 62],
  [6, 26, 46, 66],
];

const EXP = new Uint8Array(512),
  LOG = new Uint8Array(256);
for (let i = 0, x = 1; i < 255; i++) {
  EXP[i] = EXP[i + 255] = x;
  LOG[x] = i;
  x = (x << 1) ^ (x & 128 ? 0x11d : 0);
}
const mul = (a: number, b: number) => (a && b ? EXP[LOG[a] + LOG[b]] : 0);

function check(data: number[], n: number): number[] {
  let g = [1];
  for (let i = 0; i < n; i++) {
    const h = Array(g.length + 1).fill(0);
    g.forEach((c, j) => {
      h[j] ^= c;
      h[j + 1] ^= mul(c, EXP[i]);
    });
    g = h;
  }
  const r = [...data, ...Array(n).fill(0)];
  for (let i = 0; i < data.length; i++) {
    const f = r[i];
    if (f) g.forEach((c, j) => (r[i + j] ^= mul(c, f)));
  }
  return r.slice(data.length);
}
/* the bits that tell a reader about the mask and the version, with their own error correction */
const bch = (v: number, poly: number, len: number) => {
  const top = 31 - Math.clz32(poly);
  let r = v << top;
  for (let i = len - 1; i >= 0; i--) if (r & (1 << (i + top))) r ^= poly << i;
  return (v << top) | r;
};
const MASK = [
  (r: number, c: number) => (r + c) % 2,
  (r: number) => r % 2,
  (_: number, c: number) => c % 3,
  (r: number, c: number) => (r + c) % 3,
  (r: number, c: number) => ((r >> 1) + Math.floor(c / 3)) % 2,
  (r: number, c: number) => ((r * c) % 2) + ((r * c) % 3),
  (r: number, c: number) => (((r * c) % 2) + ((r * c) % 3)) % 2,
  (r: number, c: number) => (((r + c) % 2) + ((r * c) % 3)) % 2,
];

function penalty(m: number[][]): number {
  const n = m.length;
  let p = 0,
    dark = 0;
  const line = (at: (i: number) => number) => {
    let run = 1,
      s = '' + at(0);
    for (let i = 1; i < n; i++) {
      s += at(i);
      if (at(i) === at(i - 1)) run++;
      else {
        if (run > 4) p += run - 2;
        run = 1;
      }
    }
    if (run > 4) p += run - 2;
    for (let i = 0; i + 11 <= n; i++) if (/^(10111010000|00001011101)$/.test(s.substr(i, 11))) p += 40;
  };
  for (let r = 0; r < n; r++) {
    line((i) => m[r][i]);
    line((i) => m[i][r]);
    for (let c = 0; c < n; c++) {
      dark += m[r][c];
      if (r && c && m[r][c] === m[r - 1][c] && m[r][c] === m[r][c - 1] && m[r][c] === m[r - 1][c - 1]) p += 3;
    }
  }
  return p + Math.floor(Math.abs((dark * 100) / (n * n) - 50) / 5) * 10;
}

/* rows of 0 and 1 */
export function qr(text: string): number[][] {
  const bytes = [...new TextEncoder().encode(text)];
  const v = SIZE.findIndex(([, a, d, b], i) => a * d + b * (d + 1) >= bytes.length + (i > 8 ? 3 : 2)) + 1;
  if (!v) throw new Error('Too long for a QR code');
  const [ec, n1, d1, n2] = SIZE[v - 1],
    total = n1 * d1 + n2 * (d1 + 1),
    bits: number[] = [],
    put = (x: number, n: number) => {
      for (let i = n - 1; i >= 0; i--) bits.push((x >> i) & 1);
    };
  put(4, 4);
  put(bytes.length, v > 9 ? 16 : 8);
  bytes.forEach((b) => put(b, 8));
  put(0, Math.min(4, total * 8 - bits.length));
  while (bits.length % 8) bits.push(0);
  const data: number[] = [];
  for (let i = 0; i < bits.length; i += 8) data.push(parseInt(bits.slice(i, i + 8).join(''), 2));
  for (let i = 0; data.length < total; i++) data.push(i % 2 ? 0x11 : 0xec);

  const blocks: number[][] = [];
  for (let i = 0, at = 0; i < n1 + n2; i++) {
    const n = i < n1 ? d1 : d1 + 1;
    blocks.push(data.slice(at, (at += n)));
  }
  const checks = blocks.map((b) => check(b, ec)),
    out: number[] = [];
  for (let i = 0; i <= d1; i++) for (const b of blocks) if (i < b.length) out.push(b[i]);
  for (let i = 0; i < ec; i++) for (const c of checks) out.push(c[i]);

  const N = 17 + 4 * v,
    M = Array.from({ length: N }, () => Array<number>(N).fill(-1)); // -1 is still free
  const finder = (r: number, c: number) => {
    for (let i = -1; i < 8; i++)
      for (let j = -1; j < 8; j++)
        if (M[r + i]?.[c + j] !== undefined)
          M[r + i][c + j] =
            i >= 0 && i < 7 && j >= 0 && j < 7 && (i % 6 === 0 || j % 6 === 0 || (i > 1 && i < 5 && j > 1 && j < 5)) ? 1 : 0;
  };
  finder(0, 0);
  finder(0, N - 7);
  finder(N - 7, 0);
  for (const r of ALIGN[v - 1])
    for (const c of ALIGN[v - 1])
      if (M[r][c] < 0)
        for (let i = -2; i < 3; i++) for (let j = -2; j < 3; j++) M[r + i][c + j] = Math.max(Math.abs(i), Math.abs(j)) === 1 ? 0 : 1;
  for (let i = 8; i < N - 8; i++) {
    if (M[6][i] < 0) M[6][i] = (i + 1) % 2;
    if (M[i][6] < 0) M[i][6] = (i + 1) % 2;
  }
  const form: [number, number][][] = [[], []];
  for (let i = 0; i < 15; i++) {
    form[0].push(i < 6 ? [i, 8] : i < 8 ? [i + 1, 8] : i === 8 ? [8, 7] : [8, 14 - i]);
    form[1].push(i < 8 ? [8, N - 1 - i] : [N - 15 + i, 8]);
  }
  form.flat().forEach(([r, c]) => (M[r][c] = 0));
  M[N - 8][8] = 1;
  if (v > 6) {
    const w = bch(v, 0x1f25, 6);
    for (let i = 0; i < 18; i++) M[Math.floor(i / 3)][N - 11 + (i % 3)] = M[N - 11 + (i % 3)][Math.floor(i / 3)] = (w >> i) & 1;
  }
  const free: [number, number][] = [];
  for (let c = N - 1, up = true; c > 0; c -= 2, up = !up) {
    if (c === 6) c--;
    for (let i = 0; i < N; i++)
      for (const d of [0, 1]) {
        const r = up ? N - 1 - i : i;
        if (M[r][c - d] < 0) free.push([r, c - d]);
      }
  }
  let best: number[][] = [],
    low = Infinity;
  MASK.forEach((f, k) => {
    const m = M.map((r) => [...r]);
    free.forEach(([r, c], i) => (m[r][c] = (i >> 3 < out.length ? (out[i >> 3] >> (7 - (i & 7))) & 1 : 0) ^ (f(r, c) === 0 ? 1 : 0)));
    const w = bch(k, 0x537, 5) ^ 0x5412; // level M is 00
    form.forEach((l) => l.forEach(([r, c], i) => (m[r][c] = (w >> i) & 1)));
    const p = penalty(m);
    if (p < low) {
      low = p;
      best = m;
    }
  });
  return best;
}
/* one path, for an image of the given number of units plus a quiet edge */
export function qrPath(text: string) {
  const m = qr(text);
  return { n: m.length + 8, d: m.map((r, y) => r.map((x, i) => (x ? `M${i + 4},${y + 4}h1v1h-1z` : '')).join('')).join('') };
}
