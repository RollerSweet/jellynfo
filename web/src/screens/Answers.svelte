<script lang="ts">
  import { fresh, S, set } from '../lib/app.svelte';
  import { R1 } from '../lib/words';
  import Av from '../ui/Av.svelte';
  import Icon from '../ui/Icon.svelte';
  import Open from '../ui/Open.svelte';
  import Po from '../ui/Po.svelte';
  import * as L from '../views/answers';

  const v = $derived(fresh(L.lead));
  const a = $derived(fresh(L.list));
  const open = $derived(S.pop === 'at');
  const found = $derived(open ? L.matches(S.aq) : []);
  /* the field is as wide as the title in it, and long titles get smaller letters */
  const word = $derived(open ? S.aq || v?.t.n || '' : v?.t.n || '');
  let el = $state<HTMLInputElement>();

  function choose(i: number) {
    v?.ask(i);
    el?.blur();
  }
  function keys(e: KeyboardEvent) {
    if (e.key === 'Enter' && found[0]) {
      e.preventDefault();
      choose(found[0].t.i);
    } else if (e.key === 'Escape') {
      set({ pop: '', aq: '' });
      el?.blur();
    }
  }
</script>

<div class="pg">
  {#if v}
    <section class="cd ask">
      <div class="asx">
        <h1 class="aq">
          <span>When was</span>
          <span class="pw">
            <label>
              <span class="vh">Title</span><input
                bind:this={el}
                type="text"
                class="aqi {word.length > 24 ? 'aq3' : word.length > 15 ? 'aq2' : ''}"
                style="width:calc({R1(Math.max(4, Math.min(26, word.length * 0.92 + 0.4)))}ch + 80px)"
                value={open ? S.aq : v.t.n}
                placeholder={v.t.n}
                onfocus={() => set({ pop: 'at', aq: '', sop: false })}
                oninput={(e) => set({ aq: e.currentTarget.value, pop: 'at' })}
                onkeydown={keys}
                autocomplete="off"
                spellcheck="false"
              /><Icon n="down" s={26} />
            </label>
            {#if open}<span class="pop aqp">
                {#each found as x, i (x.t.i)}<button type="button" class="it {i === 0 && S.aq ? 'on' : ''}" onclick={() => choose(x.t.i)}>
                    <Po t={x.t} /><span class="el"><b class="el">{x.t.n}</b><small class="el">{x.s}</small></span>
                  </button>{/each}{#if !found.length}<p class="spn">No title like that in the library.</p>{/if}
              </span>{/if}
          </span><span>last played?</span>
        </h1>
        <div class="cps">
          {#each v.tries as t (t.i)}<button type="button" class="cp {t === v.t ? 'on' : ''}" onclick={() => v.ask(t.i)}>
              <span class="el">{t.n}</span>
            </button>{/each}
        </div>
      </div>
      <div class="asa">
        <a href="title/{v.t.i}" aria-label={v.t.n}><Po t={v.t} big w={360} /></a>
        <div>
          <strong class="asw">{v.a}</strong>
          <p class="mu">{v.b}</p>
          {#if v.seen.length}<div class="wsn">
              <small>{v.cnt}</small>
              <div class="cps">
                {#each v.seen as p (p.i)}<a class="pch" href="person/{p.i}">
                    <Av {p} c="s" /><span class="el">{p.n}</span>{#if p.s}<small>{p.s}</small>{/if}
                  </a>{/each}{#if v.more}<small class="mu">and {v.more} more</small>{/if}
              </div>
            </div>{/if}
          {#if v.no.length && v.seen.length}<div class="wsn">
              <small>Has not played it</small>
              <div class="cps">
                {#each v.no as p (p.i)}<a class="pch no" href="person/{p.i}">
                    <Av {p} c="s" /><span class="el">{p.n}</span>
                  </a>{/each}{#if v.moreNo}<small class="mu">
                    and {v.moreNo} more
                  </small>{/if}
              </div>
            </div>{/if}
          <div class="asl">
            <a class="lk g" href="title/{v.t.i}"><b>Every play of {v.t.n}</b><Icon n="go" s={16} /></a><Open
              id={v.t.i}
              sv={v.t.sv}
              text
              name={v.t.n}
            />
          </div>
        </div>
      </div>
    </section>
  {:else}<div class="h1r"><h1>Answers</h1></div>
    <section class="cd emp">
      <h3>No titles yet</h3>
      <p class="mu">Once your library is in, every common question is answered here.</p>
    </section>{/if}
  <div class="h2r">
    <h2>Already answered</h2>
    <div class="cps">
      {#each a.tabs as [k, h, n] (k)}<button
          type="button"
          class="cp {S.ac === k ? 'on' : ''}"
          aria-pressed={S.ac === k}
          onclick={() => set({ ac: k })}
        >
          {h}<small class="nu">{n}</small>
        </button>{/each}
    </div>
  </div>
  <div class="r2 qa">
    {#each a.cols as c, i (i)}<div class="stk">
        {#each c as g (g.h)}<section class="cd">
            {#if g.h}<h3>{g.h}</h3>{/if}
            <div class="qal">
              {#each g.l as x (x.q)}<button type="button" onclick={x.go}>
                  <span class="qi">
                    {#if x.t}<Po t={x.t} />{:else if x.p}<Av p={x.p} />{:else}<span class="ico"><Icon d={x.d} s={19} /></span>{/if}
                  </span><span class="qx"><small>{x.q}</small><b>{x.a}</b><small>{x.s}</small></span><Icon n="go" s={17} />
                </button>{/each}
            </div>
          </section>{/each}
      </div>{/each}
  </div>
</div>
