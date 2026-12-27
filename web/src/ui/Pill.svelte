<script lang="ts">
  // One word of the filter sentence. It opens its choices underneath.
  import type { Snippet } from 'svelte';
  import { S, set } from '../lib/app.svelte';
  import Icon from './Icon.svelte';
  let { id, text, on = false, c = '', children }: { id: string; text: string; on?: boolean; c?: string; children: Snippet } = $props();
</script>

<span class="pw">
  <button
    type="button"
    class="pi {on ? 'on' : ''}"
    onclick={() => set({ pop: S.pop === id ? '' : id, cm: 0, sop: false })}
    aria-haspopup="true"
    aria-expanded={S.pop === id}
  >
    {text}<Icon n="down" s={16} />
  </button>
  {#if S.pop === id}<span class="pop {c}">{@render children()}</span>{/if}
</span>
