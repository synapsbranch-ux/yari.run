import * as pb from '@yari/api-client';
import { createClient, type YariClient } from '@yari/api-client';
import type { Role } from './model';
import { builtinRoles } from './roles';
import { session } from '../session.svelte';
import type {
  AgentSession,
  AgentStep,
  Harness,
  HarnessProtocol,
  AppNotification,
  ApiToken,
  AuditEvent,
  ChangeAction,
  Connection,
  DataSource,
  Environment,
  HierarchyContext,
  Member,
  NotificationKind,
  Organization,
  Plan,
  PlanChange,
  PlanStatus,
  PrincipalRef,
  Project,
  ProjectSummary,
  Risk,
  ScopeType,
  Service,
  ServiceStatus,
  SessionStatus,
  StepKind,
  StepLocation,
  Workspace
} from './types';

function mapConnection(c: pb.Connection): Connection {
  return {
    id: c.id,
    organizationId: c.organizationId,
    workspaceId: c.workspaceId,
    provider: c.provider,
    name: c.name,
    authMethod: c.authMethod,
    createdAt: iso(c.createdAt),
    rotatedAt: iso(c.rotatedAt)
  };
}

// Client

let cached: { url: string; client: YariClient } | undefined;

/** One client per API URL. Auth headers are read at call time, never stored. */
function api(): YariClient {
  if (!cached || cached.url !== session.apiUrl) {
    cached = { url: session.apiUrl, client: createClient(session.apiUrl, session.headers) };
  }
  return cached.client;
}

// Mapping helpers: protobuf shapes to view types.

function timestamp(value: string): { seconds: bigint; nanos: number } {
  const ms = new Date(value).getTime();
  if (Number.isNaN(ms)) throw new Error(`Not a valid time: ${value}`);
  return { seconds: BigInt(Math.floor(ms / 1000)), nanos: (ms % 1000) * 1e6 };
}

function iso(ts?: { seconds: bigint; nanos: number }): string {
  if (!ts) return new Date(0).toISOString();
  return new Date(Number(ts.seconds) * 1000 + Math.floor(ts.nanos / 1e6)).toISOString();
}

const planStatus: Record<number, PlanStatus> = {
  [pb.PlanStatus.DRAFT]: 'draft',
  [pb.PlanStatus.PENDING_APPROVAL]: 'pending_approval',
  [pb.PlanStatus.APPROVED]: 'approved',
  [pb.PlanStatus.APPLYING]: 'applying',
  [pb.PlanStatus.APPLIED]: 'applied',
  [pb.PlanStatus.FAILED]: 'failed',
  [pb.PlanStatus.CANCELLED]: 'cancelled'
};

const riskOut: Record<number, Risk> = {
  [pb.Risk.LOW]: 'low',
  [pb.Risk.MEDIUM]: 'medium',
  [pb.Risk.HIGH]: 'high'
};

const riskIn: Record<Risk, pb.Risk> = {
  low: pb.Risk.LOW,
  medium: pb.Risk.MEDIUM,
  high: pb.Risk.HIGH
};

const actionOut: Record<number, ChangeAction> = {
  [pb.ChangeAction.CREATE]: 'create',
  [pb.ChangeAction.UPDATE]: 'update',
  [pb.ChangeAction.DELETE]: 'delete',
  [pb.ChangeAction.NOOP]: 'noop'
};

const actionIn: Record<ChangeAction, pb.ChangeAction> = {
  create: pb.ChangeAction.CREATE,
  update: pb.ChangeAction.UPDATE,
  delete: pb.ChangeAction.DELETE,
  noop: pb.ChangeAction.NOOP
};

const notificationKind: Record<number, NotificationKind> = {
  [pb.NotificationKind.APPROVAL_REQUESTED]: 'approval_requested',
  [pb.NotificationKind.APPROVAL_RESOLVED]: 'approval_resolved',
  [pb.NotificationKind.PLAN_APPROVED]: 'plan_approved',
  [pb.NotificationKind.PLAN_CANCELLED]: 'plan_cancelled',
  [pb.NotificationKind.PLAN_APPLIED]: 'plan_applied',
  [pb.NotificationKind.PLAN_FAILED]: 'plan_failed',
  [pb.NotificationKind.SESSION_ENDED]: 'session_ended'
};

