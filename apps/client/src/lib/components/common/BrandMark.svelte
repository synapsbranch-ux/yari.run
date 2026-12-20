<script lang="ts">
  import { LOGOS } from '#lib/brand/logos';
  import { theme } from '#lib/theme.svelte.js';
  import { cn } from '#lib/utils.js';

  /**
   * The official logo of a provider or harness. One-color black marks take the current text
   * color so they read on every theme; marks with a dark-background version switch with the theme.
   * Ids without an official file yet keep their slot empty rather than show an invented mark.
   */
  let { id, label, class: className }: { id: string; label: string; class?: string } = $props();

  const logo = $derived(LOGOS[id]);
  const src = $derived(logo && theme.scheme === 'dark' && logo.dark ? logo.dark : logo?.light);
</script>

{#if logo && logo.mono}
  <span
    role="img"
    aria-label={label}
    class={cn('inline-block size-4 shrink-0 bg-current', className)}
    style:mask={`url("${src}") center / contain no-repeat`}
    style:-webkit-mask={`url("${src}") center / contain no-repeat`}
  ></span>
{:else if logo}
  <img
    {src}
    alt={label}
    draggable="false"
    class={cn('size-4 shrink-0 object-contain', className)}
  />
{:else}
  <span aria-hidden="true" class={cn('inline-block size-4 shrink-0', className)}></span>
{/if}
