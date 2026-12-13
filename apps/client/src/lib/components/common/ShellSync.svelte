<script lang="ts">
  // Desktop only: keeps the tray counts in step with the API and raises a native notification
  // when a new approval arrives. Renders nothing.
  import { createQuery } from '@tanstack/svelte-query';
  import { data } from '#lib/data/index.js';
  import { keys } from '#lib/data/queries.js';
  import { notify, platform, setTrayCounts } from '#lib/platform.js';

  const POLL_MS = 30_000;
  const enabled = platform === 'tauri';

  const approvals = createQuery(() => ({
    queryKey: keys.approvals,
    queryFn: () => data.listPendingApprovals(),
    enabled,
    refetchInterval: POLL_MS
  }));
  const sessions = createQuery(() => ({
    queryKey: keys.sessions(undefined),
    queryFn: () => data.listAgentSessions(),
    enabled,
    refetchInterval: POLL_MS
  }));

  let seen: Set<string> | null = null;

  $effect(() => {
    if (!enabled || !approvals.data || !sessions.data) return;
    const running = sessions.data.filter(
      (s) => s.status === 'running' || s.status === 'queued'
    ).length;
    void setTrayCounts(approvals.data.length, running);

    const ids = new Set(approvals.data.map((p) => p.id));
    if (seen) {
      for (const p of approvals.data) {
        if (!seen.has(p.id)) {
          void notify('Approval needed', `${p.projectName} / ${p.environmentName}: ${p.summary}`);
        }
      }
    }
    seen = ids;
  });
</script>
