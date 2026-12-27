<script lang="ts">
  // The round picture of a person, or their initials.
  import { url } from '../lib/api';
  import type { Face } from '../lib/charts';
  let { p, c = '' }: { p: Pick<Face, 'ini' | 'bg' | 'pic'>; c?: string } = $props();
  let bad = $state('');
</script>

<span class="av {c}" style="background:{p.bg}" aria-hidden="true">
  {#if p.pic && bad !== p.pic}<img src={url(p.pic)} alt="" loading="lazy" onerror={() => (bad = p.pic)} />{:else}{p.ini}{/if}
</span>
