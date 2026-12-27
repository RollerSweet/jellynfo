<script lang="ts">
  // The link to the very same title, episode or song in Jellyfin or Emby.
  import { url } from '../lib/api';
  import { SRV } from '../lib/model';
  import Icon from './Icon.svelte';
  let { id, sv = 0, c = '', text = false, name = '' }: { id: number; sv?: number; c?: string; text?: boolean; name?: string } = $props();
  const app = $derived((SRV.find((s) => s.id === sv) || SRV[0])?.kind === 'emby' ? 'Emby' : 'Jellyfin');
</script>

{#if id > 0}
  <a
    class="{text ? 'bt' : 'ib opn'} {c}"
    href={url('go/' + id)}
    target="_blank"
    rel="noopener"
    aria-label="Open {name || 'this'} in {app}"
    title="Open in {app}"
  >
    <Icon n="open" s={text ? 17 : 16} />{#if text}Open in {app}{/if}
  </a>
{/if}
