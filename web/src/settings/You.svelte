<script lang="ts">
  // Your own account: looks, password, two-step sign-in, and where you are signed in.
  import { del, post } from '../lib/api';
  import { fresh, reloadNow, S, say, setTheme, signOut } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { act, copy, loader } from '../lib/load.svelte';
  import { ME } from '../lib/model';
  import { qrPath } from '../lib/qr';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  import Seg from '../ui/Seg.svelte';
  import Sure from '../ui/Sure.svelte';

  const me = $derived(fresh(() => ({ ...ME.account })));
  const list = loader<{ id: number; created: number; seen: number; ip: string; agent: string; current: boolean }[]>('api/me/sessions');
  let cur = $state(''),
    next = $state(''),
    twice = $state(''),
    bad = $state(''),
    busy = $state(false);
  async function change(e: Event) {
    e.preventDefault();
    if (busy) return;
    if (next !== twice) return void (bad = 'The two new passwords are not the same');
    busy = true;
    bad = '';
    try {
      await post('api/me/password', { current: cur, password: next });
      cur = next = twice = '';
      say('Your password is changed. Other devices are signed out.');
      list.again();
    } catch (x) {
      bad = x.message;
    }
    busy = false;
  }
  let two = $state<{ secret: string; link: string } | null>(null),
    code = $state(''),
    pw = $state(''),
    bad2 = $state(''),
    codes = $state<string[] | null>(null),
    off = $state(false);
  const pic = $derived(two ? qrPath(two.link) : null);
  const start = () =>
    act(async () => {
      bad2 = code = pw = '';
      two = await post('api/me/totp');
    });
  async function confirm(e: Event) {
    e.preventDefault();
    bad2 = '';
    try {
      codes = (await post('api/me/totp/confirm', { code: code.replace(/\s/g, ''), password: pw })).codes;
      two = null;
      await reloadNow();
    } catch (x) {
      bad2 = x.message;
    }
  }
  const out = () => act(signOut);
  /* "Chrome on macOS" out of the long text browsers send */
  const agent = (a: string) => {
    const b = /Edg\//.test(a)
      ? 'Edge'
      : /OPR\//.test(a)
        ? 'Opera'
        : /Firefox\//.test(a)
          ? 'Firefox'
          : /Chrome\//.test(a)
            ? 'Chrome'
            : /Safari\//.test(a)
              ? 'Safari'
              : a.split(/[\s/]/)[0] || 'A program';
    const o = /iPhone/.test(a)
      ? 'iPhone'
      : /iPad/.test(a)
        ? 'iPad'
        : /Android/.test(a)
          ? 'Android'
          : /Windows/.test(a)
            ? 'Windows'
            : /Mac OS X/.test(a)
              ? 'macOS'
              : /Linux/.test(a)
                ? 'Linux'
                : '';
    return o ? `${b} on ${o}` : b;
  };
</script>

<section class="cd">
  <div class="hd tg">
    <div>
      <h3>{me.name}</h3>
      <p>{me.admin ? 'Administrator' : 'Viewer'}</p>
    </div>
    <button type="button" class="bt" onclick={out}><Icon n="out" s={17} />Sign out</button>
  </div>
  <div class="lkr">
    <b>Look</b><Seg
      v={S.theme}
      o={[
        ['dark', 'Dark', 'moon'],
        ['light', 'Light', 'sun'],
        ['auto', 'As my device'],
      ]}
      pick={(t) => setTheme(t)}
      name="Look"
    />
  </div>
