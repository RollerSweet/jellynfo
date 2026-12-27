<script lang="ts">
  import { fresh, go, goBack, isAdmin, S, set, V } from '../lib/app.svelte';
  import { YEAR } from '../lib/clock';
  import Av from '../ui/Av.svelte';
  import Dial from '../ui/Dial.svelte';
  import HBars from '../ui/HBars.svelte';
  import Icon from '../ui/Icon.svelte';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import Posters from '../ui/Posters.svelte';
  import Ranked from '../ui/Ranked.svelte';
  import Rows from '../ui/Rows.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import Tiles from '../ui/Tiles.svelte';
  import Year from '../ui/Year.svelte';
  import * as L from '../views/people';

  const p = $derived(fresh(L.current));
  const h = $derived(p ? (void V.n, L.head(p)) : null);
  let cy = $state(YEAR);
  const cal = $derived(p ? (void V.n, L.year(p, cy)) : null);
  const t = $derived(p ? (void V.n, L.numbers(p)) : []);
  const d = $derived(p ? (void V.n, L.clock(p)) : null);
  const g = $derived(p ? (void V.n, L.taste1(p)) : null);
  const top = $derived(p ? (void V.n, L.top(p)) : null);
  const dv = $derived(p ? (void V.n, L.devices(p)) : []);
  const up = $derived(p ? (void V.n, L.pickUp(p)) : []);
  const rows = $derived(p ? (void V.n, L.latest(p)) : []);
  const fav = $derived(p ? (void V.n, L.favourites(p)) : []);
</script>

{#if !p || !h || !cal || !d || !g || !top}
  <div class="pg">
    <section class="cd emp">
      <h3>This person is not here any more</h3>
      <p class="mu">They may have been removed, or are not tracked.</p>
      <button type="button" class="bt pr" onclick={() => go('People')}>Open People</button>
    </section>
  </div>
{:else}
  <div class="pg">
    <button type="button" class="bk" onclick={goBack}><Icon n="left" s={18} />{h.back}</button>
    <div class="ph0">
      <Av p={h} c="x" />
      <div>
        <h1>{h.n}</h1>
        <p class="phl">{h.h}</p>
        <p class="mu">
          {h.s}{#if h.gone}
            No longer on the media server; the history stays.{/if}
        </p>
      </div>
      <div class="phr">
        <Seg v={S.pr} o={L.periods()} pick={(x) => set({ pr: x })} name="Period" />
        <div class="cps">
          <button type="button" class="bt" onclick={h.all}><Icon n="history" s={17} />Full history</button>{#if isAdmin()}<a
              class="bt"
              href="settings/people"
              title="Tracking and names"
            >
              <Icon n="settings" s={17} />Settings
            </a>{/if}
        </div>
      </div>
    </div>
    <Tiles v={t} />
    <section class="cd">
      <div class="hd">
        <div>
          <h3>{cal.y}, day by day</h3>
          <p>{cal.t}. Click a day to see it.</p>
        </div>
        {#if cal.years.length > 1}<div class="sg" role="group" aria-label="Year">
            {#each cal.years.slice(-5) as y (y)}<button
                type="button"
                class={cy === y ? 'on' : ''}
                aria-pressed={cy === y}
                onclick={() => (cy = y)}
              >
                {y}
              </button>{/each}
          </div>{/if}
      </div>
      <Year v={cal.v} open={cal.open} />
    </section>
    <div class="r3">
      <section class="cd">
        <div class="hd">
          <div>
            <h3>Around the clock</h3>
            <p>{d.t}</p>
          </div>
          <Tbl of="When {p.n} watches" tb={d.tb} name="hours of the day" />
        </div>
        <Dial {d} />
      </section>
      <section class="cd">
        <div class="hd">
          <div>
            <h3>Pick up again</h3>
            <p>Unfinished or next in line</p>
          </div>
        </div>
        <ul class="ps mini">
          {#each up as x (x.t.i)}<li>
              <a href="title/{x.t.i}" tabindex="-1" aria-hidden="true"><Po t={x.t} /></a><span class="el">
                <a class="tl el" href="title/{x.t.i}">{x.t.n}</a><small class="el">{x.a}</small><span class="np">
                  <i class={x.k} style="width:{x.w}"></i>
                </span>
              </span><span class="wn"><small>{x.b}</small></span><Open id={x.id} sv={x.t.sv} name={x.t.n} />
            </li>{/each}
        </ul>
        {#if !up.length}<p class="mu">Nothing left open in the last two months.</p>{/if}
      </section>
      <section class="cd">
        <div class="hd">
          <div><h3>Genres</h3></div>
          <Tbl of="{p.n}: genres" tb={g.tb} name="genres" />
        </div>
        <HBars l={g.l} />{#if !g.l.length}<p class="mu">Nothing with a genre in this period.</p>{/if}
      </section>
    </div>
    <div class="r21">
      <section class="cd">
        <div class="hd">
          <div><h3>Latest plays</h3></div>
          <button type="button" class="cp" onclick={h.all}>See all</button>
        </div>
        <Rows {rows} who={false} />{#if !rows.length}<p class="mu">No plays yet.</p>{/if}
      </section>
      <div class="stk">
        <section class="cd">
          <div class="hd tg">
            <div><h3>Most watched</h3></div>
            <Seg v={S.topK} o={L.kinds()} pick={(x) => set({ topK: x })} name="Type" /><Tbl
              of="{p.n}: most watched"
              tb={top.tb}
              name="most watched"
            />
          </div>
          <Ranked rows={top.rows} none="Nothing of this type in this period." />
        </section>
        <section class="cd">
          <div class="hd"><div><h3>Devices</h3></div></div>
          <HBars l={dv} c="dvb" />{#if !dv.length}<p class="mu">Nothing played in this period.</p>{/if}
        </section>
      </div>
    </div>
    {#if fav.length}<section class="cd">
        <div class="hd">
          <div>
            <h3>Favourites</h3>
            <p>Marked with a heart on the media server</p>
          </div>
        </div>
        <Posters list={fav} c="sm1" />
      </section>{/if}
  </div>
{/if}
