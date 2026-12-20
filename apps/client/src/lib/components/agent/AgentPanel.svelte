<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import ChevronDown from '@lucide/svelte/icons/chevron-down';
  import Plus from '@lucide/svelte/icons/plus';
  import Square from '@lucide/svelte/icons/square';
  import X from '@lucide/svelte/icons/x';
  import { getCanvasState } from '#lib/canvas.svelte.js';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
  import * as Select from '#lib/components/ui/select/index.js';
  import { Textarea } from '#lib/components/ui/textarea/index.js';
  import { data } from '#lib/data/index.js';
  import {
    harnessesQuery,
    keys,
    modelsQuery,
    sessionsQuery,
    stopSessionMutation
  } from '#lib/data/queries.js';
  import { relativeTime, usdMicros } from '#lib/format.js';
  import { cn } from '#lib/utils.js';
  import AgentTerminal from './AgentTerminal.svelte';
  import HarnessMark from './HarnessMark.svelte';
  import SessionView from './SessionView.svelte';
  import type { HierarchyContext, SessionStatus } from '#lib/data/types';

  let { ctx }: { ctx: HierarchyContext } = $props();

  const canvas = getCanvasState();
  const client = useQueryClient();
  const sessions = sessionsQuery(() => ctx.environment.id);
  const models = modelsQuery();
  const harnesses = harnessesQuery(() => ctx.organization.id);
  const stop = stopSessionMutation();

  let chosenId = $state<string | null>(null);
  let composing = $state(false);
  let goal = $state('');
  let model = $state('');
  let harness = $state('');
  let view = $state<'terminal' | 'activity'>('terminal');
  let startError = $state<string | null>(null);
  let starting = $state(false);

  const list = $derived(sessions.data ?? []);
  const current = $derived(
    composing ? undefined : (list.find((s) => s.id === chosenId) ?? list[0])
  );
  const showForm = $derived(composing || (!sessions.isPending && list.length === 0));

  const harnessList = $derived(harnesses.data?.harnesses ?? []);
  const selectedHarness = $derived(harness || harnesses.data?.defaultHarness || 'opencode');
  const takesPrompt = $derived(
    harnesses.data?.harnesses.find((h) => h.id === selectedHarness)?.acceptsPrompt ?? true
  );
  const selectedModel = $derived(model || models.data?.[0]?.alias || '');
  const modelLabel = $derived(
    models.data?.find((m) => m.alias === selectedModel)?.displayName ?? selectedModel
  );

  const LIVE: SessionStatus[] = ['queued', 'running'];
  const live = $derived(!!current && LIVE.includes(current.status));

  // Poll while a session is starting, so the terminal opens as soon as the sandbox is up.
  $effect(() => {
    if (current?.status !== 'queued' && !(current?.status === 'running' && !current.sandboxReady))
      return;
    const t = setInterval(
      () => client.invalidateQueries({ queryKey: keys.sessions(ctx.environment.id) }),
      1000
    );
    return () => clearInterval(t);
  });

  async function start(e: SubmitEvent) {
    e.preventDefault();
    if (!selectedModel) return;
    starting = true;
    startError = null;
    try {
      const created = await data.startAgentSession({
        environmentId: ctx.environment.id,
        goal: takesPrompt ? goal.trim() : '',
        model: selectedModel,
        harness: selectedHarness
      });
      await client.invalidateQueries({ queryKey: keys.sessions(ctx.environment.id) });
      chosenId = created.id;
      composing = false;
      view = 'terminal';
      goal = '';
    } catch (err) {
      startError = err instanceof Error ? err.message : 'Could not start the session.';
    } finally {
      starting = false;
    }
  }

  function statusLabel(s: SessionStatus) {
    return s.replace('_', ' ');
  }
</script>

