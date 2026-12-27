<script lang="ts">
  // Asks before something is lost. With "secret" it also wants the password.
  import type { Snippet } from 'svelte';
  import { focusIt, layer } from './late';
  let {
    title,
    text,
    yes,
    run,
    close,
    secret = false,
    calm = false,
    children,
  }: {
    title: string;
    text: string;
    yes: string;
    run: (password: string) => Promise<any> | any;
    close: () => void;
    secret?: boolean;
    calm?: boolean; // nothing is lost, so no red button
    children?: Snippet;
  } = $props();
  const over = layer(() => close());
  let busy = $state(false),
    bad = $state(''),
    pw = $state('');
  async function ok(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    try {
      await run(pw);
      close();
    } catch (x) {
      bad = x.message;
    }
    busy = false;
  }
</script>

<button type="button" class="veil drv" onclick={close} aria-label="Cancel" tabindex="-1"></button>
<div class="dlg" role="alertdialog" aria-modal="true" aria-labelledby="sure-t" aria-describedby="sure-d" tabindex="-1" {@attach over}>
  <form onsubmit={ok}>
    <h3 id="sure-t">{title}</h3>
    <p id="sure-d" class="mu">{text}</p>
    {@render children?.()}
    {#if secret}<label class="fi">
        <span>Your password</span><input type="password" bind:value={pw} autocomplete="current-password" required {@attach focusIt} />
      </label>{/if}
    {#if bad}<p class="err" role="alert">{bad}</p>{/if}
    <div class="acts">
      {#if secret}<button type="button" class="bt" onclick={close}>Cancel</button>{:else}<button
          type="button"
          class="bt"
          onclick={close}
          {@attach focusIt}
        >
          Cancel
        </button>{/if}<button type="submit" class="bt {calm ? 'pr' : 'dg'}" disabled={busy}>{busy ? 'One moment…' : yes}</button>
    </div>
  </form>
</div>
