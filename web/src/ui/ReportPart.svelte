<script lang="ts">
  // One part of a report, drawn.
  import { fresh } from '../lib/app.svelte';
  import { titleOf } from '../lib/model';
  import { hrs, pl } from '../lib/words';
  import { chart, rightAlign, sheet, type Out } from '../views/reports';
  import Cols from './Cols.svelte';
  import HBars from './HBars.svelte';
  import Open from './Open.svelte';
  import Plot from './Plot.svelte';
  import Po from './Po.svelte';
  import Tbl from './Tbl.svelte';
  let { o }: { o: Out } = $props();
  const c = $derived(o.type === 'chart' && !o.problem ? fresh(() => chart(o)) : null);
  const t = $derived(o.type === 'table' && !o.problem ? fresh(() => sheet(o)) : null);
  const name = $derived(o.title || o.name || 'Table');
</script>

{#if o.problem}<section class="cd">
    <h3>{o.title || 'This part'}</h3>
    <p class="mu">It could not be worked out: {o.problem}.</p>
  </section>
{:else if o.type === 'heading'}<h2 class="rph">{o.title || o.text}</h2>
{:else if o.type === 'text'}<section class="cd">
    {#if o.title}<h3>{o.title}</h3>{/if}
    <p class="rpt">{o.text}</p>
  </section>
{:else if o.type === 'number'}<section class="cd kp">
    <span>{o.title || o.name}</span><strong>{o.shown}</strong>{#if o.title && o.title !== o.name}<p>{o.name}</p>{/if}
  </section>
{:else if o.type === 'posters'}<section class="cd">
    <div class="hd"><div><h3>{o.title || 'Most watched'}</h3></div></div>
    {#if o.posters?.length}<div class="rpp">
        {#each o.posters as p, i (p.id)}{const x = $derived(fresh(() => titleOf(p.id)))}
          <div class="pcd">
            {#if x}<a href="title/{p.id}"><Po t={x} big w={240} /></a><Open id={p.id} sv={x.sv} name={p.name} />{/if}<a
              class="pcn"
              href="title/{p.id}"
            >
              <b class="el">{i + 1}. {p.name}</b><small class="el">{hrs(p.hours * 60)} h, {pl(p.plays, 'play')}</small>
            </a>
          </div>{/each}
      </div>{:else}<p class="mu">Nothing was watched in this period.</p>{/if}
  </section>
{:else if c}<section class="cd">
    <div class="hd">
      <div>
        <h3>{o.title || o.name}</h3>
        {#if o.title && o.name}<p>{o.name}</p>{/if}
      </div>
      {#if o.rows?.length}<Tbl of={name} tb={c.tb} {name} />{/if}
    </div>
    {#if !o.rows?.length}<p class="mu">Nothing in this period.</p>{:else if c.bars}<HBars l={c.bars} />{:else if c.line}<Plot
        v={c.line}
        h={210}
      />{:else if c.cols}<Cols v={c.cols} h={210} />{/if}
  </section>
{:else if t}<section class="cd">
    {#if o.title}<div class="hd"><div><h3>{o.title}</h3></div></div>{/if}{#if t.rows.length}<div class="gsc">
        <table class="tt rps">
          <thead>
            <tr>
              {#each t.head as h, i (i)}<th scope="col" class={rightAlign(t.kinds[i]) ? 'num' : ''}>{h}</th>{/each}
            </tr>
          </thead><tbody>
            {#each t.rows as r, i (i)}<tr>
                {#each r as v, j (j)}<td class={rightAlign(t.kinds[j]) ? 'num nu' : ''}>{v}</td>{/each}
              </tr>{/each}
          </tbody>
        </table>
      </div>{:else}<p class="mu">Nothing in this period.</p>{/if}
  </section>{/if}
