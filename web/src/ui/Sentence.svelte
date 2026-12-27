<script lang="ts">
  // "Showing everything watched by everyone in the last 30 days", where every marked word is a filter.
  import { S, V } from '../lib/app.svelte';
  import * as F from '../views/filter';
  import Av from './Av.svelte';
  import Choices from './Choices.svelte';
  import Icon from './Icon.svelte';
  import Pill from './Pill.svelte';
  let { more = false }: { more?: boolean } = $props();
  const f = $derived((void V.n, F.sentence()));
  let from = $state(''),
    until = $state('');
</script>

<div class="sen">
  <span>Showing</span>
  <Pill id="kind" text={f.kind} on={S.kind !== 'all'}><Choices of={F.kinds} /></Pill>
  <span>watched by</span>
  <Pill id="who" text={f.who} on={S.who.length > 0} c="tall">
    <button type="button" class="op {S.who.length ? '' : 'on'}" onclick={F.everyone}>Everyone</button>
    {#each F.whos() as o (o.i)}
      <button type="button" class="op {o.on ? 'tk' : ''}" onclick={o.go} aria-pressed={o.on}>
        <span class="bx"><Icon n="check" s={13} /></span><Av p={o} c="s" />{o.n}<small class="nu">{o.c}</small>
      </button>
    {/each}
  </Pill>
  <Pill id="range" text={f.range} on={S.range !== '30' && !f.dv} c="drp r">
    {const p = $derived(F.periods())}
    <span>
      {#each p.list as o (o.l)}<button type="button" class="op {o.on ? 'on' : ''}" onclick={o.go}>{o.l}</button>{/each}
    </span>
    <span class="cal">
      <span class="calh">
        <button type="button" onclick={p.cal.whole} title="Show all of {p.cal.name}">{p.cal.name}</button>
        <button type="button" class="ib" onclick={p.cal.prev} disabled={p.cal.noPrev} aria-label="Month before"><Icon n="left" /></button>
        <button type="button" class="ib" onclick={p.cal.next} disabled={p.cal.noNext} aria-label="Month after"><Icon n="right" /></button>
      </span>
      <span class="cald">
        {#each p.cal.names as n, i (i)}<span>{n}</span>{/each}
        {#each p.cal.pad as _, i (i)}<i></i>{/each}
        {#each p.cal.days as d (d.d)}<button type="button" class={d.cls} onclick={d.go} disabled={d.off} data-tip={d.tip}>
            {d.d}
          </button>{/each}
      </span>
      <span class="fromto">
        <label>
          From<input type="date" value={from || p.a} min={p.min} max={p.max} onchange={(e) => (from = e.currentTarget.value)} />
        </label>
        <label>
          To<input type="date" value={until || p.b} min={p.min} max={p.max} onchange={(e) => (until = e.currentTarget.value)} />
        </label>
        <button
          type="button"
          class="cp"
          onclick={() => {
            p.pick(from || p.a, until || p.b);
            from = until = '';
          }}
        >
          Use
        </button>
      </span>
    </span>
  </Pill>
  {#if more}
    <span>on</span>
    <Pill id="dev" text={f.dev} on={S.dev >= 0} c="tall"><Choices of={F.devs} /></Pill>
    <Pill id="st" text={f.st} on={S.st !== 'all'}><Choices of={F.states} /></Pill>
    <Pill id="meth" text={f.way} on={S.meth >= 0 || S.net >= 0} c="r"><Choices of={F.ways} /></Pill>
    {#if f.libs}<span>from</span><Pill id="lib" text={f.lib} on={S.lib > 0} c="r tall"><Choices of={F.libs} /></Pill>{/if}
    <span>for</span>
    <Pill id="long" text={f.long} on={S.long > 0} c="r"><Choices of={F.longs} /></Pill>
  {/if}
  {#if f.dirty}<button type="button" class="rs lk" onclick={F.resetAll}>Reset</button>{/if}
</div>
