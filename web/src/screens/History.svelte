<script lang="ts">
  import { post } from '../lib/api';
  import { fresh, isAdmin, reloadNow, S, say, set, V } from '../lib/app.svelte';
  import { SES } from '../lib/model';
  import { num, pl } from '../lib/words';
  import Av from '../ui/Av.svelte';
  import Cols from '../ui/Cols.svelte';
  import FirstDay from '../ui/FirstDay.svelte';
  import Guide from '../ui/Guide.svelte';
  import Icon from '../ui/Icon.svelte';
  import { late } from '../ui/late';
  import Legend from '../ui/Legend.svelte';
  import Mini from '../ui/Mini.svelte';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import Seg from '../ui/Seg.svelte';
  import Sentence from '../ui/Sentence.svelte';
  import Sure from '../ui/Sure.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import { resetAll } from '../views/filter';
  import * as H from '../views/history';

  const l = $derived(S.hv === 'list' ? fresh(H.list) : null);
  const sel = $derived(new Set(S.sel || []));
  let ask = $state(false);
  const picked = (ids: number[]) => ids.every((i) => sel.has(i));
  const flip = (ids: number[]) =>
    set({ sel: picked(ids) ? S.sel!.filter((i) => !ids.includes(i)) : [...new Set([...(S.sel || []), ...ids])] });
  async function drop() {
    const x = await post('api/plays/delete', { ids: S.sel });
    set({ sel: null });
    await reloadNow();
    say(`${pl(x.deleted, 'play')} deleted`);
  }
</script>

