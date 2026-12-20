<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import ChevronRight from '@lucide/svelte/icons/chevron-right';
  import ExternalLink from '@lucide/svelte/icons/external-link';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import EmptyState from '#lib/components/common/EmptyState.svelte';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import ConnectionDialog, { CONNECTABLE } from '#lib/components/org/ConnectionDialog.svelte';
  import { Badge } from '#lib/components/ui/badge/index.js';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { Skeleton } from '#lib/components/ui/skeleton/index.js';
  import { data } from '#lib/data/index.js';
  import { catalogQuery, connectionsQuery, keys, workspacesQuery } from '#lib/data/queries.js';
  import type { Connection } from '#lib/data/types';
  import { authLabel, categoryLabel, relativeTime } from '#lib/format.js';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();
  const client = useQueryClient();
  const catalog = catalogQuery();
  const connections = connectionsQuery(() => ctx.org?.id);
  const workspaces = workspacesQuery(() => ctx.org?.id);

  const providerName = (id: string) => catalog.data?.find((p) => p.id === id)?.name ?? id;
  const workspaceName = (id: string) => workspaces.data?.find((w) => w.id === id)?.name ?? id;
  const methodLabel = (provider: string, method: string) =>
    CONNECTABLE[provider]?.methods.find((m) => m.id === method)?.label ?? method;

  const connectable = $derived((catalog.data ?? []).filter((p) => p.id in CONNECTABLE));
  const others = $derived((catalog.data ?? []).filter((p) => !(p.id in CONNECTABLE)));

  let dialog = $state<{ provider: string; connection?: Connection } | null>(null);
  let dialogOpen = $state(false);
  function openDialog(provider: string, connection?: Connection) {
    dialog = { provider, connection };
    dialogOpen = true;
  }

  let removing = $state<Connection | null>(null);
  let removeOpen = $state(false);
  let removeBusy = $state(false);
  let removeError = $state('');
  async function remove() {
    if (!removing || !ctx.org) return;
    removeBusy = true;
    removeError = '';
    try {
      await data.deleteConnection(removing.id);
      await client.invalidateQueries({ queryKey: keys.connections(ctx.org.id) });
      removeOpen = false;
    } catch (err) {
      removeError = err instanceof Error ? err.message : String(err);
    } finally {
      removeBusy = false;
    }
  }
</script>

<svelte:head><title>Connections · yari.run</title></svelte:head>

<PageHeader
  title="Connections"
  description="The cloud accounts you already pay for. yari.run deploys into them through the credential broker and never hosts your workloads."
/>

