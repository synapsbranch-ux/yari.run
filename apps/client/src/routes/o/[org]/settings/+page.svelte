<script lang="ts">
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();
</script>

<svelte:head><title>Settings · yari.run</title></svelte:head>

<PageHeader title="Settings" description="Organization-wide settings." />

<div class="max-w-xl rounded-xl border border-border bg-card p-5">
  <dl class="grid grid-cols-[150px_1fr] gap-y-3 text-[13px]">
    <dt class="text-muted-foreground">Organization name</dt>
    <dd class="font-medium">{ctx.org?.name ?? ''}</dd>
    <dt class="text-muted-foreground">Slug</dt>
    <dd>
      <span class="font-mono">{ctx.org?.slug ?? ''}</span>
      <p class="mt-0.5 text-xs text-muted-foreground">Used in URLs, for example /o/{ctx.slug}.</p>
    </dd>
  </dl>
</div>
