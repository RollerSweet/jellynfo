<script lang="ts">
  // A poster from the media server. Titles without one get a drawn poster, with their name on it when it is large.
  import { url } from '../lib/api';
  import type { Title } from '../lib/model';
  let { t, w = 120, big = false, c = '', sq = false }: { t: Title; w?: number; big?: boolean; c?: string; sq?: boolean } = $props();
  const src = $derived(t.img ? url(`img/poster/${t.i}?w=${w}&v=${t.img}`) : '');
  let bad = $state('');
  const drawn = $derived(!src || bad === src);
</script>

<span class="po {big ? 'big1' : ''} {sq || t.k === 'music' ? 'sq' : ''} {c}" style="background:{t.art}">
  {#if !drawn}<img {src} alt="" loading="lazy" decoding="async" onerror={() => (bad = src)} />{:else if big}<b style="color:{t.ink}">
      {t.n}
    </b>{/if}
</span>
