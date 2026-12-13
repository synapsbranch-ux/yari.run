<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import Bot from '@lucide/svelte/icons/bot';
  import Check from '@lucide/svelte/icons/check';
  import Copy from '@lucide/svelte/icons/copy';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import Plus from '@lucide/svelte/icons/plus';
  import User from '@lucide/svelte/icons/user';
  import EmptyState from '#lib/components/common/EmptyState.svelte';
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { Input } from '#lib/components/ui/input/index.js';
  import { data } from '#lib/data/index.js';
  import { keys, membersQuery, projectSummariesQuery, tokensQuery } from '#lib/data/queries.js';
  import type { ApiToken, CreatedApiToken, Role, ScopeType } from '#lib/data/types';
  import { relativeTime } from '#lib/format.js';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();
  const client = useQueryClient();
  const tokens = tokensQuery(() => ctx.org?.id);
  const members = membersQuery(() => ctx.org?.id);
  const summaries = projectSummariesQuery(() => ctx.org?.id);

  const ciAccounts = $derived((members.data ?? []).filter((m) => m.kind === 'ci'));
  const nameOf = (id: string) => members.data?.find((m) => m.id === id);

  function status(t: ApiToken): { label: string; tone: string } {
    if (t.revokedAt) return { label: 'Revoked', tone: 'text-muted-foreground' };
    if (new Date(t.expiresAt).getTime() <= Date.now())
      return { label: 'Expired', tone: 'text-muted-foreground' };
    return { label: 'Active', tone: 'text-status-online' };
  }

  const LIFETIMES = [
    { days: 7, label: '7 days' },
    { days: 30, label: '30 days' },
    { days: 90, label: '90 days' },
    { days: 365, label: '1 year' }
  ];

  // New token
  let tokenOpen = $state(false);
  let label = $state('');
  let actsAs = $state('');
  let days = $state(30);
  let busy = $state(false);
  let error = $state('');
  let created = $state<CreatedApiToken | null>(null);
  let copied = $state(false);

  function openToken(principalId = '') {
    label = '';
    actsAs = principalId;
    days = 30;
    error = '';
    created = null;
    copied = false;
    tokenOpen = true;
  }

  async function createToken(e: SubmitEvent) {
    e.preventDefault();
    if (!ctx.org || !label.trim()) return;
    busy = true;
    error = '';
    try {
      created = await data.createApiToken({
        organizationId: ctx.org.id,
        principalId: actsAs || undefined,
        label: label.trim(),
        ttlSeconds: days * 86_400
      });
      void client.invalidateQueries({ queryKey: keys.tokens(ctx.org.id) });
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  async function copy() {
    if (!created) return;
    await navigator.clipboard.writeText(created.token);
    copied = true;
  }

  // Closing the dialog drops the plaintext token from memory.
  $effect(() => {
    if (!tokenOpen) created = null;
  });

  // New CI account
  let accountOpen = $state(false);
  let accountName = $state('');
  let role = $state<Role>('developer');
  let scope = $state('organization:');
  let accountBusy = $state(false);
  let accountError = $state('');

  const scopes = $derived.by(() => {
    const out: { value: string; label: string }[] = [
      { value: 'organization:', label: `Whole organization (${ctx.org?.name ?? ''})` }
    ];
    const seen = new Set<string>();
    for (const s of summaries.data ?? []) {
      if (!seen.has(s.workspace.id)) {
        seen.add(s.workspace.id);
        out.push({ value: `workspace:${s.workspace.id}`, label: `Workspace ${s.workspace.name}` });
      }
      out.push({
        value: `project:${s.project.id}`,
        label: `Project ${s.project.name} (${s.workspace.name})`
      });
    }
    return out;
  });

  function openAccount() {
    accountName = '';
    role = 'developer';
    scope = 'organization:';
    accountError = '';
    accountOpen = true;
  }

  async function createAccount(e: SubmitEvent) {
    e.preventDefault();
    const org = ctx.org;
    if (!org || !accountName.trim()) return;
    accountBusy = true;
    accountError = '';
    try {
      const id = await data.createServiceAccount(org.id, accountName.trim());
      const [type, scopeId] = scope.split(':') as [ScopeType, string];
      await data.grantRole(id, role, { type, id: type === 'organization' ? org.id : scopeId });
      await Promise.all([
        client.invalidateQueries({ queryKey: keys.members(org.id) }),
        client.invalidateQueries({ queryKey: keys.grants(org.id) })
      ]);
      accountOpen = false;
      openToken(id);
      label = 'CI';
    } catch (err) {
      accountError = err instanceof Error ? err.message : String(err);
    } finally {
      accountBusy = false;
    }
  }

  // Revoke
  let revoking = $state<ApiToken | null>(null);
  let revokeOpen = $state(false);
  let revokeError = $state('');

  async function revoke() {
    if (!ctx.org || !revoking) return;
    revokeError = '';
    try {
      await data.revokeApiToken(ctx.org.id, revoking.id);
      await client.invalidateQueries({ queryKey: keys.tokens(ctx.org.id) });
      revokeOpen = false;
    } catch (err) {
      revokeError = err instanceof Error ? err.message : String(err);
    }
  }

  const field =
    'h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50';
</script>

<svelte:head><title>API tokens · yari.run</title></svelte:head>

<PageHeader
  title="API tokens"
  description="Tokens let scripts, the yari CLI and CI act as you or as a CI account, with that account's roles. Only a hash of each token is stored."
>
  {#snippet actions()}
    <Button size="sm" variant="outline" onclick={openAccount}>
      <Bot class="size-3.5" /> New CI account
    </Button>
    <Button size="sm" onclick={() => openToken()}><Plus class="size-3.5" /> New token</Button>
  {/snippet}
</PageHeader>

{#if tokens.isPending}
  <p class="text-sm text-muted-foreground">Loading...</p>
{:else if tokens.isError}
  <p class="text-sm text-destructive">Could not load tokens: {tokens.error.message}</p>
{:else if tokens.data.length === 0}
  <EmptyState
    title="No API tokens yet"
    description="Create a token for the yari CLI, or a CI account with a scoped role for your pipelines."
  />
{:else}
  <div class="overflow-x-auto rounded-lg border border-border bg-card">
    <table class="w-full text-left text-[13px]">
      <thead class="border-b border-border text-xs text-muted-foreground">
        <tr>
          <th class="px-4 py-2 font-medium">Token</th>
          <th class="px-4 py-2 font-medium">Acts as</th>
          <th class="px-4 py-2 font-medium">Last used</th>
          <th class="px-4 py-2 font-medium">Expires</th>
          <th class="px-4 py-2 font-medium">Status</th>
          <th class="px-4 py-2"><span class="sr-only">Actions</span></th>
        </tr>
      </thead>
      <tbody>
        {#each tokens.data as t (t.id)}
          {@const s = status(t)}
          {@const who = nameOf(t.principalId)}
          <tr class="border-b border-border last:border-0">
            <td class="px-4 py-2.5">
              <span class="block font-medium">{t.label || 'Untitled token'}</span>
              <code class="text-[11.5px] text-muted-foreground">{t.prefix}...</code>
            </td>
            <td class="px-4 py-2.5">
              <span class="inline-flex items-center gap-1.5">
                {#if who?.kind === 'ci'}<Bot class="size-3.5 text-muted-foreground" />{:else}<User
                    class="size-3.5 text-muted-foreground"
                  />{/if}
                {who?.name ?? t.principalId.slice(0, 8)}
              </span>
            </td>
            <td class="px-4 py-2.5 text-muted-foreground">
              {t.lastUsedAt ? relativeTime(t.lastUsedAt) : 'Never'}
            </td>
            <td
              class="px-4 py-2.5 text-muted-foreground"
              title={new Date(t.expiresAt).toLocaleString()}
            >
              {new Date(t.expiresAt).toLocaleDateString()}
            </td>
            <td class="px-4 py-2.5 {s.tone}">{s.label}</td>
            <td class="px-4 py-2.5 text-right">
              {#if s.label === 'Active'}
                <Button
                  size="sm"
                  variant="ghost"
                  onclick={() => {
                    revoking = t;
                    revokeError = '';
                    revokeOpen = true;
                  }}
                >
                  Revoke
                </Button>
              {/if}
            </td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}

<Dialog.Root bind:open={tokenOpen}>
  <Dialog.Content class="sm:max-w-md">
    {#if created}
      <Dialog.Header>
        <Dialog.Title>Copy your token now</Dialog.Title>
        <Dialog.Description>
          This is the only time it is shown. Store it in your CI secrets or a password manager.
        </Dialog.Description>
      </Dialog.Header>
      <div class="flex items-center gap-2">
        <Input readonly value={created.token} class="font-mono text-xs" aria-label="API token" />
        <Button size="icon" variant="outline" onclick={copy} aria-label="Copy token">
          {#if copied}<Check class="size-4" />{:else}<Copy class="size-4" />{/if}
        </Button>
      </div>
      <p class="text-xs leading-relaxed text-muted-foreground">
        Use it with the CLI as <code class="rounded bg-muted px-1">YARI_TOKEN</code>, or send it as
        <code class="rounded bg-muted px-1">Authorization: Bearer</code> to the API. It expires on
        {new Date(created.expiresAt).toLocaleDateString()}.
      </p>
      <Dialog.Footer>
        <Button onclick={() => (tokenOpen = false)}>Done</Button>
      </Dialog.Footer>
    {:else}
      <form onsubmit={createToken} class="grid gap-4">
        <Dialog.Header>
          <Dialog.Title>New API token</Dialog.Title>
          <Dialog.Description>
            The token can do what its account can do, nothing more.
          </Dialog.Description>
        </Dialog.Header>
        <label class="grid gap-1.5 text-sm">
          Name
          <Input
            bind:value={label}
            placeholder="Deploy from GitHub Actions"
            maxlength={120}
            required
          />
        </label>
        <label class="grid gap-1.5 text-sm">
          Acts as
          <select class={field} bind:value={actsAs}>
            <option value="">Me</option>
            {#each ciAccounts as a (a.id)}<option value={a.id}>{a.name} (CI account)</option>{/each}
          </select>
        </label>
        <label class="grid gap-1.5 text-sm">
          Expires after
          <select class={field} bind:value={days}>
            {#each LIFETIMES as l (l.days)}<option value={l.days}>{l.label}</option>{/each}
          </select>
        </label>
        {#if error}<p class="text-sm text-destructive">{error}</p>{/if}
        <Dialog.Footer>
          <Button type="button" variant="ghost" onclick={() => (tokenOpen = false)}>Cancel</Button>
          <Button
            type="submit"
            disabled={busy || !label.trim()}
            title={label.trim() ? undefined : 'Give the token a name'}
          >
            <KeyRound class="size-3.5" />
            {busy ? 'Creating...' : 'Create token'}
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={accountOpen}>
  <Dialog.Content class="sm:max-w-md">
    <form onsubmit={createAccount} class="grid gap-4">
      <Dialog.Header>
        <Dialog.Title>New CI account</Dialog.Title>
        <Dialog.Description>
          An account for automation. Its tokens act with the role you give it here, on that scope
          only.
        </Dialog.Description>
      </Dialog.Header>
      <label class="grid gap-1.5 text-sm">
        Name
        <Input bind:value={accountName} placeholder="GitHub Actions" maxlength={80} required />
      </label>
      <label class="grid gap-1.5 text-sm">
        Role
        <select class={field} bind:value={role}>
          <option value="viewer">Viewer: read only</option>
          <option value="developer">
            Developer: plan and deploy outside protected environments
          </option>
          <option value="admin">Admin: also approve and manage</option>
        </select>
      </label>
      <label class="grid gap-1.5 text-sm">
        On
        <select class={field} bind:value={scope}>
          {#each scopes as s (s.value)}<option value={s.value}>{s.label}</option>{/each}
        </select>
      </label>
      {#if accountError}<p class="text-sm text-destructive">{accountError}</p>{/if}
      <Dialog.Footer>
        <Button type="button" variant="ghost" onclick={() => (accountOpen = false)}>Cancel</Button>
        <Button
          type="submit"
          disabled={accountBusy || !accountName.trim()}
          title={accountName.trim() ? undefined : 'Give the account a name'}
        >
          {accountBusy ? 'Creating...' : 'Create account'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={revokeOpen}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Revoke {revoking?.label || 'this token'}?</Dialog.Title>
      <Dialog.Description>
        Anything using it stops working at once. This cannot be undone; create a new token instead.
      </Dialog.Description>
    </Dialog.Header>
    {#if revokeError}<p class="text-sm text-destructive">{revokeError}</p>{/if}
    <Dialog.Footer>
      <Button variant="ghost" onclick={() => (revokeOpen = false)}>Cancel</Button>
      <Button variant="destructive" onclick={revoke}>Revoke token</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
