<script lang="ts">
  // The hours of a day as a clock face.
  import type { dial } from '../lib/charts';
  let { d }: { d: ReturnType<typeof dial> } = $props();
  // "6 AM" needs more room at the sides than "06"
  const x = $derived(d.lab[1].length > 3 ? 22 : 0);
</script>

<div class="dial">
  <svg viewBox="{-x} 0 {300 + 2 * x} 300" role="img" aria-label={d.t}>
    {#each d.w as w, i (i)}<path class="dbg" d={w.bg} data-tip={w.tip}></path><path class="dw {w.cls}" d={w.d}></path>{/each}
    <text x="150" y="11" text-anchor="middle">{d.lab[0]}</text><text x={296 + x} y="154" text-anchor="end">{d.lab[1]}</text><text
      x="150"
      y="298"
      text-anchor="middle"
    >
      {d.lab[2]}
    </text><text x={4 - x} y="154">{d.lab[3]}</text>
    <text class="db" x="150" y="151" text-anchor="middle">{d.a}</text><text x="150" y="170" text-anchor="middle">{d.b}</text>
  </svg>
</div>
