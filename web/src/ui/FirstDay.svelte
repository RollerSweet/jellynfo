<script lang="ts">
  // Shown while nothing has been recorded yet.
  import { isAdmin } from '../lib/app.svelte';
</script>

<section class="cd emp">
  <h3>Your history starts now</h3>
  {#if isAdmin()}<p class="mu">
      Every play from now on is recorded. If you used Jellystat or the Playback Reporting plugin before, their history can come along.
    </p>
    <a class="bt pr" href="settings/import">Bring older history</a>
  {:else}<p class="mu">Every play from now on is recorded, and shows up here by itself.</p>{/if}
</section>
