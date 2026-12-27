<script lang="ts">
  // Who may open Jellynfo, and what they see there.
  import { del, patch, post } from '../lib/api';
  import { fresh, reloadNow, say } from '../lib/app.svelte';
  import { ago, wall } from '../lib/clock';
  import { act, copy, loader } from '../lib/load.svelte';
  import { ME, SRV } from '../lib/model';
  import { cap } from '../lib/words';
  import Icon from '../ui/Icon.svelte';
  import { focusIt } from '../ui/late';
  import Sure from '../ui/Sure.svelte';
  import Switch from '../ui/Switch.svelte';

  interface Account {
    id: number;
    name: string;
    role: string;
    seesAll: boolean;
    temporary: boolean;
    disabled: boolean;
    person: number | null;
    totp: boolean;
    server: number | null;
    seen: number | null;
    me: boolean;
  }
  const list = loader<Account[]>('api/accounts');
  const people = $derived(
    fresh(() => ME.people.filter((p: any) => !p.removed).map((p: any) => ({ id: p.id, name: p.name }))) as { id: number; name: string }[],
  );
  let adding = $state(false),
    x = $state({ name: '', role: 'viewer', seesAll: false, person: 0 }),
    made = $state<{ name: string; password: string } | null>(null),
    bad = $state(''),
    open = $state(0),
    drop = $state<Account | null>(null);
  async function add(e: Event) {
    e.preventDefault();
    bad = '';
    try {
      const r = await post('api/accounts', { ...x, person: x.person || null });
      made = { name: x.name, password: r.password };
      adding = false;
      x = { name: '', role: 'viewer', seesAll: false, person: 0 };
      await list.again();
    } catch (e) {
      bad = e.message;
    }
  }
  async function change(a: Account, o: any) {
    const ok = await act(async () => {
      await patch('api/accounts/' + a.id, o);
      if (a.me) await reloadNow();
    }, 'Saved');
    if (!ok) list.clear(); // puts the old choice back on the screen
    await list.again();
  }
  const fresh1 = (a: Account) =>
    act(async () => {
      made = { name: a.name, password: (await post(`api/accounts/${a.id}/password`)).password };
      await list.again();
    });
  const what = (a: Account) =>
    [
      a.role === 'admin'
        ? 'Administrator'
        : a.seesAll
          ? 'Sees everyone'
          : `Sees ${people.find((p) => p.id === a.person)?.name || 'nobody yet'}`,
      a.server ? `signs in with ${SRV.find((s) => s.id === a.server)?.name || 'the media server'}` : '',
      a.totp ? 'two-step sign-in' : '',
      a.temporary ? 'has not chosen a password yet' : '',
      a.disabled ? 'blocked' : '',
    ]
      .filter(Boolean)
      .join(', ');
</script>

