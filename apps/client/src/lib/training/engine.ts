/**
 * The training simulation. Pure functions over a World; the UI wraps them in game.svelte.ts.
 * One tick is one second at normal speed and one minute on the simulated clock.
 */
import { kindLabel } from '#lib/kinds.js';
import type { PlanChange, Risk, ServiceStatus } from '#lib/data/types';
import type {
  FeedKind,
  Mood,
  Practice,
  Scenario,
  Score,
  SimLog,
  SimService,
  StagedChange,
  World
} from './types';

const DATABASE_KINDS = ['postgres', 'mysql', 'mongodb', 'redis', 'kv'];
const LOG_LIMIT = 80;
const FEED_LIMIT = 120;
const METRIC_POINTS = 48;
/** Ticks a deploy takes. */
export const DEPLOY_TICKS = 4;
/** Ticks an approver takes to review a Plan in a protected environment. */
export const APPROVAL_TICKS = 3;
/** Connections a pooler opens to its database, whatever the number of app replicas. */
const POOLER_CONNECTIONS = 20;

export function isDatabase(s: { kind: string }) {
  return DATABASE_KINDS.includes(s.kind);
}

/** A service with sensible defaults, for scenario setups and the Add menu. */
export function svc(
  p: Partial<SimService> & Pick<SimService, 'id' | 'name' | 'kind' | 'provider'>
): SimService {
  const db = DATABASE_KINDS.includes(p.kind);
  const memoryMb = p.memoryMb ?? (db ? 1024 : 512);
  return {
    region: 'fra',
    status: 'online',
    version: 'v1.0.0',
    history: [],
    badVersions: [],
    replicas: 1,
    capacityRps: 120,
    public: false,
    memoryMb,
    memUsedMb: Math.round(memoryMb * 0.35),
    leakMbPerTick: 0,
    leakyVersions: [],
    diskGb: db ? 10 : 0,
    diskUsedGb: db ? 2 : 0,
    diskGrowthGbPerTick: 0,
    maxConnections: db ? 60 : 0,
    poolPerReplica: db ? 0 : 10,
    pooler: false,
    backups: false,
    requires: [],
    secretLeaked: false,
    dataLost: false,
    unitCostCents: db ? 2500 : 500,
    busyTicks: 0,
    crashTicks: 0,
    cpu: 12,
    errorRate: 0,
    latencyMs: 45,
    metrics: { errors: [], latency: [], cpu: [], memory: [] },
    logs: [],
    logsRead: false,
    ...p
  };
}

export function createWorld(scenario: Scenario): World {
  const base = scenario.setup();
  const w: World = {
    tick: 0,
    phase: 'briefing',
    endReason: '',
    duration: scenario.duration,
    staged: [],
    awaitingApproval: null,
    incoming: null,
    feed: [],
    upTicks: 0,
    liveTicks: 0,
    overBudgetTicks: 0,
    practices: [],
    hintsUsed: 0,
    met: [],
    said: [],
    ...base
  };
  for (const s of w.services) {
    s.status = s.status === 'draft' ? 'online' : s.status;
    fillMetrics(w, s);
  }
  return w;
}

export function start(w: World, scenario: Scenario) {
  if (w.phase !== 'briefing') return;
  w.phase = 'running';
  feed(
    w,
    'info',
    `Training started: ${scenario.title}. Simulated environment, no provider is called.`
  );
}

// Helpers used by scenarios and actions

export function find(w: World, id: string) {
  return w.services.find((s) => s.id === id);
}

export function byName(w: World, name: string) {
  return w.services.find((s) => s.name === name);
}

export function log(w: World, s: SimService, level: SimLog['level'], message: string) {
  s.logs.push({ tick: w.tick, level, message });
  if (s.logs.length > LOG_LIMIT) s.logs.splice(0, s.logs.length - LOG_LIMIT);
  if (level === 'error') s.logsRead = false;
}

export function feed(w: World, kind: FeedKind, text: string) {
  w.feed.push({ tick: w.tick, kind, text });
  if (w.feed.length > FEED_LIMIT) w.feed.splice(0, w.feed.length - FEED_LIMIT);
}

export function say(w: World, mood: Mood, text: string) {
  w.said.push({ mood, text });
}

