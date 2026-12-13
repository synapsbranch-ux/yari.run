<script lang="ts">
  import { Button } from '#lib/components/ui/button/index.js';
  import { getCanvasState } from '#lib/canvas.svelte.js';
  import ProviderBadge from '#lib/components/common/ProviderBadge.svelte';
  import { kindLabel } from '#lib/kinds.js';
  import type { HierarchyContext, Service } from '#lib/data/types';

  let { service, ctx }: { service: Service; ctx: HierarchyContext } = $props();
  const canvas = getCanvasState();
  const staged = $derived(canvas.isStagedForDelete(service.id));
  const isDraft = $derived(service.status === 'draft');
</script>

<div class="space-y-5">
  <dl class="grid grid-cols-[110px_1fr] gap-y-2.5 text-[13px]">
    <dt class="text-muted-foreground">Name</dt>
    <dd class="font-medium">{service.name}</dd>
    <dt class="text-muted-foreground">Kind</dt>
    <dd>{kindLabel(service.kind)}</dd>
    <dt class="text-muted-foreground">Provider</dt>
    <dd><ProviderBadge provider={service.provider} /></dd>
    {#if service.region}
      <dt class="text-muted-foreground">Region</dt>
      <dd class="font-mono text-xs">{service.region}</dd>
    {/if}
    {#if service.domain}
      <dt class="text-muted-foreground">Domain</dt>
      <dd class="font-mono text-xs">{service.domain}</dd>
    {/if}
    <dt class="text-muted-foreground">Environment</dt>
    <dd>{ctx.environment.name}</dd>
  </dl>

  <div class="rounded-lg border border-border p-4">
    {#if isDraft}
      <p class="text-[13px] font-medium">Remove draft</p>
      <p class="mt-1 text-xs leading-relaxed text-muted-foreground">
        This service only exists on the canvas. Removing it changes nothing on any provider.
      </p>
      <Button
        variant="outline"
        size="sm"
        class="mt-3"
        onclick={() => canvas.removeDraft(service.id)}
      >
        Remove draft
      </Button>
    {:else}
      <p class="text-[13px] font-medium">Delete service</p>
      <p class="mt-1 text-xs leading-relaxed text-muted-foreground">
        Deleting adds a change to a Plan. Nothing is removed until the Plan is
        {ctx.environment.protected ? 'approved by an admin and' : ''} applied.
      </p>
      {#if staged}
        <Button
          variant="outline"
          size="sm"
          class="mt-3"
          onclick={() => canvas.unstageDelete(service.id)}
        >
          Keep this service
        </Button>
      {:else}
        <Button
          variant="destructive"
          size="sm"
          class="mt-3"
          onclick={() => canvas.stageDelete(service)}
        >
          Add delete to Plan
        </Button>
      {/if}
    {/if}
  </div>
</div>
