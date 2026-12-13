<script lang="ts">
  import { page } from '$app/state';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import Layers from '@lucide/svelte/icons/layers';
  import { projectsQuery } from '#lib/data/queries.js';
  import type { Workspace } from '#lib/data/types';
  import { cn } from '#lib/utils.js';
  import ExplorerProject from './ExplorerProject.svelte';
  import { tree, treeRow } from './tree.svelte';

  let {
    orgSlug,
    workspace,
    lone,
    onnavigate
  }: { orgSlug: string; workspace: Workspace; lone: boolean; onnavigate?: () => void } = $props();

  const byDefault = $derived(lone || page.params.ws === workspace.slug);
  const open = $derived(tree.isOpen(workspace.id, byDefault));
  const projects = projectsQuery(
    () => workspace.id,
    () => open
  );
</script>

<li role="treeitem" aria-expanded={open} aria-selected="false">
  <button
    type="button"
    class={cn(treeRow, 'pl-1')}
    onclick={() => tree.toggle(workspace.id, byDefault)}
  >
    <ChevronRight
      class={cn(
        'size-3.5 shrink-0 text-muted-foreground transition-transform',
        open && 'rotate-90'
      )}
    />
    <Layers class="size-3.5 shrink-0 text-muted-foreground" />
    <span class="truncate font-medium">{workspace.name}</span>
  </button>
  {#if open}
    <ul role="group">
      {#each projects.data ?? [] as p (p.id)}
        <ExplorerProject {orgSlug} {workspace} project={p} {onnavigate} />
      {:else}
        <li class="py-1 pl-9 text-xs text-muted-foreground">
          {projects.isPending
            ? 'Loading...'
            : projects.isError
              ? 'Could not load projects'
              : 'No projects'}
        </li>
      {/each}
    </ul>
  {/if}
</li>
