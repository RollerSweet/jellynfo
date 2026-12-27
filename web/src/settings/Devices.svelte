<script lang="ts">
  // Names people recognise, instead of "SM-X700".
  import { patch } from '../lib/api';
  import { fresh, reloadNow } from '../lib/app.svelte';
  import { ago } from '../lib/clock';
  import { SHAPE } from '../lib/icons';
  import { act } from '../lib/load.svelte';
  import { DEVS, SES } from '../lib/model';
  import { cap, num, pl } from '../lib/words';
  import Icon from '../ui/Icon.svelte';

  const KINDS: [string, string][] = [
    ['tv', 'TV'],
    ['phone', 'Phone'],
    ['tablet', 'Tablet'],
    ['laptop', 'Computer'],
    ['speaker', 'Speaker'],
  ];
  const list = $derived(
    fresh(() => {
      const n = new Map<number, { c: number; last: string }>();
      for (const s of SES) {
        const x = n.get(s.dv);
        if (x) x.c++;
        else n.set(s.dv, { c: 1, last: s.live ? `${s.P.n} now` : `${s.P.n} ${ago(s.end)}` });
      }
      return DEVS.map((d) => ({ ...d, c: n.get(d.i)?.c || 0, last: n.get(d.i)?.last || '' })).sort((a, b) => b.c - a.c);
    }),
  );
  let q = $state(''),
    most = $state(40);
  const shown = $derived(list.filter((d) => !q || (d.n + ' ' + d.app).toLowerCase().includes(q.toLowerCase())));
  const save = (d: any, o: any) =>
    act(async () => {
      await patch('api/devices/' + d.i, { name: d.n, shape: d.shape, ...o });
      await reloadNow();
    }, 'Saved');
</script>

<section class="cd">
  <div class="hd">
    <div>
      <h3>Devices</h3>
      <p>{pl(list.length, 'device')}, most used first. Clear a name to get the original one back.</p>
    </div>
  </div>
  {#if list.length > 12}<label class="fi">
      <span class="vh">Find a device</span><input type="search" bind:value={q} placeholder="Find a device" />
    </label>{/if}
  <ul class="rws dvs">
    {#each shown.slice(0, most) as d (d.i)}<li>
        <span class="ico"><Icon d={SHAPE[d.shape]} s={19} /></span><label class="fi">
          <span class="vh">Name of {d.n}</span><input
            type="text"
            value={d.n}
            maxlength="80"
            onchange={(e) => save(d, { name: e.currentTarget.value.trim() })}
          />
        </label><label class="fi">
          <span class="vh">Kind of device</span><select value={d.shape} onchange={(e) => save(d, { shape: e.currentTarget.value })}>
            {#each KINDS as [k, n] (k)}<option value={k}>{n}</option>{/each}
          </select>
        </label><small>{d.app}<i>, </i><br />{d.c ? `${num(d.c)} plays, ${d.last}` : cap('never used')}</small>
      </li>{/each}
  </ul>
  {#if !shown.length}<p class="mu">{list.length ? 'No device has this name.' : 'Devices appear here after the first play.'}</p>{/if}
  {#if shown.length > most}<button type="button" class="bt mt" onclick={() => (most += 40)}>Show more</button>{/if}
</section>
