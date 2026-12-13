<script lang="ts">
  import Bot from '@lucide/svelte/icons/bot';
  import Download from '@lucide/svelte/icons/download';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import User from '@lucide/svelte/icons/user';
  import EmptyState from '#lib/components/common/EmptyState.svelte';
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { auditCsv } from '#lib/audit-csv.js';
  import { data } from '#lib/data/index.js';
  import { auditLogQuery, membersQuery } from '#lib/data/queries.js';
  import type { AuditEvent, AuditFilter, PrincipalKind } from '#lib/data/types';
  import { clockTime, relativeTime } from '#lib/format.js';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();

  const AREAS = [
    { prefix: '', label: 'All actions' },
    { prefix: 'plan.', label: 'Plans and deploys' },
    { prefix: 'agent.', label: 'OpenCode sessions' },
    { prefix: 'connection.', label: 'Connections' },
    { prefix: 'credential.', label: 'Credential leases' },
    { prefix: 'grant.', label: 'Access grants' },
    { prefix: 'api_token.', label: 'API tokens' },
    { prefix: 'project.', label: 'Projects' },
    { prefix: 'environment.', label: 'Environments' },
    { prefix: 'workspace.', label: 'Workspaces' }
  ];
  const KINDS: { value: PrincipalKind | ''; label: string }[] = [
    { value: '', label: 'Anyone' },
    { value: 'human', label: 'People' },
    { value: 'agent', label: 'Agents' },
    { value: 'api_key', label: 'API tokens' },
    { value: 'ci', label: 'CI' }
  ];

  let area = $state('');
  let kind = $state<PrincipalKind | ''>('');
  let who = $state('');
  let from = $state('');
  let to = $state('');

  /** Dates are local days; "to" includes the whole day. */
  function dayStart(d: string, plusDays = 0) {
    const [y, m, day] = d.split('-').map(Number);
    return new Date(y, m - 1, day + plusDays).toISOString();
  }

  const filter = $derived<AuditFilter>({
    actionPrefix: area || undefined,
    principalKind: kind || undefined,
    principalId: who || undefined,
    since: from ? dayStart(from) : undefined,
    until: to ? dayStart(to, 1) : undefined
  });
  const rangeError = $derived(
    from && to && to < from ? 'The end date is before the start date.' : ''
  );
  const filtering = $derived(!!(area || kind || who || from || to));

  const log = auditLogQuery(
    () => (rangeError ? undefined : ctx.org?.id),
    () => filter
  );
  const members = membersQuery(() => ctx.org?.id);
  const events = $derived<AuditEvent[]>(log.data?.pages.flatMap((p) => p.events) ?? []);

  const EXPORT_LIMIT = 20_000;
  let exporting = $state(false);
  let exported = $state(0);
  let exportError = $state('');

  async function exportCsv() {
    const org = ctx.org;
    if (!org || exporting) return;
    exporting = true;
    exported = 0;
    exportError = '';
    try {
      const all: AuditEvent[] = [];
      let token = '';
      do {
        const page = await data.listAuditEvents(org.id, filter, token, 200);
        all.push(...page.events);
        exported = all.length;
        token = page.nextPageToken;
      } while (token && all.length < EXPORT_LIMIT);
      if (token) {
        exportError = `Exported the newest ${EXPORT_LIMIT.toLocaleString()} events. Narrow the dates to export older ones.`;
      }
      const blob = new Blob([auditCsv(all)], { type: 'text/csv;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${org.slug}-audit-${new Date().toISOString().slice(0, 10)}.csv`;
      a.click();
      URL.revokeObjectURL(url);
    } catch (e) {
      exportError = `Export failed: ${e instanceof Error ? e.message : String(e)}`;
    } finally {
      exporting = false;
    }
  }

  function reset() {
    area = '';
    kind = '';
    who = '';
    from = '';
    to = '';
  }

  const field =
    'h-8 rounded-md border border-input bg-transparent px-2 text-[13px] text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50';
</script>

<svelte:head><title>Audit log · yari.run</title></svelte:head>

<PageHeader
  title="Audit log"
  description="Every change made by a person, an agent or a token, newest first. Entries cannot be edited or deleted."
>
  {#snippet actions()}
    <Button size="sm" variant="outline" onclick={exportCsv} disabled={exporting || !!rangeError}>
      <Download class="size-3.5" />
      {exporting ? `Exporting ${exported.toLocaleString()} events...` : 'Export CSV'}
    </Button>
  {/snippet}
</PageHeader>

<div class="mb-4 flex flex-wrap items-end gap-2" role="search" aria-label="Filter the audit log">
  <label class="grid gap-1 text-[11px] text-muted-foreground">
    Action
    <select class={field} bind:value={area}>
      {#each AREAS as a (a.prefix)}<option value={a.prefix}>{a.label}</option>{/each}
    </select>
  </label>
  <label class="grid gap-1 text-[11px] text-muted-foreground">
    Actor type
    <select class={field} bind:value={kind}>
      {#each KINDS as k (k.value)}<option value={k.value}>{k.label}</option>{/each}
    </select>
  </label>
  <label class="grid gap-1 text-[11px] text-muted-foreground">
    Actor
    <select class="{field} max-w-48" bind:value={who}>
      <option value="">Anyone</option>
      {#each members.data ?? [] as m (m.id)}<option value={m.id}>{m.name}</option>{/each}
    </select>
  </label>
  <label class="grid gap-1 text-[11px] text-muted-foreground">
    From
    <input type="date" class={field} bind:value={from} max={to || undefined} />
  </label>
  <label class="grid gap-1 text-[11px] text-muted-foreground">
    To
    <input type="date" class={field} bind:value={to} min={from || undefined} />
  </label>
  {#if filtering}
    <Button size="sm" variant="ghost" class="h-8" onclick={reset}>Clear filters</Button>
  {/if}
</div>

{#if rangeError}
  <p class="mb-3 text-sm text-destructive">{rangeError}</p>
{/if}
{#if exportError}
  <p class="mb-3 text-sm text-muted-foreground" role="status">{exportError}</p>
{/if}

{#if rangeError}
  <!-- Nothing to show until the range is fixed. -->
{:else if log.isPending}
  <p class="text-sm text-muted-foreground">Loading...</p>
{:else if log.isError}
  <p class="text-sm text-destructive">Could not load the audit log: {log.error.message}</p>
{:else if events.length === 0}
  <EmptyState
    title={filtering ? 'No events match these filters' : 'No events yet'}
    description={filtering ? 'Try a wider date range or another actor.' : undefined}
  />
{:else}
  <div class="overflow-hidden rounded-lg border border-border bg-card">
    <ul>
      {#each events as e (e.id)}
        <li class="flex items-start gap-3 border-b border-border px-4 py-2.5 last:border-0">
          <span
            class="mt-0.5 flex size-6 shrink-0 items-center justify-center rounded-full bg-muted text-muted-foreground"
          >
            {#if e.principal.kind === 'agent'}<Bot
                class="size-3.5"
              />{:else if e.principal.kind === 'human'}<User class="size-3.5" />{:else}<KeyRound
                class="size-3.5"
              />{/if}
          </span>
          <div class="min-w-0 flex-1">
            <p class="text-[13px]">
              <span class="font-medium">{e.principal.name}</span>
              <code class="mx-1 rounded bg-muted px-1.5 py-0.5 text-[11.5px]">{e.action}</code>
              <span class="text-muted-foreground">{e.target}</span>
            </p>
            <p class="mt-0.5 text-xs text-muted-foreground">
              {e.scope.name}{e.agentSessionId
                ? ` · OpenCode session ${e.agentSessionId.slice(0, 8)}`
                : ''}
            </p>
          </div>
          <time
            class="shrink-0 text-xs text-muted-foreground"
            datetime={e.occurredAt}
            title={new Date(e.occurredAt).toLocaleString()}
          >
            {relativeTime(e.occurredAt)}
            <span class="block text-right text-[11px]">{clockTime(e.occurredAt)}</span>
          </time>
        </li>
      {/each}
    </ul>
  </div>
  {#if log.hasNextPage}
    <div class="mt-3 flex justify-center">
      <Button
        size="sm"
        variant="outline"
        onclick={() => log.fetchNextPage()}
        disabled={log.isFetchingNextPage}
      >
        {log.isFetchingNextPage ? 'Loading...' : 'Load older events'}
      </Button>
    </div>
  {/if}
{/if}
