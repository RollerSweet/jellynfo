<script lang="ts">
  // Who and what is counted.
  import { del, patch } from '../lib/api';
  import { fresh, reloadNow, say, V } from '../lib/app.svelte';
  import { ME, personOf, SRV, titlesGone, TIT, type Library } from '../lib/model';
  import { act } from '../lib/load.svelte';
  import { gb, pl, sum } from '../lib/words';
  import { pv } from '../lib/charts';
  import Av from '../ui/Av.svelte';
  import Icon from '../ui/Icon.svelte';
  import Sure from '../ui/Sure.svelte';

  const people = $derived(fresh(() => ME.people.map((p: any) => ({ ...p })) as any[]));
  const libs = $derived(
    fresh(
      () =>
        ME.libraries.map((l: Library) => ({ ...l, t: TIT.filter((t) => t.lib === l.id), gone: titlesGone(l.id) })) as (Library & {
          t: any[];
          gone: number;
        })[],
    ),
  );
  const many = $derived(fresh(() => SRV.length > 1));
  const sv = (i: number) => (many ? SRV.find((s) => s.id === i)?.name || '' : '');
  let clear = $state<any>(null),
    plays = $state(false);
  const track = (kind: 'people' | 'libraries', x: any, on: boolean) =>
    act(
      async () => {
        await patch(`api/${kind}/${x.id}`, { tracked: on });
        await reloadNow();
      },
      `${x.name} is ${on ? 'counted again' : 'no longer counted'}`,
    );
  const face = (p: any) => (void V.n, personOf(p.id) ? pv(personOf(p.id)!) : null);
</script>

<section class="cd">
  <div class="hd">
    <div>
      <h3>People</h3>
      <p>
        Switch someone off and nothing they watch is recorded or shown from then on. What is stored already comes back when you switch them
        on again.
      </p>
    </div>
  </div>
  <ul class="rws">
    {#each people as p (p.id)}{const f = $derived(face(p))}
      <li class={p.tracked ? '' : 'off'}>
        {#if f}<Av p={f} />{:else}<span class="ico"><Icon n="user" s={17} /></span>{/if}<span class="el">
          <b class="el">{p.name}</b><small class="el">
            {[p.admin ? 'Administrator' : '', p.removed ? 'No longer on the server' : '', sv(p.server)].filter(Boolean).join(', ')}
          </small>
        </span><label class="sw one">
          <input
            type="checkbox"
            checked={p.tracked}
            onchange={(e) => track('people', p, e.currentTarget.checked)}
            aria-label="Count {p.name}"
          /><span></span>
        </label>
      </li>{/each}
  </ul>
  {#if !people.length}<p class="mu">No one yet. People appear once a server is connected.</p>{/if}
</section>
<section class="cd">
  <div class="hd">
    <div>
      <h3>Libraries</h3>
      <p>Leave out a library, such as home videos, and it disappears from every page.</p>
    </div>
  </div>
  <ul class="rws">
    {#each libs as l (l.id)}<li class={l.tracked && !l.removed ? '' : 'off'}>
        <span class="ico"><Icon n={l.kind === 'movies' ? 'film' : 'library'} s={17} /></span><span class="el">
          <b class="el">{l.name}</b><small class="el">
            {[
              l.removed
                ? 'No longer on the server'
                : l.t.length
                  ? `${pl(l.t.length, 'title')}, ${gb(sum(l.t, (t) => t.gb))}`
                  : l.tracked
                    ? 'Empty'
                    : 'Not counted',
              l.gone ? `${pl(l.gone, 'deleted title')} remembered` : '',
              sv(l.server),
            ]
              .filter(Boolean)
              .join(', ')}
          </small>
        </span>{#if l.gone || l.removed}<button
            type="button"
            class="cp"
            onclick={() => {
              plays = false;
              clear = l;
            }}
          >
            Forget {l.removed ? 'it' : 'deleted titles'}
          </button>{/if}{#if !l.removed}<label class="sw one">
            <input
              type="checkbox"
              checked={l.tracked}
              onchange={(e) => track('libraries', l, e.currentTarget.checked)}
              aria-label="Count {l.name}"
            /><span></span>
          </label>{/if}
      </li>{/each}
  </ul>
  {#if !libs.length}<p class="mu">No libraries yet.</p>{/if}
</section>

{#if clear}{const l = $derived(clear)}<Sure
    title={l.removed ? `Forget ${l.name}?` : `Forget deleted titles in ${l.name}?`}
    text="Jellynfo removes the details and pictures of {pl(
      l.gone,
      'title',
    )} that no longer exist on the server. Who watched them, and when, stays in the history unless you choose otherwise."
    yes="Forget"
    run={async () => {
      await del(`api/libraries/${l.id}${plays ? '?plays=1' : ''}`);
      await reloadNow();
      say('Done');
    }}
    close={() => (clear = null)}
  >
    <label class="sw">
      <input type="checkbox" bind:checked={plays} /><span></span><em>
        Delete their plays as well<small>This changes past totals and can't be undone.</small>
      </em>
    </label>
  </Sure>{/if}