export function earn(w: World, p: Practice) {
  if (!w.practices.includes(p)) w.practices.push(p);
}

export function lose(w: World, reason: string) {
  if (w.phase !== 'running') return;
  w.phase = 'lost';
  w.endReason = reason;
  feed(w, 'incident', reason);
}

/** Deterministic random numbers, so a scenario plays the same every time. */
function random(w: World) {
  let t = (w.seed += 0x6d2b79f5);
  t = Math.imul(t ^ (t >>> 15), t | 1);
  t ^= t + Math.imul(t ^ (t >>> 7), t | 61);
  return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
}

export function clock(w: World, tick = w.tick) {
  const m = (w.clockStart + tick) % (24 * 60);
  return `${String(Math.floor(m / 60)).padStart(2, '0')}:${String(m % 60).padStart(2, '0')}`;
}

// Cost

export function serviceCostCents(s: SimService) {
  if (isDatabase(s)) {
    return (
      s.unitCostCents +
      Math.round(s.diskGb * 25) +
      (s.backups ? 200 : 0) +
      (s.standbyRegion ? s.unitCostCents : 0)
    );
  }
  return Math.round(s.unitCostCents * Math.max(1, s.memoryMb / 512) * s.replicas);
}

export function monthlyCost(w: World) {
  return w.services.reduce((sum, s) => sum + serviceCostCents(s), 0);
}

/** Minutes of downtime the scenario tolerates: its error budget. */
export function errorBudget(w: World, scenario: Scenario) {
  return Math.floor((1 - scenario.minUptime) * w.duration);
}

export function errorBudgetLeft(w: World, scenario: Scenario) {
  return errorBudget(w, scenario) - (w.liveTicks - w.upTicks);
}

export function uptime(w: World) {
  return w.liveTicks === 0 ? 1 : w.upTicks / w.liveTicks;
}

// Dependencies

/** Services that inject a variable into `s`. */
export function dependencies(w: World, s: SimService) {
  return w.edges
    .filter((e) => e.to === s.id)
    .map((e) => find(w, e.from))
    .filter((d) => !!d);
}

/** Services that `s` injects a variable into. */
export function consumers(w: World, s: SimService) {
  return w.edges
    .filter((e) => e.from === s.id)
    .map((e) => find(w, e.to))
    .filter((c) => !!c);
}

export function connectionsUsed(w: World, db: SimService) {
  const used = consumers(w, db).reduce((n, c) => n + c.replicas * c.poolPerReplica, 0);
  return db.pooler ? Math.min(used, POOLER_CONNECTIONS) : used;
}

function regionDown(w: World, s: SimService) {
  if (!w.regionsDown.includes(s.region)) return false;
  // A database with a healthy standby elsewhere is promoted.
  if (isDatabase(s) && s.standbyRegion && !w.regionsDown.includes(s.standbyRegion)) {
    return false;
  }
  return true;
}

// The tick

export function step(w: World, scenario: Scenario) {
  if (w.phase !== 'running') return;
  w.tick += 1;

  for (let i = 0; i < scenario.events.length; i++) {
    const key = `event:${i}`;
    if (w.flags[key]) continue;
    const e = scenario.events[i];
    if ((e.at !== undefined && w.tick >= e.at) || (e.when && e.when(w))) {
      w.flags[key] = 1;
      e.run(w);
    }
  }
  if (w.phase !== 'running') return;

  progressApprovals(w);
  progressIncoming(w);

  // Databases first: apps read their state.
  const ordered = [...w.services].sort((a, b) => Number(isDatabase(b)) - Number(isDatabase(a)));
  for (const s of ordered) simulate(w, s);

  const watched = w.services.filter((s) => s.public);
  const judged = watched.length > 0 ? watched : w.services;
  const up = judged.every((s) => s.status !== 'failed' && s.errorRate < 0.05);
  w.liveTicks += 1;
  if (up) w.upTicks += 1;
  if (w.budgetCents > 0 && monthlyCost(w) > w.budgetCents) w.overBudgetTicks += 1;

  react(w);
  judge(w, scenario);
}

