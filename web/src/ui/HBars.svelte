<script lang="ts">
  // Names with a bar and a value.
  import Icon from './Icon.svelte';
  let { l, c = '' }: { l: { n: string; w: string; t: string; tip?: string; ic?: string; go?: () => void }[]; c?: string } = $props();
</script>

<div class="hb {c}">
  {#each l as g, i (i)}
    <div data-tip={g.tip}>
      <b class="el">
        {#if g.ic}<Icon d={g.ic} s={17} />{/if}{#if g.go}<button type="button" class="el" onclick={g.go}>{g.n}</button>{:else}<span
            class="el tx0"
          >
            {g.n}
          </span>{/if}
      </b><span><i style="width:{g.w}"></i></span><em class="nu">{g.t}</em>
    </div>
  {/each}
</div>
