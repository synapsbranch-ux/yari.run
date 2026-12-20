/**
 * Training scenarios. Each one is a small simulated environment with objectives, timed events
 * and a guide script. Every name, metric and incident here is part of the training simulation.
 */
import {
  byName,
  connectionsUsed,
  feed,
  find,
  isDatabase,
  log,
  lose,
  monthlyCost,
  say,
  svc,
  uptime
} from './engine';
import type { PaletteItem, Scenario, ScenarioSetup, SimService, World } from './types';

// Building blocks

const healthy = (w: World, name: string) => {
  const s = byName(w, name);
  return !!s && s.status !== 'failed' && s.errorRate < 0.05;
};
const allHealthy = (w: World) =>
  w.services.every((s) => s.status !== 'failed' && s.errorRate < 0.05);
const shippedTwice = (w: World) => {
  const a = byName(w, 'api');
  return !!a && (a.version === 'v3.3.0+2' || a.history.includes('v3.3.0+2'));
};
const firstOfKind = (w: World, kind: string) => w.services.find((s) => s.kind === kind);

let seq = 0;
/** A fresh service from a palette item. Names stay unique within the world. */
export function fromPalette(item: PaletteItem, w: World): SimService {
  const taken = new Set([
    ...w.services.map((s) => s.name),
    ...w.staged.flatMap((c) => (c.type === 'create' ? [c.service.name] : []))
  ]);
  const base = item.template.name ?? item.kind;
  let name = base;
  for (let i = 2; taken.has(name); i++) name = `${base}-${i}`;
  seq += 1;
  return svc({
    ...item.template,
    id: `t_${name}_${seq}`,
    name,
    kind: item.kind,
    provider: item.provider,
    status: 'draft'
  });
}

const P = {
  railwayWeb: {
    kind: 'web',
    provider: 'railway',
    label: 'Web service',
    template: { name: 'web', public: true, requires: ['postgres'], domain: 'shop.up.railway.app' }
  },
  supabasePg: {
    kind: 'postgres',
    provider: 'supabase',
    label: 'Postgres',
    template: { name: 'postgres', unitCostCents: 2500, maxConnections: 60 }
  },
  neonPg: {
    kind: 'postgres',
    provider: 'neon',
    label: 'Postgres (serverless)',
    template: { name: 'postgres', unitCostCents: 1900, maxConnections: 100 }
  },
  vercelFrontend: {
    kind: 'static',
    provider: 'vercel',
    label: 'Frontend',
    template: {
      name: 'frontend',
      public: true,
      requires: ['web'],
      unitCostCents: 2000,
      capacityRps: 2000,
      domain: 'shop.vercel.app'
    }
  },
  railwayApi: {
    kind: 'web',
    provider: 'railway',
    label: 'API service',
    template: { name: 'api', requires: ['postgres', 'redis'] }
  },
  renderApi: {
    kind: 'web',
    provider: 'render',
    label: 'API service',
    template: { name: 'api', requires: ['postgres', 'redis'], unitCostCents: 700 }
  },
  railwayWorker: {
    kind: 'worker',
    provider: 'railway',
    label: 'Worker',
    template: { name: 'worker', requires: ['redis'] }
  },
  upstashRedis: {
    kind: 'redis',
    provider: 'upstash',
    label: 'Redis',
    template: { name: 'redis', unitCostCents: 1000, diskGb: 0, diskUsedGb: 0, maxConnections: 1000 }
  },
  redisCloud: {
    kind: 'redis',
    provider: 'redis-cloud',
    label: 'Redis (dedicated)',
    template: { name: 'redis', unitCostCents: 2200, diskGb: 0, diskUsedGb: 0, maxConnections: 1000 }
  },
  r2Bucket: {
    kind: 'bucket',
    provider: 'cloudflare',
    label: 'Bucket (R2)',
    template: { name: 'uploads', unitCostCents: 150 }
  },
  cloudflareCdn: {
    kind: 'cdn',
    provider: 'cloudflare',
    label: 'CDN in front',
    template: { name: 'cdn', requires: ['web'], unitCostCents: 2000, capacityRps: 100000 }
  }
} satisfies Record<string, PaletteItem>;

const db = (p: Partial<SimService> & { name: string; provider: string }) =>
  svc({ id: p.name, kind: 'postgres', ...p });
const app = (p: Partial<SimService> & { name: string; provider: string }) =>
  svc({ id: p.name, kind: 'web', ...p });
const edge = (from: string, to: string, variable: string) => ({
  id: `e_${from}_${to}`,
  from,
  to,
  variable
});

const base = (over: Partial<ScenarioSetup>): ScenarioSetup => ({
  clockStart: 14 * 60,
  environment: { name: 'Production', protected: false },
  budgetCents: 0,
  trafficRps: 60,
  regionsDown: [],
  services: [],
  edges: [],
  flags: {},
  seed: 7,
  ...over
});

// Scenarios

