<script lang="ts">
  // One field for titles, people, dates and questions.
  import { get } from '../lib/api';
  import { S, set, V } from '../lib/app.svelte';
  import { results, type Episode } from '../views/search';
  import Av from './Av.svelte';
  import Icon from './Icon.svelte';
  import Po from './Po.svelte';

  let field: HTMLInputElement;
  let more = $state.raw<Episode[]>([]);
  let wait = 0,
    asked = 0;
  const focus = () => field.focus();
  const sec = $derived(S.sop ? (void V.n, results(more, focus)) : []);
  const flat = $derived(sec.flatMap((s) => s.l));

  function type(e: Event & { currentTarget: HTMLInputElement }) {
    const q = e.currentTarget.value;
    set({ sq: q, sop: true, si: 0, pop: '' });
    clearTimeout(wait);
    const n = ++asked;
    if (q.trim().length < 3) return void (more = []);
    wait = window.setTimeout(async () => {
      try {
        const l = await get('api/find?q=' + encodeURIComponent(q.trim()));
        if (n === asked) more = l;
      } catch {
        more = [];
      }
    }, 220);
  }
  function key(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault();
      set({ si: Math.max(0, Math.min(flat.length - 1, S.si + (e.key === 'ArrowDown' ? 1 : -1))), sop: true });
      document.getElementById('hit' + S.si)?.scrollIntoView({ block: 'nearest' });
    } else if (e.key === 'Enter') {
      e.preventDefault();
      const x = flat[S.si];
      if (x) {
        x.go();
        if (!S.sop) field.blur();
      }
    } else if (e.key === 'Escape') {
      e.stopPropagation();
      set({ sq: S.sop ? S.sq : '', sop: false });
    }
  }
  /* "/" jumps to the search field, as on many sites */
  function slash(e: KeyboardEvent) {
    if (e.key !== '/' || e.ctrlKey || e.metaKey || /^(INPUT|TEXTAREA|SELECT)$/.test((e.target as HTMLElement).tagName)) return;
    e.preventDefault();
    focus();
  }
</script>

<svelte:window onkeydown={slash} />
<div class="sr">
  <label>
    <Icon n="search" s={19} /><span class="vh">Search</span>
    <input
      type="text"
      bind:this={field}
      value={S.sq}
      oninput={type}
      onkeydown={key}
      onfocus={() => set({ sop: true, pop: '' })}
      placeholder="Search a title or a person, or ask a question"
      autocomplete="off"
      spellcheck="false"
      role="combobox"
      aria-expanded={S.sop}
      aria-controls="hits"
      aria-activedescendant={flat.length ? 'hit' + S.si : undefined}
    />
    {#if S.sq}<button
        type="button"
        class="ib"
        onclick={() => {
          set({ sq: '', si: 0 });
          more = [];
          focus();
        }}
        aria-label="Clear search"
      >
        <Icon n="x" s={17} />
      </button>{/if}
  </label>
  {#if S.sop}
    <div class="sp" id="hits" role="listbox" aria-label="Results">
      {#each sec as g (g.h)}
        <h2>{g.h}</h2>
        {#each g.l as x (x.key)}
          {const i = $derived(flat.indexOf(x))}
          <button
            type="button"
            id="hit{i}"
            role="option"
            aria-selected={i === S.si}
            class="it {x.sm ? 'sm' : ''} {i === S.si ? 'on' : ''}"
            onclick={x.go}
            onmousemove={() => S.si !== i && set({ si: i })}
          >
            {#if x.po}<Po t={x.po} />{:else if x.av}<Av p={x.av} />{:else}<span class="ico"><Icon d={x.d} /></span>{/if}
            <span class="el">
              <b class="el">{x.t}</b>{#if x.s}<small class="el">{x.s}</small>{/if}
            </span><em>{x.e}</em>
          </button>
        {/each}
      {/each}
      {#if !flat.length}<p class="spn">
          Nothing matches "{S.sq.trim()}". Try a title, a name, or words such as "last weekend" or "unfinished".
        </p>{/if}
    </div>
  {/if}
</div>
