<script lang="ts">
  import { goto } from '$app/navigation';
  import { useQueryClient } from '@tanstack/svelte-query';
  import EmptyState from '#lib/components/common/EmptyState.svelte';
  import Wordmark from '#lib/components/common/Wordmark.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { Input } from '#lib/components/ui/input/index.js';
  import { Skeleton } from '#lib/components/ui/skeleton/index.js';
  import { data } from '#lib/data/index.js';
  import { keys, organizationsQuery } from '#lib/data/queries.js';
  import { slugify } from '#lib/slug.js';

  const orgs = organizationsQuery();
  const client = useQueryClient();

  let name = $state('');
  let creating = $state(false);
  let error = $state('');
  const slug = $derived(slugify(name));

  // With exactly one organization there is nothing to choose: open it.
  $effect(() => {
    if (orgs.data?.length === 1) void goto(`/o/${orgs.data[0].slug}`, { replaceState: true });
  });

  async function create(e: SubmitEvent) {
    e.preventDefault();
    if (!slug) return;
    creating = true;
    error = '';
    try {
      const org = await data.createOrganization({ slug, name: name.trim() });
      await client.invalidateQueries({ queryKey: keys.organizations });
      await goto(`/o/${org.slug}`);
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      creating = false;
    }
  }
</script>

<svelte:head><title>yari.run</title></svelte:head>

<main class="mx-auto flex min-h-screen w-full max-w-md flex-col justify-center gap-6 p-6">
  <Wordmark />
  {#if orgs.isPending}
    <Skeleton class="h-32 rounded-xl" />
  {:else if orgs.isError}
    <EmptyState
      title="Could not reach the yari.run API"
      description="{orgs.error.message}. Check your connection, then try again."
    >
      <Button size="sm" variant="outline" onclick={() => orgs.refetch()}>Try again</Button>
    </EmptyState>
  {:else if orgs.data.length > 1}
    <section class="space-y-2">
      <h1 class="text-sm font-medium">Choose an organization</h1>
      <ul class="divide-y divide-border rounded-xl border border-border bg-card">
        {#each orgs.data as org (org.id)}
          <li>
            <a href="/o/{org.slug}" class="block px-4 py-3 text-sm hover:bg-muted/50">{org.name}</a>
          </li>
        {/each}
      </ul>
    </section>
  {:else if orgs.data.length === 0}
    <form class="space-y-4 rounded-xl border border-border bg-card p-5" onsubmit={create}>
      <div class="space-y-1">
        <h1 class="text-sm font-medium">Create your organization</h1>
        <p class="text-xs text-muted-foreground">
          An organization holds your workspaces, projects, connections and members. You can invite
          your team later.
        </p>
      </div>
      <div class="space-y-1.5">
        <label for="org-name" class="text-xs font-medium">Name</label>
        <Input id="org-name" bind:value={name} autocomplete="organization" class="h-9" required />
        {#if name && slug}
          <p class="text-xs text-muted-foreground">
            Address: <span class="font-mono">/o/{slug}</span>
          </p>
        {:else if name}
          <p class="text-xs text-destructive">Use at least one letter or digit.</p>
        {/if}
      </div>
      {#if error}<p class="text-xs text-destructive" role="alert">{error}</p>{/if}
      <Button type="submit" size="sm" disabled={creating || !slug}>
        {creating ? 'Creating...' : 'Create organization'}
      </Button>
    </form>
  {/if}
</main>
