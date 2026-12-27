<script lang="ts">
  import { fresh, S, set, V } from '../lib/app.svelte';
  import { CK, KN } from '../lib/model';
  import Av from '../ui/Av.svelte';
  import Chips from '../ui/Chips.svelte';
  import Cols from '../ui/Cols.svelte';
  import HBars from '../ui/HBars.svelte';
  import Plot from '../ui/Plot.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import VBars from '../ui/VBars.svelte';
  import * as L from '../views/insights';

  const h = $derived(fresh(L.heading));
  const yr = $derived(fresh(L.twoYears));
  const b = $derived(fresh(L.longest));
  const g = $derived(fresh(L.owned));
  const len = $derived(fresh(L.lengths));
  const st = $derived(fresh(L.stops));
  const dec = $derived(fresh(L.decades));
  const grow = $derived(fresh(L.growth));
  const soon = $derived(fresh(L.firstPlay));
  let part = $state<(typeof L.PARTS)[number][0]>('picture');
  const made = $derived((void V.n, L.made(part)));
  const more = 'This needs a little more history.';
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{h.h1}</h1>
      <p>{h.s}</p>
    </div>
  </div>
  <Chips sel={S.ip} pick={(i) => set({ ip: i })} />
  <div class="r21">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>This year against last year</h3>
          {#if yr}<p>{yr.s}</p>{/if}
        </div>
        {#if yr}<Tbl of="Hours watched, running total" tb={yr.tb} name="both years" />{/if}
      </div>
      {#if yr}<Plot v={yr} h={270} c="e1" />{:else}<p class="mu">{more}</p>{/if}
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>The longest binges</h3>
          <p>Each block is one episode</p>
        </div>
      </div>
      <div class="bng">
        {#each b as x (x.key)}<button type="button" onclick={x.go} data-tip={x.tip}>
            <Av p={x.p} /><span class="el">
              <b class="el">{x.t}</b><small class="el">{x.s}</small><span class="bgb">
                {#each x.e as w, i (i)}<i class="h" style="width:{w}"></i>{/each}
              </span>
            </span><em class="nu">{x.v}</em>
          </button>{/each}
      </div>
      {#if !b.length}<p class="mu">No evening with several episodes yet.</p>{/if}
    </section>
  </div>
  <div class="r2">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>What you own, and what you watch</h3>
          {#if g}<p>{g.s}</p>{/if}
        </div>
        {#if g}<Tbl of="Owned and watched, by genre" tb={g.tb} name="genres" />{/if}
      </div>
      {#if g}<div class="db">
          <div class="dbt" aria-hidden="true">
            {#each g.t as k (k.x)}<i style="left:{k.x}"><em>{k.lab}</em></i>{/each}
          </div>
          {#each g.rows as x (x.n)}<button type="button" onclick={x.go} data-tip={x.tip} aria-label={x.al}>
              <b class="el">{x.n}</b><span class="dbx">
                <i class="dbl {x.cls}" style="left:{x.l};width:{x.r}"></i><i class="dbo" style="left:{x.o}"></i><i
                  class="dbw"
                  style="left:{x.w}"
                ></i>
              </span><em class="nu">{x.v}</em>
            </button>{/each}
        </div>
        <div class="lf">
          <div class="le">
            <span><i class="dbo"></i>Share of the movies you own</span><span><i class="dbw"></i>Share of movie plays</span>
          </div>
        </div>{:else}<p class="mu">{more}</p>{/if}
    </section>
    <div class="stk">
      <section class="cd">
        <div class="hd">
          <div>
            <h3>Do long movies get finished?</h3>
            {#if len}<p>{len.s}</p>{/if}
          </div>
          {#if len}<Tbl of="How often movies are finished, by length" tb={len.tb} name="movie lengths" />{/if}
        </div>
        {#if len}<VBars v={len} h={178} />{:else}<p class="mu">{more}</p>{/if}
      </section>
      <section class="cd">
        <div class="hd">
          <div>
            <h3>Where movies get dropped</h3>
            {#if st}<p>{st.s}</p>{/if}
          </div>
          {#if st}<Tbl of="Where movies are stopped" tb={st.tb} name="early stops" />{/if}
        </div>
        {#if st}<VBars v={st} h={178} />{:else}<p class="mu">Hardly any movie is stopped early.</p>{/if}
      </section>
    </div>
  </div>
  <div class="r3">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Movies by decade</h3>
          {#if dec}<p>{dec.s}</p>{/if}
        </div>
        {#if dec}<Tbl of="Movies by decade" tb={dec.v.tb} name="decades" />{/if}
      </div>
      {#if dec}<Cols v={dec.v} h={210} c="wide" />
        <div class="lf">
          <div class="le">
            <span><i class="p1"></i>This year</span><span><i class="p2"></i>Before</span><span><i class="p3"></i>Never played</span>
          </div>
        </div>{:else}<p class="mu">Shown once there are movies from different decades.</p>{/if}
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>From added to first play</h3>
          {#if soon}<p>{soon.s}</p>{/if}
        </div>
        {#if soon}<Tbl of="How soon new movies are played" tb={soon.tb} name="first plays" />{/if}
      </div>
      {#if soon}<Plot v={soon} h={210} />{:else}<p class="mu">Shown once a few new movies have been here for a month.</p>{/if}
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Library size</h3>
          {#if grow}<p>{grow.s}</p>{/if}
        </div>
        {#if grow}<Tbl of="Library size" tb={grow.tb} name="library size" />{/if}
      </div>
      {#if grow}<Plot v={grow} h={210} />{#if grow.k.length > 1}<div class="lf">
            <div class="le">
              {#each grow.k as k (k)}<span><i class={CK[k]}></i>{KN[k]}</span>{/each}
            </div>
          </div>{/if}{:else}<p class="mu">Shown once the library has been read.</p>{/if}
    </section>
  </div>
  {#if made && made.l.length}
    <section class="cd">
      <div class="hd tg">
        <div>
          <h3>What your files are</h3>
          <p>{made.s}</p>
        </div>
        <Seg v={part} o={L.PARTS.map(([k, n]) => [k, n])} pick={(x) => (part = x)} name="Part of the file" /><Tbl
          of={L.PARTS.find((x) => x[0] === part)![2]}
          tb={made.tb}
          name="files"
        />
      </div>
      <HBars l={made.l} c="two" />
    </section>
  {/if}
</div>
