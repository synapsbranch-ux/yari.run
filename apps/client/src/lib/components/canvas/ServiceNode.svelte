<script lang="ts">
  import { providerLabel } from '#lib/catalog.svelte';
  import { Handle, Position, type NodeProps, type Node } from '@xyflow/svelte';
  import KindIcon from '#lib/components/common/KindIcon.svelte';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import StatusDot from '#lib/components/common/StatusDot.svelte';
  import { getCanvasState } from '#lib/canvas.svelte.js';
  import { kindLabel } from '#lib/kinds.js';
  import { cn } from '#lib/utils.js';
  import type { Service } from '#lib/data/types';

  type ServiceNodeType = Node<{ service: Service }, 'service'>;

  let { data, selected }: NodeProps<ServiceNodeType> = $props();
  const service = $derived(data.service);
  const draft = $derived(service.status === 'draft');
  const canvas = getCanvasState();
  const deleting = $derived(canvas.isStagedForDelete(service.id));
</script>

<Handle type="target" position={Position.Left} />
<div
  class={cn(
    'w-[244px] rounded-xl border bg-card p-3.5 shadow-sm transition-colors',
    draft || deleting ? 'border-dashed' : 'border-border',
    draft && 'border-status-draft/60',
    deleting && 'border-destructive/60 opacity-70',
    selected && 'border-primary ring-3 ring-primary/25'
  )}
>
  <div class="flex items-start gap-3">
    <span
      class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
    >
      {#if service.provider}
        <ProviderLogo provider={service.provider} class="size-[18px]" />
      {:else}
        <KindIcon kind={service.kind} class="size-4" />
      {/if}
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex items-center justify-between gap-2">
        <p class="truncate text-[13px] leading-5 font-medium">{service.name}</p>
        <StatusDot status={service.status} />
      </div>
      <p class="truncate text-xs leading-4 text-muted-foreground">
        {service.domain ?? kindLabel(service.kind)}
      </p>
    </div>
  </div>
  <div class="mt-3 flex items-center justify-between">
    {#if service.provider}
      <span class="text-[11.5px] text-muted-foreground">{providerLabel(service.provider)}</span>
    {:else}
      <span class="text-[10.5px] text-muted-foreground">Provider: yari.run chooses</span>
    {/if}
    <span class="text-[11px] text-muted-foreground">
      {deleting
        ? 'Delete in next Plan'
        : draft
          ? 'Draft'
          : service.domain
            ? kindLabel(service.kind)
            : ''}
    </span>
  </div>
</div>
<Handle type="source" position={Position.Right} />
