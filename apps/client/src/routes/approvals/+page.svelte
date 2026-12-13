<script lang="ts">
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { approvalsQuery, organizationsQuery } from '#lib/data/queries.js';

  // The desktop tray and older links open /approvals: send them to the right organization.
  const orgs = organizationsQuery();
  const approvals = approvalsQuery();

  $effect(() => {
    if (!orgs.data || approvals.isPending) return;
    const planId = page.url.searchParams.get('plan');
    const plan = approvals.data?.find((p) => p.id === planId) ?? approvals.data?.[0];
    const slug = plan?.organizationSlug || orgs.data[0]?.slug;
    if (!slug) {
      goto('/', { replaceState: true });
      return;
    }
    goto(`/o/${slug}/approvals${plan ? `?plan=${plan.id}` : ''}`, { replaceState: true });
  });
</script>

<svelte:head><title>Approvals · yari.run</title></svelte:head>

{#if orgs.isError}
  <p class="p-6 text-sm text-destructive">Could not load organizations: {orgs.error.message}</p>
{:else}
  <p class="p-6 text-sm text-muted-foreground">Opening approvals...</p>
{/if}
