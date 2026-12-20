<script lang="ts">
  import { page } from '$app/state';
  import SquareTerminal from '@lucide/svelte/icons/square-terminal';
  import Command from '@lucide/svelte/icons/command';
  import Lock from '@lucide/svelte/icons/lock';
  import Plus from '@lucide/svelte/icons/plus';
  import Rocket from '@lucide/svelte/icons/rocket';
  import { CanvasState, setCanvasState } from '#lib/canvas.svelte.js';
  import AgentPanel from '#lib/components/agent/AgentPanel.svelte';
  import Board from '#lib/components/canvas/Board.svelte';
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
  <div class="relative flex min-h-0 flex-1">
    <div class="relative min-w-0 flex-1">
      {#if ctx && services.data && edges.data}
        {#key ctx.environment.id}
          <Board services={services.data} edges={edges.data} />
        {/key}
        {#if services.data.length === 0 && canvas.drafts.length === 0}
          <div class="pointer-events-none absolute inset-0 flex items-center justify-center">
            <div
              class="pointer-events-auto mx-4 max-w-sm rounded-xl border border-dashed border-border bg-card/80 p-6 text-center backdrop-blur"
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
                What would you like to create? <kbd
                  class="ml-1 text-[11px] text-muted-foreground max-md:hidden"
                >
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

      <!-- Floating controls keep the canvas uncluttered: environment and create on the left,
           agent and deploy on the right. -->
      <div class="absolute inset-x-3 top-3 z-10 flex items-start gap-2">
        {#if ctx}
          <nav
            aria-label="Environments"
            class="flex items-center rounded-lg border border-border bg-card p-0.5 shadow-sm"
          >
            {#each ctx.environments as e (e.id)}
              <a
                href="/o/{slugs.org}/w/{slugs.ws}/p/{slugs.project}/e/{e.slug}"
                aria-current={e.id === ctx.environment.id ? 'page' : undefined}
                class={cn(
                  'flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[13px] text-muted-foreground hover:text-foreground',
                  e.id === ctx.environment.id && 'bg-accent font-medium text-foreground'
                )}
              >
                {#if e.protected}<Lock class="size-3" aria-label="Protected" />{/if}
                {e.name}
              </a>
            {/each}
          </nav>
        {/if}
        <button
          type="button"
          onclick={() => (canvas.paletteOpen = true)}
          class="flex h-8 shrink-0 items-center gap-2 rounded-lg border border-border bg-card px-2.5 text-[13px] whitespace-nowrap text-muted-foreground shadow-sm hover:bg-accent hover:text-foreground"
        >
          <Plus class="size-4" /> <span class="max-sm:hidden">Add service</span>
          <kbd
            class={cn(
              'flex items-center gap-0.5 rounded bg-muted px-1.5 py-0.5 font-sans text-[11px] text-muted-foreground max-md:hidden',
              canvas.dock && 'max-2xl:hidden'
            )}
          >
            {#if isMac}<Command class="size-2.5" />K{:else}{shortcut}{/if}
          </kbd>
        </button>

        <div class="ml-auto flex shrink-0 items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onclick={() => canvas.openAgent()}
            aria-pressed={canvas.dock === 'agent'}
            class={cn('h-8 bg-card shadow-sm', canvas.dock === 'agent' && 'bg-accent')}
            disabled={!ctx}
            title={ctx ? 'Open an agent in a terminal' : 'Loading this environment'}
          >
            <SquareTerminal class="size-4" /> <span class="max-sm:hidden">Agent</span>
          </Button>
          <Button
            size="sm"
            class="h-8 shadow-sm"
            onclick={() => canvas.openDeploy()}
            disabled={!ctx}
            title={ctx ? 'Review and deploy the changes' : 'Loading this environment'}
          >
            <Rocket class="size-4" /> Deploy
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
    </div>

    {#if canvas.dock && ctx}
      <aside
        class={cn(
          'z-20 w-[460px] max-w-full shrink-0 border-l border-border bg-surface max-lg:absolute max-lg:inset-y-0 max-lg:right-0 max-lg:shadow-2xl',
          canvas.dock === 'agent' && 'xl:w-[620px]'
        )}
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
