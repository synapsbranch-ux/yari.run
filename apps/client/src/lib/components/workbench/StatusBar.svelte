<script lang="ts">
  import Bell from '@lucide/svelte/icons/bell';
  import BellDot from '@lucide/svelte/icons/bell-dot';
  import Bot from '@lucide/svelte/icons/bot';
  import CircleCheck from '@lucide/svelte/icons/circle-check';
  import Network from '@lucide/svelte/icons/network';
  import { approvalsQuery, sessionsQuery } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { notifications } from '#lib/notifications.svelte.js';
  import { workbench } from '#lib/workbench.svelte.js';

  let {
    org,
    title,
    kind,
    mod
  }: { org: Organization | undefined; title: string; kind: string; mod: string } = $props();

  const approvals = approvalsQuery();
  const sessions = sessionsQuery();
  const pending = $derived(approvals.data?.length ?? 0);
  const running = $derived(
    (sessions.data ?? []).filter((s) => s.status === 'running' || s.status === 'queued').length
  );
</script>

<footer
  class="flex h-6 shrink-0 items-stretch border-t border-border bg-surface text-[11.5px] text-muted-foreground select-none max-md:hidden"
>
  <span
    class="flex items-center gap-1.5 bg-primary px-3 font-medium text-primary-foreground"
    title={kind === 'canvas' ? 'Current environment' : 'Current page'}
  >
    {#if kind === 'canvas'}<Network class="size-3" />{/if}
    {title}
  </span>
  <span class="flex items-center px-3">{org?.name ?? ''}</span>

  <div class="ml-auto flex items-stretch">
    <a
      href={org ? `/o/${org.slug}/approvals` : '/approvals'}
      class="flex items-center gap-1.5 px-3 hover:bg-accent hover:text-foreground"
    >
      <CircleCheck class="size-3" />
      {pending === 1 ? '1 approval' : `${pending} approvals`}
    </a>
    <button
      type="button"
      class="flex items-center gap-1.5 px-3 hover:bg-accent hover:text-foreground"
      onclick={() => {
        if (!workbench.panelOpen) workbench.togglePanel();
      }}
    >
      <Bot class="size-3" />
      {running === 1 ? '1 OpenCode session running' : `${running} OpenCode sessions running`}
    </button>
    <button
      type="button"
      class="flex items-center px-3 hover:bg-accent hover:text-foreground"
      onclick={() => workbench.togglePanel()}
    >
      {mod} J panel
    </button>
    <button
      type="button"
      class="flex items-center gap-1 px-3 hover:bg-accent hover:text-foreground"
      title={notifications.connected
        ? 'Notifications'
        : 'Notifications (reconnecting to live updates)'}
      aria-label={notifications.unread > 0
        ? `Notifications, ${notifications.unread} new`
        : 'Notifications'}
      onclick={() => notifications.openCenter()}
    >
      {#if notifications.unread > 0}
        <BellDot class="size-3.5 text-primary" />
        <span class="tabular-nums">{notifications.unread}</span>
      {:else}
        <Bell class="size-3.5" />
      {/if}
    </button>
  </div>
</footer>
