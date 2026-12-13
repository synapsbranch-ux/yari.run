<script lang="ts">
  import { page } from '$app/state';
  import Bot from '@lucide/svelte/icons/bot';
  import Command from '@lucide/svelte/icons/command';
  import Plus from '@lucide/svelte/icons/plus';
  import Rocket from '@lucide/svelte/icons/rocket';
  import { CanvasState, setCanvasState } from '#lib/canvas.svelte.js';
  import AgentPanel from '#lib/components/agent/AgentPanel.svelte';
  import Board from '#lib/components/canvas/Board.svelte';
  import Breadcrumb from '#lib/components/canvas/Breadcrumb.svelte';
  import CommandPalette from '#lib/components/canvas/CommandPalette.svelte';
  import PlanDrawer from '#lib/components/canvas/PlanDrawer.svelte';
  import ServicePanel from '#lib/components/canvas/ServicePanel.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { edgesQuery, hierarchyQuery, servicesQuery } from '#lib/data/queries.js';
  import { cn } from '#lib/utils.js';

  const slugs = $derived({
    org: page.params.org ?? '',
    ws: page.params.ws ?? '',
    project: page.params.project ?? '',
    env: page.params.env ?? ''
  });

  const hierarchy = hierarchyQuery(() => slugs);
  const ctx = $derived(hierarchy.data);
  const services = servicesQuery(() => ctx?.environment.id);
  const edges = edgesQuery(() => ctx?.environment.id);

  const canvas = new CanvasState();
  setCanvasState(canvas);

  $effect(() => {
    if (ctx) {
      canvas.environmentId = ctx.environment.id;
      canvas.environmentProtected = ctx.environment.protected;
    }
  });

  // Switching environment starts a fresh canvas.
  $effect(() => {
    void slugs.env;
    void slugs.project;
    canvas.clearPending();
    canvas.closeDock();
  });

  const all = $derived([...(services.data ?? []), ...canvas.drafts]);
  const selected = $derived(all.find((s) => s.id === canvas.selectedId));

  const isMac = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform);
  const shortcut = isMac ? '⌘K' : 'Ctrl K';

  function onkeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      canvas.paletteOpen = !canvas.paletteOpen;
    }
  }

  const changeCount = $derived(canvas.pendingCount);
</script>

<svelte:window {onkeydown} />
<svelte:head>
  <title>{ctx ? `${ctx.project.name} · ${ctx.environment.name}` : 'Canvas'} · yari.run</title>
</svelte:head>

<div class="flex h-full flex-col">
  <div
    class="flex h-10 shrink-0 items-center gap-2 border-b border-border bg-background px-2 sm:px-3"
  >
    {#if ctx}
      <div class="min-w-0 flex-1 [scrollbar-width:none] overflow-x-auto"><Breadcrumb {ctx} /></div>
    {:else if hierarchy.isError}
      <span class="flex-1 text-xs text-destructive">{hierarchy.error.message}</span>
    {:else}
      <span class="h-4 w-56 flex-1 animate-pulse rounded bg-muted"></span>
    {/if}

    <div class="ml-auto flex shrink-0 items-center gap-1.5">
      <Button
        variant="outline"
        size="sm"
        onclick={() => canvas.openAgent()}
        aria-pressed={canvas.dock === 'agent'}
        class={cn(canvas.dock === 'agent' && 'bg-accent')}
        disabled={!ctx}
        title={ctx ? undefined : 'Loading this environment'}
      >
        <Bot class="size-3.5" /> <span class="max-sm:hidden">OpenCode</span>
      </Button>
      <Button
        size="sm"
        onclick={() => canvas.openDeploy()}
        disabled={!ctx}
        title={ctx ? undefined : 'Loading this environment'}
      >
        <Rocket class="size-3.5" /> Deploy
        {#if changeCount > 0}
          <span
            class="ml-0.5 rounded-full bg-primary-foreground/20 px-1.5 text-[11px] leading-[16px]"
          >
            {changeCount}
          </span>
        {/if}
      </Button>
    </div>
  </div>

  <div class="relative flex min-h-0 flex-1">
    <div class="relative min-w-0 flex-1">
      {#if ctx && services.data && edges.data}
        {#key ctx.environment.id}
          <Board services={services.data} edges={edges.data} />
        {/key}
        {#if services.data.length === 0 && canvas.drafts.length === 0}
          <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
            <div
              class="pointer-events-auto max-w-sm rounded-xl border border-dashed border-border bg-card/80 p-6 text-center backdrop-blur"
            >
              <p class="text-sm font-medium">This canvas is empty</p>
              <p class="mt-1 text-xs leading-relaxed text-muted-foreground">
                Add a web app, a database or a worker, then deploy it as a Plan.
              </p>
              <Button
                size="sm"
                variant="outline"
                class="mt-3"
                onclick={() => (canvas.paletteOpen = true)}
              >
                What would you like to create? <kbd class="ml-1 text-[11px] text-muted-foreground">
                  {shortcut}
                </kbd>
              </Button>
            </div>
          </div>
        {/if}
      {:else if hierarchy.isError || services.isError}
        <div class="flex h-full items-center justify-center">
          <p class="text-sm text-muted-foreground">
            This environment could not be loaded.
            <a href="/o/{slugs.org}" class="text-primary hover:underline">Back to projects</a>
          </p>
        </div>
      {:else}
        <div class="flex h-full items-center justify-center">
          <p class="text-xs text-muted-foreground">Loading canvas...</p>
        </div>
      {/if}

      <button
        type="button"
        onclick={() => (canvas.paletteOpen = true)}
        class="absolute top-3 left-3 z-10 flex items-center gap-2 rounded-lg border border-border bg-card py-1.5 pr-2 pl-2.5 text-xs text-muted-foreground shadow-sm hover:bg-accent hover:text-foreground"
      >
        <Plus class="size-3.5" /> Create
        <kbd
          class="flex items-center gap-0.5 rounded bg-muted px-1.5 py-0.5 font-sans text-[10.5px] text-muted-foreground max-md:hidden"
        >
          {#if isMac}<Command class="size-2.5" />K{:else}{shortcut}{/if}
        </kbd>
      </button>
    </div>

    {#if canvas.dock && ctx}
      <aside
        class="z-20 w-[460px] max-w-full shrink-0 border-l border-border bg-surface max-lg:absolute max-lg:inset-y-0 max-lg:right-0 max-lg:shadow-2xl"
        aria-label={canvas.dock === 'agent' ? 'Agent' : 'Service details'}
      >
        {#if canvas.dock === 'agent'}
          <AgentPanel {ctx} />
        {:else if selected}
          <ServicePanel
            service={selected}
            services={services.data ?? []}
            edges={edges.data ?? []}
            {ctx}
            onclose={() => canvas.closeDock()}
            ondiscard={() => canvas.removeDraft(selected.id)}
          />
        {/if}
      </aside>
    {/if}
  </div>

  {#if ctx}
    <CommandPalette services={services.data ?? []} />
    <PlanDrawer {ctx} />
  {/if}
</div>
