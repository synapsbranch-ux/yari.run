<script lang="ts">
  import Lock from '@lucide/svelte/icons/lock';
  import Money from '#lib/components/common/Money.svelte';
  import RiskBadge from '#lib/components/common/RiskBadge.svelte';
  import PlanChanges from '#lib/components/plan/PlanChanges.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { money } from '#lib/format.js';
  import { monthlyCost, submitPlan, toPlanChanges } from '#lib/training/engine.js';
  import type { Game } from '#lib/training/game.svelte.js';
  import type { Risk } from '#lib/data/types';

  /** The staged changes in the same Plan view the real canvas uses, then Apply. */
  let { game, open = $bindable(false) }: { game: Game; open?: boolean } = $props();

  const w = $derived(game.world);
  const changes = $derived(toPlanChanges(w, w.staged));
  const delta = $derived(changes.reduce((n, c) => n + c.costDeltaCents, 0));
  const after = $derived(monthlyCost(w) + delta);
  const risk = $derived<Risk>(
    changes.some((c) => c.risk === 'high')
      ? 'high'
      : changes.some((c) => c.risk === 'medium')
        ? 'medium'
        : 'low'
  );
  const overBudget = $derived(w.budgetCents > 0 && after > w.budgetCents);

  function apply() {
    submitPlan(w);
    game.flush();
    open = false;
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="max-h-[85dvh] overflow-y-auto sm:max-w-xl">
    <Dialog.Header>
      <Dialog.Title>Plan for {w.environment.name}</Dialog.Title>
      <Dialog.Description>
        {changes.length} change{changes.length === 1 ? '' : 's'}. Nothing happens until you apply.
      </Dialog.Description>
    </Dialog.Header>

    {#if changes.length > 0}
      <div class="flex flex-wrap items-center gap-x-5 gap-y-2 rounded-lg bg-muted/50 px-3.5 py-2.5">
        <RiskBadge {risk} />
        <span class="text-xs text-muted-foreground">
          Cost <Money cents={delta} class="text-xs text-foreground" />
        </span>
        <span class="text-xs text-muted-foreground">
          New total <span class="text-foreground tabular-nums">{money(after)}</span>/mo
          {#if w.budgetCents > 0}
            <span class={overBudget ? 'text-status-failed' : ''}>
              of {money(w.budgetCents)}
            </span>
          {/if}
        </span>
      </div>
      <PlanChanges {changes} />
      {#if w.environment.protected}
        <p class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <Lock class="size-3.5" />
          {w.environment.name} is protected: an approver reviews this Plan before it applies.
        </p>
      {/if}
    {:else}
      <p class="text-sm text-muted-foreground">
        Nothing staged yet. Select a service on the canvas, or add one.
      </p>
    {/if}

    <Dialog.Footer>
      <Button variant="outline" onclick={() => (open = false)}>Keep editing</Button>
      <Button disabled={changes.length === 0 || !!w.awaitingApproval} onclick={apply}>
        {w.environment.protected ? 'Request approval' : 'Apply Plan'}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
