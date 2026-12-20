<script lang="ts">
  import ChevronsDownUp from '@lucide/svelte/icons/chevrons-down-up';
  import ExternalLink from '@lucide/svelte/icons/external-link';
  import Plus from '@lucide/svelte/icons/plus';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import { useQueryClient } from '@tanstack/svelte-query';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import { providerLabel } from '#lib/catalog.svelte';
  import {
    approvalsQuery,
    auditQuery,
    connectionsQuery,
    workspacesQuery
  } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { relativeTime } from '#lib/format.js';
  import { cn } from '#lib/utils.js';
  import { workbench } from '#lib/workbench.svelte.js';
  import ExplorerWorkspace from './ExplorerWorkspace.svelte';
  import Pane from './Pane.svelte';
  import { SECTIONS } from './sections';
  import { paneAction, tree, treeRow } from './tree.svelte';

  let {
    org,
    orgSlug,
    active,
    onnavigate
  }: {
    org: Organization | undefined;
    orgSlug: string;
    active: string;
    onnavigate?: () => void;
  } = $props();

  const client = useQueryClient();
  const view = $derived(workbench.view);

  const workspaces = workspacesQuery(() => (view === 'explorer' ? org?.id : undefined));
  const connections = connectionsQuery(() => (view === 'connections' ? org?.id : undefined));
  const approvals = approvalsQuery();
  const audit = auditQuery(() => (view === 'organization' ? org?.id : undefined));

  const orgPages = SECTIONS.filter((s) =>
    ['members', 'roles', 'audit', 'tokens', 'usage', 'training', 'settings'].includes(s.id)
  );
</script>