const sessionStatus: Record<number, SessionStatus> = {
  [pb.SessionStatus.QUEUED]: 'queued',
  [pb.SessionStatus.RUNNING]: 'running',
  [pb.SessionStatus.WAITING_APPROVAL]: 'waiting_approval',
  [pb.SessionStatus.SUCCEEDED]: 'succeeded',
  [pb.SessionStatus.FAILED]: 'failed',
  [pb.SessionStatus.STOPPED]: 'stopped'
};

const stepKind: Record<number, StepKind> = {
  [pb.StepKind.MESSAGE]: 'message',
  [pb.StepKind.ACTION]: 'action',
  [pb.StepKind.OBSERVATION]: 'observation',
  [pb.StepKind.ERROR]: 'error',
  [pb.StepKind.GUARDRAIL]: 'guardrail',
  [pb.StepKind.STATUS]: 'status'
};

const stepLocation: Record<number, StepLocation> = {
  [pb.StepLocation.SANDBOX]: 'sandbox',
  [pb.StepLocation.YARI]: 'yari',
  [pb.StepLocation.NONE]: 'none'
};

const scopeType: Record<number, ScopeType> = {
  [pb.ScopeType.ORGANIZATION]: 'organization',
  [pb.ScopeType.WORKSPACE]: 'workspace',
  [pb.ScopeType.PROJECT]: 'project',
  [pb.ScopeType.ENVIRONMENT]: 'environment'
};

function serviceStatus(raw: string, provider: string): ServiceStatus {
  const v = raw.toLowerCase();
  if (['online', 'running', 'healthy', 'active'].includes(v)) return 'online';
  if (['sleeping', 'idle', 'stopped', 'paused'].includes(v)) return 'sleeping';
  if (['deploying', 'building', 'applying', 'pending'].includes(v)) return 'deploying';
  if (['failed', 'error', 'crashed'].includes(v)) return 'failed';
  return provider ? 'online' : 'draft';
}

const mapOrg = (o: pb.Organization): Organization => ({ id: o.id, slug: o.slug, name: o.name });
const mapWorkspace = (w: pb.Workspace): Workspace => ({
  id: w.id,
  organizationId: w.organizationId,
  slug: w.slug,
  name: w.name
});
const mapProject = (p: pb.Project): Project => ({
  id: p.id,
  organizationId: p.organizationId,
  workspaceId: p.workspaceId,
  slug: p.slug,
  name: p.name
});
const mapEnv = (e: pb.Environment): Environment => ({
  id: e.id,
  organizationId: e.organizationId,
  projectId: e.projectId,
  slug: e.slug,
  name: e.name,
  protected: e.protected,
  requireSecondApprover: e.requireSecondApprover
});
const mapService = (s: pb.Service, environmentId: string): Service => ({
  id: s.id,
  environmentId,
  name: s.name,
  kind: s.kind,
  provider: s.provider,
  status: serviceStatus(s.status, s.provider)
});

function mapChange(c: pb.PlanChange): PlanChange {
  return {
    service: c.service,
    kind: c.after?.kind ?? '',
    provider: c.after?.provider ?? '',
    action: actionOut[c.action] ?? 'noop',
    risk: riskOut[c.risk] ?? 'low',
    costDeltaCents: Number(c.costDeltaCents),
    description: c.description
  };
}

const protocolToPb: Record<HarnessProtocol, pb.HarnessProtocol> = {
  openai: pb.HarnessProtocol.OPENAI,
  anthropic: pb.HarnessProtocol.ANTHROPIC,
  gemini: pb.HarnessProtocol.GEMINI
};

