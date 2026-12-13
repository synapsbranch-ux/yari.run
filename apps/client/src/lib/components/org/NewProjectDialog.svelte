<script lang="ts">
  import { goto } from '$app/navigation';
  import { useQueryClient } from '@tanstack/svelte-query';
  import Plus from '@lucide/svelte/icons/plus';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { Input } from '#lib/components/ui/input/index.js';
  import { data } from '#lib/data/index.js';
  import { keys, workspacesQuery } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { slugify } from '#lib/slug.js';

  let {
    org,
    open = $bindable(false),
    trigger = true
  }: { org: Organization; open?: boolean; trigger?: boolean } = $props();

  const client = useQueryClient();
  const workspaces = workspacesQuery(() => org.id);

  const NEW = '__new__';
  let name = $state('');
  let workspaceChoice = $state('');
  let workspaceName = $state('');
  let withStaging = $state(true);
  let busy = $state(false);
  let error = $state('');

  const list = $derived(workspaces.data ?? []);
  const creatingWorkspace = $derived(list.length === 0 || workspaceChoice === NEW);
  const slug = $derived(slugify(name));
  const wsSlug = $derived(slugify(workspaceName));
  const valid = $derived(!!slug && (!creatingWorkspace || !!wsSlug));

  $effect(() => {
    if (!workspaceChoice && list.length > 0) workspaceChoice = list[0].id;
  });

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!valid) return;
    busy = true;
    error = '';
    try {
      const workspace = creatingWorkspace
        ? await data.createWorkspace({
            organizationId: org.id,
            slug: wsSlug,
            name: workspaceName.trim()
          })
        : list.find((w) => w.id === workspaceChoice)!;
      const project = await data.createProject({
        workspaceId: workspace.id,
        slug,
        name: name.trim()
      });
      // Production is always protected by the API. Staging is where changes land first.
      await data.createEnvironment({
        projectId: project.id,
        slug: 'production',
        name: 'Production',
        protected: true
      });
      if (withStaging) {
        await data.createEnvironment({
          projectId: project.id,
          slug: 'staging',
          name: 'Staging',
          protected: false
        });
      }
      await Promise.all([
        client.invalidateQueries({ queryKey: keys.workspaces(org.id) }),
        client.invalidateQueries({ queryKey: keys.projectSummaries(org.id) }),
        client.invalidateQueries({ queryKey: ['projects'] })
      ]);
      open = false;
      await goto(
        `/o/${org.slug}/w/${workspace.slug}/p/${project.slug}/e/${withStaging ? 'staging' : 'production'}`
      );
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<Dialog.Root bind:open>
  {#if trigger}
    <Dialog.Trigger>
      {#snippet child({ props })}
        <Button size="sm" {...props}><Plus class="size-3.5" /> New project</Button>
      {/snippet}
    </Dialog.Trigger>
  {/if}
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>New project</Dialog.Title>
      <Dialog.Description>
        A project is a set of services that ship together. It starts with a protected production
        environment.
      </Dialog.Description>
    </Dialog.Header>
    <form class="space-y-4" onsubmit={submit}>
      <div class="space-y-1.5">
        <label for="project-name" class="text-xs font-medium">Project name</label>
        <Input id="project-name" bind:value={name} class="h-9" required />
        {#if name && !slug}<p class="text-xs text-destructive">
            Use at least one letter or digit.
          </p>{/if}
      </div>

      {#if list.length > 0}
        <div class="space-y-1.5">
          <label for="project-ws" class="text-xs font-medium">Workspace</label>
          <select
            id="project-ws"
            bind:value={workspaceChoice}
            class="h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm"
          >
            {#each list as w (w.id)}<option value={w.id}>{w.name}</option>{/each}
            <option value={NEW}>New workspace...</option>
          </select>
        </div>
      {/if}
      {#if creatingWorkspace}
        <div class="space-y-1.5">
          <label for="ws-name" class="text-xs font-medium">Workspace name</label>
          <Input id="ws-name" bind:value={workspaceName} class="h-9" required />
          <p class="text-xs text-muted-foreground">
            A workspace is a team, or one client for an agency.
          </p>
        </div>
      {/if}

      <label class="flex items-center gap-2 text-xs">
        <input type="checkbox" bind:checked={withStaging} class="size-3.5 accent-primary" />
        Also create a staging environment
      </label>

      {#if error}<p class="text-xs text-destructive" role="alert">{error}</p>{/if}
      <Dialog.Footer>
        <Button type="submit" size="sm" disabled={busy || !valid}>
          {busy ? 'Creating...' : 'Create project'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
