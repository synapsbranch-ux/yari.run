<script lang="ts">
  import Building2 from '@lucide/svelte/icons/building-2';
  import CircleCheckBig from '@lucide/svelte/icons/circle-check-big';
  import Files from '@lucide/svelte/icons/files';
  import Gamepad2 from '@lucide/svelte/icons/gamepad-2';
  import Plug from '@lucide/svelte/icons/plug';
  import Settings from '@lucide/svelte/icons/settings';
  import type { Component } from 'svelte';
  import * as DropdownMenu from '#lib/components/ui/dropdown-menu/index.js';
  import * as Tooltip from '#lib/components/ui/tooltip/index.js';
  import { approvalsQuery } from '#lib/data/queries.js';
  import { theme } from '#lib/theme.svelte.js';
  import { THEMES } from '#lib/themes.js';
  import { cn } from '#lib/utils.js';
  import { workbench, type SideView } from '#lib/workbench.svelte.js';

  let { orgSlug, mod }: { orgSlug: string; mod: string } = $props();

  const approvals = approvalsQuery();
  const pending = $derived(approvals.data?.length ?? 0);

  const VIEWS: { id: SideView; label: string; icon: Component; keys: string }[] = $derived([
    { id: 'explorer', label: 'Explorer', icon: Files, keys: `${mod} Shift E` },
    { id: 'connections', label: 'Connections', icon: Plug, keys: '' },
    { id: 'approvals', label: 'Approvals', icon: CircleCheckBig, keys: '' },
    { id: 'organization', label: 'Organization', icon: Building2, keys: '' }
  ]);

  const drawer = () => typeof window !== 'undefined' && window.innerWidth < 1024;
</script>

<!-- The activity bar picks the side bar view, like an IDE. Clicking the shown view hides it. -->
<nav aria-label="Views" class="flex w-12 shrink-0 flex-col items-center bg-surface max-md:hidden">
  {#each VIEWS as v (v.id)}
    {@const Icon = v.icon}
    {@const isActive = workbench.view === v.id && (workbench.sidebarOpen || workbench.drawerOpen)}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <button
            {...props}
            type="button"
            aria-label={v.label}
            aria-pressed={isActive}
            onclick={() => workbench.showView(v.id, drawer())}
            class={cn(
              'relative flex h-12 w-12 items-center justify-center text-muted-foreground/80 transition-colors hover:text-foreground',
              isActive &&
                'text-foreground before:absolute before:inset-y-0 before:left-0 before:w-0.5 before:bg-primary'
            )}
          >
            <Icon class="size-6" strokeWidth={1.5} />
            {#if v.id === 'approvals' && pending > 0}
              <span
                class="absolute right-2 bottom-2 min-w-4 rounded-full bg-primary px-1 text-center text-[10px] leading-4 font-semibold text-primary-foreground"
              >
                {pending}
              </span>
            {/if}
          </button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="right">
        {v.label}{#if v.keys}<span class="ml-2 text-muted-foreground">{v.keys}</span>{/if}
      </Tooltip.Content>
    </Tooltip.Root>
  {/each}

  <div class="mt-auto">
    <!-- Training opens as a page, not a side bar view. -->
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props })}
          <a
            {...props}
            href="/o/{orgSlug}/training"
            aria-label="Training"
            class="flex h-12 w-12 items-center justify-center text-muted-foreground/80 transition-colors hover:text-foreground"
          >
            <Gamepad2 class="size-6" strokeWidth={1.5} />
          </a>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="right">Training</Tooltip.Content>
    </Tooltip.Root>
    <DropdownMenu.Root>
      <DropdownMenu.Trigger
        aria-label="Manage"
        class="flex h-12 w-12 items-center justify-center text-muted-foreground/80 hover:text-foreground"
      >
        <Settings class="size-6" strokeWidth={1.5} />
      </DropdownMenu.Trigger>
      <DropdownMenu.Content side="right" align="end" class="w-60">
        <DropdownMenu.Item onSelect={() => workbench.openGoTo('commands')}>
          Command palette
          <DropdownMenu.Shortcut>{mod} Shift P</DropdownMenu.Shortcut>
        </DropdownMenu.Item>
        <DropdownMenu.Separator />
        <DropdownMenu.Item>
          {#snippet child({ props })}
            <a href="/o/{orgSlug}/settings" {...props}>Organization settings</a>
          {/snippet}
        </DropdownMenu.Item>
        <DropdownMenu.Item>
          {#snippet child({ props })}
            <a href="/o/{orgSlug}/usage" {...props}>Usage and budgets</a>
          {/snippet}
        </DropdownMenu.Item>
        <DropdownMenu.Separator />
        <DropdownMenu.Sub>
          <DropdownMenu.SubTrigger>Theme</DropdownMenu.SubTrigger>
          <DropdownMenu.SubContent class="w-44">
            <DropdownMenu.RadioGroup value={theme.id} onValueChange={(v) => theme.set(v)}>
              {#each THEMES as t (t.id)}
                <DropdownMenu.RadioItem value={t.id}>
                  <span
                    class="size-3 rounded-full border border-border"
                    style="background: {t.swatch[2]}"
                  ></span>
                  {t.name}
                </DropdownMenu.RadioItem>
              {/each}
            </DropdownMenu.RadioGroup>
          </DropdownMenu.SubContent>
        </DropdownMenu.Sub>
        <DropdownMenu.Item>
          {#snippet child({ props })}
            <a href="/m" {...props}>Phone layout</a>
          {/snippet}
        </DropdownMenu.Item>
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  </div>
</nav>
