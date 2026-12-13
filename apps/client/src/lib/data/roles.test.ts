import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { builtinRoles } from './roles';

// Parses the permission lists of internal/authz/authz.go so the two never drift apart.
const goSource = readFileSync(
  fileURLToPath(new URL('../../../../../internal/authz/authz.go', import.meta.url)),
  'utf8'
);

function goConstants(): Record<string, string> {
  const out: Record<string, string> = {};
  for (const m of goSource.matchAll(/^\s*(\w+)\s+Permission = "([a-z.]+)"/gm)) out[m[1]] = m[2];
  return out;
}

function goList(name: string): string[] {
  const block = goSource.match(new RegExp(`var ${name} = \\[\\]Permission\\{([^}]*)\\}`));
  if (!block) throw new Error(`${name} not found in authz.go`);
  const consts = goConstants();
  return block[1]
    .replace(/\/\/.*$/gm, '')
    .split(/[\s,]+/)
    .filter(Boolean)
    .map((id) => consts[id] ?? `unknown:${id}`);
}

describe('builtinRoles', () => {
  it('matches the permissions of internal/authz', () => {
    const viewer = goList('viewerPerms');
    const developer = [...viewer, ...goList('developerPerms')];
    const admin = [...developer, ...goList('adminPerms')];
    const owner = [...admin, ...goList('ownerPerms')];
    const want = { viewer, developer, admin, owner };
    for (const r of builtinRoles) {
      expect([...r.permissions].sort()).toEqual([...want[r.role]].sort());
    }
    expect(builtinRoles.map((r) => r.role)).toEqual(['viewer', 'developer', 'admin', 'owner']);
  });
});
