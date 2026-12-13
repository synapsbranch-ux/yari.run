import { describe, expect, it } from 'vitest';
import type { AppNotification } from '#lib/data/types';
import { describeNotification } from './notification-text';

const base: AppNotification = {
  id: '42',
  kind: 'approval_requested',
  occurredAt: '2026-12-13T10:00:00Z',
  organizationId: 'org-1',
  environmentId: 'env-1',
  where: 'mango-shop / Production',
  href: '/o/kestrel/w/client-work/p/mango-shop/e/production',
  planId: 'plan-1',
  actor: { id: 'p-1', name: 'Marc Etienne', kind: 'human' }
};

describe('describeNotification', () => {
  it('asks approvers to review, and keeps the toast until dismissed', () => {
    const t = describeNotification(base, 'kestrel');
    expect(t.title).toBe('Approval requested');
    expect(t.body).toBe('Marc Etienne wants to apply a plan to mango-shop / Production.');
    expect(t.sticky).toBe(true);
    expect(t.action).toEqual({ label: 'Review', href: '/o/kestrel/approvals?plan=plan-1' });
  });

  it('only refreshes lists when someone else handled an approval', () => {
    expect(describeNotification({ ...base, kind: 'approval_resolved' }, 'kestrel').toast).toBe(
      false
    );
  });

  it('shows the error of a failed apply and links to the canvas', () => {
    const t = describeNotification(
      { ...base, kind: 'plan_failed', actor: undefined, detail: 'railway: quota reached' },
      'kestrel'
    );
    expect(t.tone).toBe('error');
    expect(t.body).toBe('Your plan for mango-shop / Production failed: railway: quota reached');
    expect(t.action?.href).toBe(base.href);
  });

  it('words each session end status', () => {
    const t = (detail: string) =>
      describeNotification({ ...base, kind: 'session_ended', detail }, 'kestrel').body;
    expect(t('succeeded')).toBe('Your session on mango-shop / Production finished.');
    expect(t('stopped')).toBe('Your session on mango-shop / Production was stopped.');
    expect(t('unknown')).toBe('Your session on mango-shop / Production ended.');
  });
});
