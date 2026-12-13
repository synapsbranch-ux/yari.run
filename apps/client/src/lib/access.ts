import type { Grant, Role, ScopeType } from './data/types';

export const ROLE_ORDER: Role[] = ['viewer', 'developer', 'admin', 'owner'];

/** The scopes above and including a resource, from the Organization down. */
export interface ScopeChain {
  organization: string;
  workspace?: string;
  project?: string;
  environment?: string;
}

export interface EffectiveRole {
  role: Role;
  /** Where the winning grant sits. */
  from: ScopeType;
  grant: Grant;
}

/**
 * The role a principal holds on a scope: the highest of its grants on the scope or any scope
 * above it. Mirrors the server rule in internal/authz; the server stays the authority.
 */
export function effectiveRole(
  grants: Grant[],
  principalId: string,
  chain: ScopeChain
): EffectiveRole | null {
  const ids: Record<ScopeType, string | undefined> = {
    organization: chain.organization,
    workspace: chain.workspace,
    project: chain.project,
    environment: chain.environment
  };
  let best: EffectiveRole | null = null;
  for (const g of grants) {
    if (g.principalId !== principalId || !ids[g.scope.type] || ids[g.scope.type] !== g.scope.id)
      continue;
    if (!best || ROLE_ORDER.indexOf(g.role) > ROLE_ORDER.indexOf(best.role)) {
      best = { role: g.role, from: g.scope.type, grant: g };
    }
  }
  return best;
}
