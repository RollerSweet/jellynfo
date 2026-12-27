<script lang="ts">
  // Brings the history over from Jellystat, from a backup file or straight from a running Jellystat.
  import { post, upload } from '../lib/api';
  import { reloadNow } from '../lib/app.svelte';
  import { untilDone, type TaskRun } from '../lib/tasks';
  let { server, done }: { server: number; done?: () => void } = $props();
  let way = $state('file'),
    url = $state(''),
    key = $state(''),
    file = $state<File | null>(null),
    busy = $state(false),
    bad = $state(''),
    at = $state(-1),
    end = $state<TaskRun | null>(null);
  async function go(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    end = null;
    at = 0;
    try {
      if (way === 'file') await upload(`api/upload/jellystat?server=${server}`, file!);
      else await post('api/import/jellystat', { server, url: url.trim(), key: key.trim() });
      end = await untilDone('import', (p) => (at = p));
      if (end.status === 'done') {
        await reloadNow();
        done?.();
      } else bad = end.summary || 'The import stopped';
    } catch (x) {
      bad = x.message;
    }
    at = -1;
    busy = false;
  }
</script>

<form class="fm" onsubmit={go}>
  <div class="sg gsg" role="group" aria-label="From">
    <button type="button" class={way === 'file' ? 'on' : ''} onclick={() => (way = 'file')}>Backup file</button><button
      type="button"
      class={way === 'live' ? 'on' : ''}
      onclick={() => (way = 'live')}
    >
      Running Jellystat
    </button>
  </div>
  {#if way === 'file'}
    <label class="fi">
      <span>Backup made by Jellystat</span><input
        type="file"
        accept=".json,.jsonl,application/json"
        onchange={(e) => (file = e.currentTarget.files?.[0] || null)}
        required
      /><small>In Jellystat: Settings, Backup, and then download the newest file.</small>
    </label>
  {:else}
    <label class="fi">
      <span>Address of Jellystat</span><input
        type="text"
        bind:value={url}
        placeholder="http://10.0.0.10:3000"
        inputmode="url"
        autocapitalize="off"
        spellcheck="false"
        required
      />
    </label>
    <label class="fi">
      <span>API key</span><input type="password" bind:value={key} autocomplete="off" required /><small>
        In Jellystat: Settings, API keys. It is used now and not stored.
      </small>
    </label>
  {/if}
  {#if at >= 0}<div class="prog">
      <span class="np"><i class="k0" style="width:{Math.max(2, at * 100)}%"></i></span><small>
        {at ? Math.round(at * 100) + '%' : 'Reading the file…'}
      </small>
    </div>{/if}
  {#if end?.status === 'done'}<p class="good" role="status">{end.summary}</p>{/if}
  {#if bad}<p class="err" role="alert">{bad}</p>{/if}
  <div class="acts">
    <button type="submit" class="bt pr" disabled={busy || (way === 'file' && !file)}>{busy ? 'Importing…' : 'Import'}</button>
  </div>
</form>