function mapHarness(h: pb.Harness): Harness {
  const protocol = (Object.entries(protocolToPb).find(([, v]) => v === h.protocol)?.[0] ??
    'openai') as HarnessProtocol;
  return {
    id: h.id,
    name: h.name,
    description: h.description,
    builtIn: h.builtIn,
    image: h.image,
    command: [...h.command],
    protocol,
    acceptsPrompt: h.acceptsPrompt
  };
}

function mapSession(s: pb.AgentSession, label: string): AgentSession {
  return {
    id: s.id,
    environmentId: s.environmentId,
    environmentLabel: label,
    goal: s.goal,
    harness: s.harness,
    harnessName: s.harnessName || s.runtime,
    model: s.model,
    status: sessionStatus[s.status] ?? 'queued',
    sandboxReady: !!s.sandboxId && !s.endedAt,
    startedBy: s.startedBy,
    budgetUsdMicros: Number(s.budgetUsdMicros),
    spendUsdMicros: Number(s.spendUsdMicros),
    startedAt: iso(s.startedAt ?? s.createdAt)
  };
}

function mapStep(s: pb.AgentStep): AgentStep {
  return {
    seq: s.seq,
    kind: stepKind[s.kind] ?? 'status',
    tool: s.tool || undefined,
    location: stepLocation[s.location] ?? 'none',
    summary: s.summary,
    planId: s.planId || undefined,
    at: iso(s.createdAt)
  };
}

// Hierarchy index: resolves ids to names for plans and sessions. Cached briefly.

interface HierarchyIndex {
  orgs: Organization[];
  workspaces: Workspace[];
  projects: Project[];
  environments: Environment[];
}

let indexCache: { at: number; value: Promise<HierarchyIndex> } | undefined;

function hierarchyIndex(): Promise<HierarchyIndex> {
  if (indexCache && Date.now() - indexCache.at < 20_000) return indexCache.value;
  const value = (async () => {
    const c = api();
    const orgs = (await c.hierarchy.listOrganizations({})).organizations.map(mapOrg);
    const workspaces = (
      await Promise.all(orgs.map((o) => c.hierarchy.listWorkspaces({ organizationId: o.id })))
    ).flatMap((r) => r.workspaces.map(mapWorkspace));
    const projects = (
      await Promise.all(workspaces.map((w) => c.hierarchy.listProjects({ workspaceId: w.id })))
    ).flatMap((r) => r.projects.map(mapProject));
    const environments = (
      await Promise.all(projects.map((p) => c.hierarchy.listEnvironments({ projectId: p.id })))
    ).flatMap((r) => r.environments.map(mapEnv));
    return { orgs, workspaces, projects, environments };
  })();
  indexCache = { at: Date.now(), value };
  value.catch(() => {
    if (indexCache?.value === value) indexCache = undefined;
  });
  return value;
}

/** A readable name for a grant or audit scope, from the hierarchy index. */
function scopeName(type: ScopeType, id: string, idx: HierarchyIndex): string {
  switch (type) {
    case 'organization':
      return idx.orgs.find((o) => o.id === id)?.name ?? id;
    case 'workspace':
      return idx.workspaces.find((w) => w.id === id)?.name ?? id;
    case 'project':
      return idx.projects.find((p) => p.id === id)?.name ?? id;
    case 'environment':
      return labelFor(id, idx);
    default:
      return id;
  }
}

// Principal names per Organization, cached briefly like the hierarchy index.
type PrincipalIndex = Map<string, Member>;
const principalCache = new Map<string, { at: number; value: Promise<Member[]> }>();

function orgPrincipals(organizationId: string): Promise<Member[]> {
  const hit = principalCache.get(organizationId);
  if (hit && Date.now() - hit.at < 20_000) return hit.value;
  const value = real.listMembers(organizationId);
  principalCache.set(organizationId, { at: Date.now(), value });
  value.catch(() => principalCache.delete(organizationId));
  return value;
}

