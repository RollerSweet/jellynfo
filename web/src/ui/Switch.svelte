<script lang="ts">
  import type { Snippet } from 'svelte';
  let {
    on,
    set,
    name,
    note = '',
    off = false,
    children,
  }: { on: boolean; set: (v: boolean) => void; name: string; note?: string; off?: boolean; children?: Snippet } = $props();
</script>

<label class="sw">
  <input type="checkbox" checked={on} disabled={off} onchange={(e) => set(e.currentTarget.checked)} /><span></span><em>
    {name}{#if note}<small>{note}</small>{/if}{@render children?.()}
  </em>
</label>
