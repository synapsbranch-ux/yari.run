<script lang="ts">
  import BellOff from '@lucide/svelte/icons/bell-off';
  import CheckCheck from '@lucide/svelte/icons/check-check';
  import X from '@lucide/svelte/icons/x';
  import { relativeTime } from '#lib/format.js';
  import { describeNotification } from '#lib/notification-text.js';
  import { notifications } from '#lib/notifications.svelte.js';
  import NotificationIcon from './NotificationIcon.svelte';

  function onkeydown(e: KeyboardEvent) {
    if (e.key === 'Escape' && notifications.centerOpen) notifications.openCenter(false);
  }
</script>

<svelte:window {onkeydown} />

{#if notifications.centerOpen}
  <section
    class="fixed right-3 bottom-8 z-50 flex max-h-[min(480px,calc(100vh-6rem))] w-[min(400px,calc(100vw-1.5rem))] flex-col rounded-md border border-border bg-popover text-[13px] text-popover-foreground shadow-xl"
    aria-label="Notifications"
  >
    <header class="flex h-9 shrink-0 items-center gap-1 border-b border-border pr-1.5 pl-3">
      <h2 class="flex-1 text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
        Notifications
      </h2>
      <button
        type="button"
        class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground disabled:opacity-40"
        title="Clear all notifications"
        aria-label="Clear all notifications"
        disabled={notifications.items.length === 0}
        onclick={() => notifications.clear()}
      >
        <CheckCheck class="size-4" strokeWidth={1.75} />
      </button>
      <button
        type="button"
        class="rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground"
        title="Close"
        aria-label="Close notifications"
        onclick={() => notifications.openCenter(false)}
      >
        <X class="size-4" strokeWidth={1.75} />
      </button>
    </header>

    {#if notifications.items.length === 0}
      <div class="flex flex-col items-center gap-2 px-6 py-10 text-center text-muted-foreground">
        <BellOff class="size-5" strokeWidth={1.5} />
        <p>No new notifications.</p>
        <p class="text-xs">
          Approval requests, decisions on your plans, applies and ended OpenCode sessions show up
          here as they happen.
        </p>
      </div>
    {:else}
      <ul class="min-h-0 flex-1 overflow-y-auto py-1">
        {#each notifications.items as n (n.id)}
          {@const t = describeNotification(n, notifications.orgSlug)}
          <li class="group flex items-start gap-2.5 px-3 py-2 hover:bg-accent/50">
            <NotificationIcon tone={t.tone} class="mt-px size-4 shrink-0" />
            <div class="min-w-0 flex-1">
              <p class="flex items-baseline gap-2">
                <span class="flex-1 font-medium">{t.title}</span>
                <span class="shrink-0 text-[11px] text-muted-foreground">
                  {relativeTime(n.occurredAt)}
                </span>
              </p>
              <p class="mt-0.5 text-muted-foreground">{t.body}</p>
              {#if t.action}
                <a
                  href={t.action.href}
                  class="mt-1 inline-block text-xs text-primary hover:underline"
                  onclick={() => notifications.openCenter(false)}
                >
                  {t.action.label}
                </a>
              {/if}
            </div>
          </li>
        {/each}
      </ul>
    {/if}
  </section>
{/if}