async function principalIndex(organizationIds: string[]): Promise<PrincipalIndex> {
  const lists = await Promise.all(
    [...new Set(organizationIds.filter(Boolean))].map((id) =>
      orgPrincipals(id).catch(() => [] as Member[])
    )
  );
  return new Map(lists.flat().map((m) => [m.id, m]));
}

/** Audit targets are often hierarchy ids: show the name when the id is known. */
function targetName(target: string, idx: HierarchyIndex): string {
  return (
    idx.orgs.find((o) => o.id === target)?.name ??
    idx.workspaces.find((w) => w.id === target)?.name ??
    idx.projects.find((p) => p.id === target)?.name ??
    (idx.environments.some((e) => e.id === target) ? labelFor(target, idx) : target)
  );
}

function principal(id: string, people: PrincipalIndex, agentSession?: string): PrincipalRef {
  const m = people.get(id);
  if (m) return { id, name: m.name, kind: m.kind };
  if (agentSession) return { id, name: 'yari agent', kind: 'agent' };
  return { id, name: id ? id.slice(0, 8) : 'unknown', kind: 'human' };
}

function mapPlan(p: pb.Plan, idx: HierarchyIndex, people: PrincipalIndex): Plan {
  const env = idx.environments.find((e) => e.id === p.environmentId);
  const project = idx.projects.find((x) => x.id === env?.projectId);
  const workspace = idx.workspaces.find((w) => w.id === project?.workspaceId);
  const org = idx.orgs.find((o) => o.id === p.organizationId);
  const changes = p.changes.map(mapChange);
  return {
    id: p.id,
    organizationId: p.organizationId,
    organizationSlug: org?.slug ?? '',
    workspaceSlug: workspace?.slug ?? '',
    environmentId: p.environmentId,
    projectName: project?.name ?? 'Unknown project',
    projectSlug: project?.slug ?? '',
    environmentName: env?.name ?? 'Unknown environment',
    environmentSlug: env?.slug ?? '',
    environmentProtected: env?.protected ?? false,
    status: planStatus[p.status] ?? 'draft',
    proposedBy: principal(p.createdBy, people, p.agentSessionId),
    agentSessionId: p.agentSessionId || undefined,
    summary: changes.length === 1 ? changes[0].description : `${changes.length} changes`,
    changes,
    costDeltaCents: Number(p.costDeltaCents),
    risk: riskOut[p.risk] ?? 'low',
    approvedBy: p.approvedBy || undefined,
    createdAt: iso(p.createdAt)
  };
}

function bySlug<T extends { slug: string }>(items: T[], slug: string, what: string): T {
  return (
    items.find((i) => i.slug === slug) ??
    (() => {
      throw new Error(`${what} "${slug}" not found`);
    })()
  );
}

