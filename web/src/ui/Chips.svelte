<script lang="ts">
  // One person, or everyone.
  import { pv } from '../lib/charts';
  import { PEO } from '../lib/model';
  import { V } from '../lib/app.svelte';
  import Av from './Av.svelte';
  let { sel, pick }: { sel: number; pick: (i: number) => void } = $props();
  const list = $derived((void V.n, PEO.filter((p) => p.ses.length || p.i === sel).map(pv)));
</script>

{#if list.length > 1}
  <div class="cps chp" role="group" aria-label="Person">
    <button type="button" class="cp {sel ? '' : 'on'}" onclick={() => pick(0)}>Everyone</button>
    {#each list as p (p.i)}<button type="button" class="cp {sel === p.i ? 'on' : ''}" onclick={() => pick(p.i)}>
        <Av {p} c="s" /><span class="el">{p.n}</span>
      </button>{/each}
  </div>
{/if}
