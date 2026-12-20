<script lang="ts">
  import ArchiveRestore from '@lucide/svelte/icons/archive-restore';
  import Check from '@lucide/svelte/icons/check';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import Minus from '@lucide/svelte/icons/minus';
  import Plus from '@lucide/svelte/icons/plus';
  import RotateCcw from '@lucide/svelte/icons/rotate-ccw';
  import RefreshCw from '@lucide/svelte/icons/refresh-cw';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import Undo2 from '@lucide/svelte/icons/undo-2';
  import X from '@lucide/svelte/icons/x';
  import Sparkline from '#lib/components/canvas/Sparkline.svelte';
  import KindIcon from '#lib/components/common/KindIcon.svelte';
  import ProviderBadge from '#lib/components/common/ProviderBadge.svelte';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import StatusDot from '#lib/components/common/StatusDot.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import { kindLabel } from '#lib/kinds.js';
  import { money } from '#lib/format.js';
  import { cn } from '#lib/utils.js';
  import {
    clock,
    connectionsUsed,
    dependencies,
    isDatabase,
    readLogs,
    restart,
    restoreBackup,
    rollback,
    rotateSecret,
    serviceCostCents,
    stage,
    unstage
  } from '#lib/training/engine.js';
  import type { Game } from '#lib/training/game.svelte.js';
  import { variableFor } from '#lib/training/scenarios.js';
  import type { SimService, StagedChange } from '#lib/training/types';

  let { game, service, onclose }: { game: Game; service: SimService; onclose: () => void } =
    $props();

  const w = $derived(game.world);
  const draft = $derived(service.status === 'draft');
  const db = $derived(isDatabase(service));
  const isApp = $derived(['web', 'worker', 'static'].includes(service.kind));
  let tab = $state<'overview' | 'logs'>('overview');

  // Changes to this service waiting in the next Plan.
  const mine = $derived(
    w.staged
      .map((c, i) => ({ c, i }))
      .filter(({ c }) =>
        c.type === 'create'
          ? c.service.id === service.id
          : c.type === 'connect'
            ? c.to === service.id
            : c.id === service.id
      )
  );
  const stagedOf = <T extends StagedChange['type']>(type: T) =>
    mine.find(({ c }) => c.type === type)?.c as Extract<StagedChange, { type: T }> | undefined;
  const deleting = $derived(!!stagedOf('delete'));

  let replicas = $state(1);
  let memory = $state(512);
  $effect(() => {
    replicas = stagedOf('scale')?.replicas ?? service.replicas;
    memory = stagedOf('memory')?.memoryMb ?? service.memoryMb;
  });

  const all = $derived([
    ...w.services,
    ...w.staged.flatMap((c) => (c.type === 'create' ? [c.service] : []))
  ]);
  const regions = $derived(game.scenario.regions ?? ['fra', 'ams', 'lhr', 'iad']);
  const versions = $derived(
    [...new Set([...service.history, service.fixVersion ?? ''])].filter(
      (v) => v && v !== service.version
    )
  );

  function act(fn: () => void) {
    fn();
    game.flush();
  }

  function stageChange(c: StagedChange) {
    stage(w, c);
  }

  const pct = (n: number) => `${(Math.round(n * 1000) / 10).toFixed(1)}%`;
  const last = (a: number[]) => a[a.length - 1] ?? 0;

  function openLogs() {
    tab = 'logs';
    act(() => readLogs(w, service.id));
  }

  const row = 'flex items-center justify-between gap-3 py-2';
  const label = 'text-[12.5px] text-muted-foreground';
  const select =
    'h-7 rounded-md border border-border bg-background px-1.5 text-[12.5px] text-foreground';
</script>