export const real: DataSource = {
  kind: 'api',

  async listOrganizations() {
    return (await api().hierarchy.listOrganizations({})).organizations.map(mapOrg);
  },
  async createOrganization(input) {
    const res = await api().hierarchy.createOrganization(input);
    indexCache = undefined;
    if (!res.organization) throw new Error('The API returned no organization');
    return mapOrg(res.organization);
  },
  async createWorkspace(input) {
    const res = await api().hierarchy.createWorkspace(input);
    indexCache = undefined;
    if (!res.workspace) throw new Error('The API returned no workspace');
    return mapWorkspace(res.workspace);
  },
  async createProject(input) {
    const res = await api().hierarchy.createProject(input);
    indexCache = undefined;
    if (!res.project) throw new Error('The API returned no project');
    return mapProject(res.project);
  },
  async createEnvironment(input) {
    const res = await api().hierarchy.createEnvironment(input);
    indexCache = undefined;
    if (!res.environment) throw new Error('The API returned no environment');
    return mapEnv(res.environment);
  },
  async listWorkspaces(organizationId) {
    return (await api().hierarchy.listWorkspaces({ organizationId })).workspaces.map(mapWorkspace);
  },
  async listProjects(workspaceId) {
    return (await api().hierarchy.listProjects({ workspaceId })).projects.map(mapProject);
  },
  async listProjectSummaries(organizationId): Promise<ProjectSummary[]> {
    const c = api();
    const workspaces = (await c.hierarchy.listWorkspaces({ organizationId })).workspaces.map(
      mapWorkspace
    );
    const perWorkspace = await Promise.all(
      workspaces.map(async (workspace) => {
        const projects = (await c.hierarchy.listProjects({ workspaceId: workspace.id })).projects;
        return Promise.all(
          projects.map(async (p): Promise<ProjectSummary> => {
            const envs = (await c.hierarchy.listEnvironments({ projectId: p.id })).environments;
            const env = envs.find((e) => e.slug === 'production') ?? envs[0];
            const services = env
              ? (await c.hierarchy.listServices({ environmentId: env.id })).services
              : [];
            return {
              project: mapProject(p),
              workspace,
              environment: env ? mapEnv(env) : null,
              environments: envs.map(mapEnv),
              services: services.map((s) => ({
                id: s.id,
                name: s.name,
                kind: s.kind,
                provider: s.provider,
                status: serviceStatus(s.status, s.provider)
              }))
            };
          })
        );
      })
    );
    return perWorkspace.flat();
  },
  async listEnvironments(projectId) {
    return (await api().hierarchy.listEnvironments({ projectId })).environments.map(mapEnv);
  },
  async resolveHierarchy({ org, ws, project, env }): Promise<HierarchyContext> {
    const c = api();
    const organizations = (await c.hierarchy.listOrganizations({})).organizations.map(mapOrg);
    const organization = bySlug(organizations, org, 'Organization');
    const workspaces = (
      await c.hierarchy.listWorkspaces({ organizationId: organization.id })
    ).workspaces.map(mapWorkspace);
    const workspace = bySlug(workspaces, ws, 'Workspace');
    const projects = (await c.hierarchy.listProjects({ workspaceId: workspace.id })).projects.map(
      mapProject
    );
    const proj = bySlug(projects, project, 'Project');
    const environments = (
      await c.hierarchy.listEnvironments({ projectId: proj.id })
    ).environments.map(mapEnv);
    const environment = bySlug(environments, env, 'Environment');
    return {
      organizations,
      organization,
      workspaces,
      workspace,
      projects,
      project: proj,
      environments,
      environment
    };
  },

  async listServices(environmentId) {
    const res = await api().hierarchy.listServices({ environmentId });
    return res.services.map((s) => mapService(s, environmentId));
  },
  // Edges, deployments, logs and metrics have no API before M2: the UI shows them as empty.
  async listEdges() {
    return [];
  },
  async getServiceDetail() {
    return { deployments: [], logs: [], metrics: [] };
  },

  async listCatalog() {
    const res = await api().catalog.listProviders({});
    return res.providers.map((p) => ({
      id: p.id,
      name: p.name,
      category: p.category,
      kinds: p.kinds,
      auth: p.authMethods,
      adapter: p.adapterFamily,
      status: p.status,
      docs: p.docsUrl
    }));
  },

  async listPendingApprovals() {
    const [res, idx] = await Promise.all([api().plan.listPendingApprovals({}), hierarchyIndex()]);
    const people = await principalIndex(res.plans.map((p) => p.organizationId));
    return res.plans.map((p) => mapPlan(p, idx, people));
  },
  async approvePlan(planId) {
    await api().plan.approvePlan({ planId });
    indexCache = undefined;
  },
  async rejectPlan(planId) {
    await api().plan.cancelPlan({ planId });
  },
  async getPlan(planId) {
    const [res, idx] = await Promise.all([api().plan.getPlan({ planId }), hierarchyIndex()]);
    if (!res.plan) return null;
    return mapPlan(res.plan, idx, await principalIndex([res.plan.organizationId]));
  },
  // Staged (not yet proposed) changes live in the client until they are submitted as a Plan.
  async getStagedPlan() {
    return null;
  },
  async submitPlan(environmentId, changes) {
    const c = api();
    const created = await c.plan.createPlan({
      environmentId,
      changes: changes.map((ch) => ({
        service: ch.service,
        action: actionIn[ch.action],
        risk: riskIn[ch.risk],
        costDeltaCents: BigInt(ch.costDeltaCents),
        description: ch.description,
        after: { name: ch.service, kind: ch.kind, provider: ch.provider }
      }))
    });
    const planId = created.plan?.id ?? '';
    const applied = await c.plan.applyPlan({ planId });
    const idx = await hierarchyIndex();
    const raw = applied.plan ?? created.plan!;
    const plan = mapPlan(raw, idx, await principalIndex([raw.organizationId]));
    return { plan, requiresApproval: applied.requiresApproval };
  },

  async listAuditEvents(organizationId, filter = {}, pageToken = '', pageSize = 100) {
    const [res, idx, people] = await Promise.all([
      api().audit.listAuditEvents({
        organizationId,
        pageSize,
        pageToken,
        actionPrefix: filter.actionPrefix ?? '',
        principalId: filter.principalId ?? '',
        principalKind: filter.principalKind ?? '',
        since: filter.since ? timestamp(filter.since) : undefined,
        until: filter.until ? timestamp(filter.until) : undefined
      }),
      hierarchyIndex(),
      principalIndex([organizationId])
    ]);
    const events = res.events.map((e): AuditEvent => ({
      id: Number(e.id),
      organizationId: e.organizationId,
      occurredAt: iso(e.occurredAt),
      principal: principal(e.principalId, people, e.agentSessionId),
      action: e.action,
      scope: {
        type: scopeType[e.scope?.type ?? 0] ?? 'organization',
        id: e.scope?.id ?? '',
        name: scopeName(scopeType[e.scope?.type ?? 0] ?? 'organization', e.scope?.id ?? '', idx)
      },
      target: targetName(e.target, idx),
      planId: e.planId || undefined,
      agentSessionId: e.agentSessionId || undefined
    }));
    return { events, nextPageToken: res.nextPageToken };
  },
  async listConnections(organizationId) {
    const res = await api().connection.listConnections({ organizationId });
    return res.connections.map(mapConnection);
  },
  async createConnection(input) {
    const res = await api().connection.createConnection(input);
    if (!res.connection) throw new Error('The API returned no connection');
    return mapConnection(res.connection);
  },
  async rotateConnection(connectionId, secret) {
    const res = await api().connection.rotateConnection({ connectionId, secret });
    if (!res.connection) throw new Error('The API returned no connection');
    return mapConnection(res.connection);
  },
  async deleteConnection(connectionId) {
    await api().connection.deleteConnection({ connectionId });
  },
  async listMembers(organizationId) {
    const res = await api().access.listPrincipals({ organizationId });
    const kind: Record<number, Member['kind']> = {
      [pb.PrincipalKind.HUMAN]: 'human',
      [pb.PrincipalKind.API_KEY]: 'api_key',
      [pb.PrincipalKind.CI]: 'ci',
      [pb.PrincipalKind.AGENT]: 'agent'
    };
    return res.principals.map((p): Member => ({
      id: p.id,
      name: p.displayName,
      email: p.email || undefined,
      kind: kind[p.kind] ?? 'human'
    }));
  },
  async listGrants(organizationId) {
    const [res, idx] = await Promise.all([
      api().access.listGrants({ organizationId }),
      hierarchyIndex()
    ]);
    const role: Record<number, Role> = {
      [pb.Role.VIEWER]: 'viewer',
      [pb.Role.DEVELOPER]: 'developer',
      [pb.Role.ADMIN]: 'admin',
      [pb.Role.OWNER]: 'owner'
    };
    return res.grants.map((g) => ({
      id: g.id,
      principalId: g.principalId,
      role: role[g.role] ?? 'viewer',
      scope: {
        type: scopeType[g.scope?.type ?? 0] ?? 'organization',
        id: g.scope?.id ?? '',
        name: scopeName(scopeType[g.scope?.type ?? 0] ?? 'organization', g.scope?.id ?? '', idx)
      }
    }));
  },
  async grantRole(principalId, role, scope) {
    const roleValue: Record<Role, pb.Role> = {
      viewer: pb.Role.VIEWER,
      developer: pb.Role.DEVELOPER,
      admin: pb.Role.ADMIN,
      owner: pb.Role.OWNER
    };
    const scopeValue: Record<ScopeType, pb.ScopeType> = {
      organization: pb.ScopeType.ORGANIZATION,
      workspace: pb.ScopeType.WORKSPACE,
      project: pb.ScopeType.PROJECT,
      environment: pb.ScopeType.ENVIRONMENT
    };
    await api().access.grantRole({
      principalId,
      role: roleValue[role],
      scope: { type: scopeValue[scope.type], id: scope.id }
    });
  },
  async revokeGrant(organizationId, grantId) {
    await api().access.revokeGrant({ organizationId, grantId });
  },
  async listApiTokens(organizationId) {
    const res = await api().identity.listApiTokens({ organizationId });
    return res.tokens.map((t): ApiToken => ({
      id: t.id,
      principalId: t.principalId,
      prefix: t.prefix,
      label: t.label,
      createdAt: iso(t.createdAt),
      expiresAt: iso(t.expiresAt),
      revokedAt: t.revokedAt ? iso(t.revokedAt) : undefined,
      lastUsedAt: t.lastUsedAt ? iso(t.lastUsedAt) : undefined
    }));
  },
  async createApiToken(input) {
    const res = await api().identity.createApiToken({
      organizationId: input.organizationId,
      principalId: input.principalId ?? '',
      label: input.label,
      ttlSeconds: BigInt(input.ttlSeconds)
    });
    return { id: res.tokenId, token: res.token, prefix: res.prefix, expiresAt: iso(res.expiresAt) };
  },
  async revokeApiToken(organizationId, tokenId) {
    await api().identity.revokeApiToken({ organizationId, tokenId });
  },
  async createServiceAccount(organizationId, displayName) {
    const res = await api().identity.createServiceAccount({ organizationId, displayName });
    return res.principalId;
  },
  async listRoles() {
    return builtinRoles;
  },
  async getUsage() {
    return { period: 'This month', totalCents: 0, rows: [] };
  },

  async listModels() {
    const res = await api().agent.listModels({});
    return res.models.map((m) => ({
      alias: m.alias,
      displayName: m.displayName,
      provider: m.provider
    }));
  },
  async listAgentSessions(environmentId) {
    const [res, idx] = await Promise.all([
      api().agent.listSessions({ environmentId: environmentId ?? '', pageSize: 50 }),
      hierarchyIndex()
    ]);
    return res.sessions.map((s) => mapSession(s, labelFor(s.environmentId, idx)));
  },
  async getAgentSession(sessionId) {
    const [res, idx] = await Promise.all([api().agent.getSession({ sessionId }), hierarchyIndex()]);
    const s = res.session;
    if (!s) throw new Error('Session not found');
    return mapSession(s, labelFor(s.environmentId, idx));
  },
  async startAgentSession(input) {
    const [res, idx] = await Promise.all([api().agent.startSession(input), hierarchyIndex()]);
    const s = res.session;
    if (!s) throw new Error('The API returned no session');
    return mapSession(s, labelFor(s.environmentId, idx));
  },
  async openTerminal(sessionId) {
    const res = await api().agent.openTerminal({ sessionId });
    const base = new URL(session.apiUrl);
    base.protocol = base.protocol === 'https:' ? 'wss:' : 'ws:';
    return new URL(res.path, base).toString();
  },
  async listHarnesses(orgId) {
    const res = await api().agent.listHarnesses({ organizationId: orgId });
    return { harnesses: res.harnesses.map(mapHarness), defaultHarness: res.defaultHarness };
  },
  async createHarness(input) {
    const res = await api().agent.createHarness({
      ...input,
      protocol: protocolToPb[input.protocol]
    });
    if (!res.harness) throw new Error('The harness was not returned');
    return mapHarness(res.harness);
  },
  async deleteHarness(harnessId) {
    await api().agent.deleteHarness({ harnessId });
  },
  async stopAgentSession(sessionId) {
    const [res, idx] = await Promise.all([
      api().agent.stopSession({ sessionId }),
      hierarchyIndex()
    ]);
    const s = res.session;
    if (!s) throw new Error('The API returned no session');
    return mapSession(s, labelFor(s.environmentId, idx));
  },
  async watchAgentSession(sessionId, handlers, signal) {
    try {
      const stream = api().agent.watchSession({ sessionId, afterSeq: 0 }, { signal });
      for await (const msg of stream) {
        if (msg.step) handlers.onStep(mapStep(msg.step));
        if (msg.status !== pb.SessionStatus.UNSPECIFIED) {
          const mapped = sessionStatus[msg.status];
          if (mapped) handlers.onStatus(mapped);
        }
      }
    } catch (err) {
      if (!signal.aborted) handlers.onError?.(err);
    }
  },
  async watchNotifications(organizationId, handlers, signal) {
    let cursor = 0n;
    let delay = 1000;
    while (!signal.aborted) {
      try {
        const stream = api().notification.watchNotifications(
          { organizationId, afterId: cursor },
          { signal }
        );
        for await (const msg of stream) {
          cursor = msg.cursor;
          if (!msg.notification) {
            delay = 1000;
            handlers.onConnected?.();
            continue;
          }
          const kind = notificationKind[msg.notification.kind];
          if (kind) handlers.onNotification(await mapNotification(msg.notification, kind));
        }
        // The server ended the stream (a deploy or restart): reconnect right away.
        if (!signal.aborted) handlers.onDisconnected?.(undefined);
        await sleep(1000, signal);
      } catch (err) {
        if (signal.aborted) return;
        handlers.onDisconnected?.(err);
        await sleep(delay, signal);
        delay = Math.min(delay * 2, 30_000);
      }
    }
  }
};