function simulate(w: World, s: SimService) {
  const before = s.status;
  let errors = 0;
  let status: ServiceStatus = 'online';
  const r = random(w);

  if (s.busyTicks > 0) {
    s.busyTicks -= 1;
    if (s.busyTicks === 0)
      log(
        w,
        s,
        'info',
        `${s.version} is live on ${s.replicas} replica${s.replicas === 1 ? '' : 's'}.`
      );
  }

  let load = 0.25 + r * 0.05;
  if (s.public) {
    const shielded = consumers(w, s).some((c) => c.kind === 'cdn' && c.status !== 'failed');
    const traffic = w.trafficRps * (shielded ? 0.35 : 1);
    load = traffic / Math.max(1, s.replicas * s.capacityRps);
  }

  const crashed = s.crashTicks > 0;
  if (crashed) {
    s.crashTicks -= 1;
    if (s.crashTicks === 0) {
      s.memUsedMb = Math.round(s.memoryMb * 0.35);
      log(w, s, 'warn', 'Platform restarted the service after the crash.');
    }
  }

  if (regionDown(w, s)) {
    status = 'failed';
    errors = 1;
    if (w.tick % 5 === 0)
      log(w, s, 'error', `Region ${s.region} is unreachable. Health checks time out.`);
  } else if (crashed) {
    status = 'failed';
    errors = 1;
  } else if (s.diskGb > 0 && s.diskUsedGb >= s.diskGb) {
    status = 'failed';
    errors = 1;
    if (w.tick % 4 === 0)
      log(w, s, 'error', 'PANIC: could not write to file: No space left on device');
  } else {
    if (isDatabase(s) && w.regionsDown.includes(s.region) && s.standbyRegion) {
      if (!w.flags[`promoted:${s.id}`]) {
        w.flags[`promoted:${s.id}`] = 1;
        log(w, s, 'warn', `Primary in ${s.region} lost. Standby in ${s.standbyRegion} promoted.`);
        feed(w, 'resolved', `${s.name}: standby in ${s.standbyRegion} took over.`);
        earn(w, 'standby');
      }
    }

    // Memory
    if (s.busyTicks === 0 && s.leakMbPerTick > 0 && s.leakyVersions.includes(s.version)) {
      s.memUsedMb += s.leakMbPerTick;
      if (s.memUsedMb >= s.memoryMb) {
        s.crashTicks = 4;
        s.memUsedMb = s.memoryMb;
        status = 'failed';
        errors = 1;
        log(
          w,
          s,
          'error',
          `OOMKilled: container used ${s.memoryMb} MB of ${s.memoryMb} MB. Restarting.`
        );
        feed(w, 'incident', `${s.name} ran out of memory and crashed.`);
      } else if (s.memUsedMb > s.memoryMb * 0.85 && w.tick % 3 === 0) {
        log(
          w,
          s,
          'warn',
          `Memory at ${Math.round((s.memUsedMb / s.memoryMb) * 100)}% and climbing.`
        );
      }
    }

    // Disk
    if (s.diskGrowthGbPerTick > 0) {
      s.diskUsedGb = Math.min(s.diskGb, s.diskUsedGb + s.diskGrowthGbPerTick);
      const pct = s.diskUsedGb / s.diskGb;
      if (pct >= 1) {
        feed(w, 'incident', `${s.name}: disk full, writes refused.`);
      } else if (pct > 0.8 && w.tick % 4 === 0) {
        log(
          w,
          s,
          'warn',
          `Disk ${Math.round(pct * 100)}% full (${s.diskUsedGb.toFixed(1)} of ${s.diskGb} GB).`
        );
      }
    }

    if (status === 'online') {
      // Dependencies
      for (const need of s.requires) {
        const deps = dependencies(w, s).filter((d) => d.kind === need);
        if (deps.length === 0) {
          errors += 0.9;
          if (w.tick % 5 === 0) {
            log(
              w,
              s,
              'error',
              `${kindLabel(need)} connection missing: ${need === 'postgres' ? 'DATABASE_URL' : `${need.toUpperCase()}_URL`} is not set.`
            );
          }
        } else if (deps.every((d) => d.status === 'failed')) {
          errors += 0.85;
          if (w.tick % 3 === 0)
            log(w, s, 'error', `Could not reach ${deps[0].name}: connection refused.`);
        }
      }
      for (const d of dependencies(w, s)) {
        if (isDatabase(d) && d.status !== 'failed' && connectionsUsed(w, d) > d.maxConnections) {
          errors += 0.45;
          if (w.tick % 3 === 0) {
            log(
              w,
              s,
              'error',
              `FATAL: sorry, too many clients already (${d.name} allows ${d.maxConnections}).`
            );
          }
        }
        if (d.dataLost) {
          errors += 0.3;
          if (w.tick % 4 === 0)
            log(w, s, 'error', `ERROR: relation "orders" does not exist (${d.name}).`);
        }
      }

      // Bad build
      if (s.badVersions.includes(s.version) && s.busyTicks === 0) {
        errors += 0.38;
        if (w.tick % 3 === 0)
          log(
            w,
            s,
            'error',
            `TypeError: cannot read properties of undefined (reading 'total') in ${s.version}`
          );
      }

      // Load
      if (load > 1) {
        errors += Math.min(0.8, (load - 1) * 0.7);
        if (w.tick % 4 === 0)
          log(w, s, 'warn', `Request queue backing up: ${Math.round(load * 100)}% of capacity.`);
      }
      if (load > 2.6) {
        s.crashTicks = 3;
        status = 'failed';
        errors = 1;
        log(w, s, 'error', 'Health check failed: no response in 10s. Restarting.');
        feed(w, 'incident', `${s.name} fell over under load.`);
      }
    }
  }

  if (status === 'online' && s.busyTicks > 0) status = 'deploying';
  s.errorRate = Math.max(0, Math.min(1, errors + (status === 'online' ? r * 0.004 : 0)));
  if (status === 'online' && s.errorRate >= 0.25) status = 'failed';
  s.status = status;
  s.cpu = status === 'failed' && errors >= 1 ? 0 : Math.min(100, Math.round(load * 62 + r * 8));
  s.latencyMs =
    status === 'failed' && errors >= 1
      ? 0
      : Math.round(38 * (1 + Math.max(0, load - 0.6) * 5) + r * 12 + (s.errorRate > 0.1 ? 200 : 0));

  if (status === 'online' && s.errorRate < 0.05 && w.tick % 7 === 0) {
    log(w, s, 'info', healthyLine(s, r));
  }
  if (before !== 'failed' && status === 'failed') s.logsRead = false;
  fillMetrics(w, s);
}

