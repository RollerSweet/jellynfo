<script lang="ts">
  import type { Component } from 'svelte';
  import { isAdmin, S } from '../lib/app.svelte';
  import Accounts from '../settings/Accounts.svelte';
  import Alerts from '../settings/Alerts.svelte';
  import Backups from '../settings/Backups.svelte';
  import Devices from '../settings/Devices.svelte';
  import General from '../settings/General.svelte';
  import Import from '../settings/Import.svelte';
  import Keys from '../settings/Keys.svelte';
  import Log from '../settings/Log.svelte';
  import People from '../settings/People.svelte';
  import Servers from '../settings/Servers.svelte';
  import Tasks from '../settings/Tasks.svelte';
  import You from '../settings/You.svelte';
  import Icon from '../ui/Icon.svelte';

  type Tab = [key: string, name: string, icon: string, page: Component];
  const ALL: [string, Tab[]][] = [
    [
      'Your server',
      [
        ['servers', 'Servers', 'server', Servers],
        ['people', 'People and libraries', 'people', People],
        ['devices', 'Devices', 'playback', Devices],
      ],
    ],
    [
      'Jellynfo',
      [
        ['general', 'General', 'settings', General],
        ['import', 'Older history', 'history', Import],
        ['tasks', 'Tasks', 'clock', Tasks],
        ['backups', 'Backups', 'disk', Backups],
      ],
    ],
    [
      'Connections',
      [
        ['alerts', 'Alerts', 'bell', Alerts],
        ['keys', 'API keys', 'key', Keys],
      ],
    ],
    [
      'Access',
      [
        ['you', 'Your account', 'user', You],
        ['accounts', 'Accounts', 'lock', Accounts],
        ['log', 'Activity log', 'list', Log],
      ],
    ],
  ];
  const groups = $derived(isAdmin() ? ALL : ([['Access', ALL[3][1].slice(0, 1)]] as typeof ALL));
  const tabs = $derived(groups.flatMap((g) => g[1]));
  const at = $derived(tabs.find((t) => t[0] === S.tab) || tabs[0]);
  const Page = $derived(at[3]);
</script>

<div class="pg">
  <div class="h1r"><div><h1>Settings</h1></div></div>
  <div class="stg {S.tab ? '' : 'idx'}">
    <nav class="stl" aria-label="Settings">
      {#each groups as [g, l] (g)}<h2>{g}</h2>
        {#each l as t (t[0])}<a class="stn {at === t ? 'on' : ''}" href="settings/{t[0]}" aria-current={at === t ? 'page' : undefined}>
            <Icon n={t[2]} s={18} /><b>{t[1]}</b><Icon n="right" s={16} c="stx" />
          </a>{/each}{/each}
    </nav>
    <div class="stc stk">
      <a class="lk bkk" href="settings"><Icon n="left" s={15} />All settings</a>{#key at[0]}<Page />{/key}
    </div>
  </div>
</div>
