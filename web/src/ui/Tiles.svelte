<script lang="ts">
  // The headline numbers.
  let {
    v,
  }: {
    v: {
      l: string;
      a: string;
      b: string;
      sub: string;
      dl?: { t: string } | null;
      sp?: { d: string; ar: string } | null;
      bar?: string | null;
    }[];
  } = $props();
</script>

<div class="r4">
  {#each v as t (t.l)}
    <section class="cd kp">
      <span>{t.l}</span><strong>{t.a}<small>{t.b}</small></strong>
      <p>{t.sub}</p>
      {#if t.sp}<svg class="spk" viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true">
          <path class="ar" d={t.sp.ar}></path><path d={t.sp.d}></path>
        </svg>{/if}
      {#if t.bar}<div class="sbar" aria-hidden="true"><i style="width:{t.bar}"></i><i></i></div>{/if}
      {#if t.dl}<div class="dlt">{t.dl.t}</div>{/if}
    </section>
  {/each}
</div>
