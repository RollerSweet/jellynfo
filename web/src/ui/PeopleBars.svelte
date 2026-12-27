<script lang="ts">
  import Av from './Av.svelte';
  let { v }: { v: { rows: any[] } } = $props();
</script>

<div class="pb">
  {#each v.rows as p (p.i)}
    <button type="button" onclick={p.go} data-tip={p.tip} aria-label={p.al}>
      <Av {p} /><b class="el">{p.n}</b>
      <span class="sx">
        {#each p.seg as s (s.c)}<i class="{s.c} {s.x}" style="width:{s.w}"></i>{/each}{#if p.none}<small class="mu el">{p.nt}</small>{/if}
      </span>
      <span class="vl">{p.t}</span>
    </button>
  {/each}
</div>
