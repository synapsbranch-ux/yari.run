<script lang="ts">
  import Bot from '@lucide/svelte/icons/bot';
  import GitBranch from '@lucide/svelte/icons/git-branch';
  import User from '@lucide/svelte/icons/user';
  import PlanChanges from '#lib/components/plan/PlanChanges.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { approveIncoming, rejectIncoming, toPlanChanges } from '#lib/training/engine.js';
  import type { Game } from '#lib/training/game.svelte.js';
  import type { IncomingPlan } from '#lib/training/types';

  /** A Plan from someone else, like the approvals inbox shows it. */
  let { game, plan }: { game: Game; plan: IncomingPlan } = $props();

  const w = $derived(game.world);
  const changes = $derived(toPlanChanges(w, plan.changes));
  const Icon = $derived(
    plan.authorKind === 'agent' ? Bot : plan.authorKind === 'ci' ? GitBranch : User
  );
</script>

<div
  class="w-[min(420px,calc(100vw-2rem))] rounded-xl border border-status-deploying/50 bg-card p-3.5 shadow-xl"
>
  <div class="flex items-start gap-2.5">
    <span class="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted">
      <Icon class="size-4" />
    </span>
    <div class="min-w-0 flex-1">
      <p class="text-[13px] font-medium">{plan.author} proposed a Plan</p>
      <p class="mt-0.5 text-xs leading-relaxed text-muted-foreground">{plan.summary}</p>
    </div>
  </div>
  <div class="mt-3"><PlanChanges {changes} /></div>
  <p class="mt-2 text-[11.5px] text-muted-foreground">
    {#if w.environment.protected}
      Waiting for your approval.
    {:else}
      No approval rule: applies by itself in <span
        class="font-medium text-status-deploying tabular-nums"
      >
        {plan.autoApplyIn} min
      </span>.
    {/if}
  </p>
  <div class="mt-3 flex justify-end gap-2">
    <Button
      variant="outline"
      size="sm"
      onclick={() => {
        rejectIncoming(w);
        game.flush();
      }}
    >
      Reject
    </Button>
    <Button
      size="sm"
      onclick={() => {
        approveIncoming(w);
        game.flush();
      }}
    >
      Approve
    </Button>
  </div>
</div>
