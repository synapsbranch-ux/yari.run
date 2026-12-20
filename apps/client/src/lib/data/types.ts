export type {
  AgentSession,
  AppNotification,
  ApiToken,
  CreatedApiToken,
  AgentStep,
  AuditEvent,
  ChangeAction,
  Connection,
  Deployment,
  Edge,
  Environment,
  Grant,
  Harness,
  HarnessProtocol,
  InjectedVariable,
  LogLine,
  Member,
  MetricSeries,
  ModelInfo,
  NotificationKind,
  Organization,
  Plan,
  PlanChange,
  PlanStatus,
  PrincipalKind,
  PrincipalRef,
  Project,
  ProviderInfo,
  Risk,
  Role,
  RoleDefinition,
  Scope,
  ScopeType,
  Service,
  ServiceDetail,
  ServiceStatus,
  SessionStatus,
  StepKind,
  StepLocation,
  UsageSummary,
  Workspace
} from './model';

import type {
  AgentSession,
  AppNotification,
  ApiToken,
  CreatedApiToken,
  AgentStep,
  AuditEvent,
  Connection,
  Edge,
  Environment,
  Grant,
  Harness,
  HarnessProtocol,
  Member,
  ModelInfo,
  Organization,
  Plan,
  PlanChange,
  PrincipalKind,
  Project,
  ProviderInfo,
  Role,
  RoleDefinition,
  ScopeType,
  Service,
  ServiceDetail,
  SessionStatus,
  UsageSummary,
  Workspace
} from './model';

/** Optional audit log filters. Times are ISO strings; until is exclusive. */
export interface AuditFilter {
  actionPrefix?: string;
  principalId?: string;
  principalKind?: PrincipalKind;
  since?: string;
  until?: string;
}

export interface AuditPage {
  events: AuditEvent[];
  /** Empty on the last page. */
  nextPageToken: string;
}

/** The path from the URL resolved to real records, plus the siblings for the breadcrumb menus. */
export interface HierarchyContext {
  organizations: Organization[];
  organization: Organization;
  workspaces: Workspace[];
  workspace: Workspace;
  projects: Project[];
  project: Project;
  environments: Environment[];
  environment: Environment;
}

/** A project card on the Organization home. */
export interface ProjectSummary {
  project: Project;
  workspace: Workspace;
  /** The environment the card reports on (production when it exists). */
  environment: Environment | null;
  /** Every environment of the project, for navigation. */
  environments: Environment[];
  services: { id: string; name: string; kind: string; provider: string; status: string }[];
}

export interface WatchHandlers {
  onStep: (step: AgentStep) => void;
  onStatus: (status: SessionStatus) => void;
  onError?: (error: unknown) => void;
}

export interface NotificationHandlers {
  onNotification: (n: AppNotification) => void;
  /** Called each time the stream is (re)connected. */
  onConnected?: () => void;
  /** Called when the stream drops; it reconnects on its own until the signal aborts. */
  onDisconnected?: (error: unknown) => void;
}

export interface StartSessionInput {
  environmentId: string;
  /** Optional first instruction, typed into the harness when it starts. */
  goal: string;
  model: string;
  harness: string;
}

export interface CreateHarnessInput {
  organizationId: string;
  name: string;
  image: string;
  command: string[];
  protocol: HarnessProtocol;
}

/**
 * Everything the UI needs from the backend, implemented over the Connect API in `real.ts`.
 * Components never import it directly, only `data` from index.ts.
 */
export interface DataSource {
  readonly kind: 'api';

  listOrganizations(): Promise<Organization[]>;
  createOrganization(input: { slug: string; name: string }): Promise<Organization>;
  createWorkspace(input: {
    organizationId: string;
    slug: string;
    name: string;
  }): Promise<Workspace>;
  createProject(input: { workspaceId: string; slug: string; name: string }): Promise<Project>;
  createEnvironment(input: {
    projectId: string;
    slug: string;
    name: string;
    protected: boolean;
  }): Promise<Environment>;
  listWorkspaces(organizationId: string): Promise<Workspace[]>;
  listProjects(workspaceId: string): Promise<Project[]>;
  /** Projects of every workspace of the organization, with a status summary. */
  listProjectSummaries(organizationId: string): Promise<ProjectSummary[]>;
  listEnvironments(projectId: string): Promise<Environment[]>;
  resolveHierarchy(slugs: {
    org: string;
    ws: string;
    project: string;
    env: string;
  }): Promise<HierarchyContext>;