function sleep(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const t = setTimeout(resolve, ms);
    signal.addEventListener('abort', () => (clearTimeout(t), resolve()), { once: true });
  });
}

async function mapNotification(
  n: pb.Notification,
  kind: NotificationKind
): Promise<AppNotification> {
  // A plan may come from an environment created after the index was cached.
  let idx = await hierarchyIndex();
  if (n.environmentId && !idx.environments.some((e) => e.id === n.environmentId)) {
    indexCache = undefined;
    idx = await hierarchyIndex();
  }
  const people = await principalIndex([n.organizationId]);
  const env = idx.environments.find((e) => e.id === n.environmentId);
  const project = idx.projects.find((p) => p.id === env?.projectId);
  const workspace = idx.workspaces.find((w) => w.id === project?.workspaceId);
  const org = idx.orgs.find((o) => o.id === n.organizationId);
  return {
    id: n.id.toString(),
    kind,
    occurredAt: iso(n.occurredAt),
    organizationId: n.organizationId,
    environmentId: n.environmentId,
    where: env ? labelFor(env.id, idx) : 'an environment you cannot see',
    href:
      env && project && workspace && org
        ? `/o/${org.slug}/w/${workspace.slug}/p/${project.slug}/e/${env.slug}`
        : undefined,
    planId: n.planId || undefined,
    agentSessionId: n.agentSessionId || undefined,
    actor: n.actorId ? principal(n.actorId, people) : undefined,
    detail: n.detail || undefined
  };
}

function labelFor(environmentId: string, idx: HierarchyIndex): string {
  const env = idx.environments.find((e) => e.id === environmentId);
  const project = idx.projects.find((p) => p.id === env?.projectId);
  return env && project ? `${project.name} / ${env.name}` : environmentId;
}
