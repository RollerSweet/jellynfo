<script lang="ts">
  // Sends a report every day, week or month.
  import { del, post, put } from '../lib/api';
  import { say } from '../lib/app.svelte';
  import { ago, wall, WDL, WEEK } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  let { report }: { report: number } = $props();
  interface Plan {
    id: number;
    report: number;
    webhook: number;
    every: string;
    weekday: number;
    monthday: number;
    at: string;
    format: string;
    enabled: boolean;
    last: number | null;
  }
  const plans = loader<Plan[]>('api/schedules'),
    hooks = loader<{ list: { id: number; name: string; kind: string }[] }>('api/webhooks');
  const mine = $derived((plans.v || []).filter((p) => p.report === report));
  const FILE: Record<string, string> = {
    text: 'As text',
    pdf: 'PDF',
    png: 'Picture',
    html: 'Web page',
    csv: 'Spreadsheet (CSV)',
    json: 'JSON',
  };
  const only = (hook: number) => ['slack', 'gotify', 'pushover'].includes(hooks.v?.list.find((h) => h.id === hook)?.kind || '');
  let x = $state<any>(null),
    bad = $state('');
  const add = () => {
    bad = '';
    x = {
      webhook: hooks.v?.list[0]?.id || 0,
      every: 'week',
      weekday: 1,
      monthday: 1,
      at: '08:00',
      format: only(hooks.v?.list[0]?.id || 0) ? 'text' : 'pdf',
    };
  };
  async function save(e: Event) {
    e.preventDefault();
    bad = '';
    try {
      await post('api/schedules', { ...x, report, enabled: true });
      x = null;
      await plans.again();
      say('Scheduled');
    } catch (e) {
      bad = e.message;
    }
  }
  const when = (p: Plan) =>
    (p.every === 'day' ? 'Every day' : p.every === 'week' ? `Every ${WDL[p.weekday]}` : `Every month on day ${p.monthday}`) + ` at ${p.at}`;
</script>

<section class="cd">
  <div class="hd"><div><h3>Send it regularly</h3></div></div>
  {#if hooks.v && !hooks.v.list.length}<p class="mu">
      First tell Jellynfo where to send messages, under <a class="lk" href="settings/alerts">Alerts</a>.
    </p>
  {:else}
    <ul class="rws">
      {#each mine as p (p.id)}<li class={p.enabled ? '' : 'off'}>
          <span class="ico"><Icon n="send" s={17} /></span><span class="el">
            <b class="el">{when(p)}</b><small class="el">
              {FILE[p.format]} to {hooks.v?.list.find((h) => h.id === p.webhook)?.name || 'a deleted alert'}{p.last && p.last
                ? `, last checked ${ago(wall(p.last))}`
                : ''}
            </small>
          </span><button type="button" class="cp" onclick={() => act(() => post(`api/schedules/${p.id}/send`), 'Sent')}>
            Send now
          </button><label class="sw one">
            <input
              type="checkbox"
              checked={p.enabled}
              onchange={(e) =>
                act(async () => {
                  await put('api/schedules/' + p.id, { ...p, enabled: e.currentTarget.checked });
                  await plans.again();
                })}
              aria-label="Send {when(p)}"
            /><span></span>
          </label><button
            type="button"
            class="ib"
            onclick={() =>
              act(async () => {
                await del('api/schedules/' + p.id);
                await plans.again();
              })}
            aria-label="Stop sending {when(p)}"
            title="Delete"
          >
            <Icon n="trash" s={17} />
          </button>
        </li>{/each}
    </ul>
    {#if x}<form class="fm nar mt" onsubmit={save}>
        <div class="fg">
          <label class="fi">
            <span>To</span><select
              value={x.webhook}
              {@attach focusIt}
              onchange={(e) => {
                x.webhook = +e.currentTarget.value;
                if (only(x.webhook)) x.format = 'text';
              }}
            >
              {#each hooks.v?.list || [] as h (h.id)}<option value={h.id}>{h.name}</option>{/each}
            </select>
          </label>
          <label class="fi">
            <span>As</span><select bind:value={x.format} disabled={only(x.webhook)}>
              {#each Object.entries(FILE) as [k, n] (k)}<option value={k}>{n}</option>{/each}
            </select>
          </label>
          <label class="fi">
            <span>How often</span><select bind:value={x.every}>
              <option value="day">Every day</option><option value="week">Every week</option><option value="month">Every month</option>
            </select>
          </label>
          {#if x.every === 'week'}<label class="fi">
              <span>On</span><select bind:value={x.weekday}>
                {#each WEEK() as d (d)}<option value={d}>{WDL[d]}</option>{/each}
              </select>
            </label>
          {:else if x.every === 'month'}<label class="fi">
              <span>On day</span><input type="number" min="1" max="31" bind:value={x.monthday} required />
            </label>{/if}
          <label class="fi"><span>At</span><input type="time" bind:value={x.at} required /></label>
        </div>
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          <button type="button" class="bt" onclick={() => (x = null)}>Cancel</button><button type="submit" class="bt pr">Schedule</button>
        </div>
      </form>
    {:else if hooks.v}<div class="acts l">
        <button type="button" class="bt" onclick={add}><Icon n="plus" s={17} />New schedule</button>
      </div>{/if}
  {/if}
</section>
