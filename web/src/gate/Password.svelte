<script lang="ts">
  import { post } from '../lib/api';
  import { boot, START_INFO } from '../lib/app.svelte';
  import { focusIt } from '../ui/late';
  import Logo from '../ui/Logo.svelte';
  let a = $state(''),
    b = $state(''),
    busy = $state(false),
    bad = $state('');
  async function go(e: Event) {
    e.preventDefault();
    if (busy) return;
    if (a !== b) return void (bad = 'The two passwords are not the same');
    busy = true;
    bad = '';
    try {
      await post('api/me/first-password', { password: a });
      a = b = '';
      await boot();
    } catch (x) {
      bad = x.message;
    }
    busy = false;
  }
</script>

<div class="gate">
  <form class="gc" onsubmit={go}>
    <div class="lg"><Logo /><b>jellynfo</b></div>
    <h1>Choose your password</h1>
    <p class="mu">
      The temporary one stops working as soon as you save this. Use at least 10 characters; a few words in a row are easy to remember and
      hard to guess.
    </p>
    <input type="text" value={START_INFO.name || 'admin'} autocomplete="username" hidden />
    <label class="fi">
      <span>New password</span><input
        type="password"
        bind:value={a}
        autocomplete="new-password"
        required
        minlength="10"
        maxlength="200"
        {@attach focusIt}
      />
    </label>
    <label class="fi">
      <span>The same again</span><input type="password" bind:value={b} autocomplete="new-password" required maxlength="200" />
    </label>
    {#if bad}<p class="err" role="alert">{bad}</p>{/if}
    <button type="submit" class="bt pr xl" disabled={busy}>{busy ? 'One moment…' : 'Save and continue'}</button>
  </form>
</div>
