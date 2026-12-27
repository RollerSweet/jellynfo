<script lang="ts">
  import { fresh, V } from '../lib/app.svelte';
  import { num } from '../lib/words';
  import Av from '../ui/Av.svelte';
  import Legend from '../ui/Legend.svelte';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as L from '../views/people';
  let most = $state(12);
  const v = $derived((void V.n, L.everyone(most)));
  const m = $derived(fresh(L.taste));
  const all = $derived(fresh(L.common));
</script>

<div class="pg">
  <div class="h1r"><div><h1>{v.h1}</h1></div></div>
  {#if !v.n}<section class="cd emp">
      <h3>No people yet</h3>
      <p class="mu">They appear here as soon as your media server is connected.</p>
    </section>{/if}
  <div class="r4">
    {#each v.cards as p (p.i)}
      <a class="cd pcx" href="person/{p.i}">
        <span class="pct">
          <Av {p} c="l" /><span class="el">
            <b class="el">{p.n}</b><small class="el">
              {#if p.live}<i class="pu"></i>{/if}{p.now}
            </small>
          </span>
        </span>
        <span class="pcm"><strong>{p.h}<small>h</small></strong><small>in the last 30 days</small></span>
        <span class="sx pcb" data-tip={p.tip}>
          {#each p.seg as s (s.c)}<i class={s.c} style="width:{s.w}"></i>{/each}
        </span>
        <svg class="spk" viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true">
          <path class="ar" d={p.sp.ar}></path><path d={p.sp.d}></path>
        </svg><small class="cap">Last 26 weeks</small>
        <span class="pcf">
          <span class="el"><small>Favourite</small><b class="el">{p.g}</b></span><span class="el">
            <small>Lately</small><b class="el">{p.top}</b>
          </span>
        </span>
      </a>
    {/each}
  </div>
  {#if v.n}<Legend />{/if}
  {#if v.more}<button type="button" class="bt ctr" onclick={() => (most += 48)}>Show {num(v.more)} more</button>{/if}
  {#if m || all.length}
    <div class={m && all.length ? 'r21' : ''}>
      {#if m}<section class="cd">
          <div class="hd">
            <div>
              <h3>Who shares whose taste</h3>
              <p>{m.t}</p>
            </div>
            <Tbl of="Titles in common" tb={m.tb} name="shared titles" />
          </div>
          <div class="gsc">
            <div class="mx" style="grid-template-columns:108px repeat({m.n},minmax(44px,1fr))">
              <div></div>
              {#each m.heads as p (p.i)}<div class="mxh" title={p.n}><Av {p} c="s" /></div>{/each}{#each m.rows as r (r.i)}<a
                  class="wp"
                  href="person/{r.i}"
                >
                  <Av p={r} c="s" /><span class="el">{r.n}</span>
                </a>{#each r.c as x, i (i)}<div class="mxc {x.cls}" data-tip={x.tip}>{x.n}</div>{/each}{/each}
            </div>
          </div>
          <div class="lf mu fs">
            Each number is how many titles both have finished. Brighter means a bigger share of everything the two have seen.{#if m.left > 0}
              The {m.n} people with the longest lists are shown.{/if}
          </div>
        </section>{/if}
      {#if all.length}<section class="cd">
          <div class="hd"><div><h3>What nearly everyone has seen</h3></div></div>
          <ul class="ps mini">
            {#each all as t (t.t.i)}<li>
                <a href="title/{t.t.i}" tabindex="-1" aria-hidden="true"><Po t={t.t} /></a><span class="el">
                  <a class="tl el" href="title/{t.t.i}">{t.n}</a><small class="el">{t.s}</small>
                </span><span class="avs">
                  {#each t.w as p (p.i)}<Av {p} c="s" />{/each}{#if t.mw}<small class="mu">+{t.mw}</small>{/if}
                </span><Open id={t.t.i} sv={t.t.sv} name={t.n} />
              </li>{/each}
          </ul>
        </section>{/if}
    </div>
  {/if}
</div>
