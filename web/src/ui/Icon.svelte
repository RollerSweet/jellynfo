<script lang="ts">
  import { IC } from '../lib/icons';
  let { n = '', d = '', s = 18, c = '' }: { n?: string; d?: string; s?: number; c?: string } = $props();
</script>

<svg class="ic {c}" width={s} height={s} viewBox="0 0 24 24" aria-hidden="true"><path d={d || IC[n]}></path></svg>
