import { describe, expect, it } from 'vitest';
import {
  approveIncoming,
  byName,
  createWorld,
  monthlyCost,
  rejectIncoming,
  restoreBackup,
  rollback,
  rotateSecret,
  score,
  setProtected,
  stage,
  start,
  step,
  submitPlan,
  toPlanChanges
} from './engine';
import { fromPalette, SCENARIOS, scenarioById, variableFor } from './scenarios';
import type { Scenario, World } from './types';

function setup(id: string) {
  const scenario = scenarioById(id) as Scenario;
  const w = createWorld(scenario);
  start(w, scenario);
  return { scenario, w };
}

/** Runs ticks, calling `act` before each one, until the game ends or the clock runs out. */
function play(scenario: Scenario, w: World, act: (w: World) => void = () => undefined) {
  while (w.phase === 'running') {
    act(w);
    step(w, scenario);
  }
  return w;
}

const id = (w: World, name: string) => byName(w, name)?.id ?? '';

describe('training scenarios', () => {
  it('has unique ids and at least one objective each', () => {
    const ids = SCENARIOS.map((s) => s.id);
    expect(new Set(ids).size).toBe(ids.length);
    for (const s of SCENARIOS) expect(s.objectives.length).toBeGreaterThan(0);
  });

  it('every scenario sets up without errors and is labelled as running only after start', () => {
    for (const s of SCENARIOS) {
      const w = createWorld(s);
      expect(w.phase).toBe('briefing');
      step(w, s);
      expect(w.tick).toBe(0);
    }
  });
});

describe('Hello, production', () => {
  it('is won by shipping web and postgres connected in one Plan', () => {
    const { scenario, w } = setup('first-deploy');
    const web = fromPalette(scenario.palette[0], w);
    stage(w, { type: 'create', service: web });
    const pg = fromPalette(scenario.palette[1], w);
    stage(w, { type: 'create', service: pg });
    stage(w, { type: 'connect', from: pg.id, to: web.id, variable: variableFor(pg, web) });
    stage(w, { type: 'backups', id: pg.id });
    expect(toPlanChanges(w, w.staged).map((c) => c.action)).toEqual([
      'create',
      'create',
      'update',
      'update'
    ]);
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
    expect(score(w, scenario).stars).toBe(3);
  });

  it('a web service without its database errors', () => {
    const { scenario, w } = setup('first-deploy');
    stage(w, { type: 'create', service: fromPalette(scenario.palette[0], w) });
    submitPlan(w);
    for (let i = 0; i < 8; i++) step(w, scenario);
    expect(w.services[0].status).toBe('failed');
    expect(w.services[0].logs.some((l) => l.message.includes('DATABASE_URL'))).toBe(true);
  });
});

describe('Lock the front door', () => {
  it('is lost when the agent Plan applies unreviewed', () => {
    const { scenario, w } = setup('lock-the-door');
    play(scenario, w);
    expect(w.phase).toBe('lost');
    expect(w.endReason).toContain('main-db');
  });

  it('is won by requiring approvals and rejecting the Plan', () => {
    const { scenario, w } = setup('lock-the-door');
    setProtected(w, true);
    play(scenario, w, (w) => {
      if (w.incoming) rejectIncoming(w);
    });
    expect(w.phase).toBe('won');
  });

  it('approving the dangerous Plan loses', () => {
    const { scenario, w } = setup('lock-the-door');
    setProtected(w, true);
    play(scenario, w, (w) => {
      if (w.incoming) approveIncoming(w);
    });
    expect(w.phase).toBe('lost');
  });
});

describe('Key in a public repo', () => {
  it('is won by rotating each leaked credential', () => {
    const { scenario, w } = setup('leaked-key');
    play(scenario, w, (w) => {
      for (const s of w.services) if (s.secretLeaked) rotateSecret(w, s.id);
    });
    expect(w.phase).toBe('won');
    expect(w.practices).toContain('rotated-fast');
  });

  it('is lost when a leak is ignored', () => {
    const { scenario, w } = setup('leaked-key');
    play(scenario, w);
    expect(w.phase).toBe('lost');
  });
});

