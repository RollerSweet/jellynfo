<script lang="ts">
  import type { Component } from 'svelte';
  import { post } from './lib/api';
  import { answered, ASK, closeAll, follow, fresh, go, isAdmin, isDark, PAGES, S, set, setMain, setTheme, V } from './lib/app.svelte';
  import { cday, fd, hm, NOW } from './lib/clock';
  import { LIVE, ME, personOf, pickServer, SRV, titleOf } from './lib/model';
  import { low } from './lib/words';
  import Password from './gate/Password.svelte';
  import Setup from './gate/Setup.svelte';
  import SignIn from './gate/SignIn.svelte';
  import History from './screens/History.svelte';
  import Home from './screens/Home.svelte';
  import Live from './screens/Live.svelte';
  import Drawer from './ui/Drawer.svelte';
  import Icon from './ui/Icon.svelte';
  import Logo from './ui/Logo.svelte';
  import PlayInfo from './ui/PlayInfo.svelte';
  import Search from './ui/Search.svelte';
  import Sure from './ui/Sure.svelte';
  import Table from './ui/Table.svelte';
  import Tip, { focusTip, hideTip, moveTip } from './ui/Tip.svelte';

  // The three pages people open first come with the app; the others load when they are needed.
  const now: Record<string, Component> = { Overview: Home, 'Live now': Live, History };
  const later: Record<string, () => Promise<{ default: Component }>> = {
    Library: () => import('./screens/Library.svelte'),
    Title: () => import('./screens/Title.svelte'),
    People: () => import('./screens/People.svelte'),
    Answers: () => import('./screens/Answers.svelte'),
    Insights: () => import('./screens/Insights.svelte'),
    Playback: () => import('./screens/Playback.svelte'),
    'Clean-up': () => import('./screens/Cleanup.svelte'),
    Rewind: () => import('./screens/Rewind.svelte'),
    Reports: () => import('./screens/Reports.svelte'),
    Settings: () => import('./screens/Settings.svelte'),
    About: () => import('./screens/About.svelte'),
    Person: () => import('./screens/Person.svelte'),
  };
  const page = $derived(now[S.screen] || null);
  const act = $derived(S.screen === 'Title' ? 'Library' : S.screen === 'Person' ? 'People' : S.screen);
  const groups = [
    ['Watch', PAGES.slice(0, 3)],
    ['Browse', PAGES.slice(3, 6)],
    ['Understand', PAGES.slice(6, 11)],
  ] as [string, typeof PAGES][];
  const bottom = ['Overview', 'Live now', 'History', 'Library'];
  const name = $derived(fresh(() => (S.screen === 'Title' ? titleOf(S.t)?.n : S.screen === 'Person' ? personOf(S.p)?.n : '') || S.screen));
  const live = $derived((void V.live, fresh(() => LIVE.length)));
  const clock = $derived((void V.sec, fresh(() => ({ t: hm(NOW), d: fd(cday(NOW)) }))));
  const servers = $derived((void V.live, fresh(() => SRV.map((s) => ({ ...s })))));
  const off = $derived(servers.filter((s) => !s.online));
  function esc(e: KeyboardEvent) {
    if (e.key === 'Escape' && (S.pop || S.sop || S.more)) closeAll();
  }
  const nav = (e: MouseEvent, n: string) => {
    if (e.metaKey || e.ctrlKey || e.shiftKey || e.button) return;
    e.preventDefault();
    go(n);
  };
  const href = (n: string) => ({ Overview: './', 'Live now': 'live' })[n] || n.toLowerCase();
</script>

<svelte:head><title>{S.gate === 'app' && S.screen !== 'Overview' ? `${name}, Jellynfo` : 'Jellynfo'}</title></svelte:head>
<svelte:window onkeydown={esc} />

