<script lang="ts">
  import { goto } from '$app/navigation';
  import Network from '@lucide/svelte/icons/network';
  import * as Command from '#lib/components/ui/command/index.js';
  import { projectSummariesQuery } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { theme } from '#lib/theme.svelte.js';
  import { THEMES } from '#lib/themes.js';
  import { workbench } from '#lib/workbench.svelte.js';
  import { SECTIONS } from './sections';

  let {
    org,
    orgSlug,
    mod,
    active
  }: { org: Organization | undefined; orgSlug: string; mod: string; active: string } = $props();

  const summaries = projectSummariesQuery(() =>
    workbench.goToOpen && workbench.goToMode === 'goto' ? org?.id : undefined
  );

  const drawer = () => window.innerWidth < 1024;

  // Typing ">" in Go to switches to commands, as in VS Code.
  let query = $state('');
  $effect(() => {
    if (workbench.goToMode === 'goto' && query.startsWith('>')) {
      query = query.slice(1).trimStart();
      workbench.goToMode = 'commands';
    }
  });
  $effect(() => {
    if (!workbench.goToOpen) query = '';
  });

  function run(fn: () => void) {
    workbench.goToOpen = false;
    fn();
  }

  const commands = $derived([
    { label: 'View: Toggle Side Bar', keys: `${mod} B`, run: () => workbench.toggleSidebar() },
    { label: 'View: Toggle Panel', keys: `${mod} J`, run: () => workbench.togglePanel() },
    {
      label: 'View: Maximize Panel',
      keys: '',
      run: () => {
        if (!workbench.panelOpen) workbench.togglePanel();
        workbench.panelMaximized = true;
      }
    },
    {
      label: 'View: Show Explorer',
      keys: `${mod} Shift E`,
      run: () => workbench.showView('explorer', drawer())
    },
    {
      label: 'View: Show Connections',
      keys: '',
      run: () => workbench.showView('connections', drawer())
    },
    {
      label: 'View: Show Approvals',
      keys: '',
      run: () => workbench.showView('approvals', drawer())
    },
    {
      label: 'View: Show Organization',
      keys: '',
      run: () => workbench.showView('organization', drawer())
    },
    { label: 'Project: New Project', keys: '', run: () => (workbench.newProjectOpen = true) },
    {
      label: 'Editor: Close All Editors',
      keys: '',
      run: () => {
        workbench.tabs = [];
        workbench.save();
        void goto(`/o/${orgSlug}`);
      }
    },
    { label: 'Editor: Close Other Editors', keys: '', run: () => workbench.closeOthers(active) },
    ...THEMES.filter((t) => t.id !== theme.id).map((t) => ({
      label: `Preferences: ${t.name} Theme`,
      keys: '',
      run: () => theme.set(t.id)
    })),
    ...SECTIONS.map((s) => ({
      label: `Open: ${s.label}`,
      keys: '',
      run: () => void goto(s.href(orgSlug))
    }))
  ]);
</script>

<Command.Dialog
  bind:open={workbench.goToOpen}
  title={workbench.goToMode === 'commands' ? 'Command palette' : 'Go to'}
  description={workbench.goToMode === 'commands'
    ? 'Run a workbench command'
    : 'Jump to a project or a page'}
  class="top-[12%] translate-y-0 sm:max-w-[600px]"
>
  {#if workbench.goToMode === 'commands'}
    <Command.Input placeholder="Type a command" bind:value={query} />
    <Command.List class="max-h-[420px] p-1">
      <Command.Empty>No matching commands.</Command.Empty>
      {#each commands as c (c.label)}
        <Command.Item value={c.label} onSelect={() => run(c.run)}>
          <span class="flex-1">{c.label}</span>
          {#if c.keys}<Command.Shortcut>{c.keys}</Command.Shortcut>{/if}
        </Command.Item>
      {/each}
    </Command.List>
  {:else}
    <Command.Input
      placeholder="Search projects and pages, or type > for commands"
      bind:value={query}
    />
    <Command.List class="max-h-[420px] p-1">
      <Command.Empty>No results.</Command.Empty>
      <Command.Group heading="Environments">
        {#each summaries.data ?? [] as s (s.project.id)}
          {#each s.environments as env (env.id)}
            <Command.Item
              value="{s.project.name} {env.name} {s.workspace.name}"
              onSelect={() =>
                run(
                  () =>
                    void goto(
                      `/o/${orgSlug}/w/${s.workspace.slug}/p/${s.project.slug}/e/${env.slug}`
                    )
                )}
            >
              <Network class="text-muted-foreground" />
              <span class="flex-1">{s.project.name} · {env.name}</span>
              <span class="text-xs text-muted-foreground">{s.workspace.name}</span>
            </Command.Item>
          {/each}
        {/each}
        {#if summaries.isPending}
          <p class="px-2 py-2 text-xs text-muted-foreground">Loading projects...</p>
        {/if}
      </Command.Group>
      <Command.Group heading="Pages">
        {#each SECTIONS as s (s.id)}
          {@const Icon = s.icon}
          <Command.Item value={s.label} onSelect={() => run(() => void goto(s.href(orgSlug)))}>
            <Icon class="text-muted-foreground" />
            <span>{s.label}</span>
          </Command.Item>
        {/each}
      </Command.Group>
    </Command.List>
  {/if}
</Command.Dialog>
