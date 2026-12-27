<script lang="ts">
  // Plays as a short list for narrow places.
  import type { Row } from '../views/shared';
  import Open from './Open.svelte';
  import Po from './Po.svelte';
  let { rows, days = false }: { rows: (Row & { sd?: boolean; dl?: string })[]; days?: boolean } = $props();
</script>

<ul class="ps mini">
  {#each rows as s (s.key)}
    <li>
      <a href="title/{s.t.i}" tabindex="-1" aria-hidden="true"><Po t={s.t} /></a>
      <span class="el">
        {#if days && s.sd}<b class="dh">{s.dl}</b>{/if}<a class="tl el" href="title/{s.t.i}">
          {s.n}{s.k === 'h' && s.sub ? ` ${s.sub.split(' · ')[0]}` : ''}
        </a><small class="el">{s.face.n}, {s.stl}</small>
      </span>
      <span class="wn"><b class="nu">{days ? s.tm : s.end}</b><small>{s.dur}</small></span>
      <Open id={s.item} sv={s.t.sv} name={s.full} />
    </li>
  {/each}
</ul>