</section>
{#if me.local}
  <section class="cd">
    <div class="hd"><div><h3>Password</h3></div></div>
    <form class="fm nar" onsubmit={change}>
      <input type="text" name="username" value={me.name} autocomplete="username" hidden readonly />
      <label class="fi">
        <span>Current password</span><input type="password" bind:value={cur} autocomplete="current-password" required />
      </label>
      <label class="fi">
        <span>New password</span><input type="password" bind:value={next} autocomplete="new-password" minlength="10" required /><small>
          At least 10 characters. A few words are easy to remember and hard to guess.
        </small>
      </label>
      <label class="fi">
        <span>New password again</span><input type="password" bind:value={twice} autocomplete="new-password" required />
      </label>
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      <div class="acts"><button type="submit" class="bt pr" disabled={busy}>{busy ? 'One moment…' : 'Change password'}</button></div>
    </form>
  </section>
  <section class="cd">
    <div class="hd">
      <div>
        <h3>Two-step sign-in</h3>
        <p>
          {me.totp
            ? 'On. Signing in also needs a code from your phone.'
            : 'Asks for a code from your phone as well. Worth it when Jellynfo can be reached from the internet.'}
        </p>
      </div>
    </div>
    {#if codes}<p>Keep these codes somewhere safe. Each works once, for when you don't have your phone.</p>
      <ul class="cds">
        {#each codes as c (c)}<li><code>{c}</code></li>{/each}
      </ul>
      <div class="acts l">
        <button type="button" class="bt" onclick={() => copy(codes!.join('\n'))}>Copy them</button><button
          type="button"
          class="bt pr"
          onclick={() => (codes = null)}
        >
          I have them
        </button>
      </div>
    {:else if two && pic}<form class="tw2" onsubmit={confirm}>
        <div>
          <svg class="qr" viewBox="0 0 {pic.n} {pic.n}" role="img" aria-label="QR code for your authenticator app">
            <path class="qrb" d="M0,0h{pic.n}v{pic.n}h-{pic.n}z"></path><path class="qrf" d={pic.d}></path>
          </svg><a class="lk" href={two.link}>Open it on this device</a>
        </div>
        <div class="fm">
          <p>
            Scan this with an authenticator app, or enter the key by hand:<br /><code class="brk">
              {two.secret.replace(/(.{4})/g, '$1 ').trim()}
            </code>
          </p>
          <label class="fi">
            <span>Code from the app</span><input
              type="text"
              bind:value={code}
              inputmode="numeric"
              autocomplete="one-time-code"
              maxlength="7"
              required
              {@attach focusIt}
            />
          </label>
          <label class="fi">
            <span>Your password</span><input type="password" bind:value={pw} autocomplete="current-password" required />
          </label>
          {#if bad2}<p class="err" role="alert">{bad2}</p>{/if}
          <div class="acts">
            <button type="button" class="bt" onclick={() => (two = null)}>Cancel</button><button type="submit" class="bt pr">
              Switch it on
            </button>
          </div>
        </div>
      </form>
    {:else}<div class="acts l">
        {#if me.totp}<button type="button" class="bt" onclick={() => (off = true)}>Switch it off</button>{:else}<button
            type="button"
            class="bt"
            onclick={start}
          >
            <Icon n="lock" s={17} />Set it up
          </button>{/if}
      </div>{/if}
  </section>
{/if}
<section class="cd">
  <div class="hd">
    <div><h3>Where you are signed in</h3></div>
    {#if (list.v?.length || 0) > 1}<button
        type="button"
        class="cp"
        onclick={() =>
          act(async () => {
            await del('api/me/sessions/others');
            await list.again();
          }, 'Signed out everywhere else')}
      >
        Sign out everywhere else
      </button>{/if}
  </div>
  <ul class="rws">
    {#each list.v || [] as s (s.id)}<li>
        <span class="ico"><Icon n={/iPhone|Android|iPad/.test(s.agent) ? 'user' : 'server'} s={17} /></span><span class="el">
          <b class="el">{agent(s.agent)}{s.current ? ' (this one)' : ''}</b><small class="el">{s.ip}, since {ago(wall(s.created))}</small>
        </span><small>{s.current ? 'Now' : `Used ${ago(wall(s.seen))}`}</small>{#if !s.current}<button
            type="button"
            class="cp"
            onclick={() =>
              act(async () => {
                await del('api/me/sessions/' + s.id);
                await list.again();
              }, 'Signed out there')}
          >
            Sign out
          </button>{/if}
      </li>{/each}
  </ul>
</section>
{#if off}<Sure
    title="Switch two-step sign-in off?"
    text="From then on your password alone is enough."
    yes="Switch it off"
    secret
    run={async (password) => {
      await post('api/me/totp/off', { password });
      await reloadNow();
      say('Two-step sign-in is off');
    }}
    close={() => (off = false)}
  />{/if}
