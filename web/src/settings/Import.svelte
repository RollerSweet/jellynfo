<script lang="ts">
  // Older history: from Jellystat, from the Playback Reporting plugin, and plays that lost their title.
  import { get, post } from '../lib/api';
  import { fresh, reloadNow, say } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import { SRV } from '../lib/model';
  import { untilDone } from '../lib/tasks';
  import { cap, pl } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import Jellystat from './Jellystat.svelte';

  const servers = $derived(fresh(() => SRV.map((s) => ({ id: s.id, name: s.name }))));
  let server = $state(0);
  const at = $derived(server || servers[0]?.id || 0);
  let busy = $state(false),
    bad = $state(''),
    good = $state('');
  async function plugin() {
    if (busy) return;
    busy = true;
    bad = good = '';
    try {
      await post('api/tasks/plugin/run');
      const r = await untilDone('plugin', () => {});
      if (r.status === 'done') good = r.summary || 'Nothing new';
      else bad = r.summary;
      await reloadNow();
    } catch (e) {
      bad = e.message;
    }
    busy = false;
    lost.again();
  }
  interface Lost {
    item: number;
    name: string;
    top: string;
    kind: string;
    season: number | null;
    episode: number | null;
    plays: number;
    last: number;
    suggestion: { id: number; name: string; year: number } | null;
  }
  const lost = loader<Lost[]>('api/plays/unlinked');
  let open = $state(-1),
    q = $state(''),
    hits = $state.raw<any[]>([]),
    wait = 0;
  const full = (x: Lost) =>
    (x.kind === 'show'
      ? [x.top, x.season != null ? `S${x.season} E${x.episode ?? '?'}` : '', x.name !== x.top ? x.name : ''].filter(Boolean).join(' ')
      : x.top && x.top !== x.name
        ? `${x.name}, ${x.top}`
        : x.name) || 'Unknown title';
  const link = (x: Lost, to: number) =>
    act(async () => {
      const r = await post('api/plays/relink', { from: x.item, name: x.name, top: x.top, to });
      open = -1;
      await Promise.all([lost.again(), reloadNow()]);
      say(`${pl(r.plays, 'play')} linked`);
    });
  const sure = $derived((lost.v || []).filter((x) => x.suggestion));
  const all = () =>
    act(async () => {
      let n = 0;
      for (const x of sure) n += (await post('api/plays/relink', { from: x.item, name: x.name, top: x.top, to: x.suggestion!.id })).plays;
      await Promise.all([lost.again(), reloadNow()]);
      say(`${pl(n, 'play')} linked`);
    });
  function find(e: Event & { currentTarget: HTMLInputElement }) {
    q = e.currentTarget.value;
    clearTimeout(wait);
    wait = window.setTimeout(async () => {
      if (q.trim().length < 2) return void (hits = []);
      try {
        hits = await get('api/find/playable?q=' + encodeURIComponent(q.trim()));
      } catch {
        hits = [];
      }
    }, 220);
  }
</script>

{#if servers.length > 1}<label class="fi nar">
    <span>This history belongs to</span><select value={at} onchange={(e) => (server = +e.currentTarget.value)}>
      {#each servers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
    </select>
  </label>{/if}
<section class="cd">
  <div class="hd">
    <div>
      <h3>From Jellystat</h3>
      <p>
        Brings over every play with its person, device and stream. Doing it twice does no harm: plays that are here already are skipped.
      </p>
    </div>
  </div>
  {#if servers.length}<div class="nar"><Jellystat server={at} done={() => lost.again()} /></div>{:else}<p class="mu">
      Connect your server first, so that the plays can be matched with your library.
    </p>{/if}
</section>
<section class="cd">
  <div class="hd">
    <div>
      <h3>From the Playback Reporting plugin</h3>
      <p>
        If the plugin is installed on your Jellyfin or Emby server, Jellynfo can read what it recorded. It can also do this on a schedule,
        under Tasks.
      </p>
    </div>
  </div>
  {#if good}<p class="good" role="status">{good}</p>{/if}{#if bad}<p class="err" role="alert">{bad}</p>{/if}
  <div class="acts l">
    <button type="button" class="bt" onclick={plugin} disabled={busy || !servers.length}>{busy ? 'Reading…' : 'Read it now'}</button>
  </div>
</section>
<section class="cd">
  <div class="hd">
    <div>
      <h3>Plays without a title</h3>
      <p>
        Movies and episodes that were watched and are no longer in the library, or were replaced by another file. Link them, so that the
        history of a title stays in one place.
      </p>
    </div>
    {#if sure.length > 1}<button type="button" class="cp" onclick={all}>Link all {sure.length} suggestions</button>{/if}
  </div>
  {#if lost.v && !lost.v.length}<p class="mu">Every play belongs to a title.</p>{/if}
  <ul class="rws lnk">
    {#each (lost.v || []).slice(0, 100) as x, i (x.item + '|' + x.top + '|' + x.name)}<li>
        <span class="el"><b class="el">{full(x)}</b><small class="el">{pl(x.plays, 'play')}, last {ago(wall(x.last))}</small></span>
        {#if open === i}<div class="lkf">
            <label class="fi">
              <span class="vh">Find the title</span><input type="text" value={q} oninput={find} placeholder="A name, or Dark S1 E3" />
            </label>{#each hits as h (h.id)}<button type="button" class="bt" onclick={() => link(x, h.id)}>
                {h.type === 'episode'
                  ? `${h.top} S${h.s} E${h.e} ${h.name}`
                  : h.top
                    ? `${h.name}, ${h.top}`
                    : `${h.name}${h.year ? ` (${h.year})` : ''}`}
              </button>{/each}{#if q.trim().length > 1 && !hits.length}<p class="mu">Nothing found.</p>{/if}
          </div>
        {:else}{#if x.suggestion}<button type="button" class="cp" onclick={() => link(x, x.suggestion!.id)}>
              <Icon n="check" s={15} />{x.kind === 'show'
                ? cap(x.suggestion.name)
                : `${x.suggestion.name}${x.suggestion.year ? ` (${x.suggestion.year})` : ''}`}
            </button>{/if}<button
            type="button"
            class="cp"
            onclick={() => {
              open = i;
              q = '';
              hits = [];
            }}
          >
            Choose…
          </button>{/if}
      </li>{/each}
  </ul>
</section>