<section class="mb-10">
  <h2 class="mb-2.5 text-xs font-medium text-muted-foreground">Your connections</h2>
  {#if connections.isPending}
    <Skeleton class="h-16 rounded-xl" />
  {:else if connections.isError}
    <p class="text-sm text-destructive">
      Could not load connections: {connections.error.message}
    </p>
  {:else if connections.data.length === 0}
    <EmptyState
      title="No connections yet"
      description="Connect a provider below. Plans that deploy to it will use this token, and only the broker can read it."
    />
  {:else}
    <div class="overflow-hidden rounded-xl border border-border bg-card">
      <table class="w-full text-left text-[13px]">
        <thead class="border-b border-border text-xs text-muted-foreground">
          <tr>
            <th class="px-4 py-2.5 font-medium">Connection</th>
            <th class="px-4 py-2.5 font-medium">Used by</th>
            <th class="px-4 py-2.5 font-medium">Token</th>
            <th class="px-4 py-2.5 font-medium"><span class="sr-only">Actions</span></th>
          </tr>
        </thead>
        <tbody>
          {#each connections.data as c (c.id)}
            <tr class="border-b border-border last:border-0">
              <td class="px-4 py-3">
                <p class="font-medium">{c.name}</p>
                <p class="text-xs text-muted-foreground">{providerName(c.provider)}</p>
              </td>
              <td class="px-4 py-3 text-xs">
                {c.workspaceId ? `Workspace ${workspaceName(c.workspaceId)}` : 'Every workspace'}
              </td>
              <td class="px-4 py-3 text-xs text-muted-foreground">
                <span class="inline-flex items-center gap-1.5">
                  <KeyRound class="size-3" />
                  {methodLabel(c.provider, c.authMethod)}, set {relativeTime(c.rotatedAt)}
                </span>
              </td>
              <td class="px-4 py-3 text-right whitespace-nowrap">
                <Button size="xs" variant="outline" onclick={() => openDialog(c.provider, c)}>
                  Replace token
                </Button>
                <Button
                  size="xs"
                  variant="ghost"
                  class="text-destructive"
                  onclick={() => {
                    removing = c;
                    removeError = '';
                    removeOpen = true;
                  }}
                >
                  Remove
                </Button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  {/if}
</section>

<section class="mb-10">
  <h2 class="mb-2.5 text-xs font-medium text-muted-foreground">Connect a provider</h2>
  {#if catalog.isPending}
    <div class="grid gap-3 sm:grid-cols-3">
      {#each [0, 1, 2] as i (i)}<Skeleton class="h-[92px] rounded-xl" />{/each}
    </div>
  {:else if catalog.isError}
    <p class="text-sm text-destructive">Could not load the catalog: {catalog.error.message}</p>
  {:else}
    <div class="grid gap-3 sm:grid-cols-3">
      {#each connectable as p (p.id)}
        <article class="flex flex-col gap-3 rounded-xl border border-border bg-card p-4">
          <div class="flex items-start justify-between gap-3">
            <ProviderLogo provider={p.id} class="mt-0.5 size-5 shrink-0" />
            <div class="min-w-0 flex-1">
              <h3 class="truncate text-sm font-medium">{p.name}</h3>
              <p class="mt-1 text-xs text-muted-foreground">{p.kinds.slice(0, 5).join(', ')}</p>
            </div>
            {#if p.docs}
              <a
                href={p.docs}
                target="_blank"
                rel="noreferrer"
                class="mt-0.5 shrink-0 text-muted-foreground hover:text-foreground"
                aria-label="{p.name} documentation"
              >
                <ExternalLink class="size-3.5" />
              </a>
            {/if}
          </div>
          <div class="mt-auto">
            <Button size="xs" onclick={() => openDialog(p.id)}>Connect</Button>
          </div>
        </article>
      {/each}
    </div>
  {/if}
</section>

{#if others.length > 0}
  <details class="group">
    <summary
      class="flex cursor-pointer list-none items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
    >
      <ChevronRight class="size-3.5 transition-transform group-open:rotate-90" />
      Other providers ({others.length})
    </summary>
    <p class="mt-2 mb-3 text-xs text-muted-foreground">
      Where each kind of service can run. These providers have no adapter yet, so they cannot be
      connected.
    </p>
    <div class="overflow-hidden rounded-xl border border-border bg-card">
      <table class="w-full text-left text-[13px]">
        <tbody>
          {#each others as p (p.id)}
            <tr class="border-b border-border last:border-0">
              <td class="px-4 py-2.5">
                <span class="font-medium">{p.name}</span>
                <Badge variant="outline" class="ml-2 h-[18px] rounded-md px-1.5 text-[10.5px]">
                  {categoryLabel(p.category)}
                </Badge>
              </td>
              <td class="px-4 py-2.5 text-xs text-muted-foreground">
                {p.kinds.slice(0, 6).join(', ')}
              </td>
              <td class="px-4 py-2.5 text-xs text-muted-foreground">
                {p.auth.map(authLabel).join(', ')}
              </td>
              <td class="px-4 py-2.5 text-right">
                {#if p.docs}
                  <a
                    href={p.docs}
                    target="_blank"
                    rel="noreferrer"
                    class="text-muted-foreground hover:text-foreground"
                    aria-label="{p.name} documentation"
                  >
                    <ExternalLink class="inline size-3.5" />
                  </a>
                {/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
  </details>
{/if}

{#if ctx.org && dialog}
  <ConnectionDialog
    bind:open={dialogOpen}
    org={ctx.org}
    provider={dialog.provider}
    providerName={providerName(dialog.provider)}
    workspaces={workspaces.data ?? []}
    connection={dialog.connection}
  />
{/if}

<Dialog.Root bind:open={removeOpen}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Remove {removing?.name}?</Dialog.Title>
      <Dialog.Description>
        yari.run deletes its encrypted copy of the token at once, and any plan using it stops at its
        next provider call. The token itself stays valid on {removing
          ? providerName(removing.provider)
          : 'the provider'}: revoke it there too if you no longer need it.
      </Dialog.Description>
    </Dialog.Header>
    {#if removeError}<p class="text-xs text-destructive" role="alert">{removeError}</p>{/if}
    <Dialog.Footer>
      <Button size="sm" variant="destructive" disabled={removeBusy} onclick={remove}>
        {removeBusy ? 'Removing...' : 'Remove connection'}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
