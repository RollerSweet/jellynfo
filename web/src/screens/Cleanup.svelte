<script lang="ts">
  import { fresh, S, set } from '../lib/app.svelte';
  import Icon from '../ui/Icon.svelte';
  import { late } from '../ui/late';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import Seg from '../ui/Seg.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import * as L from '../views/clean';
  const v = $derived(fresh(L.clean));
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{v.h1}</h1>
      <p>Pick what you no longer need. Jellynfo adds up the space and gives you the list. It never deletes anything itself.</p>
    </div>
    <Seg v={S.ck} o={L.kinds()} pick={(x) => set({ ck: x, cn: 12 })} name="Type" c="on0" />
  </div>
  {#if !v.empty}
    <section class="cd">
      <div class="hd">
        <div>
          <h3>{v.w} by size, and how long since anyone played them</h3>
          <p>Each dot is one title. {v.less}Click a dot to choose it.</p>
        </div>
        <Tbl of="{v.w} by size and last play" tb={v.tb} name="sizes and last plays" />
      </div>
      <div class="sld">
        <label for="clr">Not played for at least</label><input
          id="clr"
          type="range"
          min="1"
          max="24"
          step="1"
          value={S.cl}
          oninput={(e) => set({ cl: +e.currentTarget.value, cn: 12 })}
          aria-valuetext={v.months}
        /><b class="nu">{v.months}</b><small>{v.share}</small>
      </div>
      <div class="gsc" {@attach late}>
        <div class="sct">
          <div class="yg" aria-hidden="true">
            {#each v.ticks as k (k.y)}<div style="bottom:{k.y}"><em>{k.lab}</em></div>{/each}
          </div>
          <div class="sca">
            <div class="scz" style="left:{v.cut}"></div>
            {#each v.d as t (t.i)}<button
                type="button"
                class="sd0 {t.cls}"
                style="left:{t.x};bottom:{t.y}"
                data-tip={t.tip}
                aria-label={t.al}
                aria-pressed={t.on}
                onclick={t.go}
              ></button>{/each}
            <div class="scx" aria-hidden="true">
              {#each v.x as k (k.x)}<div style="left:{k.x}">{k.lab}</div>{/each}
            </div>
          </div>
          {#if v.n.length}<div class="scn">
              {#each v.n as t (t.i)}<button
                  type="button"
                  class="sd0 {t.cls}"
                  style="left:{t.x};bottom:{t.y}"
                  data-tip={t.tip}
                  aria-label={t.al}
                  aria-pressed={t.on}
                  onclick={t.go}
                ></button>{/each}
              <div class="scx" aria-hidden="true"><div>Never played, newest first</div></div>
            </div>{/if}
        </div>
      </div>
      <div class="lf">
        <div class="le">
          <span><i class="s0a"></i>Played more recently</span><span><i class="s0b"></i>Past your limit</span><span>
            <i class="s0c"></i>Chosen
          </span>
        </div>
      </div>
    </section>
    <div class="r4">
      {#each v.quick as t (t.n)}<button type="button" class="cd ez {t.on ? 'on' : ''}" onclick={t.go} disabled={t.off} aria-pressed={t.on}>
          <b>{t.n}</b><small>{t.s}</small><strong>{t.g}</strong><span><em>{t.c}</em><u>{t.b}</u></span>
        </button>{/each}
    </div>
    <section class="cd">
      <div class="hd">
        <div><h3>Past your limit, largest first</h3></div>
        {#if v.hasH}<button type="button" class="cp" onclick={v.allGo}>{v.allT}</button>{/if}
      </div>
      {#if !v.rows.length}<p class="mu">Nothing here. Move the slider to the left to see more.</p>{/if}
      <ul class="cll">
        {#each v.rows as x (x.t.i)}<li class={x.on ? 'sl' : ''}>
            <label class="ckb">
              <input type="checkbox" checked={x.on} onchange={x.go} aria-label="Choose {x.t.n}" /><span><Icon n="check" s={15} /></span>
            </label><a href="title/{x.t.i}" tabindex="-1" aria-hidden="true"><Po t={x.t} /></a><span class="el">
              <a class="tl el" href="title/{x.t.i}">{x.t.n}</a><small class="el">{x.m}</small>
            </span><span class="clb"><b class="nu">{x.gb}</b><i style="width:{x.gw}"></i></span><span class="cl1">
              <b>{x.ls}</b><small class="el">{x.by}</small>
            </span><span class="cl2"><b class="nu">{x.pn}</b><small>Plays</small></span><span class="cl2">
              <b class="nu">{x.fin}</b><small>{v.fh}</small>
            </span><Open id={x.t.i} sv={x.t.sv} name={x.t.n} />
          </li>{/each}
      </ul>
      {#if v.more}<button type="button" class="bt mt" onclick={() => set({ cn: S.cn + 24 })}>
          Show {Math.min(24, v.more)} more of {v.more}
        </button>{/if}
    </section>
    {#if v.c}<div class="cbar">
        <div><b>{v.cA}</b><span>{v.cB}</span></div>
        <button type="button" class="lk" onclick={v.clear}>Clear</button><button type="button" class="bt" onclick={v.list}>
          Show the list
        </button>
      </div>{/if}
  {/if}
</div>
