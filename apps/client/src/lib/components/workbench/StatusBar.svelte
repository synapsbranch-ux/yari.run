<script lang="ts">
  import Bell from '@lucide/svelte/icons/bell';
  import BellDot from '@lucide/svelte/icons/bell-dot';
  import Bot from '@lucide/svelte/icons/bot';
  import CircleCheck from '@lucide/svelte/icons/circle-check';
  import { approvalsQuery, sessionsQuery } from '#lib/data/queries.js';
  import type { Organization } from '#lib/data/types';
  import { notifications } from '#lib/notifications.svelte.js';
  import { workbench } from '#lib/workbench.svelte.js';

  let { org }: { org: Organization | undefined } = $props();

  const approvals = approvalsQuery();
  const sessions = sessionsQuery();
  const pending = $derived(
    (approvals.data ?? []).filter((p) => !org || p.organizationId === org.id).length
  );
  const running = $derived(
    (sessions.data ?? []).filter((s) => s.status === 'running' || s.status === 'queued').length
  );
</script>

<!-- Quiet by default: an item only shows when there is something to act on. -->
<footer
  class="flex h-7 shrink-0 items-stretch border-t border-border bg-surface px-1 text-xs text-muted-foreground select-none max-md:hidden"
>
  <span class="flex items-center gap-1.5 px-2">
    <span
      class="size-1.5 rounded-full {notifications.connected
        ? 'bg-status-online'
        : 'bg-status-sleeping'}"
    ></span>
    {notifications.connected ? 'Live' : 'Connecting'}
  </span>

  <div class="ml-auto flex items-stretch">
    {#if pending > 0}
      <a
        href={org ? `/o/${org.slug}/approvals` : '/approvals'}
        class="flex items-center gap-1.5 rounded px-2 text-status-deploying hover:bg-accent"
      >
        <CircleCheck class="size-3.5" />
        {pending === 1 ? '1 plan to review' : `${pending} plans to review`}
      </a>
    {/if}
    {#if running > 0}
      <button
        type="button"
        class="flex items-center gap-1.5 rounded px-2 hover:bg-accent hover:text-foreground"
        onclick={() => {
          if (!workbench.panelOpen) workbench.togglePanel();
        }}
      >
        <Bot class="size-3.5" />
        {running === 1 ? '1 session running' : `${running} sessions running`}
      </button>
    {/if}
    <button
      type="button"
      class="flex items-center gap-1 rounded px-2 hover:bg-accent hover:text-foreground"
      title="Notifications"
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
