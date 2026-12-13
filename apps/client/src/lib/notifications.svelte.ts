import type { QueryClient } from '@tanstack/svelte-query';
import { data } from '#lib/data/index.js';
import { keys } from '#lib/data/queries.js';
import type { AppNotification } from '#lib/data/types';
import { describeNotification } from '#lib/notification-text.js';

const KEEP = 50;
const TOAST_MS = 8000;
const MAX_TOASTS = 3;

/**
 * Live notifications for the open Organization: one stream per tab, a list for the
 * notification center and a few toasts. Each notification also refreshes the lists it affects,
 * so the approvals inbox and canvases stay current without a reload.
 */
class Notifications {
  items = $state<AppNotification[]>([]);
  toasts = $state<AppNotification[]>([]);
  unread = $state(0);
  connected = $state(false);
  centerOpen = $state(false);
  orgSlug = $state('');

  #orgId = '';
  #abort: AbortController | undefined;
  #seen = new Set<string>();
  #timers = new Map<string, ReturnType<typeof setTimeout>>();

  /** Starts (or switches) the stream. Safe to call on every render. */
  watch(orgId: string, orgSlug: string, client: QueryClient) {
    this.orgSlug = orgSlug;
    if (orgId === this.#orgId) return;
    this.stop();
    this.#orgId = orgId;
    const abort = new AbortController();
    this.#abort = abort;
    void data.watchNotifications(
      orgId,
      {
        onConnected: () => (this.connected = true),
        onDisconnected: () => (this.connected = false),
        onNotification: (n) => {
          if (abort.signal.aborted) return;
          this.#receive(n, client);
        }
      },
      abort.signal
    );
  }

  stop() {
    this.#abort?.abort();
    this.#abort = undefined;
    this.#orgId = '';
    this.connected = false;
    this.items = [];
    this.toasts = [];
    this.unread = 0;
    this.#seen.clear();
    for (const t of this.#timers.values()) clearTimeout(t);
    this.#timers.clear();
  }

  dismiss(id: string) {
    this.toasts = this.toasts.filter((t) => t.id !== id);
    clearTimeout(this.#timers.get(id));
    this.#timers.delete(id);
  }

  openCenter(open = !this.centerOpen) {
    this.centerOpen = open;
    if (open) {
      this.unread = 0;
      for (const t of this.toasts) this.dismiss(t.id);
    }
  }

  clear() {
    this.items = [];
    this.unread = 0;
  }

  #receive(n: AppNotification, client: QueryClient) {
    // A resumed stream can repeat a recent notification.
    if (this.#seen.has(n.id)) return;
    this.#seen.add(n.id);
    refresh(n, client);
    const text = describeNotification(n, this.orgSlug);
    if (!text.toast) return;
    this.items = [n, ...this.items].slice(0, KEEP);
    if (this.centerOpen) return;
    this.unread += 1;
    this.toasts = [n, ...this.toasts].slice(0, MAX_TOASTS);
    if (!text.sticky)
      this.#timers.set(
        n.id,
        setTimeout(() => this.dismiss(n.id), TOAST_MS)
      );
  }
}

/** Refetches what a notification changed. */
function refresh(n: AppNotification, client: QueryClient) {
  client.invalidateQueries({ queryKey: keys.approvals });
  client.invalidateQueries({ queryKey: keys.audit(n.organizationId) });
  if (n.planId) client.invalidateQueries({ queryKey: keys.plan(n.planId) });
  if (n.kind === 'plan_applied' || n.kind === 'plan_failed') {
    client.invalidateQueries({ queryKey: keys.services(n.environmentId) });
    client.invalidateQueries({ queryKey: keys.edges(n.environmentId) });
    client.invalidateQueries({ queryKey: keys.projectSummaries(n.organizationId) });
  }
  if (n.kind === 'session_ended' || n.agentSessionId) {
    client.invalidateQueries({ queryKey: ['sessions'] });
    if (n.agentSessionId) client.invalidateQueries({ queryKey: keys.session(n.agentSessionId) });
  }
}

export const notifications = new Notifications();
