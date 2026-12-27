<script lang="ts">
  // Plays as a list. "what" leads with the title, "who" with the person.
  import type { Row } from '../views/shared';
  import { set } from '../lib/app.svelte';
  import Av from './Av.svelte';
  import Icon from './Icon.svelte';
  import Open from './Open.svelte';
  import Po from './Po.svelte';
  let { rows, kind = 'what', who = true }: { rows: Row[]; kind?: 'what' | 'who'; who?: boolean } = $props();
</script>

<ul class="ps {kind} {who ? '' : 'nowho'}">
  {#each rows as s (s.key)}
    <li>
      {#if kind === 'what'}<a href="title/{s.t.i}" tabindex="-1" aria-hidden="true"><Po t={s.t} /></a><span class="el">
          <a class="tl el" href="title/{s.t.i}">{s.n}</a><small class="el">{s.sub}</small>
        </span>
      {:else}<Av p={s.face} /><span class="el">
          <a class="tl el" href="person/{s.face.i}">{s.face.n}</a><small class="el">{s.sub}</small>
        </span>{/if}
      {#if kind === 'what' && who}<a class="wp" href="person/{s.face.i}"><Av p={s.face} c="s" />{s.face.n}</a>{/if}
      <span class="pg0"><span class="np"><i class={s.k} style="width:{s.w}"></i></span><small>{s.st}</small></span>
      <span class="dv"><Icon d={s.di} s={17} /><small class="el">{s.dev}</small></span>
      <button type="button" class="wn" onclick={() => set({ play: s.ids })} title="Show the details of this play">
        <b>{s.rel}</b><small class="nu">{s.wh}</small>
      </button>
      <Open id={s.item} sv={s.t.sv} name={s.full} />
    </li>
  {/each}
</ul>
