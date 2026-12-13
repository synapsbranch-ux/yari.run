import type { AuditEvent } from './data/types';

export const AUDIT_CSV_HEADER = [
  'id',
  'occurred_at',
  'principal',
  'principal_kind',
  'principal_id',
  'action',
  'scope_type',
  'scope',
  'target',
  'plan_id',
  'agent_session_id'
];

/**
 * One CSV cell. Quotes cells with separators, quotes or line breaks, and defuses cells a
 * spreadsheet would run as a formula (they start with =, +, -, @, a tab or a carriage return).
 */
export function csvCell(value: string | number | undefined): string {
  let s = value === undefined ? '' : String(value);
  if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`;
  return /[",\r\n]/.test(s) ? `"${s.replaceAll('"', '""')}"` : s;
}

/** The audit events as CSV, with a header row and CRLF line ends (RFC 4180). */
export function auditCsv(events: AuditEvent[]): string {
  const rows = events.map((e) =>
    [
      e.id,
      e.occurredAt,
      e.principal.name,
      e.principal.kind,
      e.principal.id,
      e.action,
      e.scope.type,
      e.scope.name,
      e.target,
      e.planId,
      e.agentSessionId
    ]
      .map(csvCell)
      .join(',')
  );
  return [AUDIT_CSV_HEADER.join(','), ...rows].join('\r\n') + '\r\n';
}
