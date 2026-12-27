<script lang="ts">
  import { fresh, prefs, S, savePrefs, set, V } from '../lib/app.svelte';
  import { SES, TIT } from '../lib/model';
  import Av from '../ui/Av.svelte';
  import Cols from '../ui/Cols.svelte';
  import FirstDay from '../ui/FirstDay.svelte';
  import Guide from '../ui/Guide.svelte';
  import Heat from '../ui/Heat.svelte';
  import Icon from '../ui/Icon.svelte';
  import Legend from '../ui/Legend.svelte';
  import PeopleBars from '../ui/PeopleBars.svelte';
  import Po from '../ui/Po.svelte';
  import Posters from '../ui/Posters.svelte';
  import Ranked from '../ui/Ranked.svelte';
  import Rows from '../ui/Rows.svelte';
  import Seg from '../ui/Seg.svelte';
  import Sentence from '../ui/Sentence.svelte';
  import Tbl from '../ui/Tbl.svelte';
  import Tiles from '../ui/Tiles.svelte';
  import * as H from '../views/home';

  // The blocks of this page, how wide each one may be (in twelfths), and which are there at first.
  const ALL: Record<string, { name: string; w: number[]; off?: boolean }> = {
    now: { name: 'Playing now', w: [12] },
    evening: { name: 'Who watched what today', w: [12] },
    filter: { name: 'Filter', w: [12] },
    tiles: { name: 'Headline numbers', w: [12] },
    amounts: { name: 'Hours or plays over time', w: [8, 12, 6] },
    most: { name: 'Most watched', w: [4, 6, 8, 12] },
    when: { name: 'When you watch', w: [8, 12, 6] },
    who: { name: 'Who watched most', w: [4, 6, 8, 12] },
    shelves: { name: 'What is in the library', w: [12] },
    facts: { name: 'Good to know', w: [12] },
    popular: { name: 'Seen by the most people', w: [4, 6, 8, 12], off: true },
    taste: { name: 'Genres', w: [4, 6, 8, 12], off: true },
    latest: { name: 'Last played', w: [8, 12, 6], off: true },
    added: { name: 'Recently added', w: [12], off: true },
    peak: { name: 'Most streams at once', w: [4, 6], off: true },
  };
  const home = $derived.by(() => {
    void V.n;
    const p = prefs().home || {},
      order: string[] = [...(p.order || []).filter((k: string) => ALL[k])],
      hidden = new Set<string>(p.hidden || Object.keys(ALL).filter((k) => ALL[k].off));
    for (const k of Object.keys(ALL)) if (!order.includes(k)) order.push(k);
    return { order, hidden, size: (p.size || {}) as Record<string, number> };
  });
  const keep = (o: any) => savePrefs({ home: { order: home.order, hidden: [...home.hidden], size: home.size, ...o } });
  const wide = (k: string) => (ALL[k].w.includes(home.size[k]) ? home.size[k] : ALL[k].w[0]);
  function move(k: string, by: number) {
    const shown = home.order.filter((x) => !home.hidden.has(x)),
      at = shown.indexOf(k),
      other = shown[at + by];
    if (!other) return;
    const o = home.order.filter((x) => x !== k);
    o.splice(o.indexOf(other) + (by > 0 ? 1 : 0), 0, k);
    keep({ order: o });
  }
  function drop(k: string) {
    if (!held || held === k) return;
    const o = home.order.filter((x) => x !== held),
      from = home.order.indexOf(held),
      at = o.indexOf(k);
    o.splice(at + (from <= at ? 1 : 0), 0, held);
    held = '';
    keep({ order: o });
  }
  const hide = (k: string) => keep({ hidden: [...home.hidden, k] });
  const show = (k: string) => keep({ hidden: [...home.hidden].filter((x) => x !== k) });
  let held = $state('');
  const list = $derived(home.order.filter((k) => !home.hidden.has(k)));
  const head = $derived(fresh(H.nowHead));
  const cards = $derived((void V.live, void V.n, H.nowCards()));
</script>

