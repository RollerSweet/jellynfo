<script lang="ts">
  // The evening as a TV guide: one lane per person.
  import type { Guide } from '../lib/charts';
  import Av from './Av.svelte';
  import Legend from './Legend.svelte';
  import { late } from './late';
  let { v }: { v: Guide } = $props();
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
          {#each p.blocks as b, i (i)}
            <button type="button" class="gb {b.cls}" style="left:{b.x};width:{b.w}" data-tip={b.tip} aria-label={b.al} onclick={b.go}>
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
<div class="gle"><Legend><span><i class="ox"></i>Stopped before the end</span><span><i class="gx2"></i>Still to go</span></Legend></div>
