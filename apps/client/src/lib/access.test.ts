import { describe, expect, it } from 'vitest';
import { effectiveRole } from './access';
import type { Grant } from './data/types';

const g = (
  id: string,
  principalId: string,
  role: Grant['role'],
  type: Grant['scope']['type'],
  scopeId: string
): Grant => ({
  id,
  principalId,
  role,
  scope: { type, id: scopeId, name: scopeId }
});

const chain = { organization: 'o', workspace: 'w', project: 'p', environment: 'e' };

describe('effectiveRole', () => {
  it('is null without a grant on the chain', () => {
    expect(effectiveRole([g('1', 'a', 'admin', 'project', 'other')], 'a', chain)).toBeNull();
    expect(effectiveRole([g('1', 'b', 'admin', 'organization', 'o')], 'a', chain)).toBeNull();
  });

  it('inherits from above', () => {
    const r = effectiveRole([g('1', 'a', 'viewer', 'organization', 'o')], 'a', chain);
    expect(r?.role).toBe('viewer');
    expect(r?.from).toBe('organization');
  });

  it('takes the highest role on the chain, wherever it sits', () => {
    const grants = [
      g('1', 'a', 'admin', 'workspace', 'w'),
      g('2', 'a', 'developer', 'environment', 'e'),
      g('3', 'a', 'owner', 'project', 'elsewhere')
    ];
    const r = effectiveRole(grants, 'a', chain);
    expect(r?.role).toBe('admin');
    expect(r?.from).toBe('workspace');
  });

  it('ignores scopes below the one asked about', () => {
    const r = effectiveRole([g('1', 'a', 'admin', 'environment', 'e')], 'a', {
      organization: 'o',
      workspace: 'w',
      project: 'p'
    });
    expect(r).toBeNull();
  });
});
