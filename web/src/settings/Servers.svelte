<script lang="ts">
  // Which Jellyfin or Emby servers Jellynfo reads, and the address its links open.
  import { del, patch, post } from '../lib/api';
  import { reloadNow, say, TASKS, V } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import { SRV } from '../lib/model';
  import { cap } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  import Sure from '../ui/Sure.svelte';
  import Switch from '../ui/Switch.svelte';
  import Connect from './Connect.svelte';

  interface Server {
    id: number;
    name: string;
    kind: string;
    version: string;
    url: string;
    publicUrl: string;
    insecure: boolean;
    allowSignIn: boolean;
    online: boolean;
    problem: string;
    synced: number | null;
    owned: boolean;
  }
  const list = loader<Server[]>('api/servers');
  let adding = $state(false),
    drop = $state<Server | null>(null),
    edit = $state<any>(null),
    busy = $state(false),
    bad = $state('');
  /* ask again when a server goes away or comes back, not with every beat of the live view */
  const beat = $derived((void V.live, SRV.map((s) => s.id + '|' + s.online + '|' + s.problem).join()));
  $effect(() => void (TASKS.n, beat, list.again()));
  const what = (s: Server) => (s.kind === 'emby' ? 'Emby' : 'Jellyfin');
  const sync = (s: Server) => act(() => post('api/tasks/sync/run'), `Reading everything from ${s.name}. This page shows when it is done.`);
  async function save(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    try {
      const { id, url, publicUrl, insecure, allowSignIn, key } = edit;
      await patch('api/servers/' + id, { url, publicUrl, insecure, allowSignIn, key: key.trim() });
      edit = null;
      say('Saved');
      await Promise.all([list.again(), reloadNow()]);
    } catch (x) {
      bad = x.message;
    }
    busy = false;
  }
  async function connected() {
    adding = false;
    say('Connected. The library is being read now.');
    await Promise.all([list.again(), reloadNow()]);
  }
</script>

{#each list.v || [] as s (s.id)}
  <section class="cd">
    <div class="hd">
      <div>
        <h3>{s.name}</h3>
        <p>{what(s)} {s.version}</p>
      </div>
      <span class="tg0 {s.online ? 'ok' : 'no'}"><i class="dl {s.online ? '' : 'no'}"></i>{s.online ? 'Connected' : 'Offline'}</span>
    </div>
    {#if !s.online && s.problem}<p class="err">{s.problem}</p>{/if}
    {#if edit?.id === s.id}
      <form class="fm" onsubmit={save}>
        <label class="fi">
          <span>Address for links</span><input
            type="text"
            bind:value={edit.publicUrl}
            placeholder={edit.url}
            inputmode="url"
            autocapitalize="off"
            spellcheck="false"
            {@attach focusIt}
          /><small>
            What you type in your own browser to open {what(s)}, for example https://jellyfin.example.com. Every title in Jellynfo links to
            its page there.
          </small>
        </label>
        <label class="fi">
          <span>Address for Jellynfo itself</span><input
            type="text"
            bind:value={edit.url}
            inputmode="url"
            autocapitalize="off"
            spellcheck="false"
            required
          /><small>How this machine reaches {what(s)}, usually an address in your own network.</small>
        </label>
        <label class="fi">
          <span>New API key <em>only to replace the current one</em></span><input
            type="password"
            bind:value={edit.key}
            autocomplete="off"
          />
        </label>
        <Switch
          on={edit.allowSignIn}
          set={(v) => (edit.allowSignIn = v)}
          name="People can sign in to Jellynfo with their {what(s)} account"
          note="They see their own history only, unless you allow more under Accounts."
        />
        <Switch
          on={edit.insecure}
          set={(v) => (edit.insecure = v)}
          name="Accept a certificate nobody has vouched for"
          note="Only for a server in your own network that uses a self-signed certificate."
        />
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          <button type="button" class="bt" onclick={() => (edit = null)}>Cancel</button><button type="submit" class="bt pr" disabled={busy}>
            {busy ? 'Checking…' : 'Save'}
          </button>
        </div>
      </form>
    {:else}
      <dl class="kv one">
        <div>
          <dt>Links open</dt>
          <dd><a class="lk" href={s.publicUrl} target="_blank" rel="noreferrer">{s.publicUrl}</a></dd>
        </div>
        <div>
          <dt>Jellynfo reads from</dt>
          <dd>{s.url}</dd>
        </div>
        <div>
          <dt>Key</dt>
          <dd>{s.owned ? `Made by Jellynfo, listed in ${what(s)} as "Jellynfo"` : 'Entered by you'}</dd>
        </div>
        <div>
          <dt>Last full sync</dt>
          <dd>{s.synced ? cap(ago(wall(s.synced))) : 'Not yet'}</dd>
        </div>
        <div>
          <dt>Sign in with {what(s)} accounts</dt>
          <dd>{s.allowSignIn ? 'Allowed' : 'Off'}</dd>
        </div>
      </dl>
      <div class="acts l">
        <button
          type="button"
          class="bt"
          onclick={() => {
            bad = '';
            edit = { ...s, key: '' };
          }}
        >
          <Icon n="edit" s={17} />Change
        </button><button type="button" class="bt" onclick={() => sync(s)}><Icon n="refresh" s={17} />Sync now</button><button
          type="button"
          class="bt"
          onclick={() => (drop = s)}
        >
          <Icon n="trash" s={17} />Remove
        </button>
      </div>
    {/if}
  </section>
{/each}
{#if list.bad}<p class="err">{list.bad}</p>{/if}
{#if adding || (list.v && !list.v.length)}
  <section class="cd">
    <div class="hd">
      <div>
        <h3>{list.v?.length ? 'Connect another server' : 'Connect your server'}</h3>
        <p>Jellynfo only reads. It never changes anything on the server.</p>
      </div>
    </div>
    <Connect done={connected} cancel={list.v?.length ? () => (adding = false) : undefined} />
  </section>
{:else if list.v}<button type="button" class="bt" onclick={() => (adding = true)}>
    <Icon n="plus" s={17} />Connect another server
  </button>{/if}

{#if drop}{const s = $derived(drop)}<Sure
    title="Remove {s.name}?"
    text="Everything Jellynfo recorded from this server goes with it: its titles, people and plays. The server itself is not touched. A backup made before can bring it back."
    yes="Remove it"
    run={async () => {
      await del('api/servers/' + s.id);
      await Promise.all([list.again(), reloadNow()]);
      say(`${s.name} was removed`);
    }}
    close={() => (drop = null)}
  />{/if}
