<script lang="ts">
  // Messages to a phone, a chat, or any other program.
  import { del, post, put } from '../lib/api';
  import { fresh, say } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { act, loader } from '../lib/load.svelte';
  import { SRV } from '../lib/model';
  import { low } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  import Sure from '../ui/Sure.svelte';

  interface Hook {
    id: number;
    name: string;
    kind: string;
    events: string[];
    server: number | null;
    hint: string;
    template: string;
    options: any;
    enabled: boolean;
    sent: number | null;
    status: number;
    error: string;
    failures: number;
  }
  const data = loader<{ list: Hook[]; events: { key: string; name: string }[] }>('api/webhooks');
  const servers = $derived(fresh(() => SRV.map((s) => ({ id: s.id, name: s.name }))));
  /* what each service needs: the label of its address, of its token, of the receiver */
  const KIND: Record<string, { n: string; url?: string; ph?: string; tok?: string; must?: boolean; chat?: string; help: string }> = {
    ntfy: {
      n: 'ntfy',
      url: 'Address of the topic',
      ph: 'https://ntfy.sh/my-topic',
      tok: 'Access token',
      help: 'Works with ntfy.sh and with your own ntfy server.',
    },
    telegram: {
      n: 'Telegram',
      tok: 'Token of the bot',
      must: true,
      chat: 'Chat ID',
      help: 'Make a bot with @BotFather, write to it once, and enter its token and your chat ID.',
    },
    discord: {
      n: 'Discord',
      url: 'Webhook address',
      ph: 'https://discord.com/api/webhooks/…',
      help: 'In Discord: channel settings, Integrations, Webhooks.',
    },
    slack: {
      n: 'Slack',
      url: 'Webhook address',
      ph: 'https://hooks.slack.com/services/…',
      help: 'Make an incoming webhook for a channel in your Slack workspace.',
    },
    gotify: {
      n: 'Gotify',
      url: 'Address of Gotify',
      ph: 'https://gotify.example.com',
      tok: 'Token of the application',
      must: true,
      help: 'Make an application in Gotify and copy its token.',
    },
    pushover: {
      n: 'Pushover',
      tok: 'API token of the application',
      must: true,
      chat: 'User key',
      help: 'Make an application at pushover.net.',
    },
    generic: {
      n: 'Another program',
      url: 'Address',
      ph: 'https://example.com/hook',
      help: 'Sends JSON with POST. Useful for Home Assistant, n8n and your own scripts.',
    },
  };
  const DEFAULT = ['playback.unfinished', 'media.added', 'summary.week', 'server.offline', 'task.failed'];
  let edit = $state<any>(null),
    busy = $state(false),
    bad = $state(''),
    drop = $state<Hook | null>(null),
    testing = $state(0);
  const add = () => {
    bad = '';
    edit = {
      id: 0,
      name: '',
      kind: 'ntfy',
      events: [...DEFAULT],
      server: 0,
      url: '',
      token: '',
      chat: '',
      secret: '',
      headers: '',
      template: '',
      priority: 0,
      enabled: true,
      more: false,
    };
  };
  const open = (h: Hook) => {
    bad = '';
    edit = {
      ...h,
      server: h.server || 0,
      url: '',
      token: '',
      chat: '',
      secret: '',
      headers: '',
      priority: h.options?.priority || 0,
      more: !!h.template,
    };
  };
  const names = (h: Hook) => h.events.map((e) => data.v?.events.find((x) => x.key === e)?.name).filter(Boolean) as string[];
  async function save(e: Event) {
    e.preventDefault();
    if (busy) return;
    busy = true;
    bad = '';
    const x = edit,
      o: any = {
        name: x.name,
        kind: x.kind,
        events: x.events,
        server: x.server || null,
        template: x.template,
        options: x.priority ? { priority: x.priority } : {},
        enabled: x.enabled,
      };
    /* parts that are stored already are only sent when they change */
    for (const k of ['url', 'token', 'chat', 'secret']) if (x[k].trim()) o[k] = x[k].trim();
    if (x.headers.trim())
      o.headers = Object.fromEntries(
        x.headers
          .split('\n')
          .map((l: string) => [l.slice(0, l.indexOf(':')).trim(), l.slice(l.indexOf(':') + 1).trim()])
          .filter((p: string[]) => p[0] && p[1]),
      );
    try {
      const r = x.id ? await put('api/webhooks/' + x.id, o) : await post('api/webhooks', o);
      edit = null;
      await data.again();
      say(
        r.lost
          ? 'Saved. This is another address, so the token and headers of the old one are gone. Enter them again if it needs them.'
          : 'Saved. Send a test to see whether it arrives.',
      );
    } catch (e) {
      bad = e.message;
    }
    busy = false;
  }
  async function test(h: Hook) {
    testing = h.id;
    await act(() => post(`api/webhooks/${h.id}/test`), 'Sent. Check whether it arrived.');
    testing = 0;
    data.again();
  }
  const turn = (h: Hook, enabled: boolean) =>
    act(async () => {
      await put('api/webhooks/' + h.id, {
        name: h.name,
        kind: h.kind,
        events: h.events,
        server: h.server,
        template: h.template,
        options: h.options,
        enabled,
      });
      await data.again();
    });