function healthyLine(s: SimService, r: number) {
  if (isDatabase(s)) return `checkpoint complete: wrote ${Math.round(40 + r * 300)} buffers`;
  if (s.kind === 'worker') return `job processed in ${Math.round(20 + r * 80)} ms`;
  if (s.kind === 'cdn') return `cache hit ratio ${Math.round(80 + r * 15)}%`;
  if (s.kind === 'bucket') return `PUT object ${Math.round(10 + r * 500)} KB`;
  return `GET /api/orders 200 ${Math.round(s.latencyMs)} ms`;
}

function fillMetrics(w: World, s: SimService) {
  const m = s.metrics;
  const push = (arr: number[], v: number) => {
    arr.push(v);
    if (arr.length > METRIC_POINTS) arr.splice(0, arr.length - METRIC_POINTS);
  };
  if (m.errors.length === 0) {
    for (let i = 0; i < 12; i++) {
      push(m.errors, 0);
      push(m.latency, s.latencyMs + (i % 3));
      push(m.cpu, s.cpu);
      push(m.memory, Math.round((s.memUsedMb / s.memoryMb) * 100));
    }
    return;
  }
  push(m.errors, Math.round(s.errorRate * 1000) / 10);
  push(m.latency, s.latencyMs);
  push(m.cpu, s.cpu);
  push(m.memory, Math.round((s.memUsedMb / s.memoryMb) * 100));
  void w;
}

/** Rolly reacts to services going down and coming back. */
function react(w: World) {
  for (const s of w.services) {
    const key = `down:${s.id}`;
    if (s.status === 'failed' && !w.flags[key]) {
      w.flags[key] = 1;
      say(w, 'panic', `${s.name} is down! Open it and read the logs, they usually tell you why.`);
    } else if (s.status !== 'failed' && w.flags[key] && s.errorRate < 0.05) {
      w.flags[key] = 0;
      feed(w, 'resolved', `${s.name} is healthy again.`);
      say(w, 'happy', `${s.name} is back. Nice save.`);
    }
  }
}

