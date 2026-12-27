<script lang="ts">
  // Columns made of blocks: each block is one stream.
  let {
    v,
    h = 200,
  }: {
    v: {
      ticks: { y: string; lab: string }[];
      xt: { x: string; lab: string }[];
      cols: { tip: string; al: string; go?: () => void; u: { c: string; h: string }[] }[];
    };
    h?: number;
  } = $props();
</script>

<div class="cc" style="--ch:{h}px">
  <div class="yg" aria-hidden="true">
    {#each v.ticks as k (k.y)}<div style="bottom:{k.y}"><em>{k.lab}</em></div>{/each}
  </div>
  <div class="cb un">
    {#each v.cols as b, i (i)}<button type="button" class="co" data-tip={b.tip} aria-label={b.al} onclick={b.go}>
        {#each b.u as q, j (j)}<i class={q.c} style="height:{q.h}"></i>{/each}
      </button>{/each}
  </div>
  <div class="xg" aria-hidden="true">
    {#each v.xt as k (k.x)}<div style="left:{k.x}">{k.lab}</div>{/each}
  </div>
</div>
