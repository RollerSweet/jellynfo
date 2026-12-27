<script lang="ts">
  // A small switch between two or more views.
  import Icon from './Icon.svelte';
  let {
    v,
    o,
    pick,
    name,
    c = '',
  }: { v: any; o: [value: any, label: string, icon?: string][]; pick: (x: any) => void; name: string; c?: string } = $props();
</script>

<div class="sg {c}" role="group" aria-label={name}>
  {#each o as x (x[0])}<button type="button" class={v === x[0] ? 'on' : ''} aria-pressed={v === x[0]} onclick={() => pick(x[0])}>
      {#if x[2]}<Icon n={x[2]} s={17} />{/if}{x[1]}
    </button>{/each}
</div>