{#snippet item([n, icon]: [string, string, string])}
  <a class="nv {act === n ? 'on' : ''}" href={href(n)} onclick={(e) => nav(e, n)} aria-current={act === n ? 'page' : undefined}>
    <Icon n={icon} /><b>{n}</b>{#if n === 'Live now' && live}<em><i class="pu"></i>{live}</em>{/if}
  </a>
{/snippet}

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div
  class="app {fresh(isDark) ? '' : 'lt'}"
  onclick={follow}
  onmousemove={moveTip}
  onmouseleave={hideTip}
  onfocusin={focusTip}
  onfocusout={hideTip}
>
  {#if S.gate === 'app'}
    <div class="fr">
      <nav class="sb" aria-label="Pages">
        <a class="lg" href="./" aria-label="Jellynfo, to the overview" onclick={(e) => nav(e, 'Overview')}><Logo /><b>jellynfo</b></a>
        {#each groups as [h, l] (h)}<h2>{h}</h2>
          {#each l as p (p[0])}{@render item(p)}{/each}{/each}
        <div class="sbx">
          {#each PAGES.slice(11) as p (p[0])}{@render item(p)}{/each}
        </div>
        <div class="sf">
          {#if servers.length > 1}<label class="vh" for="sv">Server</label><select
              id="sv"
              value={S.srv}
              onchange={(e) => {
                set({ srv: +e.currentTarget.value });
                pickServer(S.srv);
                V.n++;
              }}
            >
              <option value={0}>All servers</option>{#each servers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
            </select>{/if}
          {#if !V.online}<strong><i class="dl no"></i>Reconnecting</strong>Jellynfo does not answer
          {:else if !servers.length}<strong><i class="dl no"></i>No server yet</strong>{#if isAdmin()}<a class="lk" href="settings/servers">
                Connect Jellyfin
              </a>{/if}
          {:else if off.length}<strong><i class="dl no"></i>{off[0].name} is offline</strong>{low(off[0].problem || 'It does not answer')}
          {:else}<strong><i class="dl"></i>Connected</strong>{servers.length > 1 ? `${servers.length} servers` : servers[0].name}{/if}
        </div>
      </nav>
      <main class="mn" bind:this={() => null, (el) => setMain(el)} onscroll={hideTip}>
        <div class="tb">
          <Search />
          <div class="ck"><b class="nu">{clock.t}</b>{clock.d}</div>
          <button
            type="button"
            class="ib"
            onclick={() => setTheme(isDark() ? 'light' : 'dark')}
            aria-label="Use the {fresh(isDark) ? 'light' : 'dark'} theme"
            title="{fresh(isDark) ? 'Light' : 'Dark'} theme"
          >
            <Icon n={fresh(isDark) ? 'sun' : 'moon'} s={19} />
          </button>
        </div>
        {#if page}
          {const Page = $derived(page)}
          <Page />
        {:else if later[S.screen]}
          {#await later[S.screen]()}<div class="pg wait"><p class="mu">One moment…</p></div>{:then x}{const Page = $derived(x.default)}<Page
            />{:catch}<div class="pg">
              <section class="cd emp">
                <h3>This page did not load</h3>
                <p class="mu">Jellynfo may have been updated a moment ago.</p>
                <button type="button" class="bt pr" onclick={() => location.reload()}>Load it again</button>
              </section>
            </div>{/await}
        {:else}<div class="pg"><section class="cd emp"><h3>{S.screen}</h3></section></div>{/if}
      </main>
    </div>
    <div class="bb">
      {#each PAGES.filter((p) => bottom.includes(p[0])) as [n, icon] (n)}<a
          href={href(n)}
          class={act === n ? 'on' : ''}
          onclick={(e) => nav(e, n)}
          aria-current={act === n ? 'page' : undefined}
        >
          <Icon n={icon} s={22} />{n === 'Live now' ? 'Live' : n}{#if n === 'Live now' && live}<i class="pu"></i>{/if}
        </a>{/each}
      <button
        type="button"
        class={S.more || !bottom.includes(act) ? 'on' : ''}
        onclick={() => set({ more: !S.more, pop: '' })}
        aria-expanded={S.more}
      >
        <Icon n="more" s={22} c="dots" />More
      </button>
    </div>
    {#if S.more}<div class="mo">
        {#each PAGES.filter((p) => !bottom.includes(p[0])) as p (p[0])}{@render item(p)}{/each}
        <p>
          <i class="dl {off.length || !servers.length || !V.online ? 'no' : ''}"></i><span>
            {!V.online
              ? 'Reconnecting'
              : off.length
                ? `${off[0].name} is offline`
                : servers.length
                  ? `Connected to ${servers.map((s) => s.name).join(', ')}`
                  : 'No server yet'}
          </span>
        </p>
      </div>{/if}
    {#if S.pop || S.more}<button type="button" class="veil" onclick={closeAll} aria-label="Close" tabindex="-1"></button>{/if}
    {#if S.sop}<button type="button" class="veil sv" onclick={closeAll} aria-label="Close search" tabindex="-1"></button>{/if}
    {#if S.tbl}<Drawer title={S.tbl.title} note={S.tbl.note} close={() => set({ tbl: null })}><Table tb={S.tbl} /></Drawer>{/if}
    {#if S.play}{#key S.play.join()}<PlayInfo />{/key}{/if}
  {:else if S.gate === 'signin'}<SignIn />
  {:else if S.gate === 'password'}<Password />
  {:else if S.gate === 'setup'}<Setup />
  {:else}
    <div class="gate">
      <div class="gc">
        <div class="lg"><Logo /><b>jellynfo</b></div>
        {#if S.gate === 'down'}<h1>Jellynfo does not answer</h1>
          <p class="mu" role="alert">It may still be starting. This page tries again by itself.</p>{:else}<p class="mu late">
            Opening…
          </p>{/if}
      </div>
    </div>
  {/if}
  {#if ASK.open}<Sure
      title="Is it still you?"
      text="This needs {ME.account?.local === false
        ? 'the password of your media server'
        : 'your password'}. After that, Jellynfo does not ask for 15 minutes."
      yes="Go on"
      secret
      calm
      run={async (password) => {
        await post('api/me/confirm', { password });
        answered(true);
      }}
      close={() => answered(false)}
    />{/if}
  <Tip />
  <div class="toast {V.note ? 'sh' : ''} {V.noteBad ? 'bad' : ''}" role="status">{V.note}</div>
</div>
