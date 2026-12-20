<script lang="ts">
  import { page } from '$app/state';
  import PlayScreen from '#lib/components/training/PlayScreen.svelte';
  import { getOrgContext } from '#lib/org-context.js';
  import { scenarioById } from '#lib/training/scenarios.js';

  const ctx = getOrgContext();
  const scenario = $derived(scenarioById(page.params.scenario ?? ''));
</script>

<svelte:head>
  <title>{scenario ? `${scenario.title} · Training` : 'Training'} · yari.run</title>
</svelte:head>

{#if scenario}
  <PlayScreen {scenario} orgSlug={ctx.slug} />
{:else}
  <div class="flex h-full items-center justify-center">
    <p class="text-sm text-muted-foreground">
      There is no scenario called "{page.params.scenario}".
      <a href="/o/{ctx.slug}/training" class="text-primary hover:underline">See all scenarios</a>
    </p>
  </div>
{/if}
