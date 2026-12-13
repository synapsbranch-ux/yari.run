<script lang="ts">
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import type { Snippet } from 'svelte';
  import { cn } from '#lib/utils.js';
  import { tree } from './tree.svelte';

  /** A collapsible section of a side bar view, with hover actions in its header. */
  let {
    id,
    title,
    open: byDefault = true,
    grow = false,
    actions,
    children
  }: {
    id: string;
    title: string;
    open?: boolean;
    grow?: boolean;
    actions?: Snippet;
    children: Snippet;
  } = $props();

  const open = $derived(tree.isOpen(`pane:${id}`, byDefault));
</script>

<section
  class={cn(
    'flex min-h-0 flex-col border-t border-border first:border-t-0',
    open && grow && 'flex-1'
  )}
>
  <div class="group/pane flex h-[22px] shrink-0 items-center pr-1.5">
    <button
      type="button"
      aria-expanded={open}
      onclick={() => tree.toggle(`pane:${id}`, byDefault)}
      class="flex h-full min-w-0 flex-1 items-center gap-0.5 pl-0.5 text-[11px] font-bold tracking-wide text-foreground/80 uppercase focus-visible:ring-1 focus-visible:ring-ring focus-visible:outline-none focus-visible:ring-inset"
    >
      <ChevronRight class={cn('size-4 shrink-0 transition-transform', open && 'rotate-90')} />
      <span class="truncate">{title}</span>
    </button>
    {#if actions && open}
      <div
        class="flex items-center gap-0.5 opacity-0 group-focus-within/pane:opacity-100 group-hover/pane:opacity-100"
      >
        {@render actions()}
      </div>
    {/if}
  </div>
  {#if open}
    <div class={cn('min-h-0 overflow-y-auto pb-1', grow && 'flex-1')}>
      {@render children()}
    </div>
  {/if}
</section>
