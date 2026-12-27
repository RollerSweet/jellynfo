<script lang="ts">
  // Every chart can also be read as a table.
  import { table } from '../lib/app.svelte';
  import Icon from './Icon.svelte';
  let { of, tb, name = 'chart' }: { of: string; tb: { head: string[]; rows: any[][]; note?: string }; name?: string } = $props();
</script>

<button type="button" class="ib" onclick={() => table(of, tb)()} aria-label="Show {name} as a table" title="Show as table">
  <Icon n="table" s={17} />
</button>
