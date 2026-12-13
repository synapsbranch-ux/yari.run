import type { RoleDefinition } from './model';

// The four built-in roles. Same permissions as internal/authz/authz.go (viewerPerms,
// developerPerms, adminPerms, ownerPerms); roles.test.ts keeps the two in sync.
const viewer = [
  'organization.read',
  'workspace.read',
  'project.read',
  'environment.read',
  'service.read',
  'plan.read',
  'logs.read',
  'agent.read'
];
const developer = [
  'service.write',
  'plan.create',
  'connection.use',
  'agent.run',
  'plan.apply',
  'secret.read'
];
const admin = [
  'plan.approve',
  'connection.manage',
  'member.manage',
  'environment.manage',
  'audit.read',
  'agent.manage'
];

export const builtinRoles: RoleDefinition[] = [
  { role: 'viewer', summary: 'Read everything, change nothing.', permissions: viewer },
  {
    role: 'developer',
    summary:
      'Edit services, propose and apply plans, run the agent. Applying to a protected environment needs approval.',
    permissions: [...viewer, ...developer]
  },
  {
    role: 'admin',
    summary: 'Approve plans, manage connections, members and environments, read the audit log.',
    permissions: [...viewer, ...developer, ...admin]
  },
  {
    role: 'owner',
    summary: 'Everything, including organization settings.',
    permissions: [...viewer, ...developer, ...admin, 'organization.manage']
  }
];
