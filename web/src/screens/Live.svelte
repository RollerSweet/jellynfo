<script lang="ts">
  import { fresh, V } from '../lib/app.svelte';
  import { SRV } from '../lib/model';
  import Av from '../ui/Av.svelte';
  import Cols from '../ui/Cols.svelte';
  import Icon from '../ui/Icon.svelte';
  import Legend from '../ui/Legend.svelte';
  import Mini from '../ui/Mini.svelte';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as L from '../views/live';

  let open = $state(0);
  const head = $derived((void V.live, fresh(L.summary)));
  const cards = $derived((void V.live, void V.sec, fresh(L.cards)));
  const o = $derived(fresh(L.once));
  const f = $derived(fresh(L.finished));
  const off = $derived((void V.live, fresh(() => SRV.filter((s) => !s.online).map((s) => ({ n: s.name, p: s.problem })))));
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{head.h1}</h1>
      <p>{head.sub}</p>
    </div>
  </div>
  {#each off as s (s.n)}<section class="cd bad">
      <Icon n="alert" s={20} />
      <div>
        <b>{s.n} does not answer</b>
        <p class="mu">{s.p || 'Jellynfo keeps trying. Plays that happen while the server is away may be missing.'}</p>
      </div>
    </section>{/each}
  <div class="r2">
    {#each cards as s (s.id)}
      <article class="cd lc">
        <span class="lb0" style="background:{s.t.art}" aria-hidden="true"></span>
        <a href="title/{s.t.i}" aria-label={s.t.n}><Po t={s.t} w={240} /></a>
        <div class="lx">
          <div class="lw">
            <Av p={s.face} />
            <div class="el">
              <a class="tl" href="person/{s.face.i}">{s.face.n}</a><small class="el">{s.dev}<b class="plc">{s.place}</b></small>
            </div>
            {#if s.paused}<span class="stt mu"><Icon n="pause" s={16} />Paused</span>{:else}<span class="stt">
                <i class="pu"></i>Playing
              </span>{/if}
            <Open id={s.item} sv={s.t.sv} name={s.n} />
          </div>
          <a class="lt1" href="title/{s.t.i}">{s.n}</a>
          <p class="mu">{s.meta || '\u00a0'}</p>
          <div class="np lp">
            {#if s.done}<i class="buf" style="width:{s.done}"></i>{/if}<i class={s.k} style="width:{s.w}"></i>
          </div>
          <div class="tms nu"><span>{s.at}{s.len ? ` of ${s.len}` : ''}</span><span>{s.ends}</span></div>
          <div class="fpw">
            <div class="path">
              <span><small>File</small><b>{s.from}</b><small class="nu">{[s.fromS, s.rIn].filter(Boolean).join(', ')}</small></span><em
                class={s.tr ? 'wa' : ''}
              >
                <Icon n={s.tr ? 'alert' : 'go'} s={17} />{s.how}
              </em><span>
                <small>Arrives as</small><b>{s.out}</b><small class="nu">{[s.outS, s.rOut].filter(Boolean).join(', ')}</small>
              </span>
            </div>
          </div>
          {#if s.tr}<p class="wy">Why: {s.why}</p>{/if}
          <button type="button" class="lk mo1" onclick={() => (open = open === s.id ? 0 : s.id)} aria-expanded={open === s.id}>
            {open === s.id ? 'Hide details' : 'All details'}
          </button>
          {#if open === s.id}<dl class="kv sml">
              <div>
                <dt>Started</dt>
                <dd>{s.since.replace('Started ', '')}</dd>
              </div>
              {#each s.more as m (m[0])}<div>
                  <dt>{m[0]}</dt>
                  <dd class="el" title={m[1]}>{m[1]}</dd>
                </div>{/each}
            </dl>{/if}
        </div>
      </article>
    {/each}
  </div>
  <div class="r21">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Streams at once today</h3>
          <p>{o.sub}</p>
        </div>
        <Tbl of="Streams at once today" tb={o.v.tb} name="streams at once" />
      </div>
      <Cols v={o.v} h={220} c="tight" />
      <div class="lf"><Legend /></div>
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Finished today</h3>
          <p>{f.n}</p>
        </div>
        <button type="button" class="cp" onclick={f.all}>See all</button>
      </div>
      <Mini rows={f.rows} />
    </section>
  </div>
</div>
