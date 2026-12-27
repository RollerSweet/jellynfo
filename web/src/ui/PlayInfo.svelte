<script lang="ts">
  // Everything Jellynfo knows about one play, or about a few songs played after each other.
  import { get, post } from '../lib/api';
  import { isAdmin, reloadNow, S, say, set, V } from '../lib/app.svelte';
  import { pv } from '../lib/charts';
  import { cday, fd, hm, upTo } from '../lib/clock';
  import { fullName, libOf, METH, SES, type Play } from '../lib/model';
  import { stopTx } from '../lib/query';
  import { dur, pl } from '../lib/words';
  import { whyOf } from '../lib/why';
  import { path, sound } from '../views/live';
  import Av from './Av.svelte';
  import Drawer from './Drawer.svelte';
  import Icon from './Icon.svelte';
  import Open from './Open.svelte';
  import Po from './Po.svelte';
  import Sure from './Sure.svelte';

  const close = () => set({ play: null });
  const list = $derived((void V.n, (S.play as number[]).map((i) => SES.find((s) => s.id === i)).filter(Boolean) as Play[]));
  let at = $state(0);
  const s = $derived(list[Math.min(at, list.length - 1)]);
  let more = $state.raw<any>(null),
    bad = $state(''),
    ask = $state(false),
    place = $state(''),
    maxmind = $state(false);
  $effect(() => {
    const id = s?.id;
    more = null;
    bad = place = '';
    maxmind = false;
    if (!id || s.live) return;
    get('api/play/' + id)
      .then((x) => s.id === id && (more = x))
      .catch((e) => (bad = e.message));
  });
  const x = $derived(s?.live ? s.L!.stream || {} : more?.stream || {});
  const p = $derived(s ? path(s, x) : null);
  const ip = $derived(s?.live ? s.L!.ip : more?.ip);
  const SOURCE: Record<string, string> = {
    live: 'Seen live by Jellynfo',
    jellystat: 'Imported from Jellystat',
    plugin: 'Imported from the Playback Reporting plugin',
  };
  const lines = $derived.by(() => {
    if (!s) return [];
    const o: [string, string][] = [],
      add = (k: string, v?: any) => v && o.push([k, String(v)]),
      to = x.to || {};
    add('Watched', dur(s.min));
    if (more?.paused > 60) add('Paused for', dur(more.paused / 60));
    if (more?.runtime) add('Length', dur(more.runtime / 60));
    add('Result', stopTx(s) + (s.again ? ', seen before' : ''));
    add('Playback', METH[s.m]);
    add('Where', s.net ? 'Away from home' : 'At home');
    add('App', s.D.app);
    add('Library', libOf(s.T.lib)?.name || more?.library);
    add('Sound', [x.language, sound(x.channels)].filter(Boolean).join(', '));
    add('Subtitles', x.subtitle);
    add('Version', x.version);
    add('File type', x.container?.toUpperCase());
    if (s.m === 2)
      add(
        'Converted by',
        to.hardware && !/^none$/i.test(to.hardware)
          ? `Graphics chip (${to.hardware.toUpperCase()})`
          : to.video || to.audio
            ? 'Processor'
            : '',
      );
    add('Recorded', SOURCE[more?.source] || (more?.source ? 'Imported' : ''));
    return o;
  });
  const why = $derived(s?.m === 2 ? ((s.live ? s.L!.reasons : more?.reasons) || []).map(whyOf) : []);
  async function where() {
    place = 'Looking it up…';
    try {
      const g = await get('api/geo/' + encodeURIComponent(ip!));
      place = [g.city, g.region, g.country].filter(Boolean).join(', ') || 'Nothing is known about this address';
      if (g.network) place += ` (${g.network})`;
      maxmind = !g.home;
    } catch (e) {
      place = e.message;
    }
  }
  async function drop() {
    await post('api/plays/delete', { ids: [s.id] });
    const n = list.length;
    if (n < 2) close();
    await reloadNow();
    say('Play deleted');
  }
</script>

{#if s}
  <Drawer title={s.live ? 'Playing now' : 'One play'} note="{fd(cday(s.st), 1)}, {upTo(hm(s.st), s.live ? 'now' : hm(s.end))}" {close}>
    {#if list.length > 1}<div class="cps sm">
        {#each [...list].reverse() as y (y.id)}<button
            type="button"
            class="cp {y === s ? 'on' : ''}"
            onclick={() => (at = list.indexOf(y))}
          >
            {y.nm || fullName(y)}
          </button>{/each}
      </div>{/if}
    <div class="pih">
      <a href="title/{s.T.i}"><Po t={s.T} w={240} /></a>
      <div class="el">
        <a class="tl" href="title/{s.T.i}"><b>{fullName(s)}</b></a>
        <p class="mu">{[s.nm && fullName(s) !== s.nm ? s.nm : '', s.k === 'music' ? s.T.n : ''].filter(Boolean).join(', ')}</p>
        <a class="wp" href="person/{s.P.i}"><Av p={pv(s.P)} c="s" />{s.P.n}</a> <span class="mu">on {s.D.n}</span>
      </div>
    </div>
    {#if p && (p.rIn || x.video || x.audio)}<div class="fpw">
        <div class="path">
          <span><small>File</small><b>{p.from}</b><small class="nu">{[p.fromS, p.rIn].filter(Boolean).join(', ')}</small></span><em
            class={s.m === 2 ? 'wa' : ''}
          >
            <Icon n={s.m === 2 ? 'alert' : 'go'} s={17} />{s.m === 2 ? 'Transcoded' : s.m === 1 ? 'Repacked' : 'Sent as it is'}
          </em><span><small>Arrived as</small><b>{p.out}</b><small class="nu">{[p.outS, p.rOut].filter(Boolean).join(', ')}</small></span>
        </div>
      </div>{/if}
    {#each why as w (w[1])}<p class="wy">
        <b>{w[1]}</b>{#if w[2]}<br />{w[2]}{/if}
      </p>{/each}
    <dl class="kv one">
      {#each lines as l (l[0])}<div>
          <dt>{l[0]}</dt>
          <dd>{l[1]}</dd>
        </div>{/each}
      {#if ip}<div>
          <dt>Address</dt>
          <dd>
            {ip}{#if s.net}{#if place}<small class="d2">{place}</small>{#if maxmind}<small class="d2"
                  >Roughly. Includes GeoLite Data created by MaxMind, available from <a
                    class="lk"
                    href="https://www.maxmind.com"
                    target="_blank"
                    rel="noreferrer">maxmind.com</a
                  ></small
                >{/if}{:else}<button type="button" class="lk" onclick={where}>
                  Where is that?
                </button>{/if}{/if}
          </dd>
        </div>{/if}
    </dl>
    {#if bad}<p class="err">{bad}</p>{/if}
    <div class="acts l">
      <Open id={s.e || s.T.i} sv={s.T.sv} text name={fullName(s)} /><a class="bt" href="title/{s.T.i}">
        History of this title
      </a>{#if isAdmin() && !s.live}<button type="button" class="bt" onclick={() => (ask = true)}>Delete</button>{/if}
    </div>
  </Drawer>
  {#if ask}<Sure
      title="Delete this play?"
      text="{fullName(s)} by {s.P.n} disappears from the history and the charts. Nothing changes on your media server."
      yes="Delete"
      run={drop}
      close={() => (ask = false)}
    />{/if}
{:else}
  <Drawer title="This play is gone" {close}><p class="mu">It was deleted, or joined with another {pl(1, 'play').slice(2)}.</p></Drawer>
{/if}
