<script lang="ts">
  import { providerLabel } from '#lib/catalog.svelte';
  import { cn } from '#lib/utils.js';
  import ProviderLogo from './ProviderLogo.svelte';

  /** A provider's logo and name, quiet enough to sit inside a node or a row. */
  let {
    provider,
    name,
    class: className
  }: { provider: string; name?: string; class?: string } = $props();
</script>

<span
  class={cn(
    'inline-flex items-center gap-1.5 text-[11.5px] leading-none whitespace-nowrap text-muted-foreground',
    className
  )}
>
  <ProviderLogo {provider} class="size-3.5" />
  {name ?? providerLabel(provider)}
</span>