<div class="pg">
  <div class="h1r">
    <div><h1>Who watched what, and when</h1></div>
    <Seg
      v={S.hv}
      o={[
        ['list', 'List', 'list'],
        ['day', 'Day', 'lanes'],
        ['week', 'Week', 'week'],
      ]}
      pick={H.view}
      name="View"
    />
  </div>
  <Sentence more />
  <div class="cps">
    {#each (void V.n, H.presets()) as p (p.l)}<button type="button" class="cp {p.on ? 'on' : ''}" onclick={p.go}>{p.l}</button>{/each}
  </div>
  {#if l}
    <section class="cd">
      <div class="hd">
        <div>
          <h3>{l.sumA}</h3>
          <p>{l.sumB}</p>
        </div>
        <label class="tf">
          <Icon n="search" s={16} /><span class="vh">Filter by title</span><input
            type="text"
            value={S.txt}
            oninput={(e) => set({ txt: e.currentTarget.value, hn: 40, sel: null })}
            placeholder="Filter by title"
            autocomplete="off"
          />{#if S.txt}<button type="button" class="ib" onclick={() => set({ txt: '' })} aria-label="Clear title filter">
              <Icon n="x" s={15} />
            </button>{/if}
        </label>
        {#if l.n}<button type="button" class="ib" onclick={H.csv} aria-label="Save these plays for a spreadsheet" title="Save as CSV">
            <Icon n="save" s={17} />
          </button>{/if}
        {#if isAdmin() && l.n}<button
            type="button"
            class="ib"
            onclick={() => set({ sel: S.sel ? null : [] })}
            aria-pressed={!!S.sel}
            aria-label="Select plays"
            title="Select plays"
          >
            <Icon n="check" s={17} />
          </button>{/if}
        <Tbl of="Hours watched" tb={l.strip.tb} name="hours watched" />
      </div>
      <Cols v={l.strip} h={96} c="strip" />
      <p class="hint">{l.hint}</p>
    </section>
    {#if fresh(() => !SES.length)}<FirstDay />{:else if !l.n}<section class="cd emp">
        <h3>No plays match these filters</h3>
        <p class="mu">Try a longer period, or bring back everyone.</p>
        <button type="button" class="bt pr" onclick={resetAll}>Reset filters</button>
      </section>
    {:else}
      <section class="cd tw onlyw">
        <table class="ht0">
          <thead>
            <tr>
              {#if S.sel}<th class="sl"></th>{/if}
              {#each H.COLS as [k, n, w] (k)}<th
                  scope="col"
                  style="width:{w}"
                  aria-sort={S.so !== k ? 'none' : S.sd > 0 ? 'ascending' : 'descending'}
                >
                  <button type="button" onclick={() => H.sortBy(k)}>
                    {n}{#if S.so === k}<Icon n={S.sd > 0 ? 'up' : 'down'} s={15} />{/if}
                  </button>
                </th>{/each}
              <th class="sl"><span class="vh">Open</span></th>
            </tr>
          </thead>
          <tbody>
            {#each l.rows as s (s.key)}
              <tr class={s.cls}>
                {#if S.sel}<td class="sl">
                    {#if !s.live}<label class="ckb">
                        <input type="checkbox" checked={picked(s.ids)} onchange={() => flip(s.ids)} aria-label="Select {s.full}" /><span>
                          <Icon n="check" s={14} />
                        </span>
                      </label>{/if}
                  </td>{/if}
                <td>
                  {#if s.sd}<span class="dy"><b>{s.dl}</b><small>{s.dn}</small></span>{/if}<button
                    type="button"
                    class="nu tl"
                    onclick={() => set({ play: s.ids })}
                    title="Show the details of this play"
                  >
                    {s.tx}
                  </button>{#if s.date}<small class="d2">{s.date}</small>{/if}
                </td>
                <th scope="row">
                  <span class="wt">
                    <a href="title/{s.t.i}" tabindex="-1" aria-hidden="true"><Po t={s.t} /></a><span class="el">
                      <a class="tl el" href="title/{s.t.i}">{s.n}</a><small class="el">{s.sub}</small>
                    </span>
                  </span>
                </th>
                <td><a class="wp" href="person/{s.face.i}"><Av p={s.face} c="s" />{s.face.n}</a></td>
                <td>
                  <span class="pg0">
                    <span class="np"><i class={s.k} style="width:{s.w}"></i></span><small>{s.st}{s.again ? ', again' : ''}</small>
                  </span>
                </td>
                <td class="nu">{s.dur}</td>
                <td>
                  <span class="dv">
                    <Icon d={s.di} s={17} /><span class="el">
                      {s.dev}{#if s.away}<small class="d2">Away from home</small>{/if}
                    </span>
                  </span>
                </td>
                <td>
                  {#if s.tc}<span class="wa" title={s.why}><Icon n="alert" s={15} />Transcode</span>{:else}{s.meth}{/if}
                </td>
                <td class="sl"><Open id={s.item} sv={s.t.sv} name={s.full} /></td>
              </tr>
            {/each}
          </tbody>
        </table>
      </section>
      <section class="cd onlyn"><Mini rows={l.rows} days /></section>
      {#if l.more}<button type="button" class="bt ctr" onclick={() => set({ hn: S.hn + 60 })}>Show more of {num(l.more)}</button>{/if}
    {/if}
    {#if S.sel}
      <div class="cbar">
        <b>{S.sel.length ? `${pl(S.sel.length, 'play')} selected` : 'Pick plays in the list'}</b><button
          type="button"
          class="lk"
          onclick={() =>
            set({
              sel: H.matches()
                .filter((s) => !s.live)
                .map((s) => s.id),
            })}
        >
          Select all {num(l.n)}
        </button><button type="button" class="lk" onclick={() => set({ sel: null })}>Cancel</button><button
          type="button"
          class="bt"
          disabled={!S.sel.length}
          onclick={() => (ask = true)}
        >
          Delete
        </button>
      </div>
    {/if}
    {#if ask}<Sure
        title="Delete {pl(S.sel?.length || 0, 'play')}?"
        text="They disappear from the history and from every chart. Nothing changes on your media server. This can only be undone with a backup."
        yes="Delete"
        run={drop}
        close={() => (ask = false)}
      />{/if}
  {:else if S.hv === 'day'}
    {const g = $derived(fresh(H.day))}
    <section class="cd">
      <div class="hd">
        <div>
          <h3>{g.name}</h3>
          <p>{g.sum}</p>
        </div>
        <div class="dn">
          <button type="button" class="ib" onclick={g.prev} disabled={g.first} aria-label="Day before"><Icon n="left" /></button><b>
            {g.date}
          </b><button type="button" class="ib" onclick={g.next} disabled={g.last} aria-label="Day after"><Icon n="right" /></button>
        </div>
        <Tbl of={g.date} tb={g.tb} name="this day" />
      </div>
      <Guide v={g} />
    </section>
  {:else}
    {const w = $derived(fresh(H.week))}
    <section class="cd">
      <div class="hd">
        <div>
          <h3>{w.name}</h3>
          <p>{w.sum}</p>
        </div>
        <div class="dn">
          <button type="button" class="ib" onclick={w.prev} disabled={w.first} aria-label="Week before"><Icon n="left" /></button><button
            type="button"
            class="ib"
            onclick={w.next}
            disabled={w.last}
            aria-label="Week after"
          >
            <Icon n="right" />
          </button>
        </div>
        <Tbl of="Week of {w.name}" tb={w.tb} name="this week" />
      </div>
      <div class="gsc" {@attach late}>
        <div class="wk">
          <div></div>
          {#each w.days as d (d.d)}<button type="button" class="wd {d.cls}" onclick={d.go} disabled={d.off}>
              <span>{d.n}</span><b>{d.dt}</b><small>{d.t}</small>
            </button>{/each}
          {#each w.rows as p (p.i)}
            <button type="button" class="gp" onclick={p.go}>
              <Av {p} /><span class="el"><b class="el">{p.n}</b><small>{p.t}</small></span>
            </button>
            {#each p.c as d (d.d)}<div class="wc {d.cls}">
                {#each d.i as x (x.key)}<button type="button" class="wi {x.k}" onclick={x.go} data-tip={x.tip}>
                    <b class="el">{x.n}</b>
                  </button>{/each}{#if d.more}<button type="button" class="wm" onclick={d.more.go}>{d.more.n}</button>{/if}
              </div>{/each}
          {/each}
        </div>
      </div>
      <div class="lf"><Legend><span><i class="ox"></i>Stopped before the end</span></Legend></div>
    </section>
  {/if}
</div>
