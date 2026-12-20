<script lang="ts">
  import { providerLabel } from '#lib/catalog.svelte';
  import BrandMark from './BrandMark.svelte';

  /** A provider's official logo. */
  let { provider, class: className }: { provider: string; class?: string } = $props();
</script>

<BrandMark id={provider} label={providerLabel(provider)} class={className} />
