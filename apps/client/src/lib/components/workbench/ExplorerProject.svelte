<script lang="ts">
  import { page } from '$app/state';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import FolderClosed from '@lucide/svelte/icons/folder-closed';
  import FolderOpen from '@lucide/svelte/icons/folder-open';
  import Lock from '@lucide/svelte/icons/lock';
  import Network from '@lucide/svelte/icons/network';
  import { environmentsQuery } from '#lib/data/queries.js';
  import type { Project, Workspace } from '#lib/data/types';
  import { cn } from '#lib/utils.js';
  import { tree, treeRow } from './tree.svelte';

  let {
    orgSlug,
    workspace,
    project,
    onnavigate
  }: { orgSlug: string; workspace: Workspace; project: Project; onnavigate?: () => void } =
    $props();

  const here = $derived(page.params.ws === workspace.slug && page.params.project === project.slug);
  const open = $derived(tree.isOpen(project.id, here));
  const envs = environmentsQuery(
    () => project.id,
    () => open
  );
</script>

<li role="treeitem" aria-expanded={open} aria-selected="false">
  <button type="button" class={cn(treeRow, 'pl-5')} onclick={() => tree.toggle(project.id, here)}>
    <ChevronRight
      class={cn(
        'size-3.5 shrink-0 text-muted-foreground transition-transform',
        open && 'rotate-90'
      )}
    />
    {#if open}
      <FolderOpen class="size-3.5 shrink-0 text-primary/80" />
    {:else}
      <FolderClosed class="size-3.5 shrink-0 text-primary/80" />
    {/if}
    <span class="truncate">{project.name}</span>
  </button>
  {#if open}
    <ul role="group">
      {#each envs.data ?? [] as e (e.id)}
        {@const current = here && page.params.env === e.slug}
        <li role="treeitem" aria-selected={current}>
          <a
            href="/o/{orgSlug}/w/{workspace.slug}/p/{project.slug}/e/{e.slug}"
            onclick={() => onnavigate?.()}
            aria-current={current ? 'page' : undefined}
            class={cn(
              treeRow,
              'pl-[46px]',
              current && 'bg-primary/12 text-foreground hover:bg-primary/15'
            )}
          >
            <Network class="size-3.5 shrink-0 text-muted-foreground" />
            <span class="truncate">{e.name}</span>
            {#if e.protected}
              <Lock class="ml-auto size-3 shrink-0 text-muted-foreground" aria-label="Protected" />
            {/if}
          </a>
        </li>
      {:else}
        <li class="py-1 pl-[46px] text-xs text-muted-foreground">
          {envs.isPending ? 'Loading...' : envs.isError ? 'Could not load' : 'No environments'}
        </li>
      {/each}
    </ul>
  {/if}
</li>
