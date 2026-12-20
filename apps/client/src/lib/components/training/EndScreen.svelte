<script lang="ts">
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import Star from '@lucide/svelte/icons/star';
  import { Button } from '#lib/components/ui/button/index.js';
  import { cn } from '#lib/utils.js';
  import type { Game } from '#lib/training/game.svelte.js';
  import type { Scenario } from '#lib/training/types';

  let {
    game,
    next,
    backHref,
    nextHref
  }: { game: Game; next?: Scenario; backHref: string; nextHref?: string } = $props();

  const r = $derived(game.result);
  const won = $derived(game.world.phase === 'won');
</script>

{#if r}
  <div
    class="absolute inset-0 z-30 flex items-center justify-center bg-background/70 p-4 backdrop-blur-sm"
  >
    <div class="w-full max-w-md rounded-2xl border border-border bg-card p-6 shadow-2xl">
      <p
        class={cn(
          'text-xs font-semibold tracking-wide uppercase',
          won ? 'text-primary' : 'text-status-failed'
        )}
      >
        {won ? 'Shift complete' : 'Incident lost'}
      </p>
      <h2 class="mt-1 text-xl font-semibold tracking-tight">{game.scenario.title}</h2>
      <p class="mt-1 text-sm text-muted-foreground">{game.world.endReason}</p>

      <div class="mt-4 flex items-center gap-1" aria-label="{r.stars} of 3 stars">
        {#each [1, 2, 3] as i (i)}
          <Star
            class={cn(
              'size-7',
              i <= r.stars
                ? 'fill-status-deploying text-status-deploying'
                : 'text-muted-foreground/40'
            )}
          />
        {/each}
        {#if r.best}<span
            class="ml-2 rounded-md bg-primary/15 px-1.5 py-0.5 text-[11px] font-medium text-primary"
          >
            New best
          </span>{/if}
      </div>

      <!-- Score: chips times multiplier -->
      <div class="mt-4 flex items-stretch gap-2 font-mono">
        <div class="flex-1 rounded-lg bg-status-online/15 px-3 py-2 text-center">
          <p class="text-[10px] tracking-wide text-muted-foreground uppercase">Points</p>
          <p class="text-2xl font-semibold text-status-online tabular-nums">{r.chips}</p>
        </div>
        <span class="self-center text-xl text-muted-foreground">×</span>
        <div class="flex-1 rounded-lg bg-status-deploying/15 px-3 py-2 text-center">
          <p class="text-[10px] tracking-wide text-muted-foreground uppercase">Multiplier</p>
          <p class="text-2xl font-semibold text-status-deploying tabular-nums">
            {r.mult.toFixed(2)}
          </p>
        </div>
        <span class="self-center text-xl text-muted-foreground">=</span>
        <div class="flex-1 rounded-lg bg-muted px-3 py-2 text-center">
          <p class="text-[10px] tracking-wide text-muted-foreground uppercase">Score</p>
          <p class="text-2xl font-semibold tabular-nums">{r.total}</p>
        </div>
      </div>

      <ul class="mt-4 space-y-1 text-[12.5px]">
        {#each r.breakdown as b (b.label)}
          <li class="flex justify-between gap-3">
            <span class="text-muted-foreground">{b.label}</span>
            {#if b.chips !== undefined}
              <span class="text-status-online tabular-nums">+{b.chips}</span>
            {:else if b.mult !== undefined}
              <span
                class={cn(
                  'tabular-nums',
                  b.mult < 0 ? 'text-status-failed' : 'text-status-deploying'
                )}
              >
                {b.mult < 0 ? '' : '+'}{b.mult.toFixed(2)} mult
              </span>
            {/if}
          </li>
        {/each}
      </ul>

      {#if game.scenario.practices.some((p) => !game.world.practices.includes(p))}
        <p class="mt-3 text-xs text-muted-foreground">
          Still to earn: {game.scenario.practices.filter((p) => !game.world.practices.includes(p))
            .length} habit{game.scenario.practices.filter((p) => !game.world.practices.includes(p))
            .length === 1
            ? ''
            : 's'}
          on the objectives panel.
        </p>
      {/if}

      <p class="mt-4 rounded-lg border border-border bg-muted/40 p-3 text-[13px] leading-relaxed">
        {game.scenario.lesson}
      </p>

      <div class="mt-5 flex flex-wrap justify-end gap-2">
        <Button variant="ghost" href={backHref}>All scenarios</Button>
        <Button variant="outline" onclick={() => game.restart()}>
          <RotateCcw class="size-4" /> Try again
        </Button>
        {#if won && next && nextHref}
          <Button href={nextHref}>Next: {next.title}</Button>
        {/if}
      </div>
    </div>
  </div>
{/if}
