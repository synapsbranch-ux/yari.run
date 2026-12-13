<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import Bot from '@lucide/svelte/icons/bot';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import Lock from '@lucide/svelte/icons/lock';
  import Plus from '@lucide/svelte/icons/plus';
  import User from '@lucide/svelte/icons/user';
  import X from '@lucide/svelte/icons/x';
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import GrantDialog from '#lib/components/org/GrantDialog.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { effectiveRole } from '#lib/access.js';
  import { data } from '#lib/data/index.js';
  import {
    environmentsQuery,
    grantsQuery,
    keys,
    membersQuery,
    projectSummariesQuery
  } from '#lib/data/queries.js';
  import type { Grant, ScopeType } from '#lib/data/types';
  import { getOrgContext } from '#lib/org-context.js';
  import { cn } from '#lib/utils.js';

  const ctx = getOrgContext();
  const client = useQueryClient();
  const members = membersQuery(() => ctx.org?.id);
  const grants = grantsQuery(() => ctx.org?.id);
  const summaries = projectSummariesQuery(() => ctx.org?.id);

  const KIND: Record<string, string> = {
    human: 'Member',
    agent: 'Agent',
    ci: 'CI account',
    api_key: 'API key'
  };
  const LEVEL: Record<ScopeType, string> = {
    organization: 'organization',
    workspace: 'workspace',
    project: 'project',
    environment: 'environment'
  };

  // Grant dialog
  let grantOpen = $state(false);
  let preset = $state<{
    principalId: string;
    scopeType: ScopeType;
    scopeId: string;
    projectId: string;
  }>({ principalId: '', scopeType: 'organization', scopeId: '', projectId: '' });
  function openGrant(p: Partial<typeof preset> = {}) {
    preset = { principalId: '', scopeType: 'organization', scopeId: '', projectId: '', ...p };
    grantOpen = true;
  }

  let revokeError = $state('');
  async function revoke(g: Grant) {
    if (!ctx.org) return;
    revokeError = '';
    try {
      await data.revokeGrant(ctx.org.id, g.id);
      await client.invalidateQueries({ queryKey: keys.grants(ctx.org.id) });
    } catch (err) {
      revokeError = err instanceof Error ? err.message : String(err);
    }
  }

  // Environment matrix
  let projectId = $state('');
  $effect(() => {
    if (!projectId && summaries.data?.length) projectId = summaries.data[0].project.id;
  });
  const summary = $derived(summaries.data?.find((s) => s.project.id === projectId));
  const envs = environmentsQuery(() => projectId || undefined);
  const matrixPeople = $derived((members.data ?? []).filter((m) => m.kind !== 'agent'));
</script>

<svelte:head><title>Members & Teams · yari.run</title></svelte:head>

<PageHeader
  title="Members & Teams"
  description="Everyone and everything that can act here, with the roles they hold. A role applies to its level and everything below it."
