<script lang="ts">
  import X from '@lucide/svelte/icons/x';
  import { describeNotification } from '#lib/notification-text.js';
  import { notifications } from '#lib/notifications.svelte.js';
  import NotificationIcon from './NotificationIcon.svelte';
</script>

<!-- Bottom right, above the status bar (and above the phone bottom bar). -->
<div
  class="pointer-events-none fixed right-3 bottom-9 z-50 flex w-[min(380px,calc(100vw-1.5rem))] flex-col gap-2 max-md:bottom-[4.5rem]"
  aria-live="polite"
>
  {#each notifications.toasts as n (n.id)}
    {@const t = describeNotification(n, notifications.orgSlug)}
    <div
      role="status"
      class="pointer-events-auto rounded-md border border-border bg-popover text-[13px] text-popover-foreground shadow-lg"
    >
      <div class="flex items-start gap-2.5 px-3 pt-2.5 pb-2">
        <NotificationIcon tone={t.tone} class="mt-px size-4 shrink-0" />
        <div class="min-w-0 flex-1">
          <p class="font-medium">{t.title}</p>
          <p class="mt-0.5 text-muted-foreground">{t.body}</p>
        </div>
        <button
          type="button"
          class="-mt-0.5 -mr-1 rounded p-1 text-muted-foreground hover:bg-accent hover:text-foreground"
          aria-label="Dismiss notification"
          onclick={() => notifications.dismiss(n.id)}
        >
          <X class="size-3.5" />
        </button>
      </div>
      {#if t.action}
        <div class="flex justify-end px-3 pb-2.5">
          <a
            href={t.action.href}
            class="rounded bg-primary px-2.5 py-1 text-xs font-medium text-primary-foreground hover:bg-primary/90"
            onclick={() => notifications.dismiss(n.id)}
          >
            {t.action.label}
          </a>
        </div>
      {/if}
    </div>
  {/each}
</div>
