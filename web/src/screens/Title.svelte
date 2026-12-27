<script lang="ts">
  import { del, post, url } from '../lib/api';
  import { fresh, go, goBack, isAdmin, reloadNow, S, say, set, V } from '../lib/app.svelte';
  import { detail, forgetDetail } from '../lib/detail.svelte';
  import { fd, vday, wall } from '../lib/clock';
  import { list3, num, pl, some } from '../lib/words';
  import Av from '../ui/Av.svelte';
  import Icon from '../ui/Icon.svelte';
  import { late } from '../ui/late';
  import Open from '../ui/Open.svelte';
  import Plot from '../ui/Plot.svelte';
  import Po from '../ui/Po.svelte';
  import Posters from '../ui/Posters.svelte';
  import Rows from '../ui/Rows.svelte';
  import Sure from '../ui/Sure.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as T from '../views/title';

  const t = $derived(fresh(T.current));
  const d = $derived(t && !t.lost ? (void V.n, detail(t.i)) : null);
  const h = $derived(t ? (void V.n, T.head(t, d)) : null);
  const w = $derived(t ? (void V.n, T.who(t, d)) : null);
  const f = $derived(t ? (void V.n, T.file(t, d)) : null);
  const c = $derived(t ? (void V.n, T.curve(t, d)) : null);
  const p = $derived(t ? (void V.n, T.plays(t)) : null);
  const sim = $derived(t ? (void V.n, T.similar(t)) : null);
  let allWho = $state(false),
    allLanes = $state(false),
    allText = $state(false),
    season = $state<number | null>(null),
    most = $state(26),
    ask = $state(false),
    busy = $state(false);
  const l = $derived(t ? (void V.n, T.lanes(t, allLanes ? 1e4 : 10)) : null);
  const e = $derived(t ? (void V.n, T.parts(t, d, season, most)) : null);
  /* a different title starts afresh */
  let was = 0;
  $effect(() => {
    if (S.t === was) return;
    was = S.t;
    allWho = allLanes = allText = false;
    season = null;
    most = 26;
  });
  async function again() {
    busy = true;
    try {
      await post(`api/titles/${t!.i}/refresh`);
      forgetDetail(t!.i);
      await reloadNow();
      say('Everything about this title was read again');
    } catch (x) {
      say(x.message, true);
    }
    busy = false;
  }
  let withPlays = $state(false);
  async function drop() {
    await del(`api/titles/${t!.i}${withPlays ? '?plays=1' : ''}`);
    await reloadNow();
    go('Library');
    say('Removed from Jellynfo');
  }
</script>

