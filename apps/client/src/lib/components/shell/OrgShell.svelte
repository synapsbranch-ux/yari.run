<script lang="ts">
  import { page } from '$app/state';
  import Building2 from '@lucide/svelte/icons/building-2';
  import CircleCheckBig from '@lucide/svelte/icons/circle-check-big';
  import Files from '@lucide/svelte/icons/files';
  import Plug from '@lucide/svelte/icons/plug';
  import { useQueryClient } from '@tanstack/svelte-query';
  import type { Component, Snippet } from 'svelte';
  import { onDestroy, onMount } from 'svelte';
  import ActivityBar from '#lib/components/workbench/ActivityBar.svelte';
  import BottomPanel from '#lib/components/workbench/BottomPanel.svelte';
  import EditorTabs from '#lib/components/workbench/EditorTabs.svelte';
  import SideBar from '#lib/components/workbench/SideBar.svelte';
  import NewProjectDialog from '#lib/components/org/NewProjectDialog.svelte';
  import GoTo from '#lib/components/workbench/GoTo.svelte';
  import NotificationCenter from '#lib/components/workbench/NotificationCenter.svelte';
  import NotificationToasts from '#lib/components/workbench/NotificationToasts.svelte';
  import { SECTIONS, describePath } from '#lib/components/workbench/sections';
  import StatusBar from '#lib/components/workbench/StatusBar.svelte';
  import TitleBar from '#lib/components/workbench/TitleBar.svelte';
  import * as Sheet from '#lib/components/ui/sheet/index.js';
  import { organizationsQuery } from '#lib/data/queries.js';
  import { notifications } from '#lib/notifications.svelte.js';
  import { cn } from '#lib/utils.js';
  import { workbench, type SideView } from '#lib/workbench.svelte.js';

  let { orgSlug, children }: { orgSlug: string; children: Snippet } = $props();

  const orgs = organizationsQuery();
  const org = $derived(orgs.data?.find((o) => o.slug === orgSlug));

  const path = $derived(page.url.pathname);
  const here = $derived(describePath(path));
  const isCanvas = $derived(here.kind === 'canvas');

  const isMac = typeof navigator !== 'undefined' && /mac|iphone|ipad/i.test(navigator.platform);
  const mod = isMac ? '⌘' : 'Ctrl';

  onMount(() => workbench.init());

  // Live notifications for this Organization, for as long as the workbench is open.
  const queryClient = useQueryClient();
  $effect(() => {
    if (org) notifications.watch(org.id, org.slug, queryClient);
  });
  onDestroy(() => notifications.stop());

  const DRAWER_VIEWS: { id: SideView; label: string; icon: Component }[] = [
    { id: 'explorer', label: 'Explorer', icon: Files },
    { id: 'connections', label: 'Connections', icon: Plug },
    { id: 'approvals', label: 'Approvals', icon: CircleCheckBig },
    { id: 'organization', label: 'Organization', icon: Building2 }
  ];

  // Every page visited opens (or refreshes) its editor tab.
  $effect(() => {
    workbench.openTab({ path, title: here.title, kind: here.kind });
  });

  // The drawer closes on navigation.
  $effect(() => {
    void path;
    workbench.drawerOpen = false;
  });

  function onkeydown(e: KeyboardEvent) {
    if (!(e.metaKey || e.ctrlKey) || e.altKey) return;
    const k = e.key.toLowerCase();
    if (e.shiftKey) {
      if (k === 'p') {
        e.preventDefault();
        workbench.openGoTo('commands');
      } else if (k === 'e') {
        e.preventDefault();
        workbench.showView('explorer', window.innerWidth < 1024);
      }
      return;
    }
    if (k === 'p') {
      e.preventDefault();
      workbench.openGoTo('goto');
    } else if (k === 'b') {
      e.preventDefault();
      workbench.toggleSidebar();
    } else if (k === 'j') {
      e.preventDefault();
      workbench.togglePanel();
    }
  }

  let resizing = $state(false);
  function startSidebarResize(e: PointerEvent) {
    const target = e.currentTarget as HTMLElement;
    const left = (target.parentElement?.getBoundingClientRect().left ?? 0) + 48;
    resizing = true;
    target.setPointerCapture(e.pointerId);
    const move = (ev: PointerEvent) => workbench.setSidebarWidth(ev.clientX - left);
    const up = () => {
      resizing = false;
      target.removeEventListener('pointermove', move);
      target.removeEventListener('pointerup', up);
    };
    target.addEventListener('pointermove', move);
    target.addEventListener('pointerup', up);
  }