function judge(w: World, scenario: Scenario) {
  if (w.phase !== 'running') return;
  for (const o of scenario.objectives) {
    if (o.sticky && !w.met.includes(o.id) && o.done(w)) {
      w.met.push(o.id);
      feed(w, 'resolved', `Objective met: ${o.label}`);
    }
  }
  const allDone = scenario.objectives.every((o) => objectiveMet(w, o));
  if (scenario.endOnSuccess && allDone) {
    finish(w, scenario, 'won', 'Every objective met.');
    return;
  }
  if (errorBudgetLeft(w, scenario) < 0) {
    lose(
      w,
      `Error budget spent: users saw errors for more than ${errorBudget(w, scenario)} minutes.`
    );
    return;
  }
  if (w.tick >= w.duration) {
    if (allDone) finish(w, scenario, 'won', 'You made it to the end of the shift.');
    else lose(w, 'The shift ended before every objective was met.');
  }
}

export function objectiveMet(w: World, o: Scenario['objectives'][number]) {
  return o.sticky ? w.met.includes(o.id) || o.done(w) : o.done(w);
}

function finish(w: World, scenario: Scenario, phase: 'won' | 'lost', reason: string) {
  w.phase = phase;
  w.endReason = reason;
  if (w.upTicks === w.liveTicks && w.liveTicks > 0) earn(w, 'no-downtime');
  if (w.budgetCents > 0 && w.overBudgetTicks === 0) earn(w, 'under-budget');
  const dbs = w.services.filter(isDatabase);
  if (dbs.length > 0 && dbs.every((d) => d.backups)) earn(w, 'backups-on');
  if (w.environment.protected) earn(w, 'approvals-on');
  feed(w, phase === 'won' ? 'resolved' : 'incident', reason);
  void scenario;
}

// Plans

export function stage(w: World, change: StagedChange) {
  // A newer change to the same setting replaces the staged one.
  const same = (c: StagedChange) =>
    c.type === change.type &&
    (('id' in c && 'id' in change && c.id === change.id) ||
      (c.type === 'connect' &&
        change.type === 'connect' &&
        c.from === change.from &&
        c.to === change.to));
  w.staged = [...w.staged.filter((c) => !same(c)), change];
}

export function unstage(w: World, index: number) {
  w.staged = w.staged.filter((_, i) => i !== index);
}

/** The staged changes as the real Plan view shows them. */
export function toPlanChanges(w: World, changes: StagedChange[]): PlanChange[] {
  return changes.map((c) => describe(w, c));
}

/** A live service, or one staged for creation in the next Plan. */
export function lookup(w: World, id: string) {
  return (
    find(w, id) ??
    w.staged.flatMap((x) => (x.type === 'create' && x.service.id === id ? [x.service] : []))[0]
  );
}