<div class="flex h-full min-h-0 flex-col">
  <header class="flex items-start gap-3 border-b border-border px-4 py-3.5">
    <span
      class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-muted text-muted-foreground"
    >
      {#if service.provider}
        <ProviderLogo provider={service.provider} class="size-[18px]" />
      {:else}
        <KindIcon kind={service.kind} class="size-[18px]" />
      {/if}
    </span>
    <div class="min-w-0 flex-1">
      <div class="flex items-center gap-2">
        <h2 class="truncate text-sm font-semibold">{service.name}</h2>
        <StatusDot status={service.status} label />
      </div>
      <div class="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1">
        <ProviderBadge provider={service.provider} />
        <span class="text-xs text-muted-foreground">
          {kindLabel(service.kind)} · {service.region}{isApp ? ` · ${service.version}` : ''}
        </span>
      </div>
    </div>
    <Button variant="ghost" size="icon-sm" onclick={onclose} aria-label="Close panel">
      <X class="size-4" />
    </Button>
  </header>

  {#if !draft}
    <div class="flex shrink-0 gap-4 border-b border-border px-4">
      {#each [['overview', 'Overview'], ['logs', 'Logs']] as [id, text] (id)}
        <button
          type="button"
          onclick={() => (id === 'logs' ? openLogs() : (tab = 'overview'))}
          class={cn(
            'relative h-9 text-[12.5px] text-muted-foreground hover:text-foreground',
            tab === id &&
              'text-foreground after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-primary'
          )}
        >
          {text}
          {#if id === 'logs' && !service.logsRead && service.logs.some((l) => l.level === 'error')}
            <span class="ml-1 inline-block size-1.5 rounded-full bg-status-failed align-middle"
            ></span>
          {/if}
        </button>
      {/each}
    </div>
  {/if}

  <div class="min-h-0 flex-1 overflow-y-auto">
    {#if tab === 'logs' && !draft}
      <ol class="space-y-0.5 p-3 font-mono text-[11.5px] leading-relaxed">
        {#each [...service.logs].reverse() as l, i (i)}
          <li class="flex gap-2">
            <span class="shrink-0 text-muted-foreground/70">{clock(w, l.tick)}</span>
            <span
              class={cn(
                'break-words',
                l.level === 'error' && 'text-status-failed',
                l.level === 'warn' && 'text-status-deploying'
              )}
            >
              {l.message}
            </span>
          </li>
        {:else}
          <li class="text-muted-foreground">No log lines yet.</li>
        {/each}
      </ol>
    {:else}
      <div class="space-y-5 p-4">
        {#if draft}
          <div class="rounded-lg border border-dashed border-status-draft/40 p-3">
            <p class="text-[13px] font-medium">Draft</p>
            <p class="mt-1 text-xs leading-relaxed text-muted-foreground">
              Created when you apply the Plan. {money(serviceCostCents(service))} a month.
            </p>
          </div>
        {:else}
          <!-- Metrics -->
          <section class="grid grid-cols-2 gap-2">
            {#each [{ name: 'Errors', value: pct(service.errorRate), points: service.metrics.errors, bad: service.errorRate >= 0.05 }, { name: 'Latency', value: `${service.latencyMs} ms`, points: service.metrics.latency, bad: service.latencyMs > 400 }, { name: 'CPU', value: `${service.cpu}%`, points: service.metrics.cpu, bad: service.cpu > 85 }, db && service.diskGb > 0 ? { name: 'Disk', value: `${Math.round((service.diskUsedGb / service.diskGb) * 100)}%`, points: [], bad: service.diskUsedGb / service.diskGb > 0.8 } : { name: 'Memory', value: `${last(service.metrics.memory)}%`, points: service.metrics.memory, bad: last(service.metrics.memory) > 85 }] as m (m.name)}
              <div class="rounded-lg border border-border bg-card px-2.5 pt-2 pb-1">
                <div class="flex items-baseline justify-between">
                  <span class="text-[11px] text-muted-foreground">{m.name}</span>
                  <span
                    class={cn(
                      'text-[13px] font-medium tabular-nums',
                      m.bad && 'text-status-failed'
                    )}
                  >
                    {m.value}
                  </span>
                </div>
                {#if m.points.length > 1}
                  <Sparkline points={m.points} class="h-7" />
                {:else}
                  <div class="my-2 h-1.5 overflow-hidden rounded-full bg-muted">
                    <div
                      class={cn('h-full rounded-full', m.bad ? 'bg-status-failed' : 'bg-primary')}
                      style:width="{Math.min(
                        100,
                        (service.diskUsedGb / Math.max(1, service.diskGb)) * 100
                      )}%"
                    ></div>
                  </div>
                {/if}
              </div>
            {/each}
          </section>
        {/if}

        <!-- Connections -->
        {#if service.requires.length > 0}
          <section>
            <h3 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
              Connections
            </h3>
            <ul class="mt-1 divide-y divide-border">
              {#each service.requires as need (need)}
                {@const have = dependencies(w, service).filter((d) => d.kind === need)}
                {@const pending = w.staged.find(
                  (c) =>
                    c.type === 'connect' &&
                    c.to === service.id &&
                    all.find((s) => s.id === c.from)?.kind === need
                )}
                {@const candidates = all.filter((s) => s.kind === need && s.id !== service.id)}
                <li class={row}>
                  <span class="flex items-center gap-1.5 text-[12.5px]">
                    <KindIcon kind={need} class="size-3.5 text-muted-foreground" />
                    {kindLabel(need)}
                  </span>
                  {#if have.length > 0}
                    <span class="flex items-center gap-1 text-[12px] text-status-online">
                      <Check class="size-3.5" />
                      {have[0].name}
                    </span>
                  {:else if pending && pending.type === 'connect'}
                    <span class="text-[12px] text-status-draft">
                      {pending.variable} in next Plan
                    </span>
                  {:else if candidates.length > 0}
                    <select
                      class={select}
                      aria-label="Connect {kindLabel(need)}"
                      onchange={(e) => {
                        const dep = all.find((s) => s.id === e.currentTarget.value);
                        if (dep)
                          stageChange({
                            type: 'connect',
                            from: dep.id,
                            to: service.id,
                            variable: variableFor(dep, service)
                          });
                      }}
                    >
                      <option value="">Connect...</option>
                      {#each candidates as c (c.id)}
                        <option value={c.id}>{c.name}</option>
                      {/each}
                    </select>
                  {:else}
                    <span class="text-[12px] text-status-failed">Missing, add one</span>
                  {/if}
                </li>
              {/each}
            </ul>
          </section>
        {/if}

        {#if !draft && !deleting}
          {#if isApp}
            <section>
              <h3 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
                Scale
              </h3>
              <div class="mt-1 divide-y divide-border">
                <div class={row}>
                  <span class={label}>Replicas</span>
                  <div class="flex items-center gap-1">
                    <Button
                      variant="outline"
                      size="icon-xs"
                      aria-label="Fewer replicas"
                      disabled={replicas <= 1}
                      onclick={() => {
                        replicas -= 1;
                        stageChange({ type: 'scale', id: service.id, replicas });
                      }}
                    >
                      <Minus />
                    </Button>
                    <span class="w-7 text-center text-[13px] tabular-nums">{replicas}</span>
                    <Button
                      variant="outline"
                      size="icon-xs"
                      aria-label="More replicas"
                      disabled={replicas >= 12}
                      onclick={() => {
                        replicas += 1;
                        stageChange({ type: 'scale', id: service.id, replicas });
                      }}
                    >
                      <Plus />
                    </Button>
                  </div>
                </div>
                <div class={row}>
                  <span class={label}>Memory per replica</span>
                  <select
                    class={select}
                    value={memory}
                    onchange={(e) =>
                      stageChange({
                        type: 'memory',
                        id: service.id,
                        memoryMb: Number(e.currentTarget.value)
                      })}
                  >
                    {#each [256, 512, 1024, 2048, 4096] as m (m)}
                      <option value={m}>{m >= 1024 ? `${m / 1024} GB` : `${m} MB`}</option>
                    {/each}
                  </select>
                </div>
                {#if service.kind !== 'static'}
                  <div class={row}>
                    <span class={label}>Region</span>
                    <select
                      class={select}
                      value={stagedOf('region')?.region ?? service.region}
                      onchange={(e) =>
                        stageChange({
                          type: 'region',
                          id: service.id,
                          region: e.currentTarget.value
                        })}
                    >
                      {#each regions as r (r)}
                        <option value={r} disabled={w.regionsDown.includes(r)}>
                          {r}{w.regionsDown.includes(r) ? ' (down)' : ''}
                        </option>
                      {/each}
                    </select>
                  </div>
                {/if}
              </div>
            </section>

            <section>
              <h3 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
                Deploy
              </h3>
              <div class={row}>
                <span class={label}>Running {service.version}</span>
                {#if versions.length > 0}
                  <select
                    class={select}
                    aria-label="Deploy a version"
                    onchange={(e) => {
                      if (e.currentTarget.value)
                        stageChange({
                          type: 'deploy',
                          id: service.id,
                          version: e.currentTarget.value
                        });
                    }}
                  >
                    <option value="">Deploy version...</option>
                    {#each versions as v (v)}
                      <option value={v}>{v}{v === service.fixVersion ? ' (new build)' : ''}</option>
                    {/each}
                  </select>
                {/if}
              </div>
              <div class="mt-1 flex flex-wrap gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={service.history.length === 0 || service.busyTicks > 0}
                  onclick={() => act(() => rollback(w, service.id))}
                  title={service.history.length
                    ? `Back to ${service.history[service.history.length - 1]}`
                    : 'No earlier version'}
                >
                  <RotateCcw class="size-3.5" /> Roll back
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={service.busyTicks > 0}
                  onclick={() => act(() => restart(w, service.id))}
                >
                  <RefreshCw class="size-3.5" /> Restart
                </Button>
              </div>
            </section>
          {/if}

          {#if db}
            <section>
              <h3 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
                Database
              </h3>
              <div class="mt-1 divide-y divide-border">
                {#if service.diskGb > 0}
                  <div class={row}>
                    <span class={label}>
                      Storage {service.diskUsedGb.toFixed(1)} of {service.diskGb} GB
                    </span>
                    <select
                      class={select}
                      value={stagedOf('disk')?.diskGb ?? service.diskGb}
                      onchange={(e) =>
                        stageChange({
                          type: 'disk',
                          id: service.id,
                          diskGb: Number(e.currentTarget.value)
                        })}
                    >
                      {#each [10, 20, 30, 40, 50, 80, 100, 200].filter((g) => g >= service.diskGb) as g (g)}
                        <option value={g}>{g} GB</option>
                      {/each}
                    </select>
                  </div>
                {/if}
                {#if service.kind === 'postgres'}
                  <div class={row}>
                    <span class={label}>
                      Connections {connectionsUsed(w, service)} of {service.maxConnections}
                    </span>
                    {#if service.pooler}
                      <span class="text-[12px] text-status-online">Pooler on</span>
                    {:else if stagedOf('pooler')}
                      <span class="text-[12px] text-status-draft">Pooler in next Plan</span>
                    {:else}
                      <Button
                        variant="outline"
                        size="xs"
                        onclick={() => stageChange({ type: 'pooler', id: service.id })}
                      >
                        Add a pooler
                      </Button>
                    {/if}
                  </div>
                {/if}
                <div class={row}>
                  <span class={label}>Daily backups</span>
                  {#if service.backups}
                    <span class="text-[12px] text-status-online">On</span>
                  {:else if stagedOf('backups')}
                    <span class="text-[12px] text-status-draft">On in next Plan</span>
                  {:else}
                    <Button
                      variant="outline"
                      size="xs"
                      onclick={() => stageChange({ type: 'backups', id: service.id })}
                    >
                      Turn on
                    </Button>
                  {/if}
                </div>
                {#if service.kind === 'postgres'}
                  <div class={row}>
                    <span class={label}>Standby replica</span>
                    {#if service.standbyRegion}
                      <span class="text-[12px] text-status-online">In {service.standbyRegion}</span>
                    {:else}
                      <select
                        class={select}
                        value={stagedOf('standby')?.region ?? ''}
                        onchange={(e) => {
                          if (e.currentTarget.value)
                            stageChange({
                              type: 'standby',
                              id: service.id,
                              region: e.currentTarget.value
                            });
                        }}
                      >
                        <option value="">None</option>
                        {#each regions.filter((r) => r !== service.region) as r (r)}
                          <option value={r}>{r}</option>
                        {/each}
                      </select>
                    {/if}
                  </div>
                {/if}
              </div>
              {#if service.dataLost}
                <Button
                  class="mt-2 w-full"
                  size="sm"
                  disabled={!service.backups}
                  onclick={() => act(() => restoreBackup(w, service.id))}
                >
                  <ArchiveRestore class="size-3.5" />
                  {service.backups ? 'Restore from backup' : 'No backup to restore'}
                </Button>
              {/if}
            </section>
          {/if}

          {#if db || service.kind === 'bucket'}
            <section>
              <h3 class="text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
                Credentials
              </h3>
              <div class={row}>
                <span class={cn(label, service.secretLeaked && 'font-medium text-status-failed')}>
                  {service.secretLeaked ? 'Leaked and still valid' : 'Stored in the broker'}
                </span>
                <Button
                  variant={service.secretLeaked ? 'default' : 'outline'}
                  size="xs"
                  onclick={() => act(() => rotateSecret(w, service.id))}
                >
                  <KeyRound class="size-3" /> Rotate
                </Button>
              </div>
            </section>
          {/if}
        {/if}

        <!-- Staged for this service -->
        {#if mine.length > 0}
          <section class="rounded-lg border border-status-draft/30 bg-status-draft/5 p-3">
            <h3 class="text-[11px] font-semibold tracking-wide text-status-draft uppercase">
              In the next Plan
            </h3>
            <ul class="mt-1.5 space-y-1">
              {#each mine as { c, i } (i)}
                <li class="flex items-center justify-between gap-2 text-[12.5px]">
                  <span class="min-w-0 truncate">
                    {c.type === 'create'
                      ? 'Create'
                      : c.type === 'connect'
                        ? `Inject ${c.variable}`
                        : c.type === 'scale'
                          ? `Scale to ${c.replicas}`
                          : c.type === 'memory'
                            ? `Memory ${c.memoryMb} MB`
                            : c.type === 'disk'
                              ? `Disk ${c.diskGb} GB`
                              : c.type === 'deploy'
                                ? `Deploy ${c.version}`
                                : c.type === 'region' || c.type === 'standby'
                                  ? `${c.type === 'region' ? 'Move to' : 'Standby in'} ${c.region}`
                                  : c.type === 'delete'
                                    ? 'Delete'
                                    : c.type === 'backups'
                                      ? 'Turn on backups'
                                      : 'Add a pooler'}
                  </span>
                  <button
                    type="button"
                    class="flex items-center gap-1 text-[11.5px] text-muted-foreground hover:text-foreground"
                    onclick={() => {
                      unstage(w, i);
                      if (c.type === 'create') onclose();
                    }}
                  >
                    <Undo2 class="size-3" /> Undo
                  </button>
                </li>
              {/each}
            </ul>
          </section>
        {/if}

        {#if !draft && !deleting}
          <Button
            variant="destructive"
            size="sm"
            onclick={() => stageChange({ type: 'delete', id: service.id })}
          >
            <Trash2 class="size-3.5" /> Delete in next Plan
          </Button>
        {/if}
      </div>
    {/if}
  </div>
</div>