  listServices(environmentId: string): Promise<Service[]>;
  listEdges(environmentId: string): Promise<Edge[]>;
  getServiceDetail(serviceId: string): Promise<ServiceDetail>;

  listCatalog(): Promise<ProviderInfo[]>;

  listPendingApprovals(): Promise<Plan[]>;
  approvePlan(planId: string): Promise<void>;
  /** Rejecting cancels the plan. */
  rejectPlan(planId: string): Promise<void>;
  getPlan(planId: string): Promise<Plan | null>;
  getStagedPlan(environmentId: string): Promise<Plan | null>;
  /** Creates a plan from the given changes and asks to apply it. Protected environments go to approval. */
  submitPlan(
    environmentId: string,
    changes: PlanChange[]
  ): Promise<{ plan: Plan; requiresApproval: boolean }>;

  /** One page of the audit log, newest first. Pass the previous page's token for the next one. */
  listAuditEvents(
    organizationId: string,
    filter?: AuditFilter,
    pageToken?: string,
    pageSize?: number
  ): Promise<AuditPage>;
  listMembers(organizationId: string): Promise<Member[]>;

  listConnections(organizationId: string): Promise<Connection[]>;
  /** The secret goes to the credential broker; it is never returned or stored by the client. */
  createConnection(input: {
    organizationId: string;
    workspaceId: string;
    provider: string;
    name: string;
    authMethod: string;
    secret: string;
  }): Promise<Connection>;
  rotateConnection(connectionId: string, secret: string): Promise<Connection>;
  deleteConnection(connectionId: string): Promise<void>;
  listGrants(organizationId: string): Promise<Grant[]>;
  grantRole(principalId: string, role: Role, scope: { type: ScopeType; id: string }): Promise<void>;
  revokeGrant(organizationId: string, grantId: string): Promise<void>;

  listApiTokens(organizationId: string): Promise<ApiToken[]>;
  createApiToken(input: {
    organizationId: string;
    principalId?: string;
    label: string;
    ttlSeconds: number;
  }): Promise<CreatedApiToken>;
  revokeApiToken(organizationId: string, tokenId: string): Promise<void>;
  /** Creates a CI account and returns its principal id. It has no access until granted a role. */
  createServiceAccount(organizationId: string, displayName: string): Promise<string>;
  listRoles(): Promise<RoleDefinition[]>;
  getUsage(organizationId: string): Promise<UsageSummary>;

  listModels(): Promise<ModelInfo[]>;
  listAgentSessions(environmentId?: string): Promise<AgentSession[]>;
  getAgentSession(sessionId: string): Promise<AgentSession>;
  startAgentSession(input: StartSessionInput): Promise<AgentSession>;
  /** A websocket URL to the session terminal, valid for a minute. */
  openTerminal(sessionId: string): Promise<string>;
  listHarnesses(orgId: string): Promise<{ harnesses: Harness[]; defaultHarness: string }>;
  createHarness(input: CreateHarnessInput): Promise<Harness>;
  deleteHarness(harnessId: string): Promise<void>;
  stopAgentSession(sessionId: string): Promise<AgentSession>;
  /** Streams the step log of a session until the signal aborts or the stream ends. */
  watchAgentSession(sessionId: string, handlers: WatchHandlers, signal: AbortSignal): Promise<void>;
  /**
   * Streams the signed-in person's notifications in one Organization until the signal aborts.
   * Reconnects with backoff and resumes where it left off.
   */
  watchNotifications(
    organizationId: string,
    handlers: NotificationHandlers,
    signal: AbortSignal
  ): Promise<void>;
}