>
  {#snippet actions()}
    <Button
      size="sm"
      onclick={() => openGrant()}
      disabled={!ctx.org}
      title={ctx.org ? undefined : 'Loading the organization'}
    >
      <Plus class="size-3.5" /> Grant access
    </Button>
  {/snippet}
</PageHeader>

{#if revokeError}<p class="mb-3 text-sm text-destructive">{revokeError}</p>{/if}

<div class="overflow-x-auto rounded-lg border border-border bg-card">
  <table class="w-full text-left text-[13px]">
    <thead class="border-b border-border text-xs text-muted-foreground">
      <tr>
        <th class="px-4 py-2 font-medium">Who</th>
        <th class="px-4 py-2 font-medium">Roles</th>
      </tr>
    </thead>
    <tbody>
      {#each members.data ?? [] as m (m.id)}
        {@const mine = (grants.data ?? []).filter((g) => g.principalId === m.id)}
        <tr class="border-b border-border align-top last:border-0">
          <td class="px-4 py-2.5">
            <span class="flex items-center gap-2">
              <span
                class="flex size-6 items-center justify-center rounded-full bg-muted text-muted-foreground"
              >
                {#if m.kind === 'agent'}<Bot class="size-3.5" />{:else if m.kind === 'human'}<User
                    class="size-3.5"
                  />{:else}<KeyRound class="size-3.5" />{/if}
              </span>
              <span>
                <span class="block font-medium">{m.name}</span>
                <span class="block text-xs text-muted-foreground">{m.email ?? KIND[m.kind]}</span>
              </span>
            </span>
          </td>
          <td class="px-4 py-2.5">
            <div class="flex flex-wrap items-center gap-1.5">
              {#each mine as g (g.id)}
                <span
                  class="group inline-flex items-center gap-1 rounded-md border border-border py-0.5 pr-1 pl-2 text-xs"
                >
                  <span class="font-medium capitalize">{g.role}</span>
                  <span class="text-muted-foreground">on {LEVEL[g.scope.type]} {g.scope.name}</span>
                  {#if m.kind !== 'agent'}
                    <button
                      type="button"
                      class="rounded p-0.5 text-muted-foreground opacity-60 group-hover:opacity-100 hover:bg-accent hover:text-foreground"
                      aria-label="Remove {g.role} on {g.scope.name} from {m.name}"
                      title="Remove this role"
                      onclick={() => revoke(g)}
                    >
                      <X class="size-3" />
                    </button>
                  {/if}
                </span>
              {:else}
                <span class="text-xs text-muted-foreground">No roles</span>
              {/each}
              {#if m.kind !== 'agent'}
                <button
                  type="button"
                  class="rounded-md px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-foreground"
                  onclick={() => openGrant({ principalId: m.id })}
                >
                  Add role
                </button>
              {/if}
            </div>
          </td>
        </tr>
      {:else}
        <tr>
          <td colspan="2" class="px-4 py-8 text-center text-xs text-muted-foreground">
            {#if members.isPending}Loading...{:else if members.isError}Could not load members: {members
                .error.message}{:else}No members yet.{/if}
          </td>
        </tr>
      {/each}
    </tbody>
  </table>
</div>

<section class="mt-10" aria-labelledby="matrix-title">
  <div class="mb-3 flex flex-wrap items-end justify-between gap-3">
    <div>
      <h2 id="matrix-title" class="text-sm font-semibold">Environment access</h2>
      <p class="mt-1 text-[13px] text-muted-foreground">
        The role each member has in every environment of a project, and where it comes from. Select
        a cell to grant a role on that environment only.
      </p>
    </div>
    <label class="grid gap-1 text-[11px] text-muted-foreground">
      Project
      <select
        bind:value={projectId}
        class="h-8 rounded-md border border-input bg-transparent px-2 text-[13px] text-foreground"
      >
        {#each summaries.data ?? [] as s (s.project.id)}
          <option value={s.project.id}>{s.project.name} ({s.workspace.name})</option>
        {/each}
      </select>
    </label>
  </div>

  {#if !summaries.data?.length}
    <p class="text-sm text-muted-foreground">
      {summaries.isPending
        ? 'Loading projects...'
        : 'Create a project to see its environments here.'}
    </p>
  {:else if summary && envs.data && ctx.org}
    {@const org = ctx.org}
    <div class="overflow-x-auto rounded-lg border border-border bg-card">
      <table class="w-full text-left text-[13px]">
        <thead class="border-b border-border text-xs text-muted-foreground">
          <tr>
            <th class="px-4 py-2 font-medium">Who</th>
            {#each envs.data as e (e.id)}
              <th class="px-4 py-2 font-medium">
                <span class="inline-flex items-center gap-1">
                  {e.name}
                  {#if e.protected}<Lock class="size-3" aria-label="Protected" />{/if}
                </span>
              </th>
            {/each}
          </tr>
        </thead>
        <tbody>
          {#each matrixPeople as m (m.id)}
            <tr class="border-b border-border last:border-0">
              <td class="px-4 py-2 font-medium whitespace-nowrap">{m.name}</td>
              {#each envs.data as e (e.id)}
                {@const r = effectiveRole(grants.data ?? [], m.id, {
                  organization: org.id,
                  workspace: summary.workspace.id,
                  project: summary.project.id,
                  environment: e.id
                })}
                <td class="p-1">
                  <button
                    type="button"
                    onclick={() =>
                      openGrant({
                        principalId: m.id,
                        scopeType: 'environment',
                        scopeId: e.id,
                        projectId: summary.project.id
                      })}
                    class={cn(
                      'w-full rounded-md px-3 py-1.5 text-left hover:bg-accent',
                      !r && 'text-muted-foreground'
                    )}
                    aria-label="{m.name} in {e.name}: {r
                      ? r.role
                      : 'no access'}. Grant a role here."
                  >
                    {#if r}
                      <span class="block capitalize">{r.role}</span>
                      <span class="block text-[11px] text-muted-foreground">
                        {r.from === 'environment' ? 'set here' : `from ${LEVEL[r.from]}`}
                        {#if e.protected && r.role === 'developer'}· needs approval{/if}
                      </span>
                    {:else}
                      <span class="block">No access</span>
                    {/if}
                  </button>
                </td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <p class="mt-2 text-xs text-muted-foreground">
      In protected environments developers need an approval before a plan applies, and only admins
      and owners can read secrets. Agents never read secrets or approve plans.
    </p>
  {:else}
    <p class="text-sm text-muted-foreground">Loading environments...</p>
  {/if}
</section>

{#if ctx.org}
  <GrantDialog org={ctx.org} bind:open={grantOpen} {...preset} />
{/if}