function describe(w: World, c: StagedChange): PlanChange {
  const pc = (
    s: { name: string; kind: string; provider: string },
    action: PlanChange['action'],
    risk: Risk,
    cost: number,
    description: string
  ): PlanChange => ({
    service: s.name,
    kind: s.kind,
    provider: s.provider,
    action,
    risk,
    costDeltaCents: cost,
    description
  });
  if (c.type === 'create') {
    return pc(
      c.service,
      'create',
      'low',
      serviceCostCents(c.service),
      `Create ${kindLabel(c.service.kind).toLowerCase()} "${c.service.name}" in ${c.service.region}.`
    );
  }
  if (c.type === 'connect') {
    const from = lookup(w, c.from);
    const to = lookup(w, c.to);
    const target = to ?? { name: c.to, kind: 'web', provider: '' };
    return pc(
      target,
      'update',
      'low',
      0,
      `Inject ${c.variable} from ${from?.name ?? c.from} and restart.`
    );
  }
  const s = lookup(w, c.id);
  if (!s)
    return {
      service: c.id,
      kind: 'web',
      provider: '',
      action: 'noop',
      risk: 'low',
      costDeltaCents: 0,
      description: 'Service no longer exists.'
    };
  switch (c.type) {
    case 'delete':
      return pc(
        s,
        'delete',
        'high',
        -serviceCostCents(s),
        isDatabase(s) && !s.backups
          ? `Delete "${s.name}" and every row in it. There is no backup.`
          : `Delete "${s.name}" and its resources on the provider.`
      );
    case 'scale': {
      const after = { ...s, replicas: c.replicas };
      return pc(
        s,
        'update',
        c.replicas < s.replicas ? 'medium' : 'low',
        serviceCostCents(after) - serviceCostCents(s),
        `Scale from ${s.replicas} to ${c.replicas} replicas.`
      );
    }
    case 'memory': {
      const after = { ...s, memoryMb: c.memoryMb };
      return pc(
        s,
        'update',
        'low',
        serviceCostCents(after) - serviceCostCents(s),
        `Change memory from ${s.memoryMb} MB to ${c.memoryMb} MB and restart.`
      );
    }
    case 'disk': {
      const after = { ...s, diskGb: c.diskGb };
      return pc(
        s,
        'update',
        'low',
        serviceCostCents(after) - serviceCostCents(s),
        `Grow the volume from ${s.diskGb} GB to ${c.diskGb} GB, online.`
      );
    }
    case 'deploy':
      return pc(s, 'update', 'medium', 0, `Deploy ${c.version} (now ${s.version}).`);
    case 'backups':
      return pc(
        s,
        'update',
        'low',
        200,
        'Turn on daily backups with 7 days of point in time recovery.'
      );
    case 'pooler':
      return pc(
        s,
        'update',
        'low',
        0,
        `Put a connection pooler in front. Apps share ${POOLER_CONNECTIONS} connections.`
      );
    case 'standby':
      return pc(
        s,
        'update',
        'low',
        s.unitCostCents,
        `Add a standby replica in ${c.region} that takes over if ${s.region} fails.`
      );
    case 'region':
      return pc(s, 'update', 'medium', 0, `Move from ${s.region} to ${c.region}.`);
  }
}

/** Sends the staged Plan. Protected environments wait for an approver first. */
export function submitPlan(w: World) {
  if (w.staged.length === 0 || w.awaitingApproval) return;
  // Creates first so connections can reach new services, deletes last.
  const order = (c: StagedChange) => (c.type === 'create' ? 0 : c.type === 'delete' ? 2 : 1);
  const changes = [...w.staged].sort((a, b) => order(a) - order(b));
  w.staged = [];
  earn(w, 'reviewed-plan');
  if (w.environment.protected) {
    w.awaitingApproval = { changes, ticks: APPROVAL_TICKS };
    feed(
      w,
      'plan',
      `Plan with ${changes.length} change${changes.length === 1 ? '' : 's'} sent for approval.`
    );
    say(
      w,
      'thinking',
      `${w.environment.name} is protected, so I review your Plan before it applies. Give me a moment.`
    );
  } else {
    applyChanges(w, changes, 'You');
  }
}

function progressApprovals(w: World) {
  if (!w.awaitingApproval) return;
  w.awaitingApproval.ticks -= 1;
  if (w.awaitingApproval.ticks <= 0) {
    const { changes } = w.awaitingApproval;
    w.awaitingApproval = null;
    feed(w, 'plan', 'Plan approved by Rolly (training approver).');
    applyChanges(w, changes, 'You');
  }
}

function progressIncoming(w: World) {
  const p = w.incoming;
  if (!p) return;
  if (w.environment.protected) return;
  p.autoApplyIn -= 1;
  if (p.autoApplyIn <= 0) {
    w.incoming = null;
    feed(w, 'plan', `${p.author}'s Plan applied without review: ${p.summary}`);
    applyChanges(w, p.changes, p.author);
  }
}

export function approveIncoming(w: World) {
  const p = w.incoming;
  if (!p) return;
  w.incoming = null;
  feed(w, 'plan', `You approved ${p.author}'s Plan: ${p.summary}`);
  applyChanges(w, p.changes, p.author);
}

export function rejectIncoming(w: World) {
  const p = w.incoming;
  if (!p) return;
  w.incoming = null;
  feed(w, 'action', `You rejected ${p.author}'s Plan: ${p.summary}`);
  if (p.dangerous) {
    earn(w, 'rejected-danger');
    say(w, 'proud', 'Good call. That Plan would have hurt. Approvals exist for exactly this.');
  }
}

