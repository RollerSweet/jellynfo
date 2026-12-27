<script lang="ts">
  // A wall of posters.
  import type { Title } from '../lib/model';
  import Open from './Open.svelte';
  import Po from './Po.svelte';
  let { list, c = '' }: { list: { t: Title; n: string; y?: string; s: string; plays?: string; tip?: string }[]; c?: string } = $props();
</script>

<div class="pgr {c}">
  {#each list as x (x.t.i)}
    <div class="pcd">
      <a href="title/{x.t.i}" data-tip={x.tip}><Po t={x.t} w={240} big /></a><Open id={x.t.i} sv={x.t.sv} name={x.n} /><a
        href="title/{x.t.i}"
        class="pcn"
        tabindex="-1"
        aria-hidden="true"
      >
        <b class="el">{x.n}</b>
      </a><small class="ink el">{x.s}</small>{#if x.plays}<small class="el">{x.plays}</small>{/if}
    </div>
  {/each}
</div>
