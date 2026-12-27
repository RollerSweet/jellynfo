<script lang="ts">
  let { tb }: { tb: { head: string[]; rows: any[][] } } = $props();
</script>

<table class="tt">
  <thead>
    <tr>
      {#each tb.head as h, i (i)}<th scope="col" style="width:{i ? 'auto' : '34%'}">{h}</th>{/each}
    </tr>
  </thead>
  <tbody>
    {#each tb.rows as r, i (i)}<tr>
        <th scope="row">{r[0]}</th>{#each r.slice(1) as x, j (j)}<td>{x ?? ''}</td>{/each}
      </tr>{/each}
  </tbody>
</table>