</script>

{#if data.v}
  {#each data.v.list as h (h.id)}{#if edit?.id !== h.id}
      <section class="cd">
        <div class="hd">
          <div>
            <h3>{h.name}</h3>
            <p>{KIND[h.kind]?.n || h.kind}{h.hint && h.hint !== h.name ? `, ${h.hint}` : ''}</p>
          </div>
          <label class="sw one">
            <input type="checkbox" checked={h.enabled} onchange={(e) => turn(h, e.currentTarget.checked)} aria-label="Use {h.name}" /><span
            ></span>
          </label>
        </div>
        <p class={h.enabled ? '' : 'mu'}>
          {h.events.length
            ? names(h)
                .map((n, i) => (i ? low(n) : n))
                .join(', ') + '.'
            : 'Only for reports.'}
        </p>
        {#if h.error}<p class="err mt">The last message did not arrive: {low(h.error)}</p>{:else if h.sent}<p class="mu">
            Last message {ago(wall(h.sent))}
          </p>{/if}
        <div class="acts l">
          <button type="button" class="bt" onclick={() => test(h)} disabled={testing === h.id}>
            <Icon n="bell" s={17} />{testing === h.id ? 'Sending…' : 'Send a test'}
          </button><button type="button" class="bt" onclick={() => open(h)}><Icon n="edit" s={17} />Change</button><button
            type="button"
            class="bt"
            onclick={() => (drop = h)}
          >
            <Icon n="trash" s={17} />Delete
          </button>
        </div>
      </section>{/if}{/each}
  {#if edit}{const k = $derived(KIND[edit.kind])}
    <section class="cd">
      <div class="hd"><div><h3>{edit.id ? edit.name : 'New alert'}</h3></div></div>
      <form class="fm nar" onsubmit={save}>
        <label class="fi">
          <span>Send to</span><select bind:value={edit.kind} disabled={!!edit.id} {@attach focusIt}>
            {#each Object.entries(KIND) as [v, x] (v)}<option value={v}>{x.n}</option>{/each}
          </select><small>{k.help}</small>
        </label>
        {#if k.url}<label class="fi">
            <span>{k.url}</span><input
              type="text"
              bind:value={edit.url}
              placeholder={edit.id ? `Stored, on ${edit.hint}` : k.ph}
              required={!edit.id}
              inputmode="url"
              autocapitalize="off"
              autocomplete="off"
              spellcheck="false"
            />
          </label>{/if}
        {#if k.tok}<label class="fi">
            <span>
              {k.tok}{#if !k.must}<em>optional</em>{/if}
            </span><input
              type="password"
              bind:value={edit.token}
              autocomplete="off"
              placeholder={edit.id ? 'Stored, encrypted' : ''}
              required={k.must && !edit.id}
            />
          </label>{/if}
        {#if k.chat}<label class="fi">
            <span>{k.chat}</span><input
              type="text"
              bind:value={edit.chat}
              autocomplete="off"
              placeholder={edit.id ? 'Stored, encrypted' : ''}
              required={!edit.id}
            />
          </label>{/if}
        <fieldset class="cks">
          <legend>Tell me when</legend>{#each data.v.events as e (e.key)}<label class="ckb">
              <input type="checkbox" value={e.key} bind:group={edit.events} /><span><Icon n="check" s={15} /></span>{e.name}
            </label>{/each}
        </fieldset>
        {#if servers.length > 1}<label class="fi">
            <span>For</span><select bind:value={edit.server}>
              <option value={0}>All servers</option>{#each servers as s (s.id)}<option value={s.id}>{s.name}</option>{/each}
            </select>
          </label>{/if}
        <label class="fi">
          <span>Name <em>optional</em></span><input type="text" bind:value={edit.name} maxlength="80" placeholder="My phone" />
        </label>
        {#if edit.more}
          {#if ['ntfy', 'gotify'].includes(edit.kind)}<label class="fi">
              <span>Priority</span><select bind:value={edit.priority}>
                <option value={0}>Normal</option>{#each edit.kind === 'ntfy' ? [1, 2, 3, 4, 5] : [1, 2, 4, 6, 8, 10] as p (p)}<option
                    value={p}
                  >
                    {p}
                  </option>{/each}
              </select>
            </label>{/if}
          <label class="fi">
            <span>Your own text <em>optional</em></span><textarea
              rows="3"
              bind:value={edit.template}
              placeholder={edit.kind === 'generic' ? '{"message": "{{title}}: {{text}}"}' : '{{person}} is watching {{name}}'}
              spellcheck="false"></textarea><small>
              Words in double braces are filled in: title, text, link, time, event, person, name, device, percent, minutes.
            </small>
          </label>
          {#if edit.kind === 'generic'}<label class="fi">
              <span>Signing secret <em>optional</em></span><input type="password" bind:value={edit.secret} autocomplete="off" /><small>
                The receiver can then check where a message comes from: X-Jellynfo-Signature is the HMAC-SHA256 of X-Jellynfo-Timestamp, a
                dot and the message.
              </small>
            </label>
            <label class="fi">
              <span>Extra headers <em>optional</em></span><textarea
                rows="2"
                bind:value={edit.headers}
                placeholder="Authorization: Bearer …"
                spellcheck="false"></textarea>
            </label>{/if}
        {:else}<button type="button" class="lk skp" onclick={() => (edit.more = true)}>More options</button>{/if}
        {#if bad}<p class="err" role="alert">{bad}</p>{/if}
        <div class="acts">
          <button type="button" class="bt" onclick={() => (edit = null)}>Cancel</button><button type="submit" class="bt pr" disabled={busy}>
            {busy ? 'Saving…' : 'Save'}
          </button>
        </div>
      </form>
    </section>
  {:else}
    {#if !data.v.list.length}<section class="cd emp">
        <h3>No alerts yet</h3>
        <p class="mu">
          Get a message when someone stops halfway, when something new arrives, when the server goes offline, or a summary once a week.
        </p>
        <button type="button" class="bt pr" onclick={add}>Make the first one</button>
      </section>
    {:else}<button type="button" class="bt" onclick={add}><Icon n="plus" s={17} />Add another</button>{/if}
  {/if}
{:else}<p class="mu late">{data.bad || 'One moment…'}</p>{/if}
{#if drop}{const h = $derived(drop)}<Sure
    title="Delete {h.name}?"
    text="It stops at once. Reports that are sent this way stop as well."
    yes="Delete"
    run={async () => {
      await del('api/webhooks/' + h.id);
      await data.again();
    }}
    close={() => (drop = null)}
  />{/if}
