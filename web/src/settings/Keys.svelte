<script lang="ts">
  // Keys for other programs that want to read from Jellynfo.
  import { del, post, url } from '../lib/api';
  import { say, V } from '../lib/app.svelte';
  import { ago, cday, fd, wall } from '../lib/clock';
  import { copy, loader } from '../lib/load.svelte';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  import Sure from '../ui/Sure.svelte';

  interface Key {
    id: number;
    name: string;
    hint: string;
    role: string;
    by: string;
    works: boolean;
    created: number;
    used: number | null;
    expires: number | null;
  }
  const list = loader<Key[]>('api/keys');
  let name = $state(''),
    role = $state('viewer'),
    days = $state(0),
    adding = $state(false),
    made = $state(''),
    bad = $state(''),
    drop = $state<Key | null>(null);
  async function add(e: Event) {
    e.preventDefault();
    bad = '';
    try {
      made = (await post('api/keys', { name, role, days })).key;
      adding = false;
      name = '';
      await list.again();
    } catch (x) {
      bad = x.message;
    }
  }
  const at = (s: number) => (void V.n, fd(cday(wall(s)), true));
  const CALLS: [string, string][] = [
    ['GET /api/v1/live', 'Everything that is playing now'],
    ['GET /api/v1/summary?days=30', 'Totals of a period: plays, hours, people, top titles'],
    ['GET /api/v1/history?limit=50', 'Plays, newest first. Narrow it down with person, title, kind, method, days, from, to and offset'],
    ['GET /api/v1/titles?sort=last', 'Titles with their last play, plays and size. Sort by last, added, plays, size or name'],
    ['GET /api/v1/people', 'People with plays, hours and when they were last seen'],
    ['GET /api/v1/libraries', 'Libraries with their size'],
    ['POST /api/v1/tasks/sync', 'Starts a task: sync, quick, plugin or backup. Needs a key that may start tasks'],
  ];
  const example = `curl -H "X-Api-Key: jnf_…" ${new URL(url('api/v1/summary?days=7'), location.origin)}`;
</script>

{#if made}<section class="cd">
    <div class="hd">
      <div>
        <h3>Your new key</h3>
        <p>Copy it now. It is not shown again.</p>
      </div>
    </div>
    <div class="cpy"><code>{made}</code><button type="button" class="bt pr" onclick={() => copy(made)}>Copy</button></div>
    <div class="acts l"><button type="button" class="bt" onclick={() => (made = '')}>I have it</button></div>
  </section>{/if}
<section class="cd">
  <div class="hd">
    <div>
      <h3>API keys</h3>
      <p>
        For dashboards such as Homepage or Home Assistant, and for your own scripts. A key works as long as the administrator who made it.
      </p>
    </div>
  </div>
  <ul class="rws">
    {#each list.v || [] as k (k.id)}<li>
        <span class="ico"><Icon n="key" s={18} /></span><span class="el">
          <b class="el">{k.name}</b><small class="el">
            <code>{k.hint}…</code>
            {k.role === 'admin' ? 'May start tasks' : 'Read only'}, made by {k.by} on {at(k.created)}{k.expires
              ? `, valid until ${at(k.expires)}`
              : ''}
          </small>{#if !k.works}<small class="err">Stopped, because {k.by} is no administrator now</small>{/if}
        </span><small>{k.used ? `Used ${ago(wall(k.used))}` : 'Never used'}</small><button
          type="button"
          class="ib"
          onclick={() => (drop = k)}
          aria-label="Delete {k.name}"
          title="Delete"
        >
          <Icon n="trash" s={17} />
        </button>
      </li>{/each}
  </ul>
  {#if list.v && !list.v.length && !adding}<p class="mu">No keys yet.</p>{/if}
  {#if adding}<form class="fm nar mt" onsubmit={add}>
      <label class="fi">
        <span>What is it for?</span><input type="text" bind:value={name} maxlength="80" placeholder="Homepage" required {@attach focusIt} />
      </label>
      <label class="fi">
        <span>It may</span><select bind:value={role}>
          <option value="viewer">Read everything</option><option value="admin">Read everything and start tasks</option>
        </select>
      </label>
      <label class="fi">
        <span>Valid</span><select bind:value={days}>
          <option value={0}>Until I delete it</option><option value={30}>For 30 days</option><option value={90}>For 90 days</option><option
            value={365}
          >
            For a year
          </option>
        </select>
      </label>
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      <div class="acts">
        <button type="button" class="bt" onclick={() => (adding = false)}>Cancel</button><button type="submit" class="bt pr">
          Make the key
        </button>
      </div>
    </form>
  {:else}<div class="acts l">
      <button
        type="button"
        class="bt"
        onclick={() => {
          made = '';
          adding = true;
        }}
      >
        <Icon n="plus" s={17} />New key
      </button>
    </div>{/if}
</section>
<section class="cd">
  <div class="hd">
    <div>
      <h3>How to use it</h3>
      <p>Every answer is JSON. Send the key in the header <code>X-Api-Key</code>, or as a Bearer token.</p>
    </div>
  </div>
  <div class="cpy"><code>{example}</code><button type="button" class="bt" onclick={() => copy(example)}>Copy</button></div>
  <dl class="api">
    {#each CALLS as [c, t] (c)}<div>
        <dt><code>{c}</code></dt>
        <dd>{t}</dd>
      </div>{/each}
  </dl>
</section>
{#if drop}{const k = $derived(drop)}<Sure
    title="Delete {k.name}?"
    text="Programs that use this key stop working at once."
    yes="Delete"
    run={async () => {
      await del('api/keys/' + k.id);
      await list.again();
      say('Deleted');
    }}
    close={() => (drop = null)}
  />{/if}
