<script lang="ts">
  import Bot from '@lucide/svelte/icons/bot';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import ChevronUp from '@lucide/svelte/icons/chevron-up';
  import User from '@lucide/svelte/icons/user';
  import X from '@lucide/svelte/icons/x';
  import HarnessMark from '#lib/components/agent/HarnessMark.svelte';
  import Money from '#lib/components/common/Money.svelte';
  import { approvalsQuery, auditQuery, sessionsQuery } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { relativeTime, titleCase, usdMicros } from '#lib/format.js';
  import { cn } from '#lib/utils.js';
  import { workbench } from '#lib/workbench.svelte.js';

  let { org, orgSlug }: { org: Organization | undefined; orgSlug: string } = $props();

  type Tab = 'sessions' | 'approvals' | 'activity';
  let tab = $state<Tab>('sessions');

  // Only the visible tab fetches.
  const sessions = sessionsQuery();
  const approvals = approvalsQuery();
  const audit = auditQuery(() => (tab === 'activity' ? org?.id : undefined));

  const running = $derived(
    (sessions.data ?? []).filter((s) => s.status === 'running' || s.status === 'queued').length
  );

  const tabs = $derived([
    { id: 'sessions' as const, label: 'Agent sessions', count: running },
    { id: 'approvals' as const, label: 'Approvals', count: approvals.data?.length ?? 0 },
    { id: 'activity' as const, label: 'Activity', count: 0 }
  ]);

  let dragging = $state(false);
  let el: HTMLElement | undefined = $state();

  function startResize(e: PointerEvent) {
    const parent = el?.parentElement;
    if (!parent) return;
    dragging = true;
    const target = e.currentTarget as HTMLElement;
    target.setPointerCapture(e.pointerId);
    const bottom = parent.getBoundingClientRect().bottom;
    const max = parent.getBoundingClientRect().height - 120;
    const move = (ev: PointerEvent) => workbench.setPanelHeight(bottom - ev.clientY, max);
    const up = () => {
      dragging = false;
      target.removeEventListener('pointermove', move);
      target.removeEventListener('pointerup', up);
    };
    target.addEventListener('pointermove', move);
    target.addEventListener('pointerup', up);
  }

  const statusTone: Record<string, string> = {
    running: 'text-primary',
    queued: 'text-muted-foreground',
    waiting_approval: 'text-status-deploying',
    succeeded: 'text-status-online',
    failed: 'text-destructive',
    stopped: 'text-muted-foreground'
  };
</script>

<section
  bind:this={el}
  aria-label="Panel"
  class={cn(
    'relative flex shrink-0 flex-col border-t border-border bg-surface max-md:hidden',
    workbench.panelMaximized && 'min-h-0 flex-1'
  )}
  style:height={workbench.panelMaximized ? undefined : `${workbench.panelHeight}px`}
