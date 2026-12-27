<script lang="ts">
  import { fresh, S, V } from '../lib/app.svelte';
  import { YEARS } from '../lib/model';
  import Av from '../ui/Av.svelte';
  import Chips from '../ui/Chips.svelte';
  import Legend from '../ui/Legend.svelte';
  import Po from '../ui/Po.svelte';
  import Ranked from '../ui/Ranked.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as L from '../views/rewind';

  const p = $derived(fresh(L.who));
  const y = $derived(fresh(L.year));
  const years = $derived(fresh(() => YEARS.slice(-6)));
  const h = $derived(fresh(L.head));
  const big = $derived(fresh(L.big));
  const r = $derived(fresh(L.ring));
  const pm = $derived(fresh(L.months));
  const rec = $derived(fresh(L.records));
  const aw = $derived(p ? null : fresh(L.awards));
  const rank = $derived(p ? (void V.n, L.standing(p)) : []);
  const five = $derived(fresh(L.five));
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{h.h1}</h1>
      <p>{h.s}</p>
    </div>
    {#if years.length > 1}<Seg v={y} o={years.map((x) => [x, String(x)])} pick={L.pickYear} name="Year" c="on0" />{/if}
  </div>
  <Chips sel={S.rp} pick={L.pickWho} />
  {#if h.none}<section class="cd emp">
      <h3>Nothing to rewind</h3>
      <p class="mu">Pick another person or another year.</p>
    </section>
  {:else}
    <div class="rwg">
      <section class="cd rdl">
        <div class="hd">
          <div>
            <h3>Every day of the year</h3>
            <p>{r.s}</p>
          </div>
          <Tbl of="Hours per month in {y}" tb={r.tb} name="hours per month" />
        </div>
        <svg viewBox="-20 -20 640 640" role="img" aria-label={h.h1}>
          {#each r.rings as g (g.y)}<path class="rg" d={g.d}></path>{/each}
          {#each r.bars as b (b.k)}<path class="r{b.c}" d={b.d}></path>{/each}
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
          {#each r.weeks as w, i (i)}<path class="rk0" d={w.d} data-tip={w.tip} onclick={w.go}></path>{/each}
          {#each r.months as k (k.m)}<path class="rt0" d={k.t}></path><text x={k.x} y={k.y} text-anchor="middle">{k.m}</text>{/each}
          {#each r.rings as g (g.y)}<text class="rgl" x="296" y={g.y} text-anchor="end">{g.lab}</text>{/each}
          <text class="rb0" x="300" y="304" text-anchor="middle">{r.big}</text><text class="rb1" x="300" y="328" text-anchor="middle">
            hours
          </text><text class="rb1" x="300" y="350" text-anchor="middle">{r.avg}</text>
        </svg>
        <div class="lf"><Legend k={r.k} /></div>
      </section>
      {#each big as t (t.k)}<a class="rwt {t.k}" href={t.t ? `title/${t.t.i}` : 'rewind'}>
          <span class="rwx">
            <strong>{t.big}</strong><b>{t.lab}</b><small>{t.sub}</small>{#if t.t}<span class="rwm">
                <small>{t.tl}</small><b>{t.t.n}</b><small>{t.ts}</small>
              </span>{/if}
          </span>{#if t.t}<Po t={t.t} big w={240} sq={t.k === 'u'} />{/if}
        </a>{/each}
    </div>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>A movie for every month</h3>
          <p>The one played most often</p>
        </div>
      </div>
      <div class="gsc">
        <div class="pmg">
          {#each pm as x (x.m)}{#if x.t}<a class="pcd" href="title/{x.t.i}">
                <Po t={x.t} big w={240} /><b class="el">{x.m}</b><small class="el">{x.s}</small>
              </a>{:else}<div class="pcd">
                <span class="po big1 nop"></span><b class="el">{x.m}</b><small class="el">{x.s}</small>
              </div>{/if}{/each}
        </div>
      </div>
    </section>
    <div class="r4">
      {#each rec as t (t.l)}<button type="button" class="cd rf" onclick={t.go}>
          <small>{t.l}</small><strong>{t.a}</strong><small>{t.b}</small>
        </button>{/each}
    </div>
    {#if aw?.l.length}<section class="cd">
        <div class="hd">
          <div>
            <h3>{aw.all ? 'An award for everyone' : 'Awards'}</h3>
            <p>Pick one to see that person's year</p>
          </div>
        </div>
        <div class="awg">
          {#each aw.l as a (a.a)}<button type="button" onclick={() => L.pickWho(a.i)}>
              <Av p={a} c="l" /><span><b>{a.a}</b><em>{a.n}</em><small>{a.s}</small></span>
            </button>{/each}
        </div>
      </section>{/if}
    {#if p && rank.length}<section class="cd">
        <div class="hd">
          <div>
            <h3>Where {p.n} stands</h3>
            <p>The bright mark is this person, the others are everyone else</p>
          </div>
        </div>
        <div class="rnk">
          {#each rank as x (x.n)}<div data-tip={x.tip}>
              <b>{x.n}</b><span class="rnx">
                {#each x.o as o, i (i)}<i style="left:{o}"></i>{/each}<i class="me" style="left:{x.w}"></i>
              </span><em class="nu">{x.v}</em><small>{x.r}</small>
            </div>{/each}
        </div>
      </section>{/if}
    <div class={five.length === 2 ? 'r2' : 'r3'}>
      {#each five as f (f.h)}<section class="cd">
          <div class="hd">
            <div><h3>{f.h}</h3></div>
            <Tbl of="{f.h} of {y}" tb={f.tb} name={f.h.toLowerCase()} />
          </div>
          <Ranked rows={f.rows} none="Nothing played this year." />
        </section>{/each}
    </div>
  {/if}
</div>
