<script lang="ts">
  import TrainingHome from '#lib/components/training/TrainingHome.svelte';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();
</script>

<TrainingHome orgSlug={ctx.slug} />
