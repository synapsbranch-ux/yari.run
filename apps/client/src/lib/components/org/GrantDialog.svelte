<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { data } from '#lib/data/index.js';
  import {
    environmentsQuery,
    keys,
    membersQuery,
    projectSummariesQuery
  } from '#lib/data/queries.js';
  import type { Organization, Role, ScopeType } from '#lib/data/types';

  /** Grants a role to a principal on any level: organization, workspace, project or environment. */
  let {
    org,
    open = $bindable(false),
    principalId = '',
    scopeType = 'organization',
    scopeId = '',
    projectId = ''
  }: {
    org: Organization;
    open?: boolean;
    principalId?: string;
    scopeType?: ScopeType;
    scopeId?: string;
    /** For an environment scope: its project. */
    projectId?: string;
  } = $props();

  const client = useQueryClient();
  const members = membersQuery(() => org.id);
  const summaries = projectSummariesQuery(() => org.id);

  let who = $state('');
  let role = $state<Role>('developer');
  let level = $state<ScopeType>('organization');
  let target = $state('');
  let envProject = $state('');
  let busy = $state(false);
  let error = $state('');

  // Each opening starts from the values the caller passed.
  $effect(() => {
    if (!open) return;
    who = principalId;
    level = scopeType;
    target = scopeId;
    role = 'developer';
    error = '';
    envProject = projectId;
  });

  const workspaces = $derived.by(() => {
    const out: { id: string; name: string }[] = [];
    for (const s of summaries.data ?? [])
      if (!out.some((w) => w.id === s.workspace.id)) out.push(s.workspace);
    return out;
  });
  const projects = $derived((summaries.data ?? []).map((s) => s.project));
  const envs = environmentsQuery(
    () => envProject || undefined,
    () => open && level === 'environment'
  );

  const people = $derived((members.data ?? []).filter((m) => m.kind !== 'agent'));
  const valid = $derived(!!who && (level === 'organization' || !!target));
  const reason = $derived(
    !who ? 'Pick who gets access' : !valid ? 'Pick where the role applies' : undefined
  );

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!valid) return;
    busy = true;
    error = '';
    try {
      await data.grantRole(who, role, {
        type: level,
        id: level === 'organization' ? org.id : target
      });
      await client.invalidateQueries({ queryKey: keys.grants(org.id) });
      open = false;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  const field =
    'h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50';
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-md">
    <form onsubmit={submit} class="grid gap-4">
      <Dialog.Header>
        <Dialog.Title>Grant access</Dialog.Title>
        <Dialog.Description>
          A role applies to the level you pick and everything below it. You can grant up to your own
          role.
        </Dialog.Description>
      </Dialog.Header>
      <label class="grid gap-1.5 text-sm">
        Who
        <select class={field} bind:value={who}>
          <option value="" disabled>Pick a member or CI account</option>
          {#each people as m (m.id)}
            <option value={m.id}>{m.name}{m.kind === 'ci' ? ' (CI account)' : ''}</option>
          {/each}
        </select>
      </label>
      <label class="grid gap-1.5 text-sm">
        Role
        <select class={field} bind:value={role}>
          <option value="viewer">Viewer: read only</option>
          <option value="developer">
            Developer: plan and deploy outside protected environments
          </option>
          <option value="admin">Admin: approve, manage members and secrets</option>
          <option value="owner">Owner: everything, including billing and deletion</option>
        </select>
      </label>
      <label class="grid gap-1.5 text-sm">
        Level
        <select
          class={field}
          bind:value={level}
          onchange={() => {
            target = '';
            envProject = '';
          }}
        >
          <option value="organization">Organization</option>
          <option value="workspace">Workspace</option>
          <option value="project">Project</option>
          <option value="environment">Environment</option>
        </select>
      </label>
      {#if level === 'workspace'}
        <label class="grid gap-1.5 text-sm">
          Workspace
          <select class={field} bind:value={target}>
            <option value="" disabled>Pick a workspace</option>
            {#each workspaces as w (w.id)}<option value={w.id}>{w.name}</option>{/each}
          </select>
        </label>
      {:else if level === 'project' || level === 'environment'}
        <label class="grid gap-1.5 text-sm">
          Project
          {#if level === 'project'}
            <select class={field} bind:value={target}>
              <option value="" disabled>Pick a project</option>
              {#each projects as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
            </select>
          {:else}
            <select class={field} bind:value={envProject} onchange={() => (target = '')}>
              <option value="" disabled>Pick a project</option>
              {#each projects as p (p.id)}<option value={p.id}>{p.name}</option>{/each}
            </select>
          {/if}
        </label>
        {#if level === 'environment' && envProject}
          <label class="grid gap-1.5 text-sm">
            Environment
            <select class={field} bind:value={target}>
              <option value="" disabled>Pick an environment</option>
              {#each envs.data ?? [] as e (e.id)}
                <option value={e.id}>{e.name}{e.protected ? ' (protected)' : ''}</option>
              {/each}
            </select>
          </label>
        {/if}
      {/if}
      {#if error}<p class="text-sm text-destructive">{error}</p>{/if}
      <Dialog.Footer>
        <Button type="button" variant="ghost" onclick={() => (open = false)}>Cancel</Button>
        <Button type="submit" disabled={busy || !valid} title={reason}>
          {busy ? 'Granting...' : 'Grant role'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