</script>

<svelte:window {onkeydown} />

<div class={cn('flex h-dvh flex-col bg-background', resizing && 'cursor-col-resize select-none')}>
  <TitleBar {orgSlug} {org} orgs={orgs.data ?? []} {mod} />

  <div class="flex min-h-0 flex-1">
    <ActivityBar {orgSlug} {mod} />

    {#if workbench.sidebarOpen}
      <aside
        aria-label="Explorer"
        class="relative shrink-0 border-r border-border bg-surface max-lg:hidden"
        style:width="{workbench.sidebarWidth}px"
      >
        <SideBar {org} {orgSlug} active={path} />
        <div
          role="separator"
          aria-orientation="vertical"
          aria-label="Resize side bar"
          tabindex="-1"
          class={cn(
            'absolute inset-y-0 -right-1 z-10 w-2 cursor-col-resize hover:bg-primary/40',
            resizing && 'bg-primary/40'
          )}
          onpointerdown={startSidebarResize}
        ></div>
      </aside>
    {/if}

    <div class="flex min-w-0 flex-1 flex-col">
      <EditorTabs active={path} {orgSlug} />
      <main
        class={cn(
          'relative min-h-0 flex-1',
          isCanvas ? 'overflow-hidden' : 'overflow-y-auto',
          workbench.panelOpen && workbench.panelMaximized && 'hidden'
        )}
      >
        {#if isCanvas}
          {@render children()}
        {:else}
          <div class="mx-auto w-full max-w-5xl px-4 py-5 sm:px-6 md:px-10 md:py-8">
            {@render children()}
          </div>
        {/if}
      </main>
      {#if workbench.panelOpen}
        <BottomPanel {org} {orgSlug} />
      {/if}
    </div>
  </div>

  <StatusBar {org} title={here.title} kind={here.kind} {mod} />
  <NotificationToasts />
  <NotificationCenter />

  <!-- Phone: a bottom bar with the main areas. -->
  <nav
    aria-label="Main"
    class="flex h-14 shrink-0 items-stretch border-t border-border bg-surface pb-[env(safe-area-inset-bottom)] md:hidden"
  >
    {#each SECTIONS.filter( (s) => ['projects', 'connections', 'approvals', 'audit'].includes(s.id) ) as s (s.id)}
      {@const Icon = s.icon}
      <a
        href={s.href(orgSlug)}
        aria-current={here.section === s.id ? 'page' : undefined}
        class={cn(
          'flex flex-1 flex-col items-center justify-center gap-0.5 text-[10.5px] text-muted-foreground',
          here.section === s.id && 'text-primary'
        )}
      >
        <Icon class="size-[18px]" />
        {s.id === 'audit' ? 'Activity' : s.label}
      </a>
    {/each}
  </nav>
</div>

<!-- Tablet and phone: the side bar lives in a drawer, with the view switcher on top. -->
<Sheet.Root bind:open={workbench.drawerOpen}>
  <Sheet.Content side="left" class="w-[300px] gap-0 p-0" showCloseButton={false}>
    <Sheet.Title class="sr-only">Navigation</Sheet.Title>
    <div class="flex shrink-0 border-b border-border bg-surface" role="tablist" aria-label="Views">
      {#each DRAWER_VIEWS as v (v.id)}
        {@const Icon = v.icon}
        <button
          type="button"
          role="tab"
          aria-selected={workbench.view === v.id}
          aria-label={v.label}
          onclick={() => (workbench.view = v.id)}
          class={cn(
            'relative flex h-11 flex-1 items-center justify-center text-muted-foreground',
            workbench.view === v.id &&
              'text-foreground after:absolute after:inset-x-3 after:bottom-0 after:h-0.5 after:bg-primary'
          )}
        >
          <Icon class="size-5" strokeWidth={1.5} />
        </button>
      {/each}
    </div>
    <div class="min-h-0 flex-1">
      <SideBar {org} {orgSlug} active={path} onnavigate={() => (workbench.drawerOpen = false)} />
    </div>
  </Sheet.Content>
</Sheet.Root>

{#if org}
  <NewProjectDialog {org} trigger={false} bind:open={workbench.newProjectOpen} />
{/if}

<GoTo {org} {orgSlug} {mod} active={path} />
