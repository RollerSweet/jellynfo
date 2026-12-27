<script lang="ts">
  // A panel from the side.
  import type { Snippet } from 'svelte';
  import Icon from './Icon.svelte';
  import { focusIt, layer } from './late';
  let { title, note = '', close, children }: { title: string; note?: string; close: () => void; children: Snippet } = $props();
  const over = layer(() => close());
</script>

<button type="button" class="veil drv" onclick={close} aria-label="Close" tabindex="-1"></button>
<div class="dr" role="dialog" aria-modal="true" aria-label={title} tabindex="-1" {@attach over}>
  <div class="hd">
    <div>
      <h3>{title}</h3>
      {#if note}<p>{note}</p>{/if}
    </div>
    <button type="button" class="ib" onclick={close} aria-label="Close" {@attach focusIt}><Icon n="x" /></button>
  </div>
  <div class="drs">{@render children()}</div>
</div>
