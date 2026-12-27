<script lang="ts">
  import { del, get, post, put, url } from '../lib/api';
  import { go, isAdmin, S, say, set, V } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { loader } from '../lib/load.svelte';
  import { cap } from '../lib/words';
  import ReportEdit from '../settings/ReportEdit.svelte';
  import ReportSend from '../settings/ReportSend.svelte';
  import Icon from '../ui/Icon.svelte';
  import ReportPart from '../ui/ReportPart.svelte';
  import Sure from '../ui/Sure.svelte';
  import Switch from '../ui/Switch.svelte';
  import { madeTx, partsTx, rangeTx, TEMPLATES, widths, type Dataset, type Out, type Report, type Spec } from '../views/reports';

  const list = loader<Report[]>('api/reports');
  let sets = $state.raw<Dataset[]>([]),
    draft = $state<Spec | null>(null),
    shared = $state(false),
    res = $state.raw<{ period: string; made: string; blocks: Out[] } | null>(null),
    bad = $state(''),
    busy = $state(false),
    drop = $state(false),
    down = $state(false);
  get<Dataset[]>('api/reports/fields')
    .then((x) => (sets = x))
    .catch((e) => (bad = e.message));
  const now = $derived((list.v || []).find((r) => r.id === S.rid));
  const spec = $derived(draft || now?.spec || null);
  let wait = 0,
    asked = 0;
  /* numbers follow what is typed, a moment later */
  $effect(() => {
    void V.n;
    if (!spec) return void (res = null);
    const body = JSON.parse(JSON.stringify(spec));
    clearTimeout(wait);
    wait = window.setTimeout(
      async () => {
        const mine = ++asked;
        try {
          const r = await post('api/reports/preview', body);
          if (mine === asked) {
            res = r;
            bad = '';
          }
        } catch (e) {
          if (mine === asked) bad = e.message;
        }
      },
      res && draft ? 450 : 0,
    );
  });
  const start = (s: Spec) => {
    draft = JSON.parse(JSON.stringify(s));
    shared = false;
    res = null;
    set({ rid: 0 });
  };
  const leave = () => {
    draft = null;
    res = null;
    go('Reports', { rid: 0 });
  };
  async function save() {
    if (busy || !draft) return;
    busy = true;
    bad = '';
    try {
      const o = { name: draft.title, spec: draft, shared },
        r = S.rid ? await put('api/reports/' + S.rid, o) : await post('api/reports', o);
      await list.again();
      draft = null;
      set({ rid: r.id });
      say('Saved');
    } catch (e) {
      bad = e.message;
    }
    busy = false;
  }
  const FILE: [string, string][] = [
    ['pdf', 'PDF'],
    ['png', 'Picture'],
    ['html', 'Web page'],
    ['csv', 'Spreadsheet (CSV)'],
    ['json', 'JSON'],
  ];
  const span = $derived(widths(res?.blocks || []));
</script>

<div class="pg">
  {#if spec}
    <div class="h1r">
      <div>
        <button type="button" class="lk bkk0" onclick={leave}><Icon n="left" s={15} />All reports</button>
        <h1>{spec.title || 'New report'}</h1>
        <p>{res?.period || rangeTx(spec.range)}{res && !draft ? `, made on ${madeTx(res.made)}` : ''}</p>
      </div>
      <div class="acts">
        {#if draft}<button
            type="button"
            class="bt"
            onclick={() => {
              draft = null;
              if (!S.rid) leave();
            }}
          >
            Cancel
          </button><button type="button" class="bt pr" onclick={save} disabled={busy || !draft.title.trim()}>
            {busy ? 'Saving…' : 'Save'}
          </button>
        {:else if now}<div class="dwn">
            <button type="button" class="bt pr" onclick={() => (down = !down)} aria-expanded={down}>
              <Icon n="save" s={17} />Download
            </button>{#if down}<div class="pop">
                {#each FILE as [f, n] (f)}<a
                    class="op"
                    href={url(`api/reports/${now.id}/export/${f}`)}
                    download
                    onclick={() => (down = false)}
                  >
                    {n}
                  </a>{/each}
              </div>{/if}
          </div>
          {#if isAdmin()}<button
              type="button"
              class="bt"
              onclick={() => {
                shared = now.shared;
                draft = JSON.parse(JSON.stringify(now.spec));
              }}
            >
              <Icon n="edit" s={17} />Change
            </button><button type="button" class="ib" onclick={() => (drop = true)} aria-label="Delete this report" title="Delete">
              <Icon n="trash" s={18} />
            </button>{/if}{/if}
      </div>
    </div>
    {#if bad}<p class="err" role="alert">{bad}</p>{/if}
    <div class={draft ? 'rpe' : ''}>
      {#if draft && sets.length}<div class="stk">
          <ReportEdit bind:spec={draft} {sets} />
          <section class="cd">
            <Switch
              on={shared}
              set={(v) => (shared = v)}
              name="Viewers may open it too"
              note="Each of them sees the numbers of what they may see: their own history, or everyone's."
            />
          </section>
        </div>{/if}
      <div class="rpg">
        {#each res?.blocks || [] as o, i (i)}<div class="s{span[i]} {o.type === 'number' ? 'sn' : ''}">
            <ReportPart {o} />
          </div>{/each}{#if !res && !bad}<p class="mu late">Working it out…</p>{/if}
      </div>
    </div>
    {#if now && !draft && isAdmin()}<ReportSend report={now.id} />{/if}
  {:else}
    <div class="h1r">
      <div>
        <h1>Reports</h1>
        <p>
          {isAdmin()
            ? 'Your own page of numbers, charts and tables. Look at it here, download it, or have it sent to you every week.'
            : 'Pages of numbers and charts that were shared with you.'}
        </p>
      </div>
    </div>
    {#if list.v?.length}<div class="r3">
        {#each list.v as r (r.id)}<a class="cd rpc" href="reports/{r.id}">
            <Icon n="doc" s={22} /><b>{r.name}</b><span>{rangeTx(r.spec.range)}</span><small>{partsTx(r.spec)}</small><small>
              Changed {ago(wall(r.updated))}{isAdmin() && r.shared ? ', viewers may open it' : ''}
            </small>
          </a>{/each}
      </div>{/if}
    {#if list.v && !list.v.length && !isAdmin()}<section class="cd emp">
        <h3>No reports yet</h3>
        <p class="mu">An administrator can make them, and choose which ones you may open.</p>
      </section>{/if}
    {#if isAdmin() && list.v}<div class="rph0"><h2>{list.v.length ? 'Make another' : 'Start with one of these'}</h2></div>
      <div class="r4">
        {#each TEMPLATES as t (t.name)}<button type="button" class="cd rpc" onclick={() => start(t.spec)}>
            <Icon n="plus" s={22} /><b>{t.name}</b><small>{t.about}</small>
          </button>{/each}<button
          type="button"
          class="cd rpc"
          onclick={() => start({ title: 'My report', range: { kind: 'days', days: 30 }, blocks: [] })}
        >
          <Icon n="plus" s={22} /><b>Empty</b><small>Choose every part yourself</small>
        </button>
      </div>{/if}
    {#if list.bad}<p class="err">{cap(list.bad)}</p>{/if}
  {/if}
</div>
{#if drop && now}<Sure
    title="Delete {now.name}?"
    text="Its schedules stop as well."
    yes="Delete"
    run={async () => {
      await del('api/reports/' + now.id);
      leave();
      await list.again();
    }}
    close={() => (drop = false)}
  />{/if}
