<script lang="ts">
  // Puts a report together: its period and its parts. The preview beside it follows along.
  import { fresh, V } from '../lib/app.svelte';
  import { iso, TODAY } from '../lib/clock';
  import { KINDS, KN, LIBS, PEO } from '../lib/model';
  import { RANGES, rangeKey, TYPES, blank, type Block, type Dataset, type Spec } from '../views/reports';
  import Icon from '../ui/Icon.svelte';
  let { spec = $bindable(), sets }: { spec: Spec; sets: Dataset[] } = $props();
  let open = $state(-1),
    filt = $state(-1);
  const people = $derived(fresh(() => PEO.map((p) => [p.i, p.n] as [number, string])));
  const libs = $derived(fresh(() => LIBS.filter((l) => l.tracked && !l.removed).map((l) => [l.id, l.name] as [number, string])));
  const range = (v: string) => {
    const [kind, days] = v.split(':');
    spec.range = kind === 'dates' ? { kind, from: iso(TODAY - 29), to: iso(TODAY) } : { kind, ...(days ? { days: +days } : {}) };
  };
  const add = (type: string) => {
    spec.blocks.push(blank(type));
    open = spec.blocks.length - 1;
    filt = -1;
  };
  const move = (i: number, by: number) => {
    const l = spec.blocks,
      x = l[i];
    l[i] = l[i + by];
    l[i + by] = x;
    if (open === i) open = i + by;
  };
  const drop = (i: number) => {
    spec.blocks.splice(i, 1);
    open = -1;
  };
  const setOf = (b: Block) => sets.find((s) => s.key === b.data) || sets[0];
  /* what fits one kind of data may not exist in another */
  function data(b: Block, key: string) {
    const s = sets.find((x) => x.key === key)!;
    b.data = key;
    b.by = s.groups?.[0]?.key;
    b.measure = s.measures?.[0]?.key;
    b.columns = s.columns.slice(0, 5).map((c) => c.key);
    b.sort = '';
    b.filter = {};
  }
  const flip = (l: any[] | undefined, v: any) => (l?.includes(v) ? l.filter((x) => x !== v) : [...(l || []), v]);
  const chosen = (b: Block) =>
    (b.filter.people?.length ? 1 : 0) +
    (b.filter.libraries?.length ? 1 : 0) +
    (b.filter.kinds?.length ? 1 : 0) +
    (b.filter.methods?.length ? 1 : 0) +
    (b.filter.state ? 1 : 0) +
    (b.filter.place ? 1 : 0);
  const label = (b: Block) =>
    b.title ||
    (b.type === 'text' || b.type === 'heading'
      ? b.text?.slice(0, 40)
      : b.type === 'number' || b.type === 'chart'
        ? setOf(b).measures?.find((m) => m.key === b.measure)?.name
        : b.type === 'table'
          ? setOf(b).name
          : '') ||
    'Untitled';
  const usable = (b: Block) => (void V.n, sets.filter((s) => (b.type === 'table' ? true : s.measures?.length)));
</script>

