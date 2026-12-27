<script lang="ts">
  // The first run: connect a server, bring the old history, done.
  import { get, put } from '../lib/api';
  import { boot, reloadNow, V } from '../lib/app.svelte';
  import { SES, SRV, TIT, PEO } from '../lib/model';
  import { untilDone } from '../lib/tasks';
  import { num, pl } from '../lib/words';
  import Connect from '../settings/Connect.svelte';
  import Jellystat from '../settings/Jellystat.svelte';
  import Icon from '../ui/Icon.svelte';
  import Logo from '../ui/Logo.svelte';

  let step = $state(SRV.length ? 2 : 1),
    server = $state(SRV[0]?.id || 0),
    reading = $state(false),
    at = $state(0),
    bad = $state(''),
    busy = $state(false);
  const have = $derived((void V.n, { titles: TIT.length, people: PEO.length, plays: SES.length }));
  async function read() {
    reading = true;
    try {
      const r = await untilDone('sync', (p) => (at = p));
      if (r?.status === 'failed') bad = r.summary;
      await reloadNow();
    } catch (e) {
      bad = e.message;
    }
    reading = false;
  }
  function connected(id: number) {
    server = id;
    step = 2;
    read();
  }
  if (SRV.length && !TIT.length) read();
  /* places where the weekend is Friday and Saturday; browsers there are often set to American English */
  const FRIDAY =
    /^(Asia\/(Jerusalem|Tel_Aviv|Riyadh|Kuwait|Qatar|Bahrain|Amman|Baghdad|Muscat|Damascus|Aden)|Africa\/(Cairo|Algiers|Tripoli|Khartoum))$/;
  async function finish() {
    busy = true;
    try {
      const x = await get('api/settings'),
        zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
      /* the clock of this browser is a better guess than the one of a container */
      const local = new Intl.Locale(navigator.language) as any,
        week = local.getWeekInfo?.() || local.weekInfo;
      const at = x.timeZone === 'UTC' ? zone : x.timeZone;
      await put('api/settings', {
        ...x,
        setUp: true,
        timeZone: at,
        ...(week ? { weekStart: week.firstDay % 7, weekend: week.weekend[0] % 7 } : {}),
        ...(FRIDAY.test(at) ? { weekStart: 0, weekend: 5 } : {}),
        clock24: new Intl.DateTimeFormat(navigator.language, { hour: 'numeric' }).resolvedOptions().hourCycle?.startsWith('h2') ?? true,
      });
      await boot();
    } catch (e) {
      bad = e.message;
      busy = false;
    }
  }
</script>

<div class="gate">
  <div class="gc wide">
    <div class="lg"><Logo /><b>jellynfo</b></div>
    <ol class="stp" aria-label="Steps">
      {#each ['Connect', 'Bring your history', 'Done'] as s, i (s)}<li
          class={step === i + 1 ? 'on' : step > i + 1 ? 'ok' : ''}
          aria-current={step === i + 1 ? 'step' : undefined}
        >
          {#if step > i + 1}<Icon n="check" s={14} />{:else}<i>{i + 1}</i>{/if}{s}
        </li>{/each}
    </ol>
    {#if step === 1}
      <h1>Connect your server</h1>
      <p class="mu">Jellynfo reads your libraries, people and what is playing. It never changes anything on the server.</p>
      <Connect done={connected} />
      <button type="button" class="lk skp" onclick={finish} disabled={busy}>Skip this, I will connect later</button>
    {:else if step === 2}
      <h1>Bring your history</h1>
      {#if reading}<p class="mu">
          <i class="pu"></i> Reading your library{at ? `, ${Math.round(at * 100)}%` : ''}. You can go on meanwhile.
        </p>
      {:else}<p class="mu">
          Connected. {have.titles ? `Jellynfo found ${pl(have.titles, 'title')} and ${pl(have.people, 'person', 'people')}.` : ''} If you used
          Jellystat until now, its history can come along.
        </p>{/if}
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      <Jellystat {server} done={() => (step = 3)} />
      <button type="button" class="lk skp" onclick={() => (step = 3)}>I don't have Jellystat</button>
    {:else}
      <h1>All set</h1>
      <p class="mu">
        {have.plays ? `${num(have.plays)} plays are in.` : 'From now on, every play is recorded.'}
        {reading
          ? 'The library is still being read; new titles appear by themselves.'
          : `Titles that were watched before show when they were last played, as your server remembers it.`}
      </p>
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      <div class="acts">
        <button type="button" class="bt pr xl" onclick={finish} disabled={busy}>{busy ? 'One moment…' : 'Open Jellynfo'}</button>
      </div>
    {/if}
  </div>
</div>