<div class="flex h-full min-h-0 flex-col bg-surface">
  <div class="h-1.5 shrink-0"></div>

  {#if view === 'explorer'}
    <Pane id="org-tree" title="Projects" grow>
      {#snippet actions()}
        <button
          type="button"
          class={paneAction}
          aria-label="New project"
          title="New project"
          onclick={() => (workbench.newProjectOpen = true)}
        >
          <Plus class="size-4" />
        </button>
        <button
          type="button"
          class={paneAction}
          aria-label="Refresh"
          title="Refresh"
          onclick={() => {
            void client.invalidateQueries({ queryKey: ['workspaces'] });
            void client.invalidateQueries({ queryKey: ['projects'] });
            void client.invalidateQueries({ queryKey: ['environments'] });
          }}
        >
          <RefreshCw class="size-3.5" />
        </button>
        <button
          type="button"
          class={paneAction}
          aria-label="Collapse all"
          title="Collapse all"
          onclick={() => tree.collapseAll()}
        >
          <ChevronsDownUp class="size-3.5" />
        </button>
      {/snippet}
      {#if workspaces.isPending}
        <p class="px-5 py-1 text-xs text-muted-foreground">Loading...</p>
      {:else if workspaces.isError}
        <p class="px-5 py-1 text-xs text-destructive">Could not load workspaces</p>
      {:else if workspaces.data.length === 0}
        <div class="px-5 py-2 text-xs leading-relaxed text-muted-foreground">
          <p>This organization has no projects yet.</p>
          <button
            type="button"
            class="mt-2 w-full rounded-[4px] bg-primary px-2 py-1 text-[12.5px] font-medium text-primary-foreground hover:bg-primary/90"
            onclick={() => (workbench.newProjectOpen = true)}
          >
            New project
          </button>
        </div>
      {:else}
        <ul role="tree" aria-label="Workspaces, projects and environments">
          {#each workspaces.data as w (w.id)}
            <ExplorerWorkspace
              {orgSlug}
              workspace={w}
              lone={workspaces.data.length === 1}
              {onnavigate}
            />
          {/each}
        </ul>
      {/if}
    </Pane>
  {:else if view === 'connections'}
    <Pane id="connections" title="Connections" grow>
      {#snippet actions()}
        <a
          href="/o/{orgSlug}/connections"
          class={paneAction}
          aria-label="Connect a provider"
          title="Connect a provider"
          onclick={() => onnavigate?.()}
        >
          <Plus class="size-4" />
        </a>
      {/snippet}
      {#if connections.isPending}
        <p class="px-5 py-1 text-xs text-muted-foreground">Loading...</p>
      {:else if connections.isError}
        <p class="px-5 py-1 text-xs text-destructive">Could not load connections</p>
      {:else if connections.data.length === 0}
        <div class="px-5 py-2 text-xs leading-relaxed text-muted-foreground">
          <p>No provider is connected yet. yari.run deploys with your own provider accounts.</p>
          <a
            href="/o/{orgSlug}/connections"
            onclick={() => onnavigate?.()}
            class="mt-2 block rounded-[4px] bg-primary px-2 py-1 text-center text-[12.5px] font-medium text-primary-foreground hover:bg-primary/90"
          >
            Connect a provider
          </a>
        </div>
      {:else}
        <ul>
          {#each connections.data as c (c.id)}
            <li>
              <a
                href="/o/{orgSlug}/connections"
                onclick={() => onnavigate?.()}
                class={cn(treeRow, 'h-auto gap-2.5 py-1 pl-5')}
              >
                <ProviderLogo provider={c.provider} />
                <span class="min-w-0 flex-1">
                  <span class="block truncate">{c.name || providerLabel(c.provider)}</span>
                  <span class="block truncate text-[11px] text-muted-foreground">
                    {providerLabel(c.provider)} · {c.workspaceId
                      ? 'one workspace'
                      : 'whole organization'}
                  </span>
                </span>
              </a>
            </li>
          {/each}
        </ul>
      {/if}
    </Pane>
  {:else if view === 'approvals'}
    <Pane id="approvals" title="Approvals" grow>
      {#snippet actions()}
        <a
          href={`/o/${orgSlug}/approvals`}
          class={paneAction}
          aria-label="Open approvals"
          title="Open approvals"
          onclick={() => onnavigate?.()}
        >
          <ExternalLink class="size-3.5" />
        </a>
      {/snippet}
      {#if approvals.isPending}
        <p class="px-5 py-1 text-xs text-muted-foreground">Loading...</p>
      {:else if approvals.isError}
        <p class="px-5 py-1 text-xs text-destructive">Could not load approvals</p>
      {:else if approvals.data.length === 0}
        <p class="px-5 py-2 text-xs text-muted-foreground">Nothing is waiting for review.</p>
      {:else}
        <ul>
          {#each approvals.data as p (p.id)}
            <li>
              <a
                href={`/o/${p.organizationSlug}/approvals?plan=${p.id}`}
                onclick={() => onnavigate?.()}
                class={cn(treeRow, 'h-auto py-1 pl-5')}
              >
                <span class="min-w-0 flex-1">
                  <span class="block truncate">{p.summary}</span>
                  <span class="block truncate text-[11px] text-muted-foreground">
                    {p.projectName} · {p.environmentName} · {p.proposedBy.name}
                  </span>
                </span>
              </a>
            </li>
          {/each}
        </ul>
      {/if}
    </Pane>
  {:else}
    <Pane id="org-pages" title="Organization">
      <ul>
        {#each orgPages as s (s.id)}
          {@const Icon = s.icon}
          <li>
            <a
              href={s.href(orgSlug)}
              onclick={() => onnavigate?.()}
              class={cn(
                treeRow,
                'gap-2 pl-5',
                active === s.href(orgSlug) && 'bg-accent text-foreground'
              )}
            >
              <Icon class="size-4 text-muted-foreground" />
              {s.label}
            </a>
          </li>
        {/each}
      </ul>
    </Pane>
    <Pane id="recent-activity" title="Recent activity" grow>
      {#if audit.isPending}
        <p class="px-5 py-1 text-xs text-muted-foreground">Loading...</p>
      {:else if audit.isError}
        <p class="px-5 py-1 text-xs text-destructive">Could not load activity</p>
      {:else if audit.data.length === 0}
        <p class="px-5 py-2 text-xs text-muted-foreground">No activity yet.</p>
      {:else}
        <ul>
          {#each audit.data.slice(0, 30) as e (e.id)}
            <li class="px-5 py-1 text-[12px] leading-4">
              <span class="text-foreground/85">{e.principal.name}</span>
              <span class="text-muted-foreground">{e.action}</span>
              <span class="block truncate text-[11px] text-muted-foreground">
                {e.target} · {relativeTime(e.occurredAt)}
              </span>
            </li>
          {/each}
        </ul>
      {/if}
    </Pane>
  {/if}
</div>