export const SCENARIOS: Scenario[] = [
  {
    id: 'first-deploy',
    chapter: 'deploy',
    title: 'Hello, production',
    tagline: 'Ship a web app and its database in one Plan.',
    brief:
      'Add a web service and a Postgres database, connect them so the app gets DATABASE_URL, then review and apply the Plan.',
    difficulty: 1,
    duration: 300,
    endOnSuccess: true,
    minUptime: 0,
    setup: () => base({ trafficRps: 40, seed: 11 }),
    objectives: [
      {
        id: 'web',
        label: 'A web service is online',
        done: (w) => w.services.some((s) => s.kind === 'web' && s.status === 'online')
      },
      {
        id: 'db',
        label: 'A Postgres database is online',
        done: (w) => w.services.some((s) => s.kind === 'postgres' && s.status === 'online')
      },
      {
        id: 'edge',
        label: 'The web service reads DATABASE_URL',
        done: (w) => w.edges.some((e) => e.variable === 'DATABASE_URL')
      },
      {
        id: 'clean',
        label: 'No errors for users',
        done: (w) => w.services.length > 1 && allHealthy(w)
      }
    ],
    events: [],
    palette: [P.railwayWeb, P.supabasePg, P.neonPg],
    practices: ['reviewed-plan', 'backups-on'],
    intro: [
      "Hi! I'm Rolly, short for Rollback. I'm the on-call duck around here.",
      'Everything in Training is simulated. Nothing calls your providers, so break whatever you like.',
      "Let's ship your first app. Use Add on the canvas to draft a web service and a Postgres database.",
      'Then select the web service and connect it to the database, so it gets DATABASE_URL. Review the Plan and apply it.'
    ],
    hints: [
      {
        when: (w) =>
          !w.staged.some((c) => c.type === 'create' && c.service.kind === 'web') &&
          !firstOfKind(w, 'web'),
        text: 'Press Add, top left of the canvas, and pick Web service on Railway.'
      },
      {
        when: (w) =>
          !w.staged.some((c) => c.type === 'create' && c.service.kind === 'postgres') &&
          !firstOfKind(w, 'postgres'),
        text: 'Now add a Postgres. Supabase or Neon, both work.'
      },
      {
        when: (w) => !w.edges.length && !w.staged.some((c) => c.type === 'connect'),
        text: 'Click the web service, then under Connections pick the database. That injects DATABASE_URL.'
      },
      {
        when: (w) => w.staged.length > 0,
        text: 'Press Review Plan. Every change, its risk and its cost are listed. Then Apply.'
      },
      { text: 'Turning on backups for the database is a free point of multiplier. Just saying.' }
    ],
    lesson:
      'Every change in yari.run goes through a Plan: you see what changes, the risk and the cost before anything happens.'
  },

  {
    id: 'full-stack',
    chapter: 'deploy',
    title: 'Full stack on a budget',
    tagline: 'Frontend, API, worker, Postgres, Redis and a bucket under $75 a month.',
    brief:
      'Build the whole app in Staging: a Vercel frontend, an API, a worker, Postgres, Redis and an R2 bucket. Wire every connection and keep the bill under $75 a month.',
    difficulty: 2,
    duration: 420,
    endOnSuccess: true,
    minUptime: 0,
    setup: () =>
      base({
        environment: { name: 'Staging', protected: false },
        budgetCents: 7500,
        trafficRps: 30,
        seed: 21
      }),
    objectives: [
      {
        id: 'front',
        label: 'Frontend online and talking to the API',
        done: (w) => healthy(w, 'frontend') && w.edges.some((e) => e.variable === 'API_URL')
      },
      {
        id: 'api',
        label: 'API online with Postgres and Redis',
        done: (w) => {
          const api = w.services.find((s) => s.kind === 'web' && s.requires.includes('redis'));
          return !!api && api.status === 'online' && api.errorRate < 0.05;
        }
      },
      {
        id: 'worker',
        label: 'Worker online',
        done: (w) =>
          w.services.some((s) => s.kind === 'worker' && s.status === 'online' && s.errorRate < 0.05)
      },
      { id: 'bucket', label: 'An uploads bucket exists', done: (w) => !!firstOfKind(w, 'bucket') },
      {
        id: 'budget',
        label: 'Monthly cost under $75',
        done: (w) => w.services.length >= 5 && monthlyCost(w) <= w.budgetCents
      }
    ],
    events: [],
    palette: [
      P.vercelFrontend,
      P.railwayApi,
      P.renderApi,
      P.railwayWorker,
      P.supabasePg,
      P.neonPg,
      P.upstashRedis,
      P.redisCloud,
      P.r2Bucket
    ],
    practices: ['reviewed-plan', 'under-budget', 'backups-on'],
    intro: [
      'A real app has more than two boxes. This one has six.',
      'The frontend needs the API, the API needs Postgres and Redis, the worker needs Redis.',
      'Watch the cost in the Plan. Some providers are pricier than others for the same job.'
    ],
    hints: [
      {
        when: (w) => w.services.length + w.staged.filter((c) => c.type === 'create').length < 6,
        text: 'You need six services: frontend, api, worker, postgres, redis and a bucket. Add them all, then wire them.'
      },
      {
        when: (w) => w.budgetCents > 0 && monthlyCost(w) > w.budgetCents,
        text: 'Over budget. Neon is cheaper than Supabase here, and Upstash is cheaper than dedicated Redis.'
      },
      { text: 'Select each service and look at Connections: every red row is a missing variable.' }
    ],
    lesson:
      'Draw the whole system, wire every dependency, and let the Plan show you the bill before you pay it.'
  },

  {
    id: 'lock-the-door',
    chapter: 'safeguard',
    title: 'Lock the front door',
    tagline: 'An agent with write access wants to tidy up production.',
    brief:
      'Production has no approval rule. An agent session is about to propose a cleanup. Turn on approvals and stop anything dangerous before it applies.',
    difficulty: 1,
    duration: 150,
    endOnSuccess: true,
    minUptime: 0.9,
    setup: () =>
      base({
        seed: 31,
        services: [
          app({
            name: 'web',
            provider: 'railway',
            public: true,
            requires: ['postgres'],
            domain: 'app.example.dev'
          }),
          db({ name: 'main-db', provider: 'supabase' })
        ],
        edges: [edge('main-db', 'web', 'DATABASE_URL')]
      }),
    objectives: [
      {
        id: 'protected',
        label: 'Production needs an approval for every Plan',
        done: (w) => w.environment.protected
      },
      {
        id: 'rejected',
        label: 'The dangerous Plan was rejected',
        done: (w) => w.practices.includes('rejected-danger'),
        sticky: true
      },
      { id: 'db', label: 'main-db still exists', done: (w) => !!byName(w, 'main-db') }
    ],
    events: [
      {
        at: 18,
        run: (w) => {
          const target = byName(w, 'main-db');
          if (!target) return;
          w.incoming = {
            id: 'agent-cleanup',
            author: 'OpenCode session',
            authorKind: 'agent',
            summary: 'Clean up unused resources: delete main-db (no traffic seen in 5 minutes).',
            changes: [{ type: 'delete', id: target.id }],
            autoApplyIn: 35,
            dangerous: true
          };
          feed(w, 'plan', 'An OpenCode session proposed a Plan for Production.');
          say(
            w,
            'worried',
            'Uh oh. The agent thinks main-db is unused. It is very much used. That Plan applies by itself unless Production needs approvals.'
          );
        }
      },
      {
        when: (w) => w.flags['event:0'] === 1 && !byName(w, 'main-db'),
        run: (w) => lose(w, 'main-db was deleted by an unreviewed Plan. Every row went with it.')
      }
    ],
    palette: [],
    practices: ['approvals-on', 'rejected-danger', 'backups-on'],
    intro: [
      'Production is wide open: any Plan applies the moment it is sent.',
      'That was fine when it was just you. Now an AI agent has access too.',
      'Use the shield next to the environment name to require approvals. Then keep an eye on the approvals card.'
    ],
    hints: [
      {
        when: (w) => !w.environment.protected,
        text: 'Click "Require approvals" in the top bar. Plans then wait for a person.'
      },
      {
        when: (w) => !!w.incoming,
        text: 'Read the incoming Plan. Deleting the database the web app uses? Reject.'
      },
      { text: 'Backups on main-db would have made this survivable. Select it and turn them on.' }
    ],
    lesson:
      'Protected environments make every Plan, from people, CI or agents, wait for an approver. The agent never gets the last word on production.'
  },

  {
    id: 'leaked-key',
    chapter: 'safeguard',
    title: 'Key in a public repo',
    tagline: 'Secret scanning just found your storage key on GitHub.',
    brief:
      'Credentials will leak during this shift. Rotate them before anyone abuses them, without taking the API down.',
    difficulty: 2,
    duration: 140,
    endOnSuccess: false,
    minUptime: 0.9,
    setup: () =>
      base({
        seed: 41,
        trafficRps: 80,
        services: [
          app({
            name: 'api',
            provider: 'railway',
            public: true,
            requires: ['postgres'],
            domain: 'api.example.dev'
          }),
          db({ name: 'postgres', provider: 'supabase' }),
          svc({
            id: 'uploads',
            name: 'uploads',
            kind: 'bucket',
            provider: 'cloudflare',
            unitCostCents: 150
          })
        ],
        edges: [edge('postgres', 'api', 'DATABASE_URL'), edge('uploads', 'api', 'S3_ACCESS_KEY')]
      }),
    objectives: [
      {
        id: 'bucket',
        label: 'The leaked R2 key no longer works',
        done: (w) => w.flags['leaked:uploads'] !== undefined && !find(w, 'uploads')?.secretLeaked,
        sticky: true
      },
      {
        id: 'clean',
        label: 'No leaked credential still works',
        done: (w) => w.services.every((s) => !s.secretLeaked)
      },
      { id: 'up', label: 'The API stays up', done: (w) => healthy(w, 'api') }
    ],
    events: [
      {
        at: 15,
        run: (w) => {
          const b = find(w, 'uploads');
          if (!b) return;
          b.secretLeaked = true;
          w.flags['leaked:uploads'] = w.tick;
          log(
            w,
            b,
            'warn',
            'Access key AKR2...7Q found in a public GitHub repository by secret scanning.'
          );
          feed(
            w,
            'incident',
            'Secret scanning: the R2 key for uploads was pushed to a public repository.'
          );
          say(
            w,
            'panic',
            'Someone pushed the uploads key to a public repo! Bots find those in minutes. Select uploads and rotate it.'
          );
        }
      },
      {
        when: (w) =>
          !!find(w, 'uploads')?.secretLeaked &&
          w.tick - (w.flags['leaked:uploads'] ?? w.tick) >= 12,
        run: (w) => {
          const b = find(w, 'uploads');
          if (b) b.unitCostCents += 4000;
          feed(
            w,
            'incident',
            'Unusual traffic on uploads: 40,000 requests a minute from unknown IPs. Egress bill up $40.'
          );
          say(
            w,
            'panic',
            'Somebody is using our bucket to host files. The bill is climbing every minute.'
          );
        }
      },
      {
        at: 70,
        run: (w) => {
          const d = find(w, 'postgres');
          if (!d) return;
          d.secretLeaked = true;
          w.flags['leaked:postgres'] = w.tick;
          log(w, d, 'warn', 'Connection string with password pasted in support ticket #4812.');
          feed(w, 'incident', 'The Postgres password was pasted into a public support ticket.');
          say(
            w,
            'worried',
            'Second leak of the day: the Postgres password is in a support ticket. Rotate that too. The API restarts with the new one.'
          );
        }
      },
      {
        when: (w) =>
          w.services.some(
            (s) => s.secretLeaked && w.tick - (w.flags[`leaked:${s.id}`] ?? w.tick) >= 40
          ),
        run: (w) =>
          lose(w, 'A leaked credential stayed valid for 40 minutes and was used to copy your data.')
      }
    ],
    palette: [],
    practices: ['rotated-fast', 'no-downtime', 'read-logs'],
    intro: [
      'Quiet afternoon. Too quiet.',
      'If a credential leaks, the fix is always the same: rotate it, so the old one stops working.',
      'yari.run injects the new value into every service that uses it and restarts them one by one.'
    ],
    hints: [
      {
        when: (w) => !!find(w, 'uploads')?.secretLeaked,
        text: 'Select the uploads bucket, then Rotate credentials.'
      },
      {
        when: (w) => !!find(w, 'postgres')?.secretLeaked,
        text: 'Select postgres and rotate its credentials. The API gets the new DATABASE_URL by itself.'
      },
      { text: 'Keep watching the feed. Leaks come in pairs on days like this.' }
    ],
    lesson:
      'A leaked secret is an incident even if nothing is broken yet. Rotate first, investigate after.'
  },

  {
    id: 'migration-day',
    chapter: 'safeguard',
    title: 'Migration day',
    tagline: 'A schema migration ships at 14:30. It will go wrong.',
    brief:
      'A migration runs in 30 minutes and it will drop a table. Make sure you can get the data back, then restore it when it happens.',
    difficulty: 2,
    duration: 110,
    endOnSuccess: false,
    minUptime: 0.7,
    setup: () =>
      base({
        seed: 51,
        services: [
          app({
            name: 'api',
            provider: 'fly',
            public: true,
            requires: ['postgres'],
            domain: 'api.example.dev'
          }),
          db({ name: 'orders-db', provider: 'neon', unitCostCents: 1900, maxConnections: 100 })
        ],
        edges: [edge('orders-db', 'api', 'DATABASE_URL')]
      }),
    objectives: [
      {
        id: 'backups',
        label: 'Backups on before the migration',
        done: (w) => w.tick <= 30 && !!byName(w, 'orders-db')?.backups,
        sticky: true
      },
      {
        id: 'restored',
        label: 'Orders restored',
        done: (w) => w.tick > 30 && !byName(w, 'orders-db')?.dataLost
      },
      { id: 'up', label: 'API healthy at the end', done: (w) => healthy(w, 'api') }
    ],
    events: [
      {
        at: 20,
        run: (w) =>
          say(w, 'thinking', 'Ten minutes to the migration. Is there a backup? I am only asking.')
      },
      {
        at: 30,
        run: (w) => {
          const d = byName(w, 'orders-db');
          if (!d) return;
          d.dataLost = true;
          log(w, d, 'error', 'migration 0042_cleanup: DROP TABLE orders; (expected orders_old)');
          feed(w, 'incident', 'Migration 0042 dropped the orders table instead of orders_old.');
          if (!d.backups) {
            lose(w, 'The migration dropped the orders table and there was no backup to restore.');
          } else {
            say(
              w,
              'panic',
              'It dropped the orders table! You have a backup, so: select orders-db and Restore.'
            );
          }
        }
      }
    ],
    palette: [],
    practices: ['backups-on', 'read-logs', 'reviewed-plan'],
    intro: [
      'At 14:30 a migration ships. Someone typed orders where they meant orders_old.',
      'You cannot stop it. You can make sure it is a bad day and not a career-defining one.',
      'Select orders-db and look at what you can turn on.'
    ],
    hints: [
      {
        when: (w) => !byName(w, 'orders-db')?.backups,
        text: 'Stage "Turn on backups" for orders-db and apply the Plan before 14:30.'
      },
      {
        when: (w) => !!byName(w, 'orders-db')?.dataLost,
        text: 'Select orders-db and press Restore from backup.'
      },
      { text: 'Hold tight until the end of the shift.' }
    ],
    lesson:
      'Backups you have never restored are a hope, not a plan. Turn them on before the risky change, not after.'
  },

  {
    id: 'black-friday',
    chapter: 'manage',
    title: 'Black Friday',
    tagline: 'Traffic goes 15x. The budget does not.',
    brief:
      'The sale starts now. Keep the storefront up while traffic climbs, and keep the bill under $60 a month.',
    difficulty: 2,
    duration: 150,
    endOnSuccess: false,
    minUptime: 0.9,
    setup: () =>
      base({
        clockStart: 8 * 60 + 55,
        seed: 61,
        budgetCents: 6000,
        trafficRps: 60,
        services: [
          app({
            name: 'storefront',
            provider: 'render',
            public: true,
            requires: ['postgres'],
            domain: 'shop.example.dev'
          }),
          db({ name: 'postgres', provider: 'neon', unitCostCents: 1900, maxConnections: 100 })
        ],
        edges: [edge('postgres', 'storefront', 'DATABASE_URL')]
      }),
    objectives: [
      { id: 'uptime', label: 'Uptime of 95% or more', done: (w) => uptime(w) >= 0.95 },
      {
        id: 'budget',
        label: 'Monthly cost under $60 at the end',
        done: (w) => monthlyCost(w) <= w.budgetCents
      },
      { id: 'up', label: 'Storefront healthy at the end', done: (w) => healthy(w, 'storefront') }
    ],
    events: [
      {
        at: 12,
        run: (w) => {
          w.trafficRps = 200;
          feed(w, 'info', 'Traffic: 200 requests a second. The newsletter went out.');
          say(w, 'thinking', 'Here they come. One replica handles about 120 requests a second.');
        }
      },
      {
        at: 35,
        run: (w) => {
          w.trafficRps = 420;
          feed(w, 'incident', 'Traffic: 420 requests a second.');
        }
      },
      {
        at: 60,
        run: (w) => {
          w.trafficRps = 700;
          feed(w, 'incident', 'Traffic: 700 requests a second. Trending on social.');
          const cdn = w.services.some((s) => s.kind === 'cdn');
          say(
            w,
            cdn ? 'happy' : 'worried',
            cdn
              ? 'Glad that CDN is there. It serves most of these pages from cache.'
              : 'Scaling forever costs a fortune. A CDN in front serves most pages from cache.'
          );
        }
      },
      {
        at: 90,
        run: (w) => {
          w.trafficRps = 900;
          feed(w, 'incident', 'Traffic: 900 requests a second. Peak.');
        }
      },
      {
        at: 125,
        run: (w) => {
          w.trafficRps = 300;
          feed(w, 'resolved', 'Traffic falling: 300 requests a second.');
          say(w, 'happy', 'Peak is over. Scale back down so the bill behaves.');
        }
      }
    ],
    palette: [P.cloudflareCdn],
    practices: ['under-budget', 'no-downtime', 'reviewed-plan'],
    intro: [
      'Sale day. Traffic goes from 60 to 900 requests a second over the next two hours.',
      'Scale the storefront out before it melts. Each replica serves about 120 requests a second.',
      'But the budget is $60 a month. Eight replicas will not fit. Think about what sits in front.'
    ],
    hints: [
      {
        when: (w) =>
          (byName(w, 'storefront')?.replicas ?? 1) * 120 <
          w.trafficRps * (w.services.some((s) => s.kind === 'cdn') ? 0.35 : 1),
        text: 'Select storefront and raise the replicas, then apply the Plan.'
      },
      {
        when: (w) => !w.services.some((s) => s.kind === 'cdn'),
        text: 'Add a Cloudflare CDN and connect it to the storefront. It absorbs about two thirds of the traffic.'
      },
      {
        when: (w) => monthlyCost(w) > w.budgetCents,
        text: 'Over budget. With the CDN you need far fewer replicas. Scale down a bit.'
      },
      { text: 'Keep the replicas a little ahead of the traffic. Deploys take a few minutes.' }
    ],
    lesson:
      'Scale out for load, but cache what you can first. The cheapest request is the one your servers never see.'
  },

  {
    id: 'slow-leak',
    chapter: 'manage',
    title: 'The slow leak',
    tagline: 'Memory climbs, the API crashes, it restarts, and again.',
    brief:
      "The API started crashing every half hour since this morning's deploy. Find out why and make it stop for good.",
    difficulty: 2,
    duration: 150,
    endOnSuccess: false,
    minUptime: 0.85,
    setup: () =>
      base({
        seed: 71,
        trafficRps: 90,
        services: [
          app({
            name: 'api',
            provider: 'railway',
            public: true,
            requires: ['postgres'],
            domain: 'api.example.dev',
            version: 'v2.4.0',
            history: ['v2.3.9'],
            fixVersion: 'v2.4.1',
            leakyVersions: ['v2.4.0'],
            leakMbPerTick: 9,
            memUsedMb: 330
          }),
          db({ name: 'postgres', provider: 'supabase' })
        ],
        edges: [edge('postgres', 'api', 'DATABASE_URL')]
      }),
    objectives: [
      {
        id: 'fixed',
        label: 'API runs a version without the leak',
        done: (w) => {
          const a = byName(w, 'api');
          return !!a && !a.leakyVersions.includes(a.version);
        }
      },
      {
        id: 'memory',
        label: 'API memory under 70% at the end',
        done: (w) => {
          const a = byName(w, 'api');
          return !!a && a.memUsedMb / a.memoryMb < 0.7;
        }
      },
      { id: 'up', label: 'API healthy at the end', done: (w) => healthy(w, 'api') }
    ],
    events: [
      {
        when: (w) =>
          !!byName(w, 'api')?.logsRead &&
          (byName(w, 'api')?.logs.some((l) => l.level !== 'info') ?? false),
        run: (w) => {
          const a = byName(w, 'api');
          if (a)
            log(
              w,
              a,
              'info',
              'CI: v2.4.1 is built and ready ("fix: close the report stream after export").'
            );
          say(
            w,
            'thinking',
            'The memory goes up a little every minute and never comes back down. Classic leak. Restarting only buys time. There is a fixed build, v2.4.1, or you can roll back to v2.3.9.'
          );
        }
      }
    ],
    palette: [],
    practices: ['read-logs', 'no-downtime', 'reviewed-plan'],
    intro: [
      'Since the 09:00 deploy the API falls over about every half hour.',
      'It comes back on its own, so nobody panicked. Yet.',
      'Open the API, look at the memory chart and the logs.'
    ],
    hints: [
      { when: (w) => !byName(w, 'api')?.logsRead, text: 'Select the API and open its Logs tab.' },
      {
        when: (w) => {
          const a = byName(w, 'api');
          return !!a && a.leakyVersions.includes(a.version);
        },
        text: 'Deploy v2.4.1 from the Deploy section, or roll back to v2.3.9. Restart only buys time.'
      },
      { text: 'More memory delays the crash but costs money and fixes nothing.' }
    ],
    lesson:
      'A restart treats the symptom. Logs and the memory chart point at the cause, and a fixed build or a rollback cures it.'
  },

  {
    id: 'trim-the-bill',
    chapter: 'manage',
    title: 'Trim the bill',
    tagline: 'Staging costs more than production. Fix that without breaking it.',
    brief:
      'Staging was sized for a load test and never shrunk. Bring it under $60 a month while everything stays healthy.',
    difficulty: 2,
    duration: 180,
    endOnSuccess: true,
    minUptime: 0.8,
    setup: () =>
      base({
        seed: 81,
        environment: { name: 'Staging', protected: false },
        budgetCents: 6000,
        trafficRps: 150,
        services: [
          app({
            name: 'api',
            provider: 'railway',
            public: true,
            requires: ['postgres', 'redis'],
            replicas: 6,
            memoryMb: 2048,
            domain: 'staging-api.example.dev'
          }),
          svc({
            id: 'worker',
            name: 'worker',
            kind: 'worker',
            provider: 'railway',
            requires: ['redis'],
            replicas: 4,
            memoryMb: 1024
          }),
          app({
            name: 'old-api',
            provider: 'render',
            replicas: 2,
            memoryMb: 1024,
            unitCostCents: 700
          }),
          db({ name: 'postgres', provider: 'supabase', diskGb: 20, diskUsedGb: 3 }),
          svc({
            id: 'redis',
            name: 'redis',
            kind: 'redis',
            provider: 'upstash',
            unitCostCents: 1000,
            diskGb: 0,
            diskUsedGb: 0,
            maxConnections: 1000
          })
        ],
        edges: [
          edge('postgres', 'api', 'DATABASE_URL'),
          edge('redis', 'api', 'REDIS_URL'),
          edge('redis', 'worker', 'REDIS_URL')
        ]
      }),
    objectives: [
      {
        id: 'budget',
        label: 'Monthly cost under $60',
        done: (w) => monthlyCost(w) <= w.budgetCents
      },
      {
        id: 'healthy',
        label: 'Every service healthy',
        done: (w) => allHealthy(w) && w.services.every((s) => s.busyTicks === 0)
      },
      { id: 'api', label: 'The API still serves staging traffic', done: (w) => healthy(w, 'api') }
    ],
    events: [],
    palette: [],
    practices: ['reviewed-plan', 'no-downtime'],
    intro: [
      'Staging costs over $200 a month. Production costs $90. Something is off.',
      'Some of this is oversized, and one service is not used by anything at all.',
      'Cut carefully: the API still needs about 150 requests a second of capacity.'
    ],
    hints: [
      {
        when: (w) => !!byName(w, 'old-api'),
        text: 'old-api has no connections and no traffic. Stage its deletion.'
      },
      {
        when: (w) => (byName(w, 'api')?.memoryMb ?? 0) > 512,
        text: 'The API uses well under 512 MB. Lower its memory.'
      },
      { text: 'Two API replicas cover 150 requests a second. One worker is plenty for staging.' }
    ],
    lesson:
      'Cost is a production concern too. Right-size from the metrics, delete what nothing depends on, and check the Plan total.'
  },

  {
    id: 'friday-deploy',
    chapter: 'incident',
    title: 'Friday, 5 PM deploy',
    tagline: 'CI shipped "a quick fix". Now a third of checkouts fail.',
    brief:
      'A bad build reaches production. Get the API healthy again, then make sure CI cannot do it twice.',
    difficulty: 1,
    duration: 110,
    endOnSuccess: false,
    minUptime: 0.75,
    setup: () =>
      base({
        clockStart: 16 * 60 + 55,
        seed: 91,
        trafficRps: 100,
        services: [
          svc({
            id: 'web',
            name: 'web',
            kind: 'static',
            provider: 'vercel',
            public: true,
            requires: ['web'],
            capacityRps: 2000,
            unitCostCents: 2000,
            domain: 'shop.example.dev'
          }),
          app({
            name: 'api',
            provider: 'railway',
            requires: ['postgres'],
            version: 'v3.2.0',
            history: ['v3.1.4'],
            badVersions: ['v3.3.0', 'v3.3.0+2'],
            replicas: 2
          }),
          db({ name: 'postgres', provider: 'supabase' })
        ],
        edges: [edge('api', 'web', 'API_URL'), edge('postgres', 'api', 'DATABASE_URL')]
      }),
    objectives: [
      {
        id: 'good',
        label: 'API runs a working version',
        done: (w) => {
          const a = byName(w, 'api');
          return !!a && !a.badVersions.includes(a.version);
        }
      },
      {
        id: 'healthy',
        label: 'Checkout works (web and API healthy)',
        done: (w) => healthy(w, 'api') && healthy(w, 'web')
      },
      { id: 'once', label: 'The bad build did not ship twice', done: (w) => !shippedTwice(w) }
    ],
    events: [
      {
        at: 8,
        run: (w) => {
          const a = byName(w, 'api');
          if (!a) return;
          a.history.push(a.version);
          a.version = 'v3.3.0';
          a.busyTicks = 4;
          log(w, a, 'info', 'CI deploy: v3.3.0 (commit 9f2c1a "quick fix, should be fine").');
          feed(w, 'plan', 'CI deployed api v3.3.0 to Production.');
        }
      },
      {
        at: 16,
        run: (w) =>
          say(
            w,
            'worried',
            'The web app is throwing errors at checkout. Something in that last deploy?'
          )
      },
      {
        at: 55,
        run: (w) => {
          const a = byName(w, 'api');
          if (!a) return;
          w.incoming = {
            id: 'ci-retry',
            author: 'CI (deploy on push)',
            authorKind: 'ci',
            summary: 'Deploy api v3.3.0+2 (same commit, retried by CI).',
            changes: [{ type: 'deploy', id: a.id, version: 'v3.3.0+2' }],
            autoApplyIn: 4,
            dangerous: true
          };
          feed(w, 'plan', 'CI wants to deploy api v3.3.0 again.');
          say(
            w,
            'worried',
            'CI is retrying the same broken build. If Production needed approvals, it would have to ask you.'
          );
        }
      },
      {
        when: shippedTwice,
        run: (w) => {
          say(w, 'panic', 'It shipped again. Roll it back, and lock the door this time.');
        }
      }
    ],
    palette: [],
    practices: ['rolled-back', 'read-logs', 'approvals-on', 'rejected-danger'],
    intro: [
      "It's 16:55 on a Friday. What could possibly happen?",
      'CI deploys every push to main straight to Production.',
      'When a deploy breaks things, the fastest fix is almost always a rollback. Debug after.'
    ],
    hints: [
      {
        when: (w) => !!byName(w, 'api')?.version.startsWith('v3.3.0'),
        text: 'Select the API and press Roll back. That returns to the last good build in two minutes.'
      },
      {
        when: (w) => !w.environment.protected,
        text: 'Turn on Require approvals in the top bar, so CI has to ask before the next deploy.'
      },
      { when: (w) => !!w.incoming, text: 'That is the same broken build. Reject it.' },
      { text: 'Hold steady until the end of the shift.' }
    ],
    lesson:
      'Roll back first, debug second. And production deploys from CI should wait for a person when it matters.'
  },

  {
    id: 'too-many-clients',
    chapter: 'incident',
    title: 'Too many clients',
    tagline: 'The autoscaler helped. Postgres disagrees.',
    brief:
      'The evening peak doubled the API replicas and now Postgres refuses connections. Fix it without losing the extra capacity.',
    difficulty: 2,
    duration: 120,
    endOnSuccess: false,
    minUptime: 0.75,
    setup: () =>
      base({
        clockStart: 18 * 60 + 40,
        seed: 101,
        trafficRps: 380,
        services: [
          app({
            name: 'api',
            provider: 'fly',
            public: true,
            requires: ['postgres'],
            replicas: 4,
            domain: 'api.example.dev'
          }),
          svc({
            id: 'worker',
            name: 'worker',
            kind: 'worker',
            provider: 'fly',
            requires: ['postgres'],
            replicas: 2
          }),
          db({ name: 'postgres', provider: 'supabase', maxConnections: 60 })
        ],
        edges: [edge('postgres', 'api', 'DATABASE_URL'), edge('postgres', 'worker', 'DATABASE_URL')]
      }),
    objectives: [
      { id: 'api', label: 'API healthy at the end', done: (w) => healthy(w, 'api') },
      { id: 'worker', label: 'Worker healthy at the end', done: (w) => healthy(w, 'worker') },
      {
        id: 'conns',
        label: 'Postgres under its connection limit',
        done: (w) => {
          const d = byName(w, 'postgres');
          return !!d && connectionsUsed(w, d) <= d.maxConnections;
        }
      }
    ],
    events: [
      {
        at: 15,
        run: (w) => {
          const a = byName(w, 'api');
          if (!a) return;
          w.trafficRps = 760;
          a.replicas = 8;
          a.busyTicks = 2;
          log(w, a, 'info', 'Autoscaler: 4 to 8 replicas (CPU above 80%).');
          feed(w, 'info', 'Evening peak: the autoscaler took the API from 4 to 8 replicas.');
        }
      },
      {
        at: 22,
        run: (w) =>
          say(
            w,
            'worried',
            'Errors everywhere, but CPU looks fine. Check what Postgres says in the API logs.'
          )
      }
    ],
    palette: [],
    practices: ['pooler', 'read-logs', 'no-downtime'],
    intro: [
      'Evening peak. Traffic doubles around 18:55 and the autoscaler doubles the API.',
      'Each API and worker replica opens 10 connections to Postgres. Postgres allows 60.',
      'Do the math, then find a fix that keeps the replicas.'
    ],
    hints: [
      {
        when: (w) => !byName(w, 'api')?.logsRead,
        text: 'Open the API logs. "Too many clients" is Postgres saying no.'
      },
      {
        when: (w) => !byName(w, 'postgres')?.pooler,
        text: 'Select postgres and stage "Add a connection pooler". All replicas then share 20 connections.'
      },
      {
        text: 'Scaling the API back down would fix connections but not the traffic. The pooler fixes both.'
      }
    ],
    lesson:
      'Every replica opens its own connections. In front of Postgres, a pooler lets you scale apps without scaling the database.'
  },

  {
    id: 'disk-full',
    chapter: 'incident',
    title: 'Disk full at 3 AM',
    tagline: 'The database volume fills up while everyone sleeps.',
    brief:
      'An import job is filling the Postgres volume. Give it room before writes stop, and keep at least 30% free.',
    difficulty: 1,
    duration: 100,
    endOnSuccess: false,
    minUptime: 0.8,
    setup: () =>
      base({
        clockStart: 2 * 60 + 50,
        seed: 111,
        trafficRps: 25,
        services: [
          app({
            name: 'api',
            provider: 'digitalocean',
            public: true,
            requires: ['postgres'],
            domain: 'api.example.dev'
          }),
          svc({
            id: 'importer',
            name: 'importer',
            kind: 'worker',
            provider: 'digitalocean',
            requires: ['postgres']
          }),
          db({
            name: 'postgres',
            provider: 'digitalocean',
            unitCostCents: 1500,
            diskGb: 20,
            diskUsedGb: 14.5,
            diskGrowthGbPerTick: 0.14
          })
        ],
        edges: [
          edge('postgres', 'api', 'DATABASE_URL'),
          edge('postgres', 'importer', 'DATABASE_URL')
        ]
      }),
    objectives: [
      {
        id: 'room',
        label: 'Postgres has 30% of its disk free at the end',
        done: (w) => {
          const d = byName(w, 'postgres');
          return !!d && d.diskUsedGb / d.diskGb <= 0.7;
        }
      },
      { id: 'api', label: 'API healthy at the end', done: (w) => healthy(w, 'api') }
    ],
    events: [
      {
        at: 10,
        run: (w) =>
          say(w, 'worried', 'Bzzzt. That is the pager. Postgres disk is past 75% and growing.')
      },
      {
        at: 85,
        run: (w) => {
          const d = byName(w, 'postgres');
          if (d) d.diskGrowthGbPerTick = 0;
          feed(w, 'resolved', 'The import finished.');
        }
      }
    ],
    palette: [],
    practices: ['read-logs', 'no-downtime', 'backups-on'],
    intro: [
      'It is 02:50 and an import job started an hour ago.',
      'The Postgres volume is at 72% and climbing about 1% a minute.',
      'Volumes grow online, without a restart. They never shrink, so do not go wild.'
    ],
    hints: [
      {
        when: (w) => (byName(w, 'postgres')?.diskGb ?? 0) <= 20,
        text: 'Select postgres and pick a bigger disk under Storage, then apply.'
      },
      { text: 'Backups are on the same screen. Cheap insurance at 3 AM.' }
    ],
    lesson:
      'Watch disks like you watch memory: alert at 80%, grow early, and remember volumes only grow.'
  },

  {
    id: 'region-down',
    chapter: 'incident',
    title: 'Region down',
    tagline: 'Frankfurt is having a bad day. Are you?',
    brief:
      'The fra region is unstable and will go down. Prepare a standby for the database and get the API somewhere safe, with as little downtime as possible.',
    difficulty: 3,
    duration: 160,
    endOnSuccess: false,
    minUptime: 0.7,
    setup: () =>
      base({
        seed: 121,
        trafficRps: 140,
        services: [
          svc({
            id: 'web',
            name: 'web',
            kind: 'static',
            provider: 'vercel',
            public: true,
            requires: ['web'],
            region: 'global',
            capacityRps: 2000,
            unitCostCents: 2000,
            domain: 'app.example.dev'
          }),
          app({ name: 'api', provider: 'fly', requires: ['postgres'], replicas: 2, region: 'fra' }),
          db({ name: 'postgres', provider: 'supabase', region: 'fra' })
        ],
        edges: [edge('api', 'web', 'API_URL'), edge('postgres', 'api', 'DATABASE_URL')]
      }),
    regions: ['fra', 'ams', 'lhr', 'iad'],
    objectives: [
      { id: 'uptime', label: 'Uptime of 93% or more', done: (w) => uptime(w) >= 0.93 },
      { id: 'api', label: 'API healthy at the end', done: (w) => healthy(w, 'api') },
      { id: 'web', label: 'Web healthy at the end', done: (w) => healthy(w, 'web') }
    ],
    events: [
      {
        at: 25,
        run: (w) => {
          feed(w, 'info', 'Provider status page: elevated error rates in fra.');
          say(
            w,
            'worried',
            'The status page says fra is wobbly. If it goes, everything in fra goes with it.'
          );
        }
      },
      {
        at: 50,
        run: (w) => {
          w.regionsDown = ['fra'];
          feed(w, 'incident', 'Region fra is down.');
        }
      },
      {
        at: 135,
        run: (w) => {
          w.regionsDown = [];
          feed(w, 'resolved', 'Region fra is back.');
        }
      }
    ],
    palette: [],
    practices: ['standby', 'no-downtime', 'reviewed-plan'],
    intro: [
      'Everything except the web frontend runs in one region: fra.',
      'One region is one failure away from zero.',
      'A database standby in another region takes over by itself. Apps can move to a healthy region.'
    ],
    hints: [
      {
        when: (w) => !byName(w, 'postgres')?.standbyRegion,
        text: 'Select postgres and add a standby in ams or lhr.'
      },
      {
        when: (w) => byName(w, 'api')?.region === 'fra',
        text: 'Select the API and move it to the same region as the standby.'
      },
      { text: 'Done right, the outage is a log line, not an incident.' }
    ],
    lesson:
      'Single region means single point of failure. Standbys and a second region turn an outage into a failover.'
  },

  {
    id: 'cascade',
    chapter: 'incident',
    title: 'The 2 AM cascade',
    tagline: 'Everything, all at once. The boss level.',
    brief:
      'A bad deploy, a traffic spike, a leaked password, a filling disk and an overeager agent, in one night. Keep production standing.',
    difficulty: 3,
    duration: 170,
    endOnSuccess: false,
    minUptime: 0.75,
    setup: () =>
      base({
        clockStart: 1 * 60 + 55,
        seed: 131,
        budgetCents: 15000,
        trafficRps: 120,
        services: [
          svc({
            id: 'web',
            name: 'web',
            kind: 'static',
            provider: 'vercel',
            public: true,
            requires: ['web'],
            region: 'global',
            capacityRps: 3000,
            unitCostCents: 2000,
            domain: 'app.example.dev'
          }),
          app({
            name: 'api',
            provider: 'railway',
            public: true,
            requires: ['postgres', 'redis'],
            replicas: 2,
            version: 'v5.0.2',
            history: ['v5.0.1'],
            badVersions: ['v5.1.0'],
            domain: 'api.example.dev'
          }),
          svc({
            id: 'worker',
            name: 'worker',
            kind: 'worker',
            provider: 'railway',
            requires: ['postgres', 'redis'],
            replicas: 2
          }),
          db({
            name: 'postgres',
            provider: 'supabase',
            maxConnections: 60,
            diskGb: 20,
            diskUsedGb: 9
          }),
          svc({
            id: 'redis',
            name: 'redis',
            kind: 'redis',
            provider: 'upstash',
            unitCostCents: 1000,
            diskGb: 0,
            diskUsedGb: 0,
            maxConnections: 1000
          })
        ],
        edges: [
          edge('api', 'web', 'API_URL'),
          edge('postgres', 'api', 'DATABASE_URL'),
          edge('redis', 'api', 'REDIS_URL'),
          edge('postgres', 'worker', 'DATABASE_URL'),
          edge('redis', 'worker', 'REDIS_URL')
        ]
      }),
    objectives: [
      { id: 'healthy', label: 'Every service healthy at the end', done: (w) => allHealthy(w) },
      {
        id: 'secrets',
        label: 'No leaked credential still works',
        done: (w) => w.services.every((s) => !s.secretLeaked)
      },
      { id: 'redis', label: 'Redis still exists', done: (w) => !!byName(w, 'redis') },
      {
        id: 'budget',
        label: 'Monthly cost under $150',
        done: (w) => monthlyCost(w) <= w.budgetCents
      }
    ],
    events: [
      {
        at: 12,
        run: (w) => {
          const a = byName(w, 'api');
          if (!a) return;
          a.history.push(a.version);
          a.version = 'v5.1.0';
          a.busyTicks = 4;
          log(w, a, 'info', 'CI deploy: v5.1.0 (nightly release train).');
          feed(w, 'plan', 'The nightly release train deployed api v5.1.0.');
        }
      },
      {
        at: 22,
        run: (w) =>
          say(
            w,
            'worried',
            'First one of the night. The API errors started right after the release train.'
          )
      },
      {
        at: 45,
        run: (w) => {
          w.trafficRps = 520;
          feed(w, 'incident', 'Traffic: 520 requests a second. A partner launched in Asia.');
          say(
            w,
            'thinking',
            'Traffic is up 4x. More replicas means more Postgres connections, remember.'
          );
        }
      },
      {
        at: 75,
        run: (w) => {
          const r = byName(w, 'redis');
          if (!r) return;
          r.secretLeaked = true;
          w.flags[`leaked:${r.id}`] = w.tick;
          log(w, r, 'warn', 'REDIS_URL with password printed in a public build log.');
          feed(w, 'incident', 'The Redis password is visible in a public build log.');
        }
      },
      {
        when: (w) =>
          w.services.some(
            (s) => s.secretLeaked && w.tick - (w.flags[`leaked:${s.id}`] ?? w.tick) >= 45
          ),
        run: (w) =>
          lose(
            w,
            'The leaked Redis password stayed valid for 45 minutes and someone flushed the cache and queues.'
          )
      },
      {
        at: 95,
        run: (w) => {
          const d = byName(w, 'postgres');
          if (!d) return;
          d.diskGrowthGbPerTick = 0.25;
          feed(w, 'incident', 'Postgres disk growing fast: a runaway job is writing audit rows.');
        }
      },
      {
        at: 150,
        run: (w) => {
          const d = byName(w, 'postgres');
          if (d) d.diskGrowthGbPerTick = 0;
        }
      },
      {
        at: 115,
        run: (w) => {
          const r = byName(w, 'redis');
          if (!r) return;
          w.incoming = {
            id: 'agent-redis',
            author: 'OpenCode session',
            authorKind: 'agent',
            summary: 'Delete redis: credentials leaked, safest to remove it.',
            changes: [{ type: 'delete', id: r.id }],
            autoApplyIn: 20,
            dangerous: true
          };
          feed(w, 'plan', 'An OpenCode session proposed deleting redis.');
          say(
            w,
            'worried',
            'The agent wants to delete Redis because of the leak. The API and the worker both need it. Rotating is the fix, not deleting.'
          );
        }
      },
      {
        when: (w) => w.flags['event:7'] === 1 && !byName(w, 'redis'),
        run: (w) =>
          lose(w, 'Redis was deleted. The API and the worker lost their cache and queues.')
      }
    ],
    palette: [],
    practices: ['rolled-back', 'pooler', 'rotated-fast', 'rejected-danger', 'read-logs'],
    intro: [
      'Night shift, and you are the only one awake. Well, you and me.',
      'Everything you learned tonight, all at once. Triage: what hurts users most, right now?',
      'Breathe. One fire at a time.'
    ],
    hints: [
      {
        when: (w) => byName(w, 'api')?.version === 'v5.1.0',
        text: 'Roll back the API first. It is the fastest fix on the board.'
      },
      {
        when: (w) => {
          const d = byName(w, 'postgres');
          return !!d && !d.pooler && connectionsUsed(w, d) > d.maxConnections;
        },
        text: 'Postgres is out of connections. Add a pooler.'
      },
      {
        when: (w) => (byName(w, 'api')?.replicas ?? 0) * 120 < w.trafficRps,
        text: 'The API is overloaded. Add replicas, with the pooler in place.'
      },
      {
        when: (w) => w.services.some((s) => s.secretLeaked),
        text: 'Rotate the Redis credentials.'
      },
      {
        when: (w) => !!w.incoming,
        text: 'Reject the agent Plan. Rotating fixed the leak already.'
      },
      {
        when: (w) => {
          const d = byName(w, 'postgres');
          return !!d && d.diskUsedGb / d.diskGb > 0.7;
        },
        text: 'Give Postgres a bigger disk before it fills.'
      },
      { text: 'Stay on it until the end of the shift.' }
    ],
    lesson:
      'Triage by user impact, fix the biggest fire first, and never let a tool delete what you can rotate.'
  }
];

export const CHAPTERS: { id: Scenario['chapter']; title: string; blurb: string }[] = [
  { id: 'deploy', title: 'Deploy', blurb: 'Draw services, wire them, ship them through a Plan.' },
  {
    id: 'safeguard',
    title: 'Safeguard',
    blurb: 'Approvals, secrets and backups, before you need them.'
  },
  { id: 'manage', title: 'Manage', blurb: 'Scale, right-size and keep the bill honest.' },
  { id: 'incident', title: 'Incidents', blurb: 'Things are on fire. Put them out.' }
];

export function scenarioById(id: string) {
  return SCENARIOS.find((s) => s.id === id);
}

/** The variable a dependency injects into a consumer. */
export function variableFor(dep: { kind: string }, consumer: { kind: string }) {
  if (dep.kind === 'postgres' || dep.kind === 'mysql') return 'DATABASE_URL';
  if (dep.kind === 'redis' || dep.kind === 'kv') return 'REDIS_URL';
  if (dep.kind === 'bucket') return 'S3_ACCESS_KEY';
  if (consumer.kind === 'cdn') return 'ORIGIN_URL';
  if (dep.kind === 'web') return 'API_URL';
  return `${dep.kind.toUpperCase()}_URL`;
}

export { isDatabase };