>
  <div
    role="separator"
    aria-orientation="horizontal"
    aria-label="Resize panel"
    tabindex="-1"
    class={cn(
      'absolute inset-x-0 -top-1 z-10 h-2 cursor-row-resize hover:bg-primary/40',
      dragging && 'bg-primary/40'
    )}
    onpointerdown={startResize}
  ></div>

  <div class="flex h-9 shrink-0 items-stretch gap-4 px-4" role="tablist" aria-label="Panel views">
    {#each tabs as t (t.id)}
      <button
        type="button"
        role="tab"
        aria-selected={tab === t.id}
        onclick={() => (tab = t.id)}
        class={cn(
          'relative flex items-center gap-1.5 text-[11px] font-medium tracking-wider text-muted-foreground uppercase hover:text-foreground',
          tab === t.id &&
            'text-foreground after:absolute after:inset-x-0 after:bottom-0 after:h-px after:bg-primary'
        )}
      >
        {t.label}
        {#if t.count > 0}
          <span class="rounded-full bg-muted px-1.5 text-[10px] leading-4 text-foreground">
            {t.count}
          </span>
        {/if}
      </button>
    {/each}
    <div class="my-auto ml-auto flex items-center gap-0.5">
      <button
        type="button"
        aria-label={workbench.panelMaximized ? 'Restore panel size' : 'Maximize panel'}
        title={workbench.panelMaximized ? 'Restore panel size' : 'Maximize panel'}
        class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground"
        onclick={() => (workbench.panelMaximized = !workbench.panelMaximized)}
      >
        {#if workbench.panelMaximized}<ChevronDown class="size-4" />{:else}<ChevronUp
            class="size-4"
          />{/if}
      </button>
      <button
        type="button"
        aria-label="Close panel"
        title="Close panel"
        class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground"
        onclick={() => workbench.togglePanel()}
      >
        <X class="size-4" />
      </button>
    </div>
  </div>

  <div class="min-h-0 flex-1 overflow-y-auto px-2 pb-2 font-mono text-[12px]" role="tabpanel">
    {#if tab === 'sessions'}
      {#if sessions.isPending}
        <p class="px-2 py-1 text-muted-foreground">Loading sessions...</p>
      {:else if sessions.isError}
        <p class="px-2 py-1 text-destructive">Could not load sessions: {sessions.error.message}</p>
      {:else if sessions.data.length === 0}
        <p class="px-2 py-1 text-muted-foreground">
          No agent sessions yet. Open an environment and start one from its canvas.
        </p>
      {:else}
        <ul>
          {#each sessions.data as s (s.id)}
            <li>
              <a
                href="/m/agent/{s.id}"
                class="flex items-center gap-3 rounded px-2 py-1 hover:bg-accent"
              >
                <span class={cn('w-28 shrink-0', statusTone[s.status])}>{titleCase(s.status)}</span>
                <span class="flex min-w-0 flex-1 items-center gap-2 text-foreground">
                  <HarnessMark id={s.harness} name={s.harnessName} class="size-3.5" />
                  <span class="truncate">{s.goal || `${s.harnessName || 'Agent'} session`}</span>
                </span>
                <span class="shrink-0 text-muted-foreground">{s.environmentLabel}</span>
                <span class="w-32 shrink-0 text-right text-muted-foreground">
                  {usdMicros(s.spendUsdMicros)} of {usdMicros(s.budgetUsdMicros)}
                </span>
              </a>
            </li>
          {/each}
        </ul>
      {/if}
    {:else if tab === 'approvals'}
      {#if approvals.isPending}
        <p class="px-2 py-1 text-muted-foreground">Loading approvals...</p>
      {:else if approvals.isError}
        <p class="px-2 py-1 text-destructive">
          Could not load approvals: {approvals.error.message}
        </p>
      {:else if approvals.data.length === 0}
        <p class="px-2 py-1 text-muted-foreground">Nothing is waiting for approval.</p>
      {:else}
        <ul>
          {#each approvals.data as p (p.id)}
            <li>
              <a
                href={`/o/${p.organizationSlug}/approvals?plan=${p.id}`}
                class="flex items-center gap-3 rounded px-2 py-1 hover:bg-accent"
              >
                <span class="w-28 shrink-0 text-status-deploying">Needs review</span>
                <span class="min-w-0 flex-1 truncate text-foreground">{p.summary}</span>
                <span class="shrink-0 text-muted-foreground">
                  {p.projectName} · {p.environmentName}
                </span>
                <span class="w-20 shrink-0 text-right"><Money cents={p.costDeltaCents} /></span>
              </a>
            </li>
          {/each}
        </ul>
      {/if}
    {:else if audit.isPending}
      <p class="px-2 py-1 text-muted-foreground">Loading activity...</p>
    {:else if audit.isError}
      <p class="px-2 py-1 text-destructive">Could not load activity: {audit.error.message}</p>
    {:else if audit.data.length === 0}
      <p class="px-2 py-1 text-muted-foreground">No activity yet.</p>
    {:else}
      <ul>
        {#each audit.data.slice(0, 100) as e (e.id)}
          <li class="flex items-center gap-3 px-2 py-0.5">
            <time class="w-20 shrink-0 text-muted-foreground" datetime={e.occurredAt}>
              {relativeTime(e.occurredAt)}
            </time>
            {#if e.principal.kind === 'agent'}
              <Bot class="size-3.5 shrink-0 text-muted-foreground" />
            {:else}
              <User class="size-3.5 shrink-0 text-muted-foreground" />
            {/if}
            <span class="shrink-0 text-foreground">{e.principal.name}</span>
            <span class="shrink-0 text-primary">{e.action}</span>
            <span class="min-w-0 truncate text-muted-foreground">{e.target} · {e.scope.name}</span>
          </li>
        {/each}
      </ul>
      <a
        href="/o/{orgSlug}/audit"
        class="block px-2 pt-1 text-muted-foreground hover:text-foreground"
      >
        Open the full audit log
      </a>
    {/if}
  </div>
</section>
