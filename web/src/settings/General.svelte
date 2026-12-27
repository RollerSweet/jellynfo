<script lang="ts">
  // Time, what counts as a play, the home network, and address lookup.
  import { put } from '../lib/api';
  import { reloadNow, say } from '../lib/app.svelte';
  import { loader } from '../lib/load.svelte';
  import Switch from '../ui/Switch.svelte';

  const list = loader('api/settings');
  let x = $state<any>(null),
    first = $state(''),
    home = $state(''),
    geoKey = $state(''),
    busy = $state(false),
    bad = $state('');
  const pack = () => JSON.stringify([x, home, geoKey]);
  const take = (v: any) => {
    x = { ...v };
    home = v.homeRanges.join('\n');
    geoKey = '';
    first = pack();
  };
  $effect(() => {
    if (list.v && !x) take(list.v);
  });
  const dirty = $derived(!!x && pack() !== first);
  const zones = (() => {
    const l = (Intl as any).supportedValuesOf?.('timeZone') || [];
    return ['UTC', ...l.filter((z: string) => z !== 'UTC')];
  })();
  const zoneTime = $derived.by(() => {
    try {
      return x ? new Intl.DateTimeFormat('en-GB', { timeZone: x.timeZone, hour: '2-digit', minute: '2-digit' }).format() : '';
    } catch {
      return '';
    }
  });
  async function save(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    try {
      const v = await put('api/settings', { ...x, homeRanges: home.split(/[\s,]+/).filter(Boolean), ...(geoKey ? { geoKey } : {}) });
      take(v);
      await Promise.all([list.again(), reloadNow()]);
      say('Saved');
    } catch (e) {
      bad = e.message;
    }
    busy = false;
  }
  const hour = (h: number) => (x.clock24 ? String(h).padStart(2, '0') + ':00' : `${h % 12 || 12} ${h < 12 ? 'AM' : 'PM'}`);
</script>

{#if x}
  <form class="stk" onsubmit={save}>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>Time</h3>
          <p>Used for every day, chart and schedule</p>
        </div>
      </div>
      <div class="fg">
        <label class="fi">
          <span>Time zone</span><select bind:value={x.timeZone}>
            {#if !zones.includes(x.timeZone)}<option>{x.timeZone}</option>{/if}{#each zones as z (z)}<option>{z}</option>{/each}
          </select><small>It is {zoneTime} there now.</small>
        </label>
        <label class="fi">
          <span>A new day starts at</span><select bind:value={x.dayStart}>
            {#each Array.from({ length: 13 }, (_, i) => i) as h (h)}<option value={h}>{hour(h)}</option>{/each}
          </select><small>A film that ends at 1 at night then still belongs to the evening before.</small>
        </label>
        <label class="fi">
          <span>Week starts on</span><select bind:value={x.weekStart}>
            <option value={1}>Monday</option><option value={0}>Sunday</option><option value={6}>Saturday</option>
          </select>
        </label>
        <label class="fi">
          <span>Weekend</span><select bind:value={x.weekend}>
            <option value={6}>Saturday and Sunday</option><option value={5}>Friday and Saturday</option><option value={4}>
              Thursday and Friday
            </option>
          </select>
        </label>
        <label class="fi">
          <span>Clock</span><select value={x.clock24 ? '24' : '12'} onchange={(e) => (x.clock24 = e.currentTarget.value === '24')}>
            <option value="24">20:30</option><option value="12">8:30 PM</option>
          </select>
        </label>
      </div>
    </section>
    <section class="cd">
      <div class="hd"><div><h3>What counts as a play</h3></div></div>
      <div class="fg">
        <label class="fi">
          <span>Finished at</span><span class="unt">
            <input type="number" min="50" max="100" bind:value={x.finishedPct} required /><b>%</b>
          </span><small>Jellyfin itself uses 90%. A change is applied to the whole history.</small>
        </label>
        <label class="fi">
          <span>Ignore plays shorter than</span><span class="unt">
            <input type="number" min="0" max="3600" bind:value={x.minSeconds} required /><b>seconds</b>
          </span>
        </label>
        <label class="fi">
          <span>Coming back within</span><span class="unt">
            <input type="number" min="0" max="48" step="0.5" bind:value={x.mergeHours} required /><b>hours</b>
          </span><small>continues the same play instead of starting a new one.</small>
        </label>
        <label class="fi">
          <span>Look for streams every</span><span class="unt">
            <input type="number" min="1" max="60" bind:value={x.pollActive} required /><b>seconds</b>
          </span><small>while something is playing.</small>
        </label>
        <label class="fi">
          <span>And when nothing plays, every</span><span class="unt">
            <input type="number" min="1" max="300" bind:value={x.pollIdle} required /><b>seconds</b>
          </span>
        </label>
      </div>
    </section>
    <section class="cd">
      <div class="hd">
        <div>
          <h3>At home or away</h3>
          <p>Private addresses such as 10.0.0.20 always count as home</p>
        </div>
      </div>
      <div class="fg">
        <label class="fi">
          <span>Other addresses that are home <em>optional</em></span><textarea
            rows="3"
            bind:value={home}
            placeholder="203.0.113.7"
            spellcheck="false"></textarea><small>One per line. Useful when your TV reaches the server through your public address.</small>
        </label>
        <div class="fm">
          <label class="fi">
            <span>MaxMind account number <em>optional</em></span><input
              type="text"
              bind:value={x.geoAccount}
              inputmode="numeric"
              autocomplete="off"
            /><small>
              With a free GeoLite account you can look up the city and network of an address. The address is sent to MaxMind only when you
              press the button.
            </small>
          </label>
          <label class="fi">
            <span>Licence key</span><input
              type="password"
              bind:value={geoKey}
              autocomplete="off"
              placeholder={x.geoReady ? 'Stored, encrypted' : ''}
            />
          </label>
        </div>
      </div>
    </section>
    <section class="cd">
      <div class="hd"><div><h3>Jellynfo itself</h3></div></div>
      <div class="fg">
        <label class="fi">
          <span>Address of Jellynfo <em>optional</em></span><input
            type="text"
            bind:value={x.publicUrl}
            placeholder={location.origin}
            inputmode="url"
            autocapitalize="off"
            spellcheck="false"
          /><small>So that alerts can link back to a title or a person.</small>
        </label>
        <label class="fi">
          <span>Sign out after</span><span class="unt">
            <input type="number" min="1" max="365" bind:value={x.sessionDays} required /><b>days without use</b>
          </span>
        </label>
        {#if x.canCheckUpdates}<Switch
            on={x.updateCheck}
            set={(v) => (x.updateCheck = v)}
            name="Look for new versions once a day"
            note="Asks GitHub. Nothing about you or your library is sent."
          />{/if}
      </div>
    </section>
    {#if dirty || bad}<div class="sav">
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          <button
            type="button"
            class="bt"
            onclick={() => {
              bad = '';
              take(list.v);
            }}
          >
            Undo
          </button><button type="submit" class="bt pr" disabled={busy}>{busy ? 'Saving…' : 'Save'}</button>
        </div>
      </div>{/if}
  </form>
{:else}<p class="mu late">{list.bad || 'One moment…'}</p>{/if}