<section class="cd">
  <div class="fm">
    <label class="fi"><span>Name</span><input type="text" bind:value={spec.title} maxlength="120" required /></label>
    <label class="fi">
      <span>Period</span><select value={rangeKey(spec.range)} onchange={(e) => range(e.currentTarget.value)}>
        {#each RANGES as [v, n] (v)}<option value={v}>{n}</option>{/each}{#if !RANGES.some((r) => r[0] === rangeKey(spec.range))}<option
            value={rangeKey(spec.range)}
          >
            The last {spec.range.days} days
          </option>{/if}
      </select>
    </label>
    {#if spec.range.kind === 'dates'}<div class="fg">
        <label class="fi"><span>From</span><input type="date" bind:value={spec.range.from} max={spec.range.to} required /></label><label
          class="fi"
        >
          <span>To</span><input type="date" bind:value={spec.range.to} min={spec.range.from} required />
        </label>
      </div>{/if}
  </div>
</section>
<section class="cd">
  <div class="hd"><div><h3>Parts</h3></div></div>
  <ol class="pts">
    {#each spec.blocks as b, i (b)}<li class={open === i ? 'on' : ''}>
        <div class="pt0">
          <button
            type="button"
            class="ptb"
            onclick={() => {
              open = open === i ? -1 : i;
              filt = -1;
            }}
            aria-expanded={open === i}
          >
            <Icon n={TYPES.find((t) => t[0] === b.type)?.[2] || 'doc'} s={17} /><span class="el">
              <b class="el">{label(b)}</b><small>{TYPES.find((t) => t[0] === b.type)?.[1]}{chosen(b) ? ', filtered' : ''}</small>
            </span>
          </button><button type="button" class="ib" onclick={() => move(i, -1)} disabled={!i} aria-label="Move up">
            <Icon n="up" s={16} />
          </button><button
            type="button"
            class="ib"
            onclick={() => move(i, 1)}
            disabled={i === spec.blocks.length - 1}
            aria-label="Move down"
          >
            <Icon n="down" s={16} />
          </button><button type="button" class="ib" onclick={() => drop(i)} aria-label="Remove this part"><Icon n="trash" s={16} /></button>
        </div>
        {#if open === i}<div class="fm">
            {#if b.type === 'text'}<label class="fi">
                <span>Text</span><textarea rows="4" bind:value={b.text} maxlength="4000"></textarea>
              </label>
            {:else if b.type === 'heading'}<label class="fi">
                <span>Heading</span><input type="text" bind:value={b.title} maxlength="120" />
              </label>
            {:else}
              <label class="fi"><span>Title <em>optional</em></span><input type="text" bind:value={b.title} maxlength="120" /></label>
              {#if b.type !== 'posters'}{const s = $derived(setOf(b))}
                <label class="fi">
                  <span>About</span><select value={b.data} onchange={(e) => data(b, e.currentTarget.value)}>
                    {#each usable(b) as x (x.key)}<option value={x.key}>{x.name}</option>{/each}
                  </select>
                </label>
                {#if b.type === 'table'}<fieldset class="cks two">
                    <legend>Columns</legend>{#each s.columns as c (c.key)}<label class="ckb">
                        <input
                          type="checkbox"
                          checked={b.columns?.includes(c.key)}
                          onchange={() =>
                            (b.columns = s.columns
                              .map((x) => x.key)
                              .filter((k) => (k === c.key ? !b.columns?.includes(k) : b.columns?.includes(k))))}
                        /><span><Icon n="check" s={15} /></span>{c.name}
                      </label>{/each}
                  </fieldset>
                  <div class="fg">
                    <label class="fi">
                      <span>Sort by</span><select value={b.sort || ''} onchange={(e) => (b.sort = e.currentTarget.value)}>
                        <option value="">As usual</option>{#each s.columns as c (c.key)}<option value={c.key}>{c.name}</option>{/each}
                      </select>
                    </label><label class="fi">
                      <span>Order</span><select value={b.up ? 'up' : ''} onchange={(e) => (b.up = !!e.currentTarget.value)}>
                        <option value="">Largest or newest first</option><option value="up">Smallest or oldest first</option>
                      </select>
                    </label>
                  </div>
                {:else}<label class="fi">
                    <span>Show</span><select bind:value={b.measure}>
                      {#each s.measures || [] as m (m.key)}<option value={m.key}>{m.name}</option>{/each}
                    </select>
                  </label>
                  {#if b.type === 'chart'}<div class="fg">
                      <label class="fi">
                        <span>For each</span><select bind:value={b.by}>
                          {#each s.groups || [] as g (g.key)}<option value={g.key}>{g.name}</option>{/each}
                        </select>
                      </label><label class="fi">
                        <span>As</span><select bind:value={b.shape}>
                          <option value="bars">Bars with names</option><option value="columns">Columns</option><option value="line">
                            Line
                          </option>
                        </select>
                      </label>
                    </div>{/if}{/if}
              {/if}
              {#if b.type !== 'number'}<label class="fi">
                  <span>How many</span><input
                    type="number"
                    min="1"
                    max={b.type === 'posters' ? 24 : 500}
                    value={b.limit || ''}
                    placeholder={b.type === 'posters' ? '6' : 'As many as fit'}
                    oninput={(e) => (b.limit = +e.currentTarget.value || undefined)}
                  />
                </label>{/if}
              {#if b.type === 'posters' || b.data === 'plays' || b.data === 'titles' || b.data === 'libraries'}
                {#if filt !== i}<button type="button" class="lk skp" onclick={() => (filt = i)}>
                    {chosen(b) ? 'Change the filter' : 'Only some of it'}
                  </button>
                {:else}
                  {#if b.data !== 'libraries'}<div class="fi">
                      <span>Kind</span>
                      <div class="cps">
                        {#each KINDS as k (k)}<button
                            type="button"
                            class="cp {b.filter.kinds?.includes(k) ? 'on' : ''}"
                            aria-pressed={!!b.filter.kinds?.includes(k)}
                            onclick={() => (b.filter.kinds = flip(b.filter.kinds, k))}
                          >
                            {KN[k]}
                          </button>{/each}
                      </div>
                    </div>{/if}
                  {#if libs.length > 1}<div class="fi">
                      <span>Library</span>
                      <div class="cps">
                        {#each libs as [id, n] (id)}<button
                            type="button"
                            class="cp {b.filter.libraries?.includes(id) ? 'on' : ''}"
                            aria-pressed={!!b.filter.libraries?.includes(id)}
                            onclick={() => (b.filter.libraries = flip(b.filter.libraries, id))}
                          >
                            <span class="el">{n}</span>
                          </button>{/each}
                      </div>
                    </div>{/if}
                  {#if b.type === 'posters' || b.data === 'plays'}
                    <div class="fi">
                      <span>People</span>
                      <div class="cps">
                        {#each people as [id, n] (id)}<button
                            type="button"
                            class="cp {b.filter.people?.includes(id) ? 'on' : ''}"
                            aria-pressed={!!b.filter.people?.includes(id)}
                            onclick={() => (b.filter.people = flip(b.filter.people, id))}
                          >
                            <span class="el">{n}</span>
                          </button>{/each}
                      </div>
                    </div>
                    <div class="fi">
                      <span>Playback</span>
                      <div class="cps">
                        {#each [['direct', 'Direct play'], ['remux', 'Direct stream'], ['transcode', 'Transcoded']] as [k, n] (k)}<button
                            type="button"
                            class="cp {b.filter.methods?.includes(k) ? 'on' : ''}"
                            aria-pressed={!!b.filter.methods?.includes(k)}
                            onclick={() => (b.filter.methods = flip(b.filter.methods, k))}
                          >
                            {n}
                          </button>{/each}
                      </div>
                    </div>
                    <div class="fg">
                      <label class="fi">
                        <span>Result</span><select
                          value={b.filter.state || ''}
                          onchange={(e) => (b.filter.state = e.currentTarget.value || undefined)}
                        >
                          <option value="">Any</option><option value="finished">Finished</option><option value="unfinished">
                            Not finished
                          </option><option value="again">Seen before</option>
                        </select>
                      </label><label class="fi">
                        <span>Where</span><select
                          value={b.filter.place || ''}
                          onchange={(e) => (b.filter.place = e.currentTarget.value || undefined)}
                        >
                          <option value="">Anywhere</option><option value="home">At home</option><option value="away">Away</option>
                        </select>
                      </label>
                    </div>{/if}
                {/if}
              {/if}
            {/if}
          </div>{/if}
      </li>{/each}
  </ol>
  {#if !spec.blocks.length}<p class="mu">Add the first part.</p>{/if}
  <div class="cps mt">
    {#each TYPES as [t, n, ic] (t)}<button type="button" class="cp" onclick={() => add(t)}><Icon n={ic} s={15} />{n}</button>{/each}
  </div>
</section>
