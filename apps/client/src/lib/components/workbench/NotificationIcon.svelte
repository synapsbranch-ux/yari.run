<script lang="ts">
  import CircleAlert from '@lucide/svelte/icons/circle-alert';
  import CircleCheck from '@lucide/svelte/icons/circle-check';
  import Info from '@lucide/svelte/icons/info';
  import TriangleAlert from '@lucide/svelte/icons/triangle-alert';
  import type { Tone } from '#lib/notification-text.js';
  import { cn } from '#lib/utils.js';

  let { tone, class: className = '' }: { tone: Tone; class?: string } = $props();
</script>

{#if tone === 'error'}
  <CircleAlert class={cn('text-status-failed', className)} strokeWidth={1.75} />
{:else if tone === 'warning'}
  <TriangleAlert class={cn('text-status-deploying', className)} strokeWidth={1.75} />
{:else if tone === 'success'}
  <CircleCheck class={cn('text-status-online', className)} strokeWidth={1.75} />
{:else}
  <Info class={cn('text-muted-foreground', className)} strokeWidth={1.75} />
{/if}
