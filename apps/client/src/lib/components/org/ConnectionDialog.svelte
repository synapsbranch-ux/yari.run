<script lang="ts" module>
  /** Providers the credential broker can hold a Connection for, with how their tokens work. */
  export const CONNECTABLE: Record<
    string,
    { methods: { id: string; label: string }[]; tokenUrl: string; tokenHint: string }
  > = {
    railway: {
      methods: [
        { id: 'token', label: 'Account or team token' },
        { id: 'project_token', label: 'Project token' }
      ],
      tokenUrl: 'https://railway.com/account/tokens',
      tokenHint: 'Create a team token for the team yari.run deploys into.'
    },
    vercel: {
      methods: [{ id: 'token', label: 'Access token' }],
      tokenUrl: 'https://vercel.com/account/settings/tokens',
      tokenHint: 'Scope the token to the team yari.run deploys into.'
    },
    supabase: {
      methods: [{ id: 'token', label: 'Personal access token' }],
      tokenUrl: 'https://supabase.com/dashboard/account/tokens',
      tokenHint: 'yari.run uses the Management API with this token.'
    }
  };
</script>

<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { Input } from '#lib/components/ui/input/index.js';
  import { data } from '#lib/data/index.js';
  import { keys } from '#lib/data/queries.js';
  import type { Connection, Organization, Workspace } from '#lib/data/types';

  let {
    org,
    provider,
    providerName,
    workspaces,
    connection,
    open = $bindable(false)
  }: {
    org: Organization;
    provider: string;
    providerName: string;
    workspaces: Workspace[];
    /** Set to replace the secret of an existing Connection. */
    connection?: Connection;
    open?: boolean;
  } = $props();

  const client = useQueryClient();
  const info = $derived(CONNECTABLE[provider]);

  let name = $state('');
  let scope = $state('');
  let method = $state('');
  let secret = $state('');
  let busy = $state(false);
  let error = $state('');

  $effect(() => {
    if (open) {
      name = connection?.name ?? providerName;
      scope = connection?.workspaceId ?? '';
      method = connection?.authMethod ?? info?.methods[0]?.id ?? '';
      secret = '';
      error = '';
    }
  });

  const valid = $derived(!!secret.trim() && (!!connection || (!!name.trim() && !!method)));

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    if (!valid) return;
    busy = true;
    error = '';
    try {
      if (connection) {
        await data.rotateConnection(connection.id, secret.trim());
      } else {
        await data.createConnection({
          organizationId: org.id,
          workspaceId: scope,
          provider,
          name: name.trim(),
          authMethod: method,
          secret: secret.trim()
        });
      }
      secret = '';
      await client.invalidateQueries({ queryKey: keys.connections(org.id) });
      open = false;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>
        {connection ? `Replace the ${providerName} token` : `Connect ${providerName}`}
      </Dialog.Title>
      <Dialog.Description>
        The token goes straight to the credential broker, which encrypts it. Nobody can read it
        back: not you, not the API, not an agent.
      </Dialog.Description>
    </Dialog.Header>
    <form class="space-y-4" onsubmit={submit}>
      {#if !connection}
        <div class="space-y-1.5">
          <label for="conn-name" class="text-xs font-medium">Name</label>
          <Input id="conn-name" bind:value={name} class="h-9" maxlength={100} required />
        </div>
        <div class="space-y-1.5">
          <label for="conn-scope" class="text-xs font-medium">Used by</label>
          <select
            id="conn-scope"
            bind:value={scope}
            class="h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm"
          >
            <option value="">Every workspace of {org.name}</option>
            {#each workspaces as w (w.id)}<option value={w.id}>
                Workspace {w.name} only
              </option>{/each}
          </select>
          <p class="text-xs text-muted-foreground">
            A workspace Connection wins over the organization-wide one for the same provider.
          </p>
        </div>
        {#if info && info.methods.length > 1}
          <div class="space-y-1.5">
            <label for="conn-method" class="text-xs font-medium">Token type</label>
            <select
              id="conn-method"
              bind:value={method}
              class="h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm"
            >
              {#each info.methods as m (m.id)}<option value={m.id}>{m.label}</option>{/each}
            </select>
          </div>
        {/if}
      {/if}
      <div class="space-y-1.5">
        <label for="conn-secret" class="text-xs font-medium">Token</label>
        <Input
          id="conn-secret"
          type="password"
          autocomplete="off"
          spellcheck={false}
          bind:value={secret}
          class="h-9 font-mono"
          required
        />
        {#if info}
          <p class="text-xs text-muted-foreground">
            {info.tokenHint}
            <a href={info.tokenUrl} target="_blank" rel="noreferrer" class="underline">
              Create one on {providerName}
            </a>
          </p>
        {/if}
      </div>

      {#if error}<p class="text-xs text-destructive" role="alert">{error}</p>{/if}
      <Dialog.Footer>
        <Button
          type="submit"
          size="sm"
          disabled={busy || !valid}
          title={!valid ? 'Enter a name and a token first' : undefined}
        >
          {busy ? 'Saving...' : connection ? 'Replace token' : 'Connect'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
