<script lang="ts">
  import ArrowLeft from '@lucide/svelte/icons/arrow-left';
  import Check from '@lucide/svelte/icons/check';
  import Circle from '@lucide/svelte/icons/circle';
  import FlaskConical from '@lucide/svelte/icons/flask-conical';
  import ListChecks from '@lucide/svelte/icons/list-checks';
  import Lock from '@lucide/svelte/icons/lock';
  import LockOpen from '@lucide/svelte/icons/lock-open';
  import Pause from '@lucide/svelte/icons/pause';
  import Play from '@lucide/svelte/icons/play';
  import Plus from '@lucide/svelte/icons/plus';
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import Rocket from '@lucide/svelte/icons/rocket';
  import { onDestroy } from 'svelte';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
  import { providerLabel } from '#lib/catalog.svelte';
  import { money } from '#lib/format.js';
  import { cn } from '#lib/utils.js';
  import {
    clock,
    errorBudget,
    errorBudgetLeft,
    lookup,
    monthlyCost,
    objectiveMet,
    PRACTICE_LABELS,
    serviceCostCents,
    setProtected,
    stage,
    uptime
  } from '#lib/training/engine.js';
  import { Game, type Speed } from '#lib/training/game.svelte.js';
  import { fromPalette, SCENARIOS } from '#lib/training/scenarios.js';
  import type { Scenario } from '#lib/training/types';
  import EndScreen from './EndScreen.svelte';
  import Guide from './Guide.svelte';
  import IncomingPlan from './IncomingPlan.svelte';
  import Inspector from './Inspector.svelte';
  import PlanReview from './PlanReview.svelte';
  import TrainingCanvas from './TrainingCanvas.svelte';

  let { scenario, orgSlug }: { scenario: Scenario; orgSlug: string } = $props();

  // A new scenario (from Next) starts a new game.
  // svelte-ignore state_referenced_locally
  let game = $state(new Game(scenario));
  $effect(() => {
    if (game.scenario.id !== scenario.id) {
      game.stop();
      game = new Game(scenario);
      selectedId = null;
    }
  });
  onDestroy(() => game.stop());

  const w = $derived(game.world);
  let selectedId = $state<string | null>(null);
  let planOpen = $state(false);
  let sideOpen = $state(false);

  const selected = $derived(selectedId ? lookup(w, selectedId) : undefined);
  const cost = $derived(monthlyCost(w));
  const budgetLeft = $derived(errorBudgetLeft(w, scenario));
  const budgetTotal = $derived(errorBudget(w, scenario));
  const index = $derived(SCENARIOS.findIndex((s) => s.id === scenario.id));
  const next = $derived(SCENARIOS[index + 1]);
  const base = $derived(`/o/${orgSlug}/training`);

  // Close the inspector when its service goes away.
  $effect(() => {
    if (selectedId && !selected) selectedId = null;
  });

  function onkeydown(e: KeyboardEvent) {
    const t = e.target as HTMLElement | null;
    if (t && ['INPUT', 'SELECT', 'TEXTAREA', 'BUTTON'].includes(t.tagName)) return;
    if (e.key === ' ' && game.running) {
      e.preventDefault();
      game.togglePause();
    }
  }

  const SPEEDS: Speed[] = [1, 2, 4];
  const chip =
    'flex h-7 items-center gap-1.5 rounded-md px-2 text-[12px] tabular-nums text-muted-foreground';
</script>

<svelte:window {onkeydown} />

