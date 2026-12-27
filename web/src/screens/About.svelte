<script lang="ts">
  import { fresh, isAdmin, V } from '../lib/app.svelte';
  import { ago, cday, fd, SIX, hh, wall } from '../lib/clock';
  import { loader } from '../lib/load.svelte';
  import { ME, SRV } from '../lib/model';
  import { cap, num } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import Logo from '../ui/Logo.svelte';

  const a = loader('api/about');
  const v = $derived(a.v);
  const servers = $derived((void V.live, fresh(() => SRV.map((s) => ({ ...s })))));
  const set = $derived(fresh(() => ({ ...ME.settings })));
  const size = (n: number) => (n > 1e9 ? (n / 1e9).toFixed(1) + ' GB' : Math.round(n / 1e6) + ' MB');
  const since = (s: number) => (void V.n, ago(wall(s)).replace(' ago', ''));
</script>

<div class="pg">
  <section class="cd abt">
    <Logo />
    <div>
      <h1>Jellynfo</h1>
      <p>Version {v?.version || ME.version}. Who watched what, and when, on your own server.</p>
    </div>
  </section>
  {#if a.bad}<p class="err">{a.bad}</p>{/if}
  {#if v?.latest?.newer}<section class="cd">
      <div class="hd tg">
        <div>
          <h3>Version {v.latest.version} is available</h3>
          <p>Get the new files, then run <code>docker compose up -d --build</code>. Your data stays.</p>
        </div>
        <a class="bt pr" href={v.latest.url} target="_blank" rel="noreferrer">What is new</a>
      </div>
    </section>{/if}
  {#if v?.proxy}<section class="cd">
      <div class="hd">
        <div>
          <h3>Tell Jellynfo about your reverse proxy</h3>
          <p>
            Visitors come in through {v.proxy}, so in the activity log they all have that address. Add
            <code>TRUSTED_PROXIES={v.proxy}</code> to <code>.env</code>, then run <code>docker compose up -d --force-recreate</code>.
          </p>
        </div>
      </div>
    </section>{/if}
  <div class="r2">
    <section class="cd">
      <div class="hd"><div><h3>What it knows</h3></div></div>
      {#if v}<dl class="kv one">
          <div>
            <dt>{ME.account.all ? 'Plays recorded' : 'Your plays'}</dt>
            <dd>{num(v.counts.plays)}</dd>
          </div>
          {#if v.counts.since}<div>
              <dt>The first one</dt>
              <dd>{fd(cday(wall(v.counts.since)), true)}</dd>
            </div>{/if}
          <div>
            <dt>Files in the library</dt>
            <dd>{num(v.counts.items)}</dd>
          </div>
          {#if v.counts.people != null}<div>
              <dt>People</dt>
              <dd>{num(v.counts.people)}</dd>
            </div>{/if}
          {#if v.counts.size}<div>
              <dt>Size of the database</dt>
              <dd>{size(v.counts.size)}</dd>
            </div>{/if}
        </dl>{/if}
    </section>
    <section class="cd">
      <div class="hd"><div><h3>How it runs</h3></div></div>
      {#if v}<dl class="kv one">
          <div>
            <dt>Running for</dt>
            <dd>{cap(since(v.started))}</dd>
          </div>
          {#if v.memory}<div>
              <dt>Memory</dt>
              <dd>{size(v.memory)}</dd>
            </div>{/if}
          <div>
            <dt>Database</dt>
            <dd>PostgreSQL {v.counts.postgres || ''}</dd>
          </div>
          <div>
            <dt>Built with</dt>
            <dd>{(v.go || 'Go').replace('go', 'Go ')}, Svelte</dd>
          </div>
          {#if isAdmin()}<div>
              <dt>Last backup</dt>
              <dd>{v.backup ? cap(ago(wall(v.backup))) : 'None yet'}, <a class="lk" href="settings/backups">Backups</a></dd>
            </div>
            <div>
              <dt>Encryption key</dt>
              <dd>{v.keyFrom?.includes('/') ? 'Made by Jellynfo, kept in the data folder' : `From ${v.keyFrom || 'SECRET_KEY'}`}</dd>
            </div>{/if}
        </dl>{/if}
    </section>
  </div>
  <section class="cd">
    <div class="hd"><div><h3>Connected to</h3></div></div>
    <ul class="rws">
      {#each servers as s (s.id)}<li>
          <span class="ico"><Icon n="server" s={18} /></span><span class="el">
            <b class="el">{s.name}</b><small class="el">
              {s.kind === 'emby' ? 'Emby' : 'Jellyfin'}
              {s.version}, {s.online ? 'connected' : 'offline'}
            </small>
          </span><a class="cp" href={s.url} target="_blank" rel="noreferrer">Open<Icon n="open" s={15} /></a>
        </li>{/each}
    </ul>
    {#if !servers.length}<p class="mu">
        No server yet.{#if isAdmin()}
          <a class="lk" href="settings/servers">Connect Jellyfin</a>{/if}
      </p>{/if}
  </section>
  <section class="cd">
    <div class="hd"><div><h3>How things are counted</h3></div></div>
    <dl class="abq">
      <div>
        <dt>A play</dt>
        <dd>
          Everything one person watched of one title, until they stop. Coming back within {set.mergeHours === 1
            ? 'an hour'
            : `${set.mergeHours} hours`} continues the same play. Anything shorter than {set.minSeconds} seconds is left out.
        </dd>
      </div>
      <div>
        <dt>Hours</dt>
        <dd>The time that was really played. Pauses do not count, and neither does skipping ahead.</dd>
      </div>
      <div>
        <dt>Finished</dt>
        <dd>At least {set.finishedPct}% of the title was reached.</dd>
      </div>
      <div>
        <dt>Last played</dt>
        <dd>
          From Jellynfo's own history, and from what your server remembers. So it also works for titles that were watched before Jellynfo
          was there.
        </dd>
      </div>
      <div>
        <dt>A day</dt>
        <dd>
          Starts at {hh(SIX / 60)}, so that a late film still belongs to the evening. The clock is that of {set.timeZone.replace(
            /_/g,
            ' ',
          )}.
        </dd>
      </div>
      <div>
        <dt>Direct play, direct stream, transcode</dt>
        <dd>The file is sent as it is, only its container is changed, or the server converts picture or sound while it plays.</dd>
      </div>
      <div>
        <dt>Away from home</dt>
        <dd>The stream went to an address outside your private network.</dd>
      </div>
    </dl>
  </section>
  <div class="r2">
    <section class="cd">
      <div class="hd"><div><h3>Good to know</h3></div></div>
      <ul class="abl">
        <li>Press <kbd>/</kbd> to search from anywhere. It also understands questions, such as "last weekend" or "unfinished".</li>
        <li>The <Icon n="open" s={15} /> next to a title opens it in Jellyfin or Emby.</li>
        <li>Hover over or tap any chart for its numbers. The table button shows them all.</li>
        <li>In most browsers you can install Jellynfo as an app, from the menu of the browser.</li>
      </ul>
    </section>
    <section class="cd">
      <div class="hd"><div><h3>Privacy</h3></div></div>
      <ul class="abl">
        <li>Everything stays on your machine. Jellynfo sends no statistics and loads nothing from other websites.</li>
        <li>It only talks to your media server, and to the services you set up yourself: alerts, address lookup and Jellystat.</li>
        <li>Stored keys are encrypted, passwords can't be read back.</li>
        <li>
          Jellynfo is free software under the AGPL-3.0. <a class="lk" href="https://github.com/RollerSweet/jellynfo" target="_blank" rel="noreferrer">
            Source code
          </a>
        </li>
        <li>
          It is an independent project, not made or endorsed by Jellyfin, Emby or Jellystat. <a class="lk" href="licenses.txt" target="_blank">
            Software it uses
          </a>
        </li>
      </ul>
    </section>
  </div>
</div>
