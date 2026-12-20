<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import Square from '@lucide/svelte/icons/square';
  import { Button } from '#lib/components/ui/button/index.js';
  import { data } from '#lib/data/index.js';
  import { keys, sessionQuery, stopSessionMutation } from '#lib/data/queries.js';
  import { usdMicros } from '#lib/format.js';
  import StepItem from './StepItem.svelte';
  import type { AgentStep, SessionStatus } from '#lib/data/types';

  let {
    sessionId,
    onreviewplan
  }: {
    sessionId: string;
    onreviewplan?: (planId: string) => void;
  } = $props();

  const client = useQueryClient();

  let steps = $state<AgentStep[]>([]);
  let liveStatus = $state<SessionStatus | null>(null);
  let streamError = $state<string | null>(null);
  let scroller = $state<HTMLElement | null>(null);

  const ACTIVE: SessionStatus[] = ['queued', 'running', 'waiting_approval'];
  const active = $derived(liveStatus !== null && ACTIVE.includes(liveStatus));

  const session = sessionQuery(
    () => sessionId,
    () => liveStatus === 'running' || liveStatus === 'queued'
  );
  const stop = stopSessionMutation();

  // Follow the step stream of the selected session.
  $effect(() => {
    const id = sessionId;
    steps = [];
    liveStatus = null;
    streamError = null;
    const controller = new AbortController();
    void data.watchAgentSession(
      id,
      {
        onStep: (step) => {
          if (steps.some((s) => s.seq === step.seq)) return;
          steps = [...steps, step].sort((a, b) => a.seq - b.seq);
        },
        onStatus: (status) => {
          liveStatus = status;
          client.invalidateQueries({ queryKey: keys.session(id) });
        },
        onError: (err) => {
          streamError = err instanceof Error ? err.message : 'The step stream was interrupted.';
        }
      },
      controller.signal
    );
    return () => controller.abort();
  });

  // Keep the newest step in view.
  $effect(() => {
    void steps.length;
    if (scroller) scroller.scrollTo({ top: scroller.scrollHeight, behavior: 'smooth' });
  });

  const s = $derived(session.data);
  const status = $derived(liveStatus ?? s?.status ?? 'queued');
</script>

<div class="flex h-full min-h-0 flex-col">
  {#if s}
    <div class="space-y-1 border-b border-border bg-surface px-4 py-2.5 text-xs">
      <p class="flex flex-wrap items-center gap-x-1.5 text-muted-foreground">
        <span class="font-mono text-foreground">{s.model}</span>
        <span>·</span>
        <span class="tabular-nums">
          {usdMicros(s.spendUsdMicros)} of {usdMicros(s.budgetUsdMicros)}
        </span>
        <span>·</span>
        <span class="capitalize">{status.replace('_', ' ')}</span>
      </p>
      <p class="text-muted-foreground">{s.harnessName} in its own sandbox</p>
    </div>
  {/if}

  <div bind:this={scroller} class="min-h-0 flex-1 space-y-3 overflow-y-auto p-4" aria-live="polite">
    {#if s?.goal}
      <p class="text-[11.5px] text-muted-foreground">First instruction</p>
      <p class="-mt-2 text-[13px] leading-relaxed font-medium">{s.goal}</p>
    {/if}
    {#each steps as step (step.seq)}
      <StepItem {step} {onreviewplan} />
    {/each}
    {#if steps.length === 0 && !streamError}
      <p class="text-xs text-muted-foreground">No activity yet.</p>
    {/if}
    {#if streamError}
      <p class="text-xs text-destructive">{streamError}</p>
    {/if}
  </div>

  <div class="space-y-2 border-t border-border p-3">
    <div class="flex items-center justify-between">
      <p class="text-[11px] text-muted-foreground">
        The agent changes infrastructure only through plans.
      </p>
      <Button
        variant="outline"
        size="xs"
        disabled={!active || stop.isPending}
        onclick={() => stop.mutate(sessionId)}
      >
        <Square class="size-3" /> Stop
      </Button>
    </div>
  </div>
</div>