<div class="flex h-full min-h-0 flex-col">
  <header class="flex items-center gap-2 border-b border-border px-3 py-2">
    {#if current && !showForm}
      <HarnessMark id={current.harness} name={current.harnessName} />
    {/if}
    {#if list.length > 0}
      <DropdownMenu.Root>
        <DropdownMenu.Trigger
          class="flex min-w-0 items-center gap-1 rounded-md px-1.5 py-1 text-[13px] font-medium hover:bg-accent"
        >
          <span class="max-w-[200px] truncate">
            {showForm ? 'New session' : (current?.harnessName ?? 'Session')}
          </span>
          <ChevronDown class="size-3 shrink-0 text-muted-foreground" />
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="start" class="w-72">
          <DropdownMenu.Label class="text-xs text-muted-foreground">Sessions</DropdownMenu.Label>
          {#each list as s (s.id)}
            <DropdownMenu.Item
              onSelect={() => {
                chosenId = s.id;
                composing = false;
              }}
              class="gap-2"
            >
              <HarnessMark id={s.harness} name={s.harnessName} />
              <div class="min-w-0">
                <p class="truncate text-[13px]">{s.goal || s.harnessName}</p>
                <p class="text-[11px] text-muted-foreground">
                  {statusLabel(s.status)} · {relativeTime(s.startedAt)}
                </p>
              </div>
            </DropdownMenu.Item>
          {/each}
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    {:else}
      <h2 class="px-1.5 text-[13px] font-medium">New session</h2>
    {/if}
    <div class="ml-auto flex items-center gap-1">
      {#if current && !showForm}
        <div class="mr-1 flex rounded-md bg-muted p-0.5 text-xs" role="tablist">
          {#each [['terminal', 'Terminal'], ['activity', 'Activity']] as [id, label] (id)}
            <button
              role="tab"
              aria-selected={view === id}
              class={cn(
                'rounded px-2 py-0.5',
                view === id ? 'bg-background shadow-sm' : 'text-muted-foreground'
              )}
              onclick={() => (view = id as 'terminal' | 'activity')}
            >
              {label}
            </button>
          {/each}
        </div>
        <Button variant="ghost" size="xs" onclick={() => (composing = true)}>
          <Plus class="size-3" /> New
        </Button>
      {/if}
      <Button
        variant="ghost"
        size="icon-sm"
        onclick={() => canvas.closeDock()}
        aria-label="Close panel"
      >
        <X class="size-4" />
      </Button>
    </div>
  </header>

  {#if showForm}
    <form class="flex-1 space-y-5 overflow-y-auto p-4" onsubmit={start}>
      <fieldset>
        <legend class="mb-2 text-[13px] font-medium">Harness</legend>
        <div class="grid grid-cols-2 gap-2">
          {#each harnessList as h (h.id)}
            <button
              type="button"
              onclick={() => (harness = h.id)}
              aria-pressed={selectedHarness === h.id}
              class={cn(
                'flex items-center gap-2.5 rounded-lg border px-3 py-2 text-left text-[13px] transition-colors',
                selectedHarness === h.id
                  ? 'border-primary bg-primary/10'
                  : 'border-border hover:bg-accent'
              )}
            >
              <HarnessMark id={h.id} name={h.name} class="size-5" />
              <span class="min-w-0 truncate font-medium">{h.name}</span>
            </button>
          {/each}
        </div>
        <p class="mt-2 text-xs text-muted-foreground">
          It runs as it ships, in a real terminal inside its own sandbox. Organization admins can
          add more harnesses in <a href="/o/{ctx.organization.slug}/settings" class="underline">
            Settings
          </a>.
        </p>
      </fieldset>

      <div>
        <p class="mb-1.5 text-[13px] font-medium">Model</p>
        <Select.Root type="single" bind:value={model}>
          <Select.Trigger class="h-8 w-full text-[13px]" aria-label="Model">
            {modelLabel || 'Choose a model'}
          </Select.Trigger>
          <Select.Content>
            {#each models.data ?? [] as m (m.alias)}
              <Select.Item value={m.alias} label={m.displayName}>
                {m.displayName}
                <span class="ml-2 text-xs text-muted-foreground">{m.provider}</span>
              </Select.Item>
            {/each}
          </Select.Content>
        </Select.Root>
        {#if models.isError}
          <p class="mt-1.5 text-xs text-destructive">
            The model gateway is not reachable, so sessions cannot start.
          </p>
        {/if}
      </div>

      {#if takesPrompt}
        <div>
          <label for="agent-goal" class="text-[13px] font-medium">First instruction</label>
          <span class="ml-1 text-xs text-muted-foreground">optional</span>
          <Textarea
            id="agent-goal"
            bind:value={goal}
            rows={3}
            placeholder="For example: find out why the api restarts and propose a fix"
            class="mt-1.5 text-[13px]"
          />
        </div>
      {/if}

      {#if startError}<p class="text-xs text-destructive">{startError}</p>{/if}
      <div class="flex justify-end gap-2">
        {#if list.length > 0}
          <Button type="button" variant="ghost" size="sm" onclick={() => (composing = false)}>
            Cancel
          </Button>
        {/if}
        <Button
          type="submit"
          size="sm"
          disabled={starting || !selectedModel}
          title={!selectedModel ? 'No model is available from the model gateway' : undefined}
        >
          Start session
        </Button>
      </div>
    </form>
  {:else if current}
    <div class="min-h-0 flex-1">
      {#if view === 'activity'}
        <SessionView sessionId={current.id} onreviewplan={(id) => canvas.reviewPlan(id)} />
      {:else if current.status === 'running' && current.sandboxReady}
        {#key current.id}
          <AgentTerminal
            sessionId={current.id}
            onexit={() => client.invalidateQueries({ queryKey: keys.sessions(ctx.environment.id) })}
          />
        {/key}
      {:else if live}
        <p class="p-4 text-xs text-muted-foreground" role="status">
          Creating the sandbox for {current.harnessName}...
        </p>
      {:else}
        <div class="space-y-2 p-4 text-xs text-muted-foreground">
          <p>
            This session {statusLabel(current.status)}. Its sandbox is gone; the record stays in
            Activity.
          </p>
          <Button variant="outline" size="xs" onclick={() => (view = 'activity')}>
            Show activity
          </Button>
        </div>
      {/if}
    </div>
    <footer
      class="flex items-center gap-2 border-t border-border px-3 py-1.5 text-[11.5px] text-muted-foreground"
    >
      <span class="font-mono">{current.model}</span>
      <span>·</span>
      <span class="tabular-nums">
        {usdMicros(current.spendUsdMicros)} of {usdMicros(current.budgetUsdMicros)}
      </span>
      <span>·</span>
      <span class="capitalize">{statusLabel(current.status)}</span>
      {#if live}
        <Button
          variant="ghost"
          size="xs"
          class="ml-auto"
          disabled={stop.isPending}
          onclick={() => stop.mutate(current.id)}
        >
          <Square class="size-3" /> Stop
        </Button>
      {/if}
    </footer>
  {:else}
    <p class="p-4 text-xs text-muted-foreground">Loading sessions...</p>
  {/if}
</div>