{#if made}{const m = $derived(made)}
  <section class="cd">
    <div class="hd">
      <div>
        <h3>A password for {m.name}</h3>
        <p>It works once. {m.name} then chooses a password of their own.</p>
      </div>
    </div>
    <div class="cpy"><code>{m.password}</code><button type="button" class="bt pr" onclick={() => copy(m.password)}>Copy</button></div>
    <div class="acts l"><button type="button" class="bt" onclick={() => (made = null)}>Done</button></div>
  </section>{/if}
<section class="cd">
  <div class="hd">
    <div>
      <h3>Accounts</h3>
      <p>People who can open Jellynfo. This is separate from who is watching.</p>
    </div>
  </div>
  <ul class="rws acc">
    {#each list.v || [] as a (a.id)}<li class={a.disabled ? 'off' : ''}>
        <span class="ico"><Icon n={a.role === 'admin' ? 'key' : 'user'} s={18} /></span><span class="el">
          <b class="el">{a.name}{a.me ? ' (you)' : ''}</b><small>{cap(what(a))}</small>
        </span><small>{a.seen ? `Here ${ago(wall(a.seen))}` : 'Never signed in'}</small><button
          type="button"
          class="cp"
          onclick={() => (open = open === a.id ? 0 : a.id)}
          aria-expanded={open === a.id}
        >
          {open === a.id ? 'Close' : 'Change'}
        </button>
        {#if open === a.id}<div class="ac0">
            <div class="fg">
              <label class="fi">
                <span>Role</span><select value={a.role} onchange={(e) => change(a, { role: e.currentTarget.value })}>
                  <option value="viewer">Viewer</option><option value="admin">Administrator</option>
                </select><small>{a.role === 'admin' ? 'Sees and changes everything.' : 'Can look, and nothing else.'}</small>
              </label>
              <label class="fi">
                <span>Is this person</span><select value={a.person || 0} onchange={(e) => change(a, { person: +e.currentTarget.value })}>
                  <option value={0}>Nobody in particular</option>{#each people as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
                </select>
              </label>
            </div>
            {#if a.role !== 'admin'}<Switch
                on={a.seesAll}
                set={(v) => change(a, { seesAll: v })}
                name="Sees everyone's history"
                note="Otherwise only what this person watched."
              />{/if}
            {#if !a.me}<Switch on={!a.disabled} set={(v) => change(a, { disabled: !v })} name="Can sign in" />{/if}
            <div class="acts l">
              {#if !a.me && !a.server}<button type="button" class="bt" onclick={() => fresh1(a)}>
                  New password
                </button>{/if}{#if a.totp && !a.me}<button type="button" class="bt" onclick={() => change(a, { totpOff: true })}>
                  Switch two-step sign-in off
                </button>{/if}<button type="button" class="bt" onclick={() => (drop = a)}><Icon n="trash" s={17} />Delete</button>
            </div>
          </div>{/if}
      </li>{/each}
  </ul>
  {#if adding}<form class="fm nar mt" onsubmit={add}>
      <label class="fi">
        <span>Name to sign in with</span><input
          type="text"
          bind:value={x.name}
          maxlength="80"
          autocomplete="off"
          autocapitalize="off"
          required
          {@attach focusIt}
        />
      </label>
      <label class="fi">
        <span>Role</span><select bind:value={x.role}>
          <option value="viewer">Viewer: can look, and nothing else</option><option value="admin">
            Administrator: sees and changes everything
          </option>
        </select>
      </label>
      {#if x.role !== 'admin'}<label class="fi">
          <span>Is this person</span><select bind:value={x.person}>
            <option value={0}>Nobody in particular</option>{#each people as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
          </select><small>Viewers see the history of this person.</small>
        </label>
        <Switch on={x.seesAll} set={(v) => (x.seesAll = v)} name="Sees everyone's history" />{/if}
      {#if bad}<p class="err" role="alert">{bad}</p>{/if}
      <div class="acts">
        <button type="button" class="bt" onclick={() => (adding = false)}>Cancel</button><button type="submit" class="bt pr">Add</button>
      </div>
    </form>
  {:else}<div class="acts l">
      <button
        type="button"
        class="bt"
        onclick={() => {
          made = null;
          bad = '';
          adding = true;
        }}
      >
        <Icon n="plus" s={17} />Add someone
      </button>
    </div>{/if}
</section>
<p class="mu fs0">
  People can also sign in with their Jellyfin or Emby account. Allow it per server under <a class="lk" href="settings/servers">Servers</a>.
</p>
{#if drop}{const a = $derived(drop)}<Sure
    title="Delete the account {a.name}?"
    text="{a.me
      ? 'This is your own account. You are signed out at once.'
      : 'It can no longer be used. What this person watched stays.'}{a.role === 'admin' ? ' API keys made with it stop working.' : ''}"
    yes="Delete"
    run={async () => {
      await del('api/accounts/' + a.id);
      if (a.me) location.reload();
      await list.again();
      say('Deleted');
    }}
    close={() => (drop = null)}
  />{/if}
