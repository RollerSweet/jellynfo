<script lang="ts">
  // The evening as a TV guide: one lane per person.
  import { get } from '../lib/api';
  import type { Guide } from '../lib/charts';
  import { hm, upTo, wall } from '../lib/clock';
  import { clock, momentAt, paused, playing, type Mark, type Part } from '../lib/marks';
  import { P } from '../lib/words';
  import Av from './Av.svelte';
  import Legend from './Legend.svelte';
  import { late } from './late';
  let { v }: { v: Guide } = $props();

  /* The marks of finished plays come from the server, those of running ones are already here. */
  let saved = $state.raw<Record<string, Mark[]>>({});
  const ids = $derived(v.lanes.flatMap((p) => p.blocks.flatMap((b) => b.parts.filter((x) => !x.live).map((x) => x.id))).join(','));
  $effect(() => {
    if (!ids) return;
    get('api/marks?ids=' + ids)
      .then((x) => (saved = x))
      .catch(() => {}); // without them the blocks stay whole
  });

  type Block = Guide['lanes'][number]['blocks'][number];
  /* one block per stretch in which something played */
  const partsOf = (b: Block) =>
    b.parts.map((p) => ({
      name: p.name,
      known: p.known,
      marks: ((p.live ? p.marks : saved[p.id]) || []).map((m) => [wall(m[0]), m[1], m[2]] as Mark),
    }));
  /* where a stretch of time lies inside a block */
  function lies(b: Block, from: number, to: number) {
    const span = b.to - b.from,
      x = span > 0 ? b.x0 + ((from - b.from) / span) * b.wd : b.x0,
      w = span > 0 ? ((to - from) / span) * b.wd : b.wd;
    return { x: P(x), w: P(Math.max(0.35, w)) };
  }

  /* the pauses of a block, drawn striped */
  function stripes(b: Block) {
    const parts = partsOf(b);
    return paused(parts, b.from, b.to).map(([from, to]) => ({
      ...lies(b, from, to),
      from,
      to,
      parts,
      go: b.go,
      tip: `${b.n}\n|${upTo(hm(from), hm(to))}|paused`,
    }));
  }

  /* one block per stretch in which something played */
  function pieces(b: Block) {
    const parts = partsOf(b);
    const list = playing(parts, b.from, b.to).filter(([a, z]) => z > a || b.to === b.from);
    return list.map(([from, to]) => {
      return {
        ...b,
        ...lies(b, from, to),
        from,
        to,
        parts,
        cls: to < b.to ? b.cls.replace(' lv', '') : b.cls,
        cuts: b.cuts.filter((c) => c > from && c < to).map((c) => P(((c - from) / (to - from)) * 100)),
        tip: list.length > 1 ? `${b.tip}\n|${upTo(hm(from), hm(to))}|without a pause` : b.tip,
      };
    });
  }

  /* the tooltip follows the pointer: the time here, and the place in the title */
  function point(e: MouseEvent, b: { tip: string; from: number; to: number; parts: (Part & { known: boolean })[] }) {
    const el = e.currentTarget as HTMLElement,
      r = el.getBoundingClientRect(),
      t = b.from + Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)) * (b.to - b.from),
      known = b.parts.filter((p) => p.known),
      m = momentAt(known, t);
    const where = m ? `${m.name ? m.name + ', ' : ''}${m.on ? `${clock(m.pos)} into it` : `paused at ${clock(m.pos)}`}` : '';
    el.dataset.tip = where ? `${b.tip}\n|${hm(t)}|${where}` : b.tip;
  }
</script>

<div class="gsc" {@attach late}>
  <div class="gd">
    <div class="gx" aria-hidden="true">
      {#each v.hours as h (h.x)}<div style="left:{h.x}">{h.lab}</div>
        <i style="left:{h.x}"></i>{/each}
      {#each v.now as n (n.x)}<div class="gn" style="left:{n.x}"><b>{n.lab}</b></div>{/each}
    </div>
    {#each v.lanes as p (p.i)}
      <div class="gl">
        <button type="button" class="gp" onclick={p.go}>
          <Av {p} /><span class="el"><b class="el">{p.n}</b><small><span class="onw">{p.pre}</span>{p.sub}</small></span>
        </button>
        <div class="gt">
          {#each p.ghost as q (q.x)}<i class="gh {q.cls}" style="left:{q.x};width:{q.w}"></i>{/each}
          {#each p.blocks.flatMap(stripes) as z, i (i)}
            <!-- a picture of the pause: the blocks around it are what the keyboard reaches -->
            <button
              type="button"
              tabindex="-1"
              aria-hidden="true"
              class="gz"
              style="left:{z.x};width:{z.w}"
              data-tip={z.tip}
              onmousemove={(e) => point(e, z)}
              onclick={z.go}
            ></button>
          {/each}
          {#each p.blocks.flatMap(pieces) as b, i (i)}
            <button
              type="button"
              class="gb {b.cls}"
              style="left:{b.x};width:{b.w}"
              data-tip={b.tip}
              aria-label={b.al}
              onmousemove={(e) => point(e, b)}
              onclick={b.go}
            >
              {#each b.cuts as k, j (j)}<i style="left:{k}"></i>{/each}<span class="tx"><b>{b.n}</b><small class="el">{b.sub}</small></span>
            </button>
          {/each}
        </div>
      </div>
    {/each}
  </div>
</div>
{#if v.hidden > 0}<p class="hint">
    {v.hidden === 1 ? '1 person who watched nothing is' : `${v.hidden} people who watched nothing are`} not shown.
  </p>{/if}
<div class="gle"><Legend><span><i class="ox"></i>Stopped before the end</span><span><i class="gx2"></i>Still to go</span><span><i class="pz"></i>Paused</span></Legend></div>
