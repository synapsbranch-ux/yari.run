<script lang="ts">
  import Check from '@lucide/svelte/icons/check';
  import ChevronsUpDown from '@lucide/svelte/icons/chevrons-up-down';
  import Menu from '@lucide/svelte/icons/menu';
  import PanelBottom from '@lucide/svelte/icons/panel-bottom';
  import PanelLeft from '@lucide/svelte/icons/panel-left';
  import Search from '@lucide/svelte/icons/search';
  import Wordmark from '#lib/components/common/Wordmark.svelte';
  import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
  import * as Tooltip from '#lib/components/ui/tooltip/index.js';
  import type { Organization } from '#lib/data/types';
  import { cn } from '#lib/utils.js';
  import { workbench } from '#lib/workbench.svelte.js';

  let {
    orgSlug,
    org,
    orgs,
    mod
  }: { orgSlug: string; org: Organization | undefined; orgs: Organization[]; mod: string } =
    $props();

  const iconBtn =
    'flex size-7 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground';
</script>

<header
  class="relative flex h-10 shrink-0 items-center gap-1.5 border-b border-border bg-surface px-2 select-none"
>
  <button
    type="button"
    class={cn(iconBtn, 'lg:hidden')}
    aria-label="Open navigation"
    onclick={() => (workbench.drawerOpen = true)}
  >
    <Menu class="size-4" />
  </button>

  <a href="/o/{orgSlug}" class="ml-1 inline-flex shrink-0 items-center" aria-label="yari.run home">
    <Wordmark class="text-[13.5px] max-sm:[&>span]:hidden" />
  </a>

  <span class="mx-1 h-4 w-px bg-border max-sm:hidden" aria-hidden="true"></span>

  <DropdownMenu.Root>
    <DropdownMenu.Trigger
      class="flex max-w-48 min-w-0 items-center gap-1.5 rounded-md px-2 py-1 text-[13px] hover:bg-accent"
    >
      <span
        class="flex size-[18px] shrink-0 items-center justify-center rounded bg-primary/15 text-[10px] font-semibold text-primary"
      >
        {(org?.name ?? orgSlug)[0]?.toUpperCase()}
      </span>
      <span class="truncate font-medium">{org?.name ?? orgSlug}</span>
      <ChevronsUpDown class="size-3 shrink-0 text-muted-foreground" />
    </DropdownMenu.Trigger>
    <DropdownMenu.Content align="start" class="w-56">
      <DropdownMenu.Label class="text-xs text-muted-foreground">Organizations</DropdownMenu.Label>
      {#each orgs as o (o.id)}
        <DropdownMenu.Item>
          {#snippet child({ props })}
            <a href="/o/{o.slug}" {...props}>
              <span class="flex-1">{o.name}</span>
              {#if o.slug === orgSlug}<Check class="size-3.5" />{/if}
            </a>
          {/snippet}
        </DropdownMenu.Item>
      {/each}
      <DropdownMenu.Separator />
      <DropdownMenu.Item>
        {#snippet child({ props })}
          <a href="/" {...props}>All organizations</a>
        {/snippet}
      </DropdownMenu.Item>
    </DropdownMenu.Content>
  </DropdownMenu.Root>

  <!-- Command center, centered like a desktop window title. -->
  <button
    type="button"
    onclick={() => workbench.openGoTo('goto')}
    class="absolute left-1/2 hidden h-7 w-[min(38vw,440px)] -translate-x-1/2 items-center gap-2 rounded-md border border-border bg-background/60 px-2.5 text-xs text-muted-foreground hover:border-foreground/20 hover:text-foreground md:flex"
  >
    <Search class="size-3.5" />
    <span class="flex-1 truncate text-left">Go to a project, environment or page</span>
    <kbd class="rounded bg-muted px-1.5 py-px font-sans text-[10.5px]">{mod} P</kbd>
  </button>

  <div class="ml-auto flex items-center gap-0.5">
    <button
      type="button"
      class={cn(iconBtn, 'md:hidden')}
      aria-label="Go to"
      onclick={() => workbench.openGoTo('goto')}
    >
      <Search class="size-4" />
    </button>
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <button
            {...props}
            type="button"
            class={cn(iconBtn, 'max-lg:hidden', workbench.sidebarOpen && 'text-foreground')}
            aria-label="Toggle side bar"
            aria-pressed={workbench.sidebarOpen}
            onclick={() => workbench.toggleSidebar()}
          >
            <PanelLeft class="size-4" />
          </button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content>Side bar ({mod} B)</Tooltip.Content>
    </Tooltip.Root>
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <button
            {...props}
            type="button"
            class={cn(iconBtn, 'max-md:hidden', workbench.panelOpen && 'text-foreground')}
            aria-label="Toggle panel"
            aria-pressed={workbench.panelOpen}
            onclick={() => workbench.togglePanel()}
          >
            <PanelBottom class="size-4" />
          </button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content>Activity panel ({mod} J)</Tooltip.Content>
    </Tooltip.Root>
  </div>
</header>
