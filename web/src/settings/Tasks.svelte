<script lang="ts">
  // What Jellynfo does by itself, when it does it, and how it went.
  import { get, post, put } from '../lib/api';
  import { reloadNow, TASKS, V } from '../lib/app.svelte';
  import { ago, cday, fd, hm, wall } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import type { Task, TaskRun } from '../lib/tasks';
  import { cap, dur } from '../lib/words';
  import Drawer from '../ui/Drawer.svelte';
  import Icon from '../ui/Icon.svelte';

  const list = loader<Task[]>('api/tasks'),
    runs = loader<TaskRun[]>('api/tasks/runs'),
    set = loader('api/settings');
  let log = $state<TaskRun | null>(null);
  $effect(() => {
    void TASKS.n;
    list.again();
    runs.again();
  });
  const last = (k: string) => (runs.v || []).find((r) => r.task === k);
  const name = (k: string) => (list.v || []).find((t) => t.key === k)?.name || cap(k);
  const when = (s: number) => (void V.n, `${fd(cday(wall(s)))} at ${hm(wall(s))}`);
  const took = (r: TaskRun) =>
    r.ended ? (r.ended - r.started < 60 ? `${Math.max(1, r.ended - r.started)} s` : dur((r.ended - r.started) / 60)) : '';
  const change = (o: any) =>
    act(async () => {
      await put('api/settings', { ...set.v, ...o });
      await Promise.all([set.again(), list.again()]);
      reloadNow();
    }, 'Saved');
  const shown = $derived(
    (list.v || []).filter((t) => t.manual || t.running || last(t.key)).filter((t) => t.key !== 'update' || set.v?.canCheckUpdates),
  );
  const word: Record<string, string> = { done: 'Done', failed: 'Failed', stopped: 'Stopped', running: 'Running' };
</script>

<section class="cd">
  <div class="hd">
    <div>
      <h3>Tasks</h3>
      <p>They run by themselves. You can also start one now.</p>
    </div>
  </div>
  <ul class="rws tks">
    {#each shown as t (t.key)}{const r = $derived(last(t.key))}{const good = $derived(!!t.last && t.last > (r?.started || 0))}
      <li>
        <span class="el">
          <b>{t.name}</b><small>{t.about}</small>{#if t.running}<span class="np">
              <i class="k0" style="width:{Math.max(2, t.progress * 100)}%"></i>
            </span>{/if}
        </span>
        <span class="tkw">
          {#if t.running}<b>Running{t.progress ? `, ${Math.round(t.progress * 100)}%` : ''}</b>{:else}<b>
              {good ? `Done ${ago(wall(t.last!))}` : r ? `${word[r.status] || r.status} ${ago(wall(r.ended || r.started))}` : 'Not run yet'}
            </b>{/if}<small>{t.running ? '' : t.next ? `Next: ${when(t.next)}` : t.manual ? 'Only when you start it' : ''}</small>
        </span>
        {#if t.running}<button type="button" class="cp" onclick={() => act(() => post(`api/tasks/${t.key}/stop`), 'Stopping…')}>
            Stop
          </button>{:else if t.manual}<button type="button" class="cp" onclick={() => act(() => post(`api/tasks/${t.key}/run`))}>
            Run now
          </button>{:else}<span></span>{/if}
      </li>{/each}
  </ul>
</section>
{#if set.v}{const x = $derived(set.v)}
  <section class="cd">
    <div class="hd"><div><h3>When they run</h3></div></div>
    <div class="fg">
      <label class="fi">
        <span>Full sync, every day at</span><input
          type="time"
          value={x.syncAt}
          onchange={(e) => e.currentTarget.value && change({ syncAt: e.currentTarget.value })}
        />
      </label>
      <label class="fi">
        <span>Quick sync</span><select value={x.syncEvery} onchange={(e) => change({ syncEvery: +e.currentTarget.value })}>
          {#each [[0, 'Off'], [5, 'Every 5 minutes'], [15, 'Every 15 minutes'], [30, 'Every 30 minutes'], [60, 'Every hour'], [360, 'Every 6 hours']] as [v, n] (v)}<option
              value={v}
            >
              {n}
            </option>{/each}{#if ![0, 5, 15, 30, 60, 360].includes(x.syncEvery)}<option value={x.syncEvery}>
              Every {x.syncEvery} minutes
            </option>{/if}
        </select><small>Finds new titles and what was marked as watched.</small>
      </label>
      <label class="fi">
        <span>Playback Reporting import</span><select
          value={x.pluginEvery}
          onchange={(e) => change({ pluginEvery: +e.currentTarget.value })}
        >
          {#each [[0, 'Off'], [1, 'Every hour'], [6, 'Every 6 hours'], [24, 'Every day']] as [v, n] (v)}<option value={v}>
              {n}
            </option>{/each}
        </select>
      </label>
      <label class="fi">
        <span>Keep the list below for</span><select value={x.keepLogDays} onchange={(e) => change({ keepLogDays: +e.currentTarget.value })}>
          {#each [7, 30, 60, 180, 365] as v (v)}<option value={v}>
              {v} days
            </option>{/each}{#if ![7, 30, 60, 180, 365].includes(x.keepLogDays)}<option value={x.keepLogDays}>
              {x.keepLogDays} days
            </option>{/if}
        </select>
      </label>
    </div>
  </section>{/if}
<section class="cd">
  <div class="hd">
    <div>
      <h3>What ran lately</h3>
      <p>Quick syncs that found nothing are left out</p>
    </div>
  </div>
  <ul class="rws rns">
    {#each runs.v || [] as r (r.id)}<li>
        <button type="button" onclick={() => act(async () => (log = await get('api/tasks/runs/' + r.id)))}>
          <span class="ico {r.status}">
            <Icon n={r.status === 'done' ? 'check' : r.status === 'running' ? 'refresh' : 'alert'} s={16} />
          </span><span class="el"><b class="el">{name(r.task)}</b><small>{r.summary || word[r.status]}</small></span><small>
            {cap(ago(wall(r.started)))}{took(r) ? `, took ${took(r)}` : ''}
          </small>
        </button>
      </li>{/each}
  </ul>
  {#if runs.v && !runs.v.length}<p class="mu">Nothing yet.</p>{/if}
</section>

{#if log}{const r = $derived(log)}<Drawer
    title={name(r.task)}
    note="{word[r.status] || r.status}, started {r.reason === 'schedule' ? 'by itself' : r.reason}"
    close={() => (log = null)}
  >
    <dl class="kv one">
      <div>
        <dt>Started</dt>
        <dd>{when(r.started)}</dd>
      </div>
      {#if r.ended}<div>
          <dt>Took</dt>
          <dd>{took(r)}</dd>
        </div>{/if}{#if r.summary}<div>
          <dt>Result</dt>
          <dd>{r.summary}</dd>
        </div>{/if}
    </dl>
    <pre class="log">{r.log?.trim() || 'Nothing more was written down.'}</pre>
  </Drawer>{/if}
