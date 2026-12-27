<script lang="ts">
  // Stacked columns.
  import type { Stack } from '../lib/charts';
  let { v, h = 220, c = '' }: { v: Stack; h?: number; c?: string } = $props();
</script>

<div class="cc {c}" style="--ch:{h}px">
  <div class="yg" aria-hidden="true">
    {#each v.ticks as k (k.y)}<div style="bottom:{k.y}"><em>{k.lab}</em></div>{/each}
  </div>
  <div class="cb">
    {#each v.cols as b, i (i)}
      <button type="button" class="co {b.cls}" data-tip={b.tip} aria-label={b.al} onclick={b.go}>
        {#each b.seg as s, j (j)}<i class={s.c} style="height:{s.h}"></i>{/each}
      </button>
    {/each}
    {#if v.avg}<div class="rl" style="bottom:{v.avg.y}"></div>{/if}
  </div>
  <div class="xg" aria-hidden="true">
    {#each v.xt as k (k.x)}<div class={k.mi ? 'mi' : ''} style="left:{k.x}">{k.lab}</div>{/each}
  </div>
</div>
