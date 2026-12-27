<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { Seg } from '../lib/charts';
  import { CK, kindsHere, KN } from '../lib/model';
  let { k, avg = null, children }: { k?: Seg[]; avg?: { lab: string } | null; children?: Snippet } = $props();
  const list = $derived(k || kindsHere().map((x) => [x, CK[x], KN[x]] as Seg));
</script>

<div class="le">
  {#each list as x (x[0])}<span><i class={x[1]}></i>{x[2]}</span>{/each}
  {#if avg}<span><i class="av0"></i>{avg.lab}</span>{/if}
  {@render children?.()}
</div>
