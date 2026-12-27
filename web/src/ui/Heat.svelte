<script lang="ts">
  // Weekdays by hour.
  import type { Rhythm } from '../lib/charts';
  import { hh } from '../lib/clock';
  import Ramp from './Ramp.svelte';
  let { v }: { v: Rhythm } = $props();
</script>

<div class="ht">
  <div></div>
  {#each v.top as t, i (i)}<div class="tp" data-tip={t.tip}><i style="height:{t.h}"></i></div>{/each}
  <div class="sd"></div>
  {#each v.rows as r, i (i)}
    <div>{r.n}</div>
    {#each r.c as x, j (j)}<div class="c {x.cls}" data-tip={x.tip}></div>{/each}
    <div class="sd nu"><i style="width:{r.w}"></i>{r.t}</div>
  {/each}
  {#each [0, 3, 6, 9, 12, 15, 18, 21] as h, i (h)}<div class="hx" style="grid-column:{2 + i * 3}/span 3">{hh(h)}</div>{/each}
</div>
<Ramp />