{#if !t || !h || !w || !f || !p || !l || !e || !sim}
  <div class="pg">
    <section class="cd emp">
      <h3>This title is not here any more</h3>
      <p class="mu">It may have been removed from your server, or it belongs to a library that is not tracked.</p>
      <button type="button" class="bt pr" onclick={() => go('Library')}>Open the library</button>
    </section>
  </div>
{:else}
  <div class="pg">
    <button type="button" class="bk" onclick={goBack}><Icon n="left" s={18} />{h.back}</button>
    <div class="th0 {d?.title.backdrop ? 'bdr' : ''}">
      {#if d?.title.backdrop}<span
          class="bd0"
          style="background-image:url('{url(`img/backdrop/${t.i}?w=960&v=${d.title.backdrop}`)}')"
          aria-hidden="true"
        ></span>{/if}
      <Po {t} w={480} big />
      <div class="thx">
        <h1>{h.n}</h1>
        <p class="mu">{h.meta}</p>
        <div class="an">
          <strong>{h.a}</strong>
          <p>{h.b}</p>
        </div>
        {#if h.st.length}<dl class="ft">
            {#each h.st as x (x[0])}<div>
                <dt>{x[0]}</dt>
                <dd>{x[1]}</dd>
              </div>{/each}
          </dl>{/if}
        {#if h.over}<p class="ovw {allText ? '' : 'cut'}">{h.over}</p>
          {#if h.over.length > 210}<button type="button" class="lk mo1" onclick={() => (allText = !allText)}>
              {allText ? 'Shorter' : 'Read all'}
            </button>{/if}{/if}
        <div class="acts l">
          <Open id={t.gone ? 0 : t.i} sv={t.sv} text c="pr" name={t.n} />
          {#each h.links as x (x[0])}<a class="bt" href={x[1]} target="_blank" rel="noopener noreferrer">
              {x[0]}<Icon n="open" s={15} />
            </a>{/each}
          {#if isAdmin() && !t.lost}{#if t.gone}<button type="button" class="bt" onclick={() => (ask = true)}>
                <Icon n="trash" s={17} />Remove from Jellynfo
              </button>{:else}<button
                type="button"
                class="bt"
                disabled={busy}
                onclick={again}
                title="Reads the details of this title from your server again"
              >
                <Icon n="refresh" s={17} />{busy ? 'Reading…' : 'Read again'}
              </button>{/if}{/if}
        </div>
      </div>
    </div>
    {#if t.gone}<section class="cd bad">
        <Icon n="info" s={20} />
        <div>
          <b>
            {t.lost
              ? 'This title is not linked to your library'
              : `Removed from your server${d?.title.removed ? ` on ${fd(vday(wall(d.title.removed)), 1)}` : ''}`}
          </b>
          <p class="mu">
            {t.lost ? 'Its plays were imported by name only.' : 'Jellynfo keeps its history.'}{#if t.lost && isAdmin()}
              <a class="lk" href="settings/import">Link them to a title</a>{/if}
          </p>
        </div>
      </section>{/if}
    {#if l.rows.length}
      <section class="cd">
        <div class="hd">
          <div>
            <h3>Every time it was played</h3>
            <p>Since {l.since}{l.rows.length > 1 ? ', one row per person' : ''}</p>
          </div>
          <Tbl of="Every play of {t.n}" tb={l.tb} name="every play" />
        </div>
        <div class="gsc" {@attach late}>
          <div class="tl0">
            <div class="gx t24" aria-hidden="true">
              {#each l.ticks as k (k.x)}<div style="left:{k.x}">{k.lab}</div>
                <i style="left:{k.x}"></i>{/each}
            </div>
            {#each l.rows as r (r.i)}<div class="tr0">
                <a class="gp" href="person/{r.i}"><Av p={r} /><span class="el"><b class="el">{r.n}</b></span><em class="nu">{r.c}</em></a>
                <div class="tt0">
                  <div class="tti">
                    {#each r.d as x, i (i)}<i class={x.cls} style="left:{x.x}" data-tip={x.tip}></i>{/each}
                  </div>
                </div>
              </div>{/each}
          </div>
        </div>
        <div class="le gle">
          {#if l.days}<span>
              <i class={t.k === 'show' ? 'h' : t.k === 'music' ? 'u' : 'o'}></i>A day with at least one {T.word(t)}
            </span>{:else}<span><i class="m rd"></i>Finished</span><span>
              <i class="op1 rd m"></i>Stopped early
            </span>{/if}{#if l.more}<button type="button" class="lk" onclick={() => (allLanes = true)}>
              {pl(l.more, 'more person', 'more people')}
            </button>{/if}
        </div>
        {#if l.older}<p class="hint">{pl(l.older, 'play')} before that {l.older === 1 ? 'is' : 'are'} in the table and in History.</p>{/if}
      </section>
    {/if}
    {#if h.undated}<p class="mu fs0">
        {t.last
          ? `${pl(h.undated, t.ses.length ? 'more play' : 'play', t.ses.length ? 'more plays' : 'plays')} ${h.undated === 1 ? 'was' : 'were'} counted by your media server before Jellynfo was there, so ${h.undated === 1 ? 'its date is' : 'their dates are'} not known.`
          : ''}
      </p>{/if}
    <div class="r2">
      <section class="cd">
        <div class="hd">
          <div>
            <h3>{t.k === 'music' ? 'Who has played it' : 'Who has seen it'}</h3>
            {#if w.t}<p>{w.t}</p>{/if}
          </div>
        </div>
        <div class="ws0">
          {#each allWho ? w.list : w.list.slice(0, 12) as x (x.i)}<a href="person/{x.i}">
              <Av p={x} /><b class="el">
                {x.n}{#if x.fav}<Icon n="heart" s={13} c="fvh" /><span class="vh">, a favourite</span>{/if}
              </b><span class="wbx">
                {#if x.seg.length}<span class="rib">
                    {#each x.seg as s, i (i)}<span class="rs0" style="width:{s.w}" title={s.lab}>
                        {#each s.r as q, j (j)}<i class={q.cls} style="width:{q.w}"></i>{/each}
                      </span>{/each}
                  </span>{:else}<span class="np"><i class={x.k} style="width:{x.w}"></i></span>{/if}<span class="wtx">
                  <span>{x.a}</span><small>{x.b}</small>
                </span>
              </span>
            </a>{/each}
        </div>
        {#if w.list.length > 12 && !allWho}<button type="button" class="bt mt" onclick={() => (allWho = true)}>
            Show all {num(w.list.length)}
          </button>{/if}
        {#if h.fav.length}<p class="hint"><Icon n="heart" s={13} c="fvh" /> A favourite of {some(h.fav, 4)}</p>{/if}
      </section>
      <div class="stk">
        {#if c}<section class="cd">
            <div class="hd">
              <div>
                <h3>{c.t}</h3>
                <p>{c.h}</p>
              </div>
              <Tbl of={c.t} tb={c.tb} name="drop-off" />
            </div>
            <Plot v={c} h={170} c="a0" />
          </section>{/if}
        <section class="cd">
          <div class="hd"><div><h3>{t.k === 'show' || t.k === 'music' ? 'The files' : 'The file'}</h3></div></div>
          <dl class="kv">
            {#each f.l as x (x[0])}<div>
                <dt>{x[0]}</dt>
                <dd class="nu">{x[1]}</dd>
              </div>{/each}
          </dl>
          {#if f.path}<p class="hint pth">{f.path}</p>{/if}{#if d?.error}<p class="err">{d.error}</p>{/if}
        </section>
      </div>
    </div>
    {#if t.k !== 'movie' && e.n > 1}
      <section class="cd">
        <div class="hd"><div><h3>{t.k === 'music' ? 'Songs' : t.k === 'show' ? 'Episodes' : 'Parts'}</h3></div></div>
        {#if e.seasons.length > 1}<div class="cps mb">
            {#each e.seasons as s (s.lab)}<button
                type="button"
                class="cp {e.on === s.s ? 'on' : ''}"
                onclick={() => {
                  season = s.s;
                  most = 26;
                }}
              >
                {s.lab}<small>{s.n}</small>
              </button>{/each}
          </div>{/if}
        <ul class="eps">
          {#each e.rows as x (x.id)}<li class={x.gone ? 'off' : ''}>
              <em class="nu">{x.no}</em><span class="el"><b class="el">{x.n}</b><small class="el">{x.s}</small></span><span
                class="avs"
                title={x.names}
              >
                {#each x.who as q (q.i)}<Av p={q} c="s" />{/each}{#if x.mw}<small class="mu">+{x.mw}</small>{/if}<span class="vh">
                  Seen by {x.names}
                </span>
              </span><span class="wn"><b>{x.last}</b><small>{x.plays}</small></span><Open id={x.gone ? 0 : x.id} sv={t.sv} name={x.n} />
            </li>{/each}
        </ul>
        {#if e.more}<button type="button" class="bt mt" onclick={() => (most += 100)}>Show more of {num(e.more)}</button>{/if}
      </section>
    {/if}
    {#if p.rows.length}<section class="cd">
        <div class="hd">
          <div><h3>All plays</h3></div>
          <button type="button" class="cp" onclick={p.all}>Open in History</button>
        </div>
        <Rows rows={p.rows} kind="who" />{#if p.more}<button type="button" class="bt mt" onclick={() => set({ tn: S.tn + 24 })}>
            Show more
          </button>{/if}
      </section>{/if}
    {#if sim.l.length > 3}<section class="cd">
        <div class="hd"><div><h3>{sim.t}</h3></div></div>
        <Posters list={sim.l} c="sm1" />
      </section>{/if}
  </div>
  {#if ask}<Sure
      title="Remove {t.n} from Jellynfo?"
      text="It is no longer on your media server. Nothing changes there."
      yes="Remove"
      run={drop}
      close={() => (ask = false)}
    >
      <label class="sw">
        <input type="checkbox" bind:checked={withPlays} /><span></span><em>
          Also delete its plays<small>
            Otherwise {t.ses.length
              ? `${pl(t.ses.length, 'play')} by ${list3(t.who.map((i) => w.list.find((x) => x.i === i)?.n || 'someone'))} stay`
              : 'its plays stay'} in the history under this name
          </small>
        </em>
      </label>
    </Sure>{/if}
{/if}
