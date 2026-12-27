<script lang="ts">
  // A square for every day of a year.
  import type { yearCal } from '../lib/charts';
  import { late } from './late';
  import Ramp from './Ramp.svelte';
  let { v, open }: { v: ReturnType<typeof yearCal>; open: (d: number) => void } = $props();
  const pick = (e: Event) => {
    const el = (e.target as HTMLElement).closest('[data-d]');
    if (el) open(+el.getAttribute('data-d')!);
  };
</script>

<div class="gsc" {@attach late}>
  <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
  <div class="yc" onclick={pick}>
    <div class="ym" aria-hidden="true">
      {#each v.mo as k (k.m)}<div style="left:{k.x}">{k.m}</div>{/each}
    </div>
    <div class="yd" aria-hidden="true">
      {#each v.names as n, i (i)}<div style="grid-row:{i + 1}">{n}</div>{/each}
    </div>
    <div class="yw">
      {#each v.days as d, i (i)}<i class={d.cls} data-tip={d.tip} data-d={d.d}></i>{/each}
    </div>
  </div>
</div>
<Ramp />