describe('Migration day', () => {
  it('without backups the migration loses the game', () => {
    const { scenario, w } = setup('migration-day');
    play(scenario, w);
    expect(w.phase).toBe('lost');
    expect(w.tick).toBe(30);
  });

  it('backups then a restore wins', () => {
    const { scenario, w } = setup('migration-day');
    stage(w, { type: 'backups', id: id(w, 'orders-db') });
    submitPlan(w);
    play(scenario, w, (w) => {
      if (byName(w, 'orders-db')?.dataLost) restoreBackup(w, id(w, 'orders-db'));
    });
    expect(w.phase).toBe('won');
  });
});

describe('Black Friday', () => {
  it('scaling alone breaks the budget', () => {
    const { scenario, w } = setup('black-friday');
    play(scenario, w, (w) => {
      const s = byName(w, 'storefront');
      const need = Math.ceil(w.trafficRps / 100);
      if (s && s.replicas < need && !w.staged.length) {
        stage(w, { type: 'scale', id: s.id, replicas: need });
        submitPlan(w);
      }
    });
    expect(w.phase).toBe('lost');
  });

  it('a CDN plus a few replicas, scaled down after the peak, wins', () => {
    const { scenario, w } = setup('black-friday');
    const cdn = fromPalette(scenario.palette[0], w);
    stage(w, { type: 'create', service: cdn });
    stage(w, { type: 'connect', from: id(w, 'storefront'), to: cdn.id, variable: 'ORIGIN_URL' });
    stage(w, { type: 'scale', id: id(w, 'storefront'), replicas: 3 });
    submitPlan(w);
    play(scenario, w, (w) => {
      if (w.tick === 128) {
        stage(w, { type: 'scale', id: id(w, 'storefront'), replicas: 2 });
        submitPlan(w);
      }
    });
    expect(w.phase).toBe('won');
    expect(monthlyCost(w)).toBeLessThanOrEqual(6000);
  });
});

describe('The slow leak', () => {
  it('crashes from memory and loses if nothing is done', () => {
    const { scenario, w } = setup('slow-leak');
    play(scenario, w);
    expect(w.phase).toBe('lost');
    expect(byName(w, 'api')?.logs.some((l) => l.message.startsWith('OOMKilled'))).toBe(true);
  });

  it('deploying the fixed build wins', () => {
    const { scenario, w } = setup('slow-leak');
    stage(w, { type: 'deploy', id: id(w, 'api'), version: 'v2.4.1' });
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
  });

  it('rolling back also wins', () => {
    const { scenario, w } = setup('slow-leak');
    rollback(w, id(w, 'api'));
    play(scenario, w);
    expect(w.phase).toBe('won');
  });
});

describe('Trim the bill', () => {
  it('right-sizing and deleting the unused service wins', () => {
    const { scenario, w } = setup('trim-the-bill');
    stage(w, { type: 'delete', id: id(w, 'old-api') });
    stage(w, { type: 'memory', id: id(w, 'api'), memoryMb: 512 });
    stage(w, { type: 'scale', id: id(w, 'api'), replicas: 2 });
    stage(w, { type: 'memory', id: id(w, 'worker'), memoryMb: 512 });
    stage(w, { type: 'scale', id: id(w, 'worker'), replicas: 1 });
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
  });

  it('cutting the API to one replica overloads it', () => {
    const { scenario, w } = setup('trim-the-bill');
    stage(w, { type: 'scale', id: id(w, 'api'), replicas: 1 });
    stage(w, { type: 'memory', id: id(w, 'api'), memoryMb: 512 });
    submitPlan(w);
    for (let i = 0; i < 10; i++) step(w, scenario);
    expect(byName(w, 'api')?.errorRate).toBeGreaterThan(0.05);
  });
});

describe('Friday, 5 PM deploy', () => {
  it('rollback plus approvals plus rejecting the retry earns three stars', () => {
    const { scenario, w } = setup('friday-deploy');
    play(scenario, w, (w) => {
      const api = byName(w, 'api');
      if (api && api.version === 'v3.3.0' && api.busyTicks === 0) {
        rollback(w, api.id);
        setProtected(w, true);
      }
      if (w.incoming) rejectIncoming(w);
      if (api && !api.logsRead && api.logs.some((l) => l.level === 'error')) api.logsRead = true;
    });
    expect(w.phase).toBe('won');
  });

  it('without approvals CI ships the bad build twice', () => {
    const { scenario, w } = setup('friday-deploy');
    play(scenario, w, (w) => {
      const api = byName(w, 'api');
      if (api && api.badVersions.includes(api.version) && api.busyTicks === 0 && w.tick < 50)
        rollback(w, api.id);
    });
    expect(w.phase).toBe('lost');
  });
});

