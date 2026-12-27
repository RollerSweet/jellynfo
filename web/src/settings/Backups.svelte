<script lang="ts">
  // One file with everything in it: make, keep, take away, bring back.
  import { del, download, get, post, put, upload, url } from '../lib/api';
  import { say, TASKS, V } from '../lib/app.svelte';
  import { ago, cday, fd, hm, wall } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import { untilDone } from '../lib/tasks';
  import { pl } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import Sure from '../ui/Sure.svelte';

  interface File0 {
    name: string;
    size: number;
    at: number;
    auto: boolean;
  }
  const list = loader<File0[]>('api/backups'),
    set = loader('api/settings');
  let back = $state<File0 | null>(null),
    drop = $state<File0 | null>(null),
    busy = $state(''),
    at = $state(0),
    look = $state(false);
  $effect(() => void (TASKS.n, list.again()));
  const change = (o: any) =>
    act(async () => {
      await put('api/settings', { ...set.v, ...o });
      await set.again();
    }, 'Saved');
  const kind = (f: File0) =>
    f.name.includes('-before') ? 'Made before a restore' : f.name.includes('-upload') ? 'Uploaded' : f.auto ? 'Daily' : 'Made by hand';
  const size = (n: number) => (n > 1e6 ? (n / 1e6).toFixed(1) + ' MB' : Math.max(1, Math.round(n / 1e3)) + ' KB');
  const left = (n: number) => (n ? `You keep ${pl(n, 'other backup')}.` : 'It is the only one you have.');
  const when = (s: number) => (void V.n, `${fd(cday(wall(s)))}, ${hm(wall(s))}`);
  async function make() {
    busy = 'make';
    await act(async () => {
      await post('api/backups');
      const r = await untilDone('backup', (p) => (at = p));
      if (r.status !== 'done') throw new Error(r.summary);
      await list.again();
    }, 'The backup is ready');
    busy = '';
    at = 0;
  }
  async function send(e: Event & { currentTarget: HTMLInputElement }) {
    const f = e.currentTarget.files?.[0],
      el = e.currentTarget;
    if (!f) return;
    busy = 'send';
    await act(async () => {
      await upload('api/upload/backup', f);
      await list.again();
    }, 'Uploaded. Choose "Restore" to use it.');
    el.value = '';
    busy = '';
  }
  /* asks for the password first, when that is needed; a download itself can't ask */
  const take = (f: File0) =>
    act(async () => {
      await get('api/me/confirmed');
      download(f.name, url('api/backups/' + f.name));
    });
  async function restore(password: string) {
    const f = back!;
    await post(`api/backups/${f.name}/restore`, { password });
    const r = await untilDone('restore', () => {});
    if (r && r.status !== 'done') throw new Error(r.summary);
    if (r?.summary.includes('need a look')) {
      look = true;
      return;
    }
    say('Everything is back as it was');
    setTimeout(() => location.reload(), 1200);
  }
</script>

{#if look}<section class="cd">
    <div class="hd">
      <div>
        <h3>The history is back</h3>
        <p>
          This backup was made with another <code>SECRET_KEY</code>, or it was changed after it was made. So Jellynfo did not take over
          anything that gives access. What is left for you:
        </p>
      </div>
    </div>
    <ul class="abl">
      <li>Connect your server again, under Servers.</li>
      <li>Look at the accounts, and allow the people you know. Two-step sign-in is off for them.</li>
      <li>Check your alerts and switch them on.</li>
      <li>Make new API keys, if you use them.</li>
    </ul>
    <div class="acts l">
      <button type="button" class="bt pr" onclick={() => (location.href = url('settings/servers'))}>Go to Servers</button>
    </div>
  </section>{/if}
<section class="cd">
  <div class="hd">
    <div>
      <h3>Backups</h3>
      <p>History, settings and accounts in one file. They are kept in the data folder of Jellynfo; take one along now and then.</p>
    </div>
  </div>
  <ul class="rws bks">
    {#each list.v || [] as f (f.name)}<li>
        <span class="ico"><Icon n="disk" s={18} /></span><span class="el">
          <b class="el">{when(f.at)}</b><small class="el">{kind(f)}, {size(f.size)}, {ago(wall(f.at))}</small>
        </span><button type="button" class="cp" onclick={() => take(f)}>Download</button><button
          type="button"
          class="cp"
          onclick={() => (back = f)}
        >
          Restore
        </button><button type="button" class="ib" onclick={() => (drop = f)} aria-label="Delete the backup of {when(f.at)}" title="Delete">
          <Icon n="trash" s={17} />
        </button>
      </li>{/each}
  </ul>
  {#if list.v && !list.v.length}<p class="mu">No backup yet.{set.v?.backupAt ? ' The first one is made tonight.' : ''}</p>{/if}
  {#if busy === 'make'}<div class="prog mt"><span class="np"><i class="k0" style="width:{Math.max(2, at * 100)}%"></i></span></div>{/if}
  <div class="acts l">
    <button type="button" class="bt" onclick={make} disabled={!!busy}>
      <Icon n="plus" s={17} />{busy === 'make' ? 'Saving…' : 'Make one now'}
    </button><label class="bt upl {busy ? 'dis' : ''}">
      <Icon n="send" s={17} />{busy === 'send' ? 'Uploading…' : 'Upload one'}<input
        type="file"
        accept=".gz,.jsonl,application/gzip"
        onchange={send}
        disabled={!!busy}
      />
    </label>
  </div>
</section>
{#if set.v}{const x = $derived(set.v)}
  <section class="cd">
    <div class="hd"><div><h3>Every day, by itself</h3></div></div>
    <div class="fg">
      <label class="fi">
        <span>Daily backup</span><select
          value={x.backupAt ? 'on' : ''}
          onchange={(e) => change({ backupAt: e.currentTarget.value ? '03:30' : '' })}
        >
          <option value="on">On</option><option value="">Off</option>
        </select>
      </label>
      {#if x.backupAt}<label class="fi">
          <span>At</span><input
            type="time"
            value={x.backupAt}
            onchange={(e) => e.currentTarget.value && change({ backupAt: e.currentTarget.value })}
          />
        </label>
        <label class="fi">
          <span>Keep</span><span class="unt">
            <input
              type="number"
              min="1"
              max="365"
              value={x.backupKeep}
              onchange={(e) => change({ backupKeep: +e.currentTarget.value })}
            /><b>daily backups</b>
          </span><small>Older ones are deleted. Those you made or uploaded yourself stay.</small>
        </label>{/if}
    </div>
    <p class="mu mt">
      Keep it safe: it holds everyone's history. Stored keys, such as the one for Jellyfin, are encrypted in the file, and passwords can't
      be read from it. To use a backup on another machine, copy <code>SECRET_KEY</code> along. Without it the history comes back, but you connect
      Jellyfin again, and the other accounts stay switched off until you allow them.
    </p>
  </section>{/if}

{#if back}{const f = $derived(back)}<Sure
    title="Go back to {when(f.at)}?"
    text="Everything recorded since then is replaced by what is in the backup. Jellynfo first saves the current state, so you can undo this."
    yes="Restore"
    secret
    run={restore}
    close={() => (back = null)}
  />{/if}
{#if drop}{const f = $derived(drop)}<Sure
    title="Delete this backup?"
    text="The backup of {when(f.at)} is removed for good. {left((list.v?.length || 1) - 1)}"
    yes="Delete"
    run={async () => {
      await del('api/backups/' + f.name);
      await list.again();
    }}
    close={() => (drop = null)}
  />{/if}
