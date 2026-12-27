<script lang="ts">
  import { fresh, S, set } from '../lib/app.svelte';
  import { num } from '../lib/words';
  import Av from '../ui/Av.svelte';
  import Choices from '../ui/Choices.svelte';
  import Icon from '../ui/Icon.svelte';
  import Open from '../ui/Open.svelte';
  import Pill from '../ui/Pill.svelte';
  import Po from '../ui/Po.svelte';
  import Posters from '../ui/Posters.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as L from '../views/library';
  const v = $derived(fresh(L.library));
</script>

<div class="pg">
  <div class="h1r"><div><h1>{v.h1}</h1></div></div>
  <div class="tabs n{v.tabs.length}">
    {#each v.tabs as t (t.k)}<button type="button" class="tab {S.lk === t.k ? 'on' : ''}" onclick={t.go}>
        <strong>{t.n}</strong><b>{t.l}</b><small>{t.s}</small>
      </button>{/each}
  </div>
  <section class="cd">
    <div class="hd">
      <div>
        <h3>When each {v.w} was last played</h3>
        <p>Every {S.lk === 'music' ? 'cover' : 'poster'} is one {v.w}. Pick a column to see only those.</p>
      </div>
      <Tbl of="When each {v.w} was last played" tb={v.tb} name="last played" />
    </div>
    <div class="wl">
      {#each v.wall as b (b.i)}
        <div class="wb {b.cls}">
          <div class="ws">
            {#each b.p as p (p.t.i)}<a href="title/{p.t.i}" data-tip={p.tip} tabindex="-1" aria-label={p.n}>
                <Po t={p.t} />
              </a>{/each}{#if b.more > 0}<small class="mu">{num(b.more)} more</small>{/if}
          </div>
          <button type="button" class="wh" onclick={b.go} aria-label={b.al} aria-pressed={S.lb === b.i}>
            <strong>{num(b.n)}</strong><small>{b.l}</small>
          </button>
        </div>
      {/each}
    </div>
  </section>
  <div class="sen">
    <span>Showing {v.noun} of</span>
    <Pill id="lg" text={v.genre} on={!!S.lg} c="two tall"><Choices of={L.genreList} /></Pill>
    <span>in</span>
    <Pill id="lq" text={v.qual} on={!!S.lq}><Choices of={L.qualities} /></Pill>
    {#if v.libs}<span>from</span><Pill id="ll" text={v.lib} on={S.ll > 0} c="tall"><Choices of={L.shelves} /></Pill>{/if}
    <Pill id="lw" text={v.who} on={!!S.lw} c="two tall">
      <span><small class="ph">Played by</small><Choices of={L.by} /></span><span>
        <small class="ph">Not yet played by</small><Choices of={L.notBy} />
      </span>
    </Pill>
    <Pill id="ls" text={v.sort} c="r"><Choices of={L.sorts} /></Pill>
    {#if v.dirty}<button type="button" class="rs lk" onclick={L.clear}>Reset</button>{/if}
  </div>
  <div class="bar0">
    <b>{v.count}</b><span class="mu">{v.size}</span>
    <label class="tf">
      <Icon n="search" s={16} /><span class="vh">Filter by title</span><input
        type="text"
        value={S.lt}
        oninput={(e) => set({ lt: e.currentTarget.value, ln: 42 })}
        placeholder="Filter by title"
        autocomplete="off"
      />{#if S.lt}<button type="button" class="ib" onclick={() => set({ lt: '' })} aria-label="Clear title filter">
          <Icon n="x" s={15} />
        </button>{/if}
    </label>
    <Seg
      v={S.lv}
      o={[
        ['grid', 'Posters', 'grid'],
        ['table', 'Table', 'list'],
      ]}
      pick={(x) => set({ lv: x })}
      name="Layout"
    />
  </div>
  {#if v.none}<section class="cd emp">
      <h3>Nothing in the library matches</h3>
      {#if v.dirty}<p class="mu">Loosen one of the choices above.</p>
        <button type="button" class="bt pr" onclick={L.clear}>Reset filters</button>{:else}<p class="mu">
          There is nothing of this type on your server yet.
        </p>{/if}
    </section>
  {:else if S.lv === 'grid'}<Posters list={v.cards} />
  {:else}
    <section class="cd tw">
      <div class="gsc">
        <table class="ht0 lt0">
          <thead>
            <tr>
              <th scope="col" style="width:26%">Title</th><th scope="col" style="width:16%">Genre</th><th scope="col" style="width:10%">
                Length
              </th><th scope="col" style="width:11%">Quality</th><th scope="col" style="width:7%">Plays</th><th
                scope="col"
                style="width:14%"
              >
                Played by
              </th><th scope="col" style="width:14%">Last played</th><th class="sl"><span class="vh">Open</span></th>
            </tr>
          </thead>
          <tbody>
            {#each v.rows as t (t.t.i)}<tr class="nd">
                <th scope="row">
                  <span class="wt">
                    <a href="title/{t.t.i}" tabindex="-1" aria-hidden="true"><Po t={t.t} /></a><span class="el">
                      <a class="tl el" href="title/{t.t.i}">{t.n}</a><small class="el">{t.m}</small>
                    </span>
                  </span>
                </th><td><span class="el bl">{t.g}</span></td><td class="nu">{t.len}</td><td>
                  {t.q}<small class="d2 nu">{t.gb}</small>
                </td><td class="nu">{t.pn}</td><td>
                  <span class="avs" title={t.names}>
                    {#each t.who as p (p.i)}<Av {p} c="s" />{/each}{#if t.mw}<small class="mu">+{t.mw}</small>{/if}
                  </span>
                </td><td>{t.last}<small class="d2">{t.by || (t.add ? `Added ${t.add}` : '')}</small></td><td class="sl">
                  <Open id={t.t.i} sv={t.t.sv} name={t.n} />
                </td>
              </tr>{/each}
          </tbody>
        </table>
      </div>
    </section>
  {/if}
  {#if v.more > 0}<button type="button" class="bt ctr" onclick={() => set({ ln: S.ln + 84 })}>Show more of {num(v.more)}</button>{/if}
</div>