export function applyChanges(w: World, changes: StagedChange[], author: string) {
  for (const c of changes) applyChange(w, c);
  feed(
    w,
    'plan',
    `${author === 'You' ? 'Your' : `${author}'s`} Plan applied: ${changes.length} change${changes.length === 1 ? '' : 's'}.`
  );
}

function applyChange(w: World, c: StagedChange) {
  if (c.type === 'create') {
    const s: SimService = { ...c.service, status: 'deploying', busyTicks: DEPLOY_TICKS };
    w.services.push(s);
    log(
      w,
      s,
      'info',
      `Provisioning ${kindLabel(s.kind).toLowerCase()} on ${s.provider} in ${s.region}.`
    );
    return;
  }
  if (c.type === 'connect') {
    if (w.edges.some((e) => e.from === c.from && e.to === c.to)) return;
    w.edges.push({ id: `e_${c.from}_${c.to}`, from: c.from, to: c.to, variable: c.variable });
    const to = find(w, c.to);
    if (to) {
      to.busyTicks = Math.max(to.busyTicks, 2);
      log(w, to, 'info', `${c.variable} injected. Restarting.`);
    }
    return;
  }
  const s = find(w, c.id);
  if (!s) return;
  switch (c.type) {
    case 'delete':
      w.services = w.services.filter((x) => x.id !== s.id);
      w.edges = w.edges.filter((e) => e.from !== s.id && e.to !== s.id);
      feed(
        w,
        isDatabase(s) ? 'incident' : 'info',
        `${s.name} deleted${isDatabase(s) && !s.backups ? ', with all of its data' : ''}.`
      );
      return;
    case 'scale':
      s.replicas = c.replicas;
      s.busyTicks = Math.max(s.busyTicks, 2);
      log(w, s, 'info', `Scaling to ${c.replicas} replicas.`);
      return;
    case 'memory':
      s.memoryMb = c.memoryMb;
      s.memUsedMb = Math.round(c.memoryMb * 0.35);
      s.crashTicks = 0;
      s.busyTicks = Math.max(s.busyTicks, 2);
      log(w, s, 'info', `Memory limit set to ${c.memoryMb} MB. Restarting.`);
      return;
    case 'disk':
      s.diskGb = c.diskGb;
      log(w, s, 'info', `Volume grown to ${c.diskGb} GB.`);
      return;
    case 'deploy':
      s.history.push(s.version);
      s.version = c.version;
      s.busyTicks = DEPLOY_TICKS;
      s.memUsedMb = Math.round(s.memoryMb * 0.35);
      s.crashTicks = 0;
      log(w, s, 'info', `Deploying ${c.version}.`);
      return;
    case 'backups':
      s.backups = true;
      log(w, s, 'info', 'Daily backups on. First snapshot taken.');
      earn(w, 'backups-on');
      return;
    case 'pooler':
      s.pooler = true;
      log(w, s, 'info', `Pooler in front: apps now share ${POOLER_CONNECTIONS} connections.`);
      earn(w, 'pooler');
      return;
    case 'standby':
      s.standbyRegion = c.region;
      log(w, s, 'info', `Standby replica streaming in ${c.region}.`);
      return;
    case 'region':
      s.region = c.region;
      s.busyTicks = DEPLOY_TICKS;
      log(w, s, 'info', `Moving to ${c.region}.`);
      return;
  }
}

// Runbook actions: immediate, like the buttons on a service in the real console.

export function restart(w: World, id: string) {
  const s = find(w, id);
  if (!s) return;
  s.memUsedMb = Math.round(s.memoryMb * 0.35);
  s.crashTicks = 0;
  s.busyTicks = Math.max(s.busyTicks, 2);
  log(w, s, 'info', 'Restart requested.');
  feed(w, 'action', `Restarted ${s.name}.`);
}

export function rollback(w: World, id: string) {
  const s = find(w, id);
  if (!s || s.history.length === 0) return;
  const to = s.history[s.history.length - 1];
  s.history = s.history.slice(0, -1);
  const from = s.version;
  s.version = to;
  s.busyTicks = 2;
  log(w, s, 'info', `Rolled back from ${from} to ${to}.`);
  feed(w, 'action', `Rolled back ${s.name} to ${to}.`);
  if (s.badVersions.includes(from) || s.leakyVersions.includes(from)) earn(w, 'rolled-back');
}