describe('Too many clients', () => {
  it('the pooler fixes it', () => {
    const { scenario, w } = setup('too-many-clients');
    play(scenario, w, (w) => {
      if (w.tick === 20) {
        stage(w, { type: 'pooler', id: id(w, 'postgres') });
        submitPlan(w);
      }
    });
    expect(w.phase).toBe('won');
  });

  it('doing nothing loses', () => {
    const { scenario, w } = setup('too-many-clients');
    play(scenario, w);
    expect(w.phase).toBe('lost');
  });
});

describe('Disk full at 3 AM', () => {
  it('fills the disk if nothing is done', () => {
    const { scenario, w } = setup('disk-full');
    play(scenario, w);
    expect(w.phase).toBe('lost');
  });

  it('growing the volume to 40 GB wins', () => {
    const { scenario, w } = setup('disk-full');
    stage(w, { type: 'disk', id: id(w, 'postgres'), diskGb: 40 });
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
  });
});

describe('Region down', () => {
  it('a standby and moving the API wins', () => {
    const { scenario, w } = setup('region-down');
    stage(w, { type: 'standby', id: id(w, 'postgres'), region: 'ams' });
    stage(w, { type: 'region', id: id(w, 'api'), region: 'ams' });
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
    expect(w.practices).toContain('standby');
  });

  it('doing nothing loses', () => {
    const { scenario, w } = setup('region-down');
    play(scenario, w);
    expect(w.phase).toBe('lost');
  });
});

describe('The 2 AM cascade', () => {
  it('can be won with good triage', () => {
    const { scenario, w } = setup('cascade');
    play(scenario, w, (w) => {
      const api = byName(w, 'api');
      const pg = byName(w, 'postgres');
      if (api && api.version === 'v5.1.0' && api.busyTicks === 0) rollback(w, api.id);
      if (w.tick === 46 && api && pg) {
        stage(w, { type: 'pooler', id: pg.id });
        stage(w, { type: 'scale', id: api.id, replicas: 5 });
        submitPlan(w);
      }
      for (const s of w.services) if (s.secretLeaked) rotateSecret(w, s.id);
      if (w.incoming) rejectIncoming(w);
      if (w.tick === 100 && pg) {
        stage(w, { type: 'disk', id: pg.id, diskGb: 50 });
        submitPlan(w);
      }
    });
    expect(w.phase).toBe('won');
  });

  it('doing nothing loses', () => {
    const { scenario, w } = setup('cascade');
    play(scenario, w);
    expect(w.phase).toBe('lost');
  });
});

describe('Full stack on a budget', () => {
  it('the cheaper providers fit the budget', () => {
    const { scenario, w } = setup('full-stack');
    const pick = (provider: string, kind: string) =>
      fromPalette(
        scenario.palette.find((p) => p.provider === provider && p.kind === kind)!,
        w
      );
    const front = pick('vercel', 'static');
    stage(w, { type: 'create', service: front });
    const api = pick('railway', 'web');
    stage(w, { type: 'create', service: api });
    const worker = pick('railway', 'worker');
    stage(w, { type: 'create', service: worker });
    const pg = pick('neon', 'postgres');
    stage(w, { type: 'create', service: pg });
    const redis = pick('upstash', 'redis');
    stage(w, { type: 'create', service: redis });
    const bucket = pick('cloudflare', 'bucket');
    stage(w, { type: 'create', service: bucket });
    stage(w, { type: 'connect', from: api.id, to: front.id, variable: 'API_URL' });
    stage(w, { type: 'connect', from: pg.id, to: api.id, variable: 'DATABASE_URL' });
    stage(w, { type: 'connect', from: redis.id, to: api.id, variable: 'REDIS_URL' });
    stage(w, { type: 'connect', from: redis.id, to: worker.id, variable: 'REDIS_URL' });
    submitPlan(w);
    play(scenario, w);
    expect(w.phase).toBe('won');
  });
});

describe('Protected environments', () => {
  it('hold the player Plan for an approver', () => {
    const { scenario, w } = setup('lock-the-door');
    setProtected(w, true);
    stage(w, { type: 'backups', id: id(w, 'main-db') });
    submitPlan(w);
    expect(w.awaitingApproval).not.toBeNull();
    for (let i = 0; i < 3; i++) step(w, scenario);
    expect(w.awaitingApproval).toBeNull();
    expect(byName(w, 'main-db')?.backups).toBe(true);
  });
});