<div class="flex h-full min-h-0 flex-col">
  <!-- Top bar: what is simulated, the clock and the health of the shift -->
  <div
    class="flex h-11 shrink-0 items-center gap-1 overflow-x-auto border-b border-border bg-surface px-2 whitespace-nowrap"
  >
    <Button variant="ghost" size="icon-sm" href={base} aria-label="All scenarios">
      <ArrowLeft class="size-4" />
    </Button>
    <span
      class="flex h-6 items-center gap-1 rounded-md border border-primary/40 bg-primary/10 px-1.5 text-[11px] font-semibold tracking-wide text-primary uppercase"
      title="Simulated environment. Nothing here calls a provider."
    >
      <FlaskConical class="size-3.5" /> Training
    </span>
    <span class="ml-1 truncate text-[13px] font-medium max-sm:hidden">{scenario.title}</span>

    <button
      type="button"
      onclick={() => {
        setProtected(w, !w.environment.protected);
        game.flush();
      }}
      disabled={!game.running}
      class={cn(
        'ml-2 flex h-7 items-center gap-1.5 rounded-md border px-2 text-[12px]',
        w.environment.protected
          ? 'border-primary/40 text-foreground'
          : 'border-border text-muted-foreground hover:text-foreground'
      )}
      title={w.environment.protected
        ? 'Every Plan needs an approval'
        : 'Plans apply without approval'}
    >
      {#if w.environment.protected}<Lock class="size-3.5 text-primary" />{:else}<LockOpen
          class="size-3.5"
        />{/if}
      <span class="max-sm:hidden">{w.environment.name}</span>
      <span class="text-muted-foreground max-md:hidden">
        · {w.environment.protected ? 'approvals on' : 'Require approvals'}
      </span>
    </button>

    <div class="ml-auto flex items-center gap-0.5">
      <span class={chip} title="Simulated time. One minute per second at 1x.">
        <span class="font-mono text-foreground">{clock(w)}</span>
        <span class="max-md:hidden">· {Math.max(0, w.duration - w.tick)} min left</span>
      </span>
      <span class={chip} title="Share of minutes in which users saw no errors">
        <span class="max-sm:hidden">Uptime</span>
        <span class={cn('text-foreground', uptime(w) < 0.95 && 'text-status-failed')}>
          {(uptime(w) * 100).toFixed(1)}%
        </span>
      </span>
      {#if budgetTotal < w.duration}
        <span
          class={cn(chip, 'max-md:hidden')}
          title="Minutes of errors you can afford before the scenario is lost"
        >
          Error budget
          <span class="h-1.5 w-14 overflow-hidden rounded-full bg-muted">
            <span
              class={cn(
                'block h-full rounded-full',
                budgetLeft / budgetTotal > 0.5
                  ? 'bg-status-online'
                  : budgetLeft / budgetTotal > 0.2
                    ? 'bg-status-deploying'
                    : 'bg-status-failed'
              )}
              style:width="{Math.max(0, (budgetLeft / Math.max(1, budgetTotal)) * 100)}%"
            ></span>
          </span>
        </span>
      {/if}
      <span
        class={cn(chip, 'max-sm:hidden')}
        title="What this environment costs per month at the current size"
      >
        <span
          class={cn(
            'text-foreground',
            w.budgetCents > 0 && cost > w.budgetCents && 'text-status-failed'
          )}
        >
          {money(cost)}
        </span>
        {#if w.budgetCents > 0}<span class="max-md:hidden">/ {money(w.budgetCents)}</span>{/if}
      </span>

      <div class="ml-1 flex items-center rounded-md border border-border p-0.5">
        <button
          type="button"
          class="flex size-6 items-center justify-center rounded text-muted-foreground hover:text-foreground disabled:opacity-40"
          aria-label={game.speed === 0 ? 'Resume' : 'Pause'}
          title="Pause or resume (Space)"
          disabled={!game.running}
          onclick={() => game.togglePause()}
        >
          {#if game.speed === 0}<Play class="size-3.5" />{:else}<Pause class="size-3.5" />{/if}
        </button>
        {#each SPEEDS as s (s)}
          <button
            type="button"
            disabled={!game.running}
            onclick={() => game.setSpeed(s)}
            class={cn(
              'h-6 rounded px-1.5 text-[11px] text-muted-foreground hover:text-foreground disabled:opacity-40 max-sm:hidden',
              game.speed === s && 'bg-accent text-foreground'
            )}
          >
            {s}x
          </button>
        {/each}
      </div>
      <Button
        variant="ghost"
        size="icon-sm"
        aria-label="Restart scenario"
        title="Restart scenario"
        class="max-sm:hidden"
        onclick={() => {
          selectedId = null;
          game.restart();
        }}
      >
        <RotateCcw class="size-4" />
      </Button>
      <Button
        variant="ghost"
        size="icon-sm"
        class="lg:hidden"
        aria-label="Objectives"
        onclick={() => {
          selectedId = null;
          sideOpen = !sideOpen;
        }}
      >
        <ListChecks class="size-4" />
      </Button>
    </div>
  </div>

  <div class="relative flex min-h-0 flex-1">
    <!-- Canvas -->
    <div class="relative min-w-0 flex-1">
      {#key game}
        <TrainingCanvas world={w} bind:selectedId />
      {/key}

      <div class="absolute inset-x-3 top-3 z-10 flex items-start gap-2">
        {#if scenario.palette.length > 0}
          <DropdownMenu.Root>
            <DropdownMenu.Trigger
              disabled={!game.running}
              class="flex h-8 items-center gap-2 rounded-lg border border-border bg-card px-2.5 text-[13px] text-muted-foreground shadow-sm hover:bg-accent hover:text-foreground disabled:opacity-50"
            >
              <Plus class="size-4" /> Add
            </DropdownMenu.Trigger>
            <DropdownMenu.Content align="start" class="w-72">
              <DropdownMenu.Label>Add to {w.environment.name}</DropdownMenu.Label>
              {#each scenario.palette as item (item.provider + item.label)}
                {@const preview = fromPalette(item, w)}
                <DropdownMenu.Item
                  onSelect={() => {
                    const s = fromPalette(item, w);
                    stage(w, { type: 'create', service: s });
                    selectedId = s.id;
                  }}
                >
                  <ProviderLogo provider={item.provider} class="size-4" />
                  <span class="flex-1">
                    {item.label}
                    <span class="block text-[11px] text-muted-foreground">
                      {providerLabel(item.provider)}
                    </span>
                  </span>
                  <span class="text-[11px] text-muted-foreground tabular-nums">
                    {money(serviceCostCents(preview))}/mo
                  </span>
                </DropdownMenu.Item>
              {/each}
            </DropdownMenu.Content>
          </DropdownMenu.Root>
        {/if}

        <div class="ml-auto flex items-center gap-2">
          {#if w.awaitingApproval}
            <span
              class="flex h-8 items-center gap-1.5 rounded-lg border border-status-deploying/40 bg-card px-2.5 text-[12.5px] text-muted-foreground shadow-sm"
            >
              <span class="size-1.5 animate-pulse rounded-full bg-status-deploying"></span>
              Waiting for approval
            </span>
          {/if}
          <Button
            size="sm"
            class="shadow-sm"
            disabled={!game.running || w.staged.length === 0}
            onclick={() => (planOpen = true)}
          >
            <Rocket class="size-4" />
            Review Plan
            {#if w.staged.length > 0}
              <span class="rounded bg-primary-foreground/20 px-1 text-[11px] tabular-nums">
                {w.staged.length}
              </span>
            {/if}
          </Button>
        </div>
      </div>

      {#if w.incoming && game.running}
        <div class="absolute top-14 right-3 z-20">
          <IncomingPlan {game} plan={w.incoming} />
        </div>
      {/if}

      {#if game.running}
        <div
          class="pointer-events-none absolute bottom-2 left-14 z-20 w-[min(440px,calc(100%-5rem))]"
        >
          <div class="pointer-events-auto">
            <Guide
              line={game.line}
              more={game.queue.length}
              onnext={() => game.advance()}
              onhint={() => game.hint()}
            />
          </div>
        </div>
      {/if}
    </div>

    <!-- Side panel: the selected service, or the objectives -->
    <aside
      class={cn(
        'w-[340px] shrink-0 border-l border-border bg-surface',
        'max-lg:absolute max-lg:inset-y-0 max-lg:right-0 max-lg:z-20 max-lg:shadow-xl max-sm:w-full',
        !selected && !sideOpen && 'max-lg:hidden'
      )}
    >
      {#if selected}
        {#key selected.id}
          <Inspector {game} service={selected} onclose={() => (selectedId = null)} />
        {/key}
      {:else}
        <div class="h-full overflow-y-auto p-4">
          <h2 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
            Objectives
          </h2>
          <ul class="mt-2 space-y-2">
            {#each scenario.objectives as o (o.id)}
              {@const done = objectiveMet(w, o)}
              <li class="flex items-start gap-2 text-[13px]">
                {#if done}
                  <Check class="mt-0.5 size-4 shrink-0 text-status-online" />
                {:else}
                  <Circle class="mt-0.5 size-4 shrink-0 text-muted-foreground/60" />
                {/if}
                <span class={done ? 'text-foreground' : 'text-muted-foreground'}>{o.label}</span>
              </li>
            {/each}
          </ul>
          <p class="mt-2 text-[11.5px] leading-relaxed text-muted-foreground">
            {scenario.endOnSuccess
              ? 'The scenario ends as soon as every objective is met.'
              : 'Objectives without a check yet must hold when the shift ends.'}
          </p>

          <h2 class="mt-6 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
            Good habits (score multiplier)
          </h2>
          <ul class="mt-2 space-y-1.5">
            {#each scenario.practices as p (p)}
              {@const got = w.practices.includes(p)}
              <li class="flex items-center justify-between gap-2 text-[12.5px]">
                <span class={got ? 'text-foreground' : 'text-muted-foreground'}>
                  {PRACTICE_LABELS[p]}
                </span>
                <span
                  class={cn(
                    'rounded px-1 font-mono text-[11px]',
                    got
                      ? 'bg-status-deploying/15 text-status-deploying'
                      : 'text-muted-foreground/60'
                  )}
                >
                  +0.5
                </span>
              </li>
            {/each}
          </ul>

          <h2 class="mt-6 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
            Activity
          </h2>
          <ol class="mt-2 space-y-1.5 font-mono text-[11.5px] leading-snug">
            {#each [...w.feed].reverse().slice(0, 40) as f, i (i)}
              <li class="flex gap-2">
                <span class="shrink-0 text-muted-foreground/70">{clock(w, f.tick)}</span>
                <span
                  class={cn(
                    f.kind === 'incident' && 'text-status-failed',
                    f.kind === 'resolved' && 'text-status-online',
                    f.kind === 'plan' && 'text-status-draft',
                    (f.kind === 'info' || f.kind === 'action') && 'text-muted-foreground'
                  )}
                >
                  {f.text}
                </span>
              </li>
            {:else}
              <li class="text-muted-foreground">Nothing yet.</li>
            {/each}
          </ol>
        </div>
      {/if}
    </aside>

    <!-- Briefing -->
    {#if w.phase === 'briefing'}
      <div
        class="absolute inset-0 z-30 flex items-center justify-center bg-background/75 p-4 backdrop-blur-sm"
      >
        <div class="w-full max-w-xl rounded-2xl border border-border bg-card p-6 shadow-2xl">
          <div class="flex items-center gap-2 text-xs text-muted-foreground">
            <span
              class="rounded-md border border-primary/40 bg-primary/10 px-1.5 py-0.5 font-semibold tracking-wide text-primary uppercase"
            >
              Training
            </span>
            <span>Simulated. Nothing here calls your providers.</span>
          </div>
          <h1 class="mt-3 text-xl font-semibold tracking-tight">{scenario.title}</h1>
          <p class="mt-1 text-sm leading-relaxed text-muted-foreground">{scenario.brief}</p>
          <Guide
            class="mt-5"
            size="lg"
            line={game.line}
            more={game.queue.length}
            onnext={game.queue.length > 0 ? () => game.advance() : undefined}
          />
          <div class="mt-2 flex items-center justify-between gap-3">
            <span class="text-xs text-muted-foreground">
              {scenario.duration} minutes{budgetTotal < w.duration
                ? ` · ${budgetTotal} minutes of error budget`
                : ''}
            </span>
            <Button onclick={() => game.begin()}>
              <Play class="size-4" /> Start shift
            </Button>
          </div>
        </div>
      </div>
    {/if}

    <EndScreen {game} {next} backHref={base} nextHref={next ? `${base}/${next.id}` : undefined} />
  </div>
</div>

<PlanReview {game} bind:open={planOpen} />
