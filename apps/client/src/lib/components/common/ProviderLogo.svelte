<script lang="ts">
  import { providerLabel } from '#lib/catalog.svelte';
  import { LOGOS } from '#lib/providers/logos';
  import { cn } from '#lib/utils.js';

  /**
   * A provider's logo. Marks whose brand color is too dark or too light to read on both themes
   * use the current text color instead, like monochrome icons in an IDE.
   */
  let {
    provider,
    class: className,
    mono = false
  }: { provider: string; class?: string; mono?: boolean } = $props();

  const logo = $derived(LOGOS[provider]);

  function readable(hex: string) {
    const n = parseInt(hex, 16);
    const [r, g, b] = [(n >> 16) & 255, (n >> 8) & 255, n & 255].map((c) => {
      const v = c / 255;
      return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
    });
    const l = 0.2126 * r + 0.7152 * g + 0.0722 * b;
    return l > 0.06 && l < 0.75;
  }

  const fill = $derived(logo && !mono && readable(logo.hex) ? `#${logo.hex}` : 'currentColor');
</script>

{#if logo}
  <svg
    viewBox="0 0 24 24"
    role="img"
    aria-label={providerLabel(provider)}
    class={cn('size-4 shrink-0', className)}
    {fill}
  >
    <path d={logo.path} />
  </svg>
{:else}
  <span
    role="img"
    aria-label={providerLabel(provider)}
    class={cn(
      'inline-flex size-4 shrink-0 items-center justify-center rounded-[4px] bg-muted text-[9px] font-semibold text-muted-foreground uppercase',
      className
    )}
  >
    {providerLabel(provider).slice(0, 1)}
  </span>
{/if}
