<script lang="ts">
  // The choices behind one word of the filter sentence, with how many plays each would give.
  import type { Choice } from '../views/filter';
  import Icon from './Icon.svelte';
  let { of }: { of: () => Choice[] } = $props();
  const list = $derived(of());
</script>

{#each list as o (o.l)}
  <button type="button" class="op {o.on ? 'on' : ''}" onclick={o.go}>
    {#if o.d}<Icon d={o.d} />{/if}{o.l}<small class="nu">{o.n}</small>
  </button>
{/each}
