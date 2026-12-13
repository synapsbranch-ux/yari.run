import { describe, expect, it } from 'vitest';
import { auditCsv, csvCell } from './audit-csv';
import type { AuditEvent } from './data/types';

describe('csvCell', () => {
  it('leaves plain values alone', () => {
    expect(csvCell('plan.apply')).toBe('plan.apply');
    expect(csvCell(42)).toBe('42');
    expect(csvCell(undefined)).toBe('');
  });

  it('quotes separators, quotes and line breaks', () => {
    expect(csvCell('a,b')).toBe('"a,b"');
    expect(csvCell('say "hi"')).toBe('"say ""hi"""');
    expect(csvCell('line\nbreak')).toBe('"line\nbreak"');
  });

  it('defuses spreadsheet formulas', () => {
    expect(csvCell('=HYPERLINK("x")')).toBe(`"'=HYPERLINK(""x"")"`);
    expect(csvCell('+1')).toBe("'+1");
    expect(csvCell('-2')).toBe("'-2");
    expect(csvCell('@cmd')).toBe("'@cmd");
  });
});

describe('auditCsv', () => {
  it('writes a header and one row per event', () => {
    const event: AuditEvent = {
      id: 7,
      organizationId: 'org',
      occurredAt: '2026-12-13T10:00:00.000Z',
      principal: { id: 'p1', name: 'Ada, Admin', kind: 'human' },
      action: 'plan.approve',
      scope: { type: 'environment', id: 'e1', name: 'shop / Production' },
      target: 'plan 184',
      planId: 'plan-184'
    };
    const lines = auditCsv([event]).split('\r\n');
    expect(lines[0]).toBe(
      'id,occurred_at,principal,principal_kind,principal_id,action,scope_type,scope,target,plan_id,agent_session_id'
    );
    expect(lines[1]).toBe(
      '7,2026-12-13T10:00:00.000Z,"Ada, Admin",human,p1,plan.approve,environment,shop / Production,plan 184,plan-184,'
    );
    expect(lines[2]).toBe('');
  });
});
