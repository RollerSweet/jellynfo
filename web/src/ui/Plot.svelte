<script lang="ts" module>
  export interface Line {
    ticks: { y: string; lab: string }[];
    paths: { cls: string; d: string }[];
    x: { x: string; lab: string }[];
    hot: { tip: string }[];
    ends?: { x: string; y: string; a: string; b: string; cls: string }[];
    tb: { head: string[]; rows: any[][]; note?: string };
  }
</script>

<script lang="ts">
  // Lines and areas.
  let { v, h = 220, c = '' }: { v: Line; h?: number; c?: string } = $props();
</script>

<div class="ac {c}" style="--ch:{h}px">
  <div class="yg" aria-hidden="true">
    {#each v.ticks as k (k.y)}<div style="bottom:{k.y}"><em>{k.lab}</em></div>{/each}
  </div>
  <div class="ax">
    <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      {#each v.paths as q, i (i)}<path class={q.cls} d={q.d}></path>{/each}
    </svg>
    <div class="hot">
      {#each v.hot as x, i (i)}<i data-tip={x.tip}></i>{/each}
    </div>
    {#each v.ends || [] as e (e.a)}<div class="en {e.cls}" style="left:{e.x};top:{e.y}"><b>{e.a}</b><small>{e.b}</small></div>{/each}
  </div>
  <div class="xg x0" aria-hidden="true">
    {#each v.x as k (k.x)}<div style="left:{k.x}">{k.lab}</div>{/each}
  </div>
</div>
