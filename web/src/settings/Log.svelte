<script lang="ts">
  // Who changed what, and who tried to sign in.
  import { get } from '../lib/api';
  import { V } from '../lib/app.svelte';
  import { cday, fd, hm, wall } from '../lib/clock';
  import { cap } from '../lib/words';

  interface Row {
    id: number;
    at: number;
    account: string;
    action: string;
    detail: string;
    ip: string;
  }
  const WORD: Record<string, string> = {
    signin: 'signed in',
    'signin.failed': 'could not sign in',
    'confirm.failed': 'entered a wrong password when asked again',
    'password.first': 'chose a password',
    'password.changed': 'changed their password',
    'password.reset': 'got a new temporary password',
    'totp.on': 'switched two-step sign-in on',
    'totp.off': 'switched two-step sign-in off',
    'settings.changed': 'changed the settings',
    'server.connected': 'connected a server',
    'server.changed': 'changed a server',
    'server.removed': 'removed a server',
    'account.made': 'added an account',
    'account.changed': 'changed an account',
    'account.password': 'set a new password for',
    'account.deleted': 'deleted an account',
    'key.made': 'made an API key',
    'key.replaced': 'started to use a new encryption key',
    'api_keys.deleted': 'deleted an API key',
    'webhook.saved': 'saved an alert',
    'webhooks.deleted': 'deleted an alert',
    'reports.deleted': 'deleted a report',
    'report_schedules.deleted': 'stopped a scheduled report',
    backup: 'made a backup',
    'backup.downloaded': 'downloaded a backup',
    'backup.uploaded': 'uploaded a backup',
    'backup.deleted': 'deleted a backup',
    restore: 'restored a backup',
    import: 'imported a history',
    'plays.deleted': 'deleted plays',
    'plays.linked': 'linked plays to a title',
    'library.cleaned': 'forgot deleted titles',
    'title.removed': 'forgot a title',
  };
  const PAGE = 50; // as many as the server sends at once
  let show = $state(''),
    rows = $state.raw<Row[]>([]),
    ready = $state(false),
    more = $state(false),
    bad = $state(''),
    asked = 0;
  async function load(next = false) {
    const mine = ++asked;
    try {
      const l = await get<Row[]>(`api/audit?show=${show}${next ? `&before=${rows[rows.length - 1].id}` : ''}`);
      if (mine !== asked) return;
      rows = next ? [...rows, ...l] : l;
      more = l.length === PAGE;
      ready = true;
      bad = '';
    } catch (e) {
      if (mine === asked) bad = e.message;
    }
  }
  load();
  const wrong = (x: Row) => x.action.endsWith('.failed');
  const text = (x: Row) => (x.action === 'signin' || /^\d+$/.test(x.detail) ? '' : x.detail);
</script>

<section class="cd">
  <div class="hd tg">
    <div>
      <h3>Activity log</h3>
      <p>Changes and sign-ins, newest first</p>
    </div>
    <div class="sg" role="group" aria-label="Show">
      {#each [['', 'Everything'], ['in', 'Sign-ins'], ['no', 'Refused'], ['ch', 'Changes']] as [v, n] (v)}<button
          type="button"
          class={show === v ? 'on' : ''}
          aria-pressed={show === v}
          onclick={() => {
            show = v;
            load();
          }}
        >
          {n}
        </button>{/each}
    </div>
  </div>
  <ul class="rws lgs">
    {#each rows as x (x.id)}<li class={wrong(x) ? 'warn' : ''}>
        <span class="el">
          <b>{x.account || 'Someone'}</b>
          {WORD[x.action] || x.action}{#if text(x)}<small>{wrong(x) ? cap(text(x)) : text(x)}</small>{/if}
        </span><small>{(void V.n, `${fd(cday(wall(x.at)))}, ${hm(wall(x.at))}`)}<br />{x.ip}</small>
      </li>{/each}
  </ul>
  {#if ready && !rows.length}<p class="mu">Nothing yet.</p>{/if}{#if bad}<p class="err">{bad}</p>{/if}
  {#if more}<button type="button" class="bt mt" onclick={() => load(true)}>Show more</button>{/if}
</section>
