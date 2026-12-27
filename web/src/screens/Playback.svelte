<script lang="ts">
  import { fresh, isAdmin, S, V } from '../lib/app.svelte';
  import Av from '../ui/Av.svelte';
  import Cols from '../ui/Cols.svelte';
  import Icon from '../ui/Icon.svelte';
  import Legend from '../ui/Legend.svelte';
  import Ranked from '../ui/Ranked.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import Units from '../ui/Units.svelte';
  import * as L from '../views/playback';

  const v = $derived(fresh(L.summary));
  const how = $derived(fresh(L.methods));
  const once = $derived(fresh(L.together));
  const why = $derived(fresh(L.reasons));
  const ti = $derived(fresh(L.titles));
  let by = $state<'device' | 'app'>('device'),
    most = $state(10);
  const dv = $derived((void V.n, L.devices(by, most)));
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{v.h1}</h1>
      <p>{v.sub}</p>
    </div>
    <Seg v={S.pbr} o={L.periods()} pick={L.setPeriod} name="Period" c="on0" />
  </div>
  <div class="r4">
    {#each v.k as t (t.l)}<section class="cd kp">
        <span>{t.l}</span><strong>{t.a}<small>{t.b}</small></strong>
        <p>{t.sub}</p>
        {#if t.who}<div class="kav">
            {#each t.who as p (p.i)}<Av {p} />{/each}
          </div>{:else}<div class="sbar" aria-hidden="true"><i style="width:{t.bar}"></i><i></i></div>{/if}
      </section>{/each}
  </div>
  <div class="r21">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>How videos reached the screen</h3>
          <p>{how.s}</p>
        </div>
        <Tbl of="How videos were played" tb={how.v.tb} name="playback methods" />
      </div>
      <Cols v={how.v} h={250} />
      <div class="lf">
        <div class="le">
          <span><i class="k1"></i>Direct play: sent as it is</span><span><i class="k2"></i>Direct stream: repacked</span><span>
            <i class="k3"></i>Transcoded: converted
          </span>
        </div>
      </div>
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Why videos get transcoded</h3>
          <p>And what would stop it</p>
        </div>
        <Tbl of="Why videos were transcoded" tb={why.tb} name="reasons" />
      </div>
      <div class="wyl">
        {#each why.l as w (w.n)}<div data-tip={w.tip}>
            <b>{w.n}</b><em class="nu">{w.v}</em><span class="wyb"><i class="k3" style="width:{w.w}"></i></span>{#if w.f}<small>
                {w.f}
              </small>{/if}
          </div>{/each}
      </div>
      {#if !why.l.length}<p class="mu">Nothing was transcoded in this period.</p>{/if}
    </section>
  </div>
  <section class="cd">
    <div class="hd tg">
      <div>
        <h3>{by === 'app' ? 'Apps' : 'Devices'}</h3>
        {#if isAdmin() && by === 'device'}<p>Give them your own names in <a class="lk" href="settings/devices">Settings</a></p>{/if}
      </div>
      <Seg
        v={by}
        o={[
          ['device', 'Devices'],
          ['app', 'Apps'],
        ]}
        pick={(x) => (by = x)}
        name="Group by"
      /><Tbl of={by === 'app' ? 'Apps' : 'Devices'} tb={dv.tb} name="devices" />
    </div>
    <div class="gsc">
      <table class="ht0 dt0">
        <thead>
          <tr>
            <th scope="col" style="width:24%">{by === 'app' ? 'App' : 'Device'}</th><th scope="col" style="width:9%">Plays</th><th
              scope="col"
              style="width:9%"
            >
              Time
            </th><th scope="col" style="width:31%">How it plays</th><th scope="col" style="width:12%">Transcoded</th><th
              scope="col"
              style="width:15%"
            >
              Last used
            </th>
          </tr>
        </thead>
        <tbody>
          {#each dv.l as d (d.key)}<tr class="nd">
              <th scope="row">
                <span class="wt">
                  <Icon d={d.ic} s={21} /><span class="el">
                    {#if d.go}<button type="button" class="tl el" onclick={d.go}>{d.n}</button>{:else}<b class="el">{d.n}</b>{/if}<small
                      class="el"
                    >
                      {d.sub}
                    </small>
                  </span>
                </span>
              </th><td class="nu">{d.plays}</td><td class="nu">{d.time}</td><td>
                <div class="sx dvx" data-tip={d.tip}>
                  <i class="k1" style="width:{d.a}"></i><i class="k2 {d.bz ? 'z' : ''}" style="width:{d.b}"></i><i
                    class="k3 {d.tz ? 'z' : ''}"
                    style="width:{d.t}"
                  ></i>
                </div>
              </td><td class="nu">{d.tc}</td><td>{d.last}</td>
            </tr>{/each}
        </tbody>
      </table>
    </div>
    {#if !dv.n}<p class="mu">Nothing was played in this period.</p>{/if}
    {#if dv.more}<button type="button" class="bt mt" onclick={() => (most += 40)}>Show {dv.more} more</button>{/if}
  </section>
  <div class="r21">
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Most streams at the same time</h3>
          <p>{once.s}</p>
        </div>
        <Tbl of="Most streams at once" tb={once.v.tb} name="streams at once" />
      </div>
      <Units v={once.v} h={200} />
      <div class="lf"><Legend /></div>
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Titles that transcode the most</h3>
          <p>Transcoded plays, out of all plays</p>
        </div>
        {#if ti.l.length}<button type="button" class="cp" onclick={ti.see}>See every play</button>{/if}
      </div>
      <Ranked rows={ti.l} none="Nothing was transcoded in this period." />
    </section>
  </div>
</div>
