<script lang="ts">
  import { post } from '../lib/api';
  import { boot, S, START_INFO } from '../lib/app.svelte';
  import { focusIt } from '../ui/late';
  import Logo from '../ui/Logo.svelte';
  let name = $state(''),
    password = $state(''),
    code = $state(''),
    server = $state(0),
    step = $state(1),
    busy = $state(false),
    bad = $state('');
  async function go(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    try {
      const x = await post('api/signin', { name: name.trim(), password, code: code.trim(), server });
      password = code = '';
      if (x.choosePassword) S.gate = 'password';
      else await boot();
    } catch (x) {
      if (x.code === 'code' && step === 1) step = 2;
      else {
        bad = x.message;
        code = '';
      }
    }
    busy = false;
  }
</script>

<div class="gate">
  <form class="gc" onsubmit={go}>
    <div class="lg"><Logo /><b>jellynfo</b></div>
    {#if step === 1}
      <h1>Sign in</h1>
      {#if START_INFO.servers.length}
        <div class="sg gsg" role="group" aria-label="Account">
          <button type="button" class={server ? '' : 'on'} onclick={() => (server = 0)}>
            Jellynfo
          </button>{#each START_INFO.servers as s (s.id)}<button
              type="button"
              class={server === s.id ? 'on' : ''}
              onclick={() => (server = s.id)}
            >
              {s.name || s.kind}
            </button>{/each}
        </div>
        {#if server}<p class="mu">Use the name and password you have on {START_INFO.servers.find((s) => s.id === server)?.name}.</p>{/if}
      {/if}
      <label class="fi">
        <span>Name</span><input
          type="text"
          bind:value={name}
          autocomplete="username"
          autocapitalize="off"
          spellcheck="false"
          required
          maxlength="100"
          {@attach focusIt}
        />
      </label>
      <label class="fi">
        <span>Password</span><input
          type="password"
          bind:value={password}
          autocomplete="current-password"
          required={!server}
          maxlength="200"
        />
      </label>
    {:else}
      <h1>One more step</h1>
      <p class="mu">Enter the 6 digits from your authenticator app, or one of your recovery codes.</p>
      <label class="fi">
        <span>Code</span><input
          type="text"
          bind:value={code}
          autocomplete="one-time-code"
          inputmode="text"
          autocapitalize="off"
          spellcheck="false"
          required
          maxlength="20"
          {@attach focusIt}
        />
      </label>
    {/if}
    {#if bad}<p class="err" role="alert">{bad}</p>{/if}
    <button type="submit" class="bt pr xl" disabled={busy}>{busy ? 'One moment…' : 'Sign in'}</button>
    {#if step === 2}<button
        type="button"
        class="lk"
        onclick={() => {
          step = 1;
          bad = '';
        }}
      >
        Use another account
      </button>
    {:else if START_INFO.first}<p class="hint">
        First time here? The name is <b>admin</b> and a temporary password is in the log of the container:
        <code>docker compose logs app</code>
      </p>{/if}
  </form>
</div>
