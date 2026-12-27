<script lang="ts">
  // A few wide bars with their value on top.
  let { v, h = 200 }: { v: { b: { x: string; v: string; h: string; cls: string; tip: string }[] }; h?: number } = $props();
</script>

<div class="vb" style="--ch:{h}px">
  {#each v.b as b, i (i)}<div class="vbc" data-tip={b.tip}>
      <div><em class="nu">{b.v}</em><i class={b.cls} style="height:{b.h}"></i></div>
      <small>{b.x}</small>
    </div>{/each}
</div>
