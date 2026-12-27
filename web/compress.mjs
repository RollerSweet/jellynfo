// Compresses the finished files once, so the server never has to do it.
import { readdirSync, readFileSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { brotliCompressSync, constants, gzipSync } from 'node:zlib';

const walk = (d) => readdirSync(d, { withFileTypes: true }).flatMap((f) => (f.isDirectory() ? walk(join(d, f.name)) : join(d, f.name)));
let before = 0, after = 0;
for (const f of walk('dist')) {
  if (!/\.(js|css|svg|webmanifest|json)$/.test(f)) continue;
  const b = readFileSync(f), br = brotliCompressSync(b, { params: { [constants.BROTLI_PARAM_QUALITY]: 11 } });
  writeFileSync(f + '.br', br);
  writeFileSync(f + '.gz', gzipSync(b, { level: 9 }));
  before += b.length;
  after += br.length;
}
console.log(`Compressed ${Math.round(before / 1024)} KB to ${Math.round(after / 1024)} KB`);