<div class="pg">
  <div class="h1r">
    <div>
      <h1>{head.h1}</h1>
      <p>{head.sub}</p>
    </div>
    <button
      type="button"
      class="ib"
      onclick={() => set({ arrange: !S.arrange })}
      aria-pressed={S.arrange}
      aria-label="Arrange this page"
      title="Arrange this page"
    >
      <Icon n={S.arrange ? 'check' : 'edit'} s={18} />
    </button>
  </div>
  {#if S.arrange}
    <section class="cd arr">
      <div class="hd">
        <div>
          <h3>Arrange this page</h3>
          <p>Drag a block, or use its arrows. Only you see your changes.</p>
        </div>
        <button type="button" class="cp" onclick={() => savePrefs({ home: undefined })}>Back to the standard page</button><button
          type="button"
          class="bt pr"
          onclick={() => set({ arrange: false })}
        >
          Done
        </button>
      </div>
      {#if home.hidden.size}<div class="cps">
          {#each [...home.hidden].filter((k) => ALL[k]) as k (k)}<button type="button" class="cp" onclick={() => show(k)}>
              <Icon n="plus" s={15} />{ALL[k].name}
            </button>{/each}
        </div>{/if}
    </section>
  {/if}
  {#if !SES.length && !TIT.length}
    <section class="cd emp">
      <h3>The library is on its way</h3>
      <p class="mu">
        Jellynfo is reading your media server for the first time. Titles appear here as soon as that is done, usually within a minute.
      </p>
    </section>
  {:else if fresh(() => !SES.length)}<FirstDay />{/if}
  <div class="g12">
    {#each list as k (k)}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <div
        class="w{wide(k)} {S.arrange ? 'arw' : ''} {held === k ? 'held' : ''} {k}"
        ondragover={(e) => held && e.preventDefault()}
        ondrop={() => drop(k)}
      >
        {#if S.arrange}
          <div
            class="arb"
            draggable="true"
            role="group"
            aria-label={ALL[k].name}
            ondragstart={(e) => {
              held = k;
              e.dataTransfer?.setData('text/plain', k);
            }}
            ondragend={() => (held = '')}
          >
            <Icon n="drag" s={16} /><b class="el">{ALL[k].name}</b>
            {#if ALL[k].w.length > 1}<button
                type="button"
                class="ib"
                onclick={() => keep({ size: { ...home.size, [k]: ALL[k].w[(ALL[k].w.indexOf(wide(k)) + 1) % ALL[k].w.length] } })}
                aria-label="Change the width of {ALL[k].name}"
                title="Change the width"
              >
                <Icon n="size" s={16} />
              </button>{/if}
            <button type="button" class="ib" onclick={() => move(k, -1)} disabled={list[0] === k} aria-label="Move {ALL[k].name} up">
              <Icon n="up" s={16} />
            </button>
            <button
              type="button"
              class="ib"
              onclick={() => move(k, 1)}
              disabled={list[list.length - 1] === k}
              aria-label="Move {ALL[k].name} down"
            >
              <Icon n="down" s={16} />
            </button>
            <button type="button" class="ib" onclick={() => hide(k)} aria-label="Hide {ALL[k].name}" title="Hide">
              <Icon n="hide" s={16} />
            </button>
          </div>
        {/if}
        {#if k === 'now'}
          {#if cards.length}<div class="nw">
              {#each cards as s (s.id)}
                <a class="nc" href="title/{s.t.i}" aria-label={s.al}>
                  <Po t={s.t} /><span class="nx">
                    <b class="el">{s.n}</b><small class="el">{s.sub ? s.sub + ', ' : ''}{s.dev}</small><span class="np">
                      <i class={s.k} style="width:{s.w}"></i>
                    </span><span class="nf"><Av p={s.face} c="s" /><em>{s.face.n}</em><small class="nu">{s.left}</small></span>
                  </span>
                </a>
              {/each}
            </div>{:else if S.arrange}<p class="mu">Nobody is watching right now.</p>{/if}
        {:else if k === 'evening'}
          {const g = $derived(fresh(H.evening))}
          <section class="cd" aria-label="Who watched what">
            <div class="hd">
              <div>
                <h3>{g.name}: who watched what, and when</h3>
                <p>{g.sum}</p>
              </div>
              {#if !g.last}<button type="button" class="cp" onclick={g.today}>Back to today</button>{/if}
              <div class="dn">
                <button type="button" class="ib" onclick={g.prev} disabled={g.first} aria-label="Day before"><Icon n="left" /></button><b>
                  {g.date}
                </b><button type="button" class="ib" onclick={g.next} disabled={g.last} aria-label="Day after"><Icon n="right" /></button>
              </div>
              <button type="button" class="cp" onclick={g.all}>Open as a list</button><Tbl
                of="{g.name}: who watched what"
                tb={g.tb}
                name="this day"
              />
            </div>
            <Guide v={g} />
          </section>
        {:else if k === 'filter'}<Sentence />
        {:else if k === 'tiles'}<Tiles v={fresh(H.headline)} />
        {:else if k === 'amounts'}
          {const a = $derived(fresh(H.amounts))}
          <section class="cd">
            <div class="hd">
              <div>
                <h3>{a.name}</h3>
                <p>{a.sub}</p>
              </div>
              <Seg
                v={S.unit}
                o={[
                  ['h', 'Hours'],
                  ['n', 'Plays'],
                ]}
                pick={(x) => set({ unit: x })}
                name="Measure"
              /><Tbl of={a.name} tb={a.days.tb} />
            </div>
            <Cols v={a.days} h={268} />
            <div class="lf"><Legend k={a.days.k} avg={a.days.avg} /></div>
          </section>
        {:else if k === 'most'}
          {const m = $derived(fresh(H.most))}
          <section class="cd">
            <div class="hd tg">
              <div><h3>Most watched</h3></div>
              {#if m.free}<Seg v={m.k} o={H.topKinds()} pick={(x) => set({ topK: x })} name="Type" />{/if}<Tbl
                of={m.name}
                tb={m.tb}
                name="most watched"
              />
            </div>
            <Ranked rows={m.rows} none="Nothing of this type was played in this period." />
          </section>
        {:else if k === 'popular'}
          {const m = $derived(fresh(H.popular))}
          <section class="cd">
            <div class="hd">
              <div><h3>Seen by the most people</h3></div>
              <Tbl of="Seen by the most people" tb={m.tb} name="this list" />
            </div>
            <Ranked rows={m.rows} />
          </section>
        {:else if k === 'when'}
          {const r = $derived(fresh(H.when))}
          <section class="cd">
            <div class="hd">
              <div>
                <h3>When you watch</h3>
                <p>{r.peak}</p>
              </div>
              <Tbl of="When you watch" tb={r.tb} name="watching times" />
            </div>
            <Heat v={r} />
          </section>
        {:else if k === 'who'}
          {const p = $derived(fresh(H.who))}
          <section class="cd">
            <div class="hd">
              <div><h3>Who watched most</h3></div>
              <Tbl of="Who watched most" tb={p.tb} name="people" />
            </div>
            <PeopleBars v={p} />
            <div class="lf"><Legend /></div>
          </section>
        {:else if k === 'taste'}
          {const g = $derived(fresh(H.taste))}
          <section class="cd">
            <div class="hd">
              <div><h3>Genres by time watched</h3></div>
              <Tbl of="Genres by time watched" tb={g.tb} name="genres" />
            </div>
            <div class="hb gnb">
              {#each g.rows as x (x.n)}<div>
                  <button type="button" class="tl el" onclick={x.go}>{x.n}</button><span><i style="width:{x.w}"></i></span><em class="nu">
                    {x.v}
                  </em>
                </div>{/each}
            </div>
            {#if !g.rows.length}<p class="mu">Nothing with a genre was played in this period.</p>{/if}
          </section>
        {:else if k === 'latest'}
          <section class="cd">
            <div class="hd">
              <div><h3>Last played</h3></div>
              <a class="cp" href="history">See all</a>
            </div>
            <Rows rows={fresh(H.latest)} />
          </section>
        {:else if k === 'added'}
          <section class="cd">
            <div class="hd">
              <div><h3>Recently added</h3></div>
              <a class="cp" href="library?sort=added">See all</a>
            </div>
            <Posters list={fresh(H.added)} c="sm1" />
          </section>
        {:else if k === 'peak'}
          {const p = $derived(fresh(H.peak))}
          <button type="button" class="cd fc" onclick={p.go}>
            <strong>{p.n === 1 ? '1 stream' : p.n + ' streams'} at once</strong><small>{p.text}</small><b class="g">
              The most in this period<Icon n="go" s={16} />
            </b>
          </button>
        {:else if k === 'shelves'}
          {const l = $derived(fresh(H.shelves))}
          <section class="cd">
            <div class="hd">
              <div>
                <h3>What is in the library</h3>
                <p>{l.size} in total</p>
              </div>
            </div>
            <div class="lbs n{l.list.length}">
              {#each l.list as t (t.l)}<button type="button" onclick={t.go}>
                  <strong class="big">{t.n}</strong><b>{t.l}</b><span class="pr"><i style="width:{t.w}"></i></span><small>{t.s}</small>
                </button>{/each}
            </div>
          </section>
        {:else if k === 'facts'}
          <div class="r4">
            {#each fresh(H.facts) as t (t.a)}<button type="button" class="cd fc" onclick={t.go}>
                <strong>{t.a}</strong><small>{t.b}</small><b class="g">{t.g}<Icon n="go" s={16} /></b>
              </button>{/each}
          </div>
        {/if}
      </div>
    {/each}
  </div>
</div>
