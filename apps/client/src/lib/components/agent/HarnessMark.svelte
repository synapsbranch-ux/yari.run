<script lang="ts">
  import SquareTerminal from '@lucide/svelte/icons/square-terminal';
  import BrandMark from '#lib/components/common/BrandMark.svelte';
  import { LOGOS } from '#lib/brand/logos';
  import { cn } from '#lib/utils.js';

  /** A harness's official logo; an organization's own harness shows a terminal icon. */
  let { id, name, class: className }: { id: string; name: string; class?: string } = $props();
</script>

{#if LOGOS[id]}
  <BrandMark {id} label={name} class={className} />
{:else}
  <SquareTerminal
    class={cn('size-4 shrink-0 text-muted-foreground', className)}
    aria-label={name}
  />
{/if}
