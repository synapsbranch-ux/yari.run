<script lang="ts">
  import Lightbulb from '@lucide/svelte/icons/lightbulb';
  import { cn } from '#lib/utils.js';
  import type { Line } from '#lib/training/game.svelte.js';
  import Rolly from './Rolly.svelte';

  /** Rolly with a speech bubble that types its line out. Click the bubble to skip or go on. */
  let {
    line,
    more = 0,
    onnext,
    onhint,
    class: className,
    size = 'md'
  }: {
    line: Line | null;
    more?: number;
    onnext?: () => void;
    onhint?: () => void;
    class?: string;
    size?: 'md' | 'lg';
  } = $props();

  let shown = $state(0);
  const text = $derived(line?.text ?? '');
  const typing = $derived(shown < text.length);

  $effect(() => {
    void text;
    shown = 0;
    const reduced =
      typeof matchMedia !== 'undefined' && matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduced) {
      shown = text.length;
      return;
    }
    const id = setInterval(() => {
      shown = Math.min(text.length, shown + 2);
      if (shown >= text.length) clearInterval(id);
    }, 22);
    return () => clearInterval(id);
  });

  function click() {
    if (typing) shown = text.length;
    else onnext?.();
  }
</script>

<div class={cn('flex items-end gap-2', className)}>
  <Rolly
    mood={line?.mood ?? 'idle'}
    talking={typing}
    class={cn('shrink-0 drop-shadow-lg', size === 'lg' ? 'size-32' : 'size-20')}
  />
  {#if line}
    <div class="relative mb-6 min-w-0 flex-1">
      <button
        type="button"
        onclick={click}
        class={cn(
          'relative block w-full rounded-xl border bg-card px-3.5 py-2.5 text-left shadow-lg transition-colors',
          line.mood === 'panic' ? 'border-status-failed/60' : 'border-border',
          size === 'lg' ? 'text-[15px] leading-relaxed' : 'text-[13px] leading-snug'
        )}
        aria-live="polite"
      >
        <span
          class={cn(
            'absolute bottom-3 -left-[7px] size-3 rotate-45 border-b border-l bg-card',
            line.mood === 'panic' ? 'border-status-failed/60' : 'border-border'
          )}
        ></span>
        <span class="mb-0.5 block text-[10.5px] font-semibold tracking-wide text-primary uppercase">
          Rolly
        </span>
        <span class="sr-only">{text}</span>
        <span aria-hidden="true">{text.slice(0, shown)}</span>
        {#if !typing && (more > 0 || onnext)}
          <span class="mt-1 block text-right text-[11px] text-muted-foreground">
            {more > 0 ? `Next (${more})` : 'Click to dismiss'}
          </span>
        {/if}
      </button>
      {#if onhint}
        <button
          type="button"
          onclick={onhint}
          class="mt-1.5 inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 text-[11.5px] text-muted-foreground hover:bg-accent hover:text-foreground"
          title="A hint lowers the score multiplier a little"
        >
          <Lightbulb class="size-3.5" /> Hint
        </button>
      {/if}
    </div>
  {:else if onhint}
    <button
      type="button"
      onclick={onhint}
      class="mb-6 inline-flex items-center gap-1 rounded-md border border-border bg-card px-2 py-1 text-[12px] text-muted-foreground shadow-sm hover:text-foreground"
      title="A hint lowers the score multiplier a little"
    >
      <Lightbulb class="size-3.5" /> Ask Rolly
    </button>
  {/if}
</div>
