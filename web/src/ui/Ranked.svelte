<script lang="ts">
  // Titles in order, with a bar and a value.
  import type { Title } from '../lib/model';
  import Open from './Open.svelte';
  import Po from './Po.svelte';
  interface Row {
    a: Title;
    n: string;
    s?: string;
    v: string;
    w?: string;
    k?: string;
  }
  let { rows, none = 'Nothing was played in this period.' }: { rows: Row[]; none?: string } = $props();
</script>

<div class="rk">
  {#each rows as t (t.a.i)}
    <div class="rkr">
      <a href="title/{t.a.i}">
        <Po t={t.a} /><span class="el">
          <b class="el">{t.n}</b>{#if t.s}<small class="el">{t.s}</small>{/if}{#if t.w}<i class="br {t.k}" style="width:{t.w}"></i>{/if}
        </span><span class="vl">{t.v}</span>
      </a>
      <Open id={t.a.i} sv={t.a.sv} name={t.n} />
    </div>
  {/each}
</div>
{#if !rows.length}<p class="mu">{none}</p>{/if}