export function rotateSecret(w: World, id: string) {
  const s = find(w, id);
  if (!s) return;
  const leakedAt = w.flags[`leaked:${s.id}`];
  const wasLeaked = s.secretLeaked;
  s.secretLeaked = false;
  for (const c of consumers(w, s)) {
    c.busyTicks = Math.max(c.busyTicks, 2);
    log(w, c, 'info', `New credentials for ${s.name} injected. Restarting.`);
  }
  log(w, s, 'info', 'Credentials rotated. The old ones no longer work.');
  feed(w, 'action', `Rotated the credentials of ${s.name}.`);
  if (wasLeaked && leakedAt !== undefined && w.tick - leakedAt <= 20) earn(w, 'rotated-fast');
}

export function restoreBackup(w: World, id: string) {
  const s = find(w, id);
  if (!s || !s.backups) return;
  s.dataLost = false;
  s.busyTicks = 3;
  log(w, s, 'info', 'Restored to 5 minutes before the incident.');
  feed(w, 'resolved', `${s.name} restored from backup.`);
}

export function setProtected(w: World, on: boolean) {
  w.environment.protected = on;
  feed(
    w,
    'action',
    on
      ? `${w.environment.name} now needs an approval for every Plan.`
      : `${w.environment.name} no longer needs approvals.`
  );
  if (on) earn(w, 'approvals-on');
}

export function readLogs(w: World, id: string) {
  const s = find(w, id);
  if (!s || s.logsRead) return;
  s.logsRead = true;
  if (s.logs.some((l) => l.level === 'error' && w.tick - l.tick < 30)) earn(w, 'read-logs');
}

export function nextHint(w: World, scenario: Scenario) {
  const h = scenario.hints.find((x) => !x.when || x.when(w));
  w.hintsUsed += 1;
  return h?.text ?? 'You are doing fine. Keep an eye on the red dots.';
}

// Score

export const PRACTICE_LABELS: Record<Practice, string> = {
  'reviewed-plan': 'Shipped through a Plan',
  'approvals-on': 'Approvals on production',
  'backups-on': 'Backups on every database',
  'rotated-fast': 'Rotated a leaked secret fast',
  'read-logs': 'Read the logs first',
  'rolled-back': 'Rolled back a bad deploy',
  'under-budget': 'Stayed under budget',
  'no-downtime': 'Zero downtime',
  'rejected-danger': 'Stopped a dangerous Plan',
  pooler: 'Pooled connections',
  standby: 'Survived on a standby'
};

export function score(w: World, scenario: Scenario): Score {
  const up = uptime(w);
  const met = scenario.objectives.filter((o) => objectiveMet(w, o)).length;
  const breakdown: Score['breakdown'] = [];
  let chips = met * 50;
  breakdown.push({ label: `${met} of ${scenario.objectives.length} objectives`, chips: met * 50 });
  const upChips = Math.round(up * 100);
  chips += upChips;
  breakdown.push({ label: `Uptime ${(up * 100).toFixed(1)}%`, chips: upChips });
  if (w.phase === 'won' && scenario.endOnSuccess) {
    const spare = Math.min(100, Math.max(0, w.duration - w.tick));
    chips += spare;
    breakdown.push({ label: 'Time to spare', chips: spare });
  }
  let mult = 1;
  const earned = scenario.practices.filter((p) => w.practices.includes(p));
  for (const p of earned) {
    mult += 0.5;
    breakdown.push({ label: PRACTICE_LABELS[p], mult: 0.5 });
  }
  if (w.hintsUsed > 0) {
    const cut = Math.min(mult - 1, w.hintsUsed * 0.25);
    mult -= cut;
    if (cut > 0)
      breakdown.push({ label: `${w.hintsUsed} hint${w.hintsUsed === 1 ? '' : 's'}`, mult: -cut });
  }
  const won = w.phase === 'won';
  const stars = (
    won ? 1 + (up >= 0.99 ? 1 : 0) + (earned.length === scenario.practices.length ? 1 : 0) : 0
  ) as Score['stars'];
  return { chips, mult, total: Math.round(chips * mult), stars, uptime: up, breakdown };
}
