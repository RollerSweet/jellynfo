<script lang="ts">
  // Connects a Jellyfin or Emby server: check the address, then a code, a password or a key.
  import { post } from '../lib/api';
  import { focusIt } from '../ui/late';
  import Icon from '../ui/Icon.svelte';
  let { done, cancel }: { done: (id: number) => void; cancel?: () => void } = $props();
  let url = $state(''),
    pub = $state(''),
    insecure = $state(false),
    found = $state<any>(null),
    way = $state(''),
    busy = $state(false),
    bad = $state(''),
    cert = $state(false);
  let name = $state(''),
    password = $state(''),
    key = $state(''),
    quick = $state<any>(null);
  const addr = () => ({ url: url.trim(), publicUrl: pub.trim(), insecure });
  const run = async (f: () => Promise<any>) => {
    if (busy) return;
    busy = true;
    bad = '';
    try {
      await f();
    } catch (e) {
      bad = e.message;
      if (/certificate/i.test(bad)) cert = true;
    }
    busy = false;
  };
  const check = (e: Event) => {
    e.preventDefault();
    run(async () => {
      found = await post('api/servers/check', addr());
      url = found.url;
      way = found.kind === 'emby' ? 'password' : 'quick';
    });
  };
  const connect = (o: any) =>
    run(async () => {
      const x = await post('api/servers', { ...addr(), ...o });
      password = key = '';
      done(x.id);
    });
  const askCode = () =>
    run(async () => {
      quick = await post('api/servers/quick', addr());
      const mine = quick.ref;
      while (quick?.ref === mine) {
        await new Promise((r) => setTimeout(r, 2000));
        if (quick?.ref !== mine) return;
        const x = await post('api/servers/quick/' + mine);
        if (x.id) {
          quick = null;
          done(x.id);
        }
      }
    });
  $effect(() => () => void (quick = null));
</script>

{#if !found}
  <form class="fm" onsubmit={check}>
    <label class="fi">
      <span>Address of Jellyfin or Emby</span><input
        type="text"
        bind:value={url}
        placeholder="http://10.0.0.10:8096"
        inputmode="url"
        autocapitalize="off"
        spellcheck="false"
        required
        {@attach focusIt}
      /><small>As this machine reaches it. In the same Docker network a name works too, such as http://jellyfin:8096.</small>
    </label>
    {#if cert}<label class="sw">
        <input type="checkbox" bind:checked={insecure} /><span></span><em>
          Accept a certificate nobody has vouched for<small>
            Only for a server in your own network that uses a self-signed certificate.
          </small>
        </em>
      </label>{/if}
    {#if bad}<p class="err" role="alert">{bad}</p>{/if}
    <div class="acts">
      {#if cancel}<button type="button" class="bt" onclick={cancel}>Cancel</button>{/if}<button type="submit" class="bt pr" disabled={busy}>
        {busy ? 'Looking for it…' : 'Find the server'}
      </button>
    </div>
  </form>
{:else}
  <div class="fm">
    <p class="fnd">
      <Icon n="check" s={18} /><span>
        <b>{found.name}</b><small>{found.kind === 'emby' ? 'Emby' : 'Jellyfin'} {found.version} at {found.url}</small>
      </span><button
        type="button"
        class="lk"
        onclick={() => {
          found = null;
          quick = null;
          bad = '';
        }}
      >
        Change
      </button>
    </p>
    <label class="fi">
      <span>Address for links <em>optional</em></span><input
        type="text"
        bind:value={pub}
        placeholder={found.url}
        inputmode="url"
        autocapitalize="off"
        spellcheck="false"
      /><small>
        Every title has a button that opens it in {found.kind === 'emby' ? 'Emby' : 'Jellyfin'}. Enter the address you type in your browser,
        if it is a different one.
      </small>
    </label>
    <div class="sg gsg" role="group" aria-label="How to connect">
      {#if found.kind !== 'emby'}<button type="button" class={way === 'quick' ? 'on' : ''} onclick={() => (way = 'quick')}>
          Quick Connect
        </button>{/if}<button
        type="button"
        class={way === 'password' ? 'on' : ''}
        onclick={() => {
          way = 'password';
          quick = null;
        }}
      >
        Password
      </button><button
        type="button"
        class={way === 'key' ? 'on' : ''}
        onclick={() => {
          way = 'key';
          quick = null;
        }}
      >
        API key
      </button>
    </div>
    {#if way === 'quick'}
      {#if quick}
        <div class="qc">
          <strong class="nu" aria-label="Code {quick.code}">{quick.code}</strong>
          <p>In Jellyfin, open your profile, choose <b>Quick Connect</b> and enter this code. Use an administrator account.</p>
          <p class="mu"><i class="pu"></i> Waiting for you to approve it</p>
        </div>
      {:else}<p class="mu">No password needed: you approve a code in Jellyfin, once.</p>{/if}
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      {#if !quick || bad}<div class="acts">
          {#if cancel}<button type="button" class="bt" onclick={cancel}>Cancel</button>{/if}<button
            type="button"
            class="bt pr"
            onclick={() => {
              quick = null;
              askCode();
            }}
            disabled={busy}
          >
            Show me a code
          </button>
        </div>{/if}
    {:else if way === 'password'}
      <form
        class="fm"
        onsubmit={(e) => {
          e.preventDefault();
          connect({ name, password });
        }}
      >
        <p class="mu">Used once, to make a key for Jellynfo. The password itself is not stored.</p>
        <label class="fi">
          <span>Name of an administrator</span><input
            type="text"
            bind:value={name}
            autocomplete="off"
            autocapitalize="off"
            spellcheck="false"
            required
            {@attach focusIt}
          />
        </label>
        <label class="fi"><span>Password</span><input type="password" bind:value={password} autocomplete="off" /></label>
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          {#if cancel}<button type="button" class="bt" onclick={cancel}>Cancel</button>{/if}<button
            type="submit"
            class="bt pr"
            disabled={busy}
          >
            {busy ? 'Connecting…' : 'Connect'}
          </button>
        </div>
      </form>
    {:else}
      <form
        class="fm"
        onsubmit={(e) => {
          e.preventDefault();
          connect({ key });
        }}
      >
        <p class="mu">
          Make one in the dashboard of {found.kind === 'emby' ? 'Emby' : 'Jellyfin'}, under API keys. It is stored encrypted.
        </p>
        <label class="fi">
          <span>API key</span><input type="password" bind:value={key} autocomplete="off" required {@attach focusIt} />
        </label>
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          {#if cancel}<button type="button" class="bt" onclick={cancel}>Cancel</button>{/if}<button
            type="submit"
            class="bt pr"
            disabled={busy}
          >
            {busy ? 'Connecting…' : 'Connect'}
          </button>
        </div>
      </form>
    {/if}
  </div>
{/if}
