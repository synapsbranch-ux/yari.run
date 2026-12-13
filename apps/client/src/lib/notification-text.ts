import type { AppNotification } from '#lib/data/types';

export type Tone = 'info' | 'success' | 'warning' | 'error';

export interface NotificationText {
  title: string;
  body: string;
  tone: Tone;
  /** Shown as a toast; false for updates that only refresh lists. */
  toast: boolean;
  /** A toast that stays until dismissed. */
  sticky: boolean;
  /** Where the main action goes, and its label. */
  action?: { label: string; href: string };
}

const sessionEnd: Record<string, string> = {
  succeeded: 'finished',
  failed: 'failed',
  stopped: 'was stopped',
  waiting_approval: 'is waiting for an approval'
};

/** The words and behavior of a notification. Pure, so it is tested on its own. */
export function describeNotification(n: AppNotification, orgSlug: string): NotificationText {
  const who = n.actor?.name ?? 'Someone';
  const review = n.planId
    ? { label: 'Review', href: `/o/${orgSlug}/approvals?plan=${n.planId}` }
    : undefined;
  const open = n.href ? { label: 'Open', href: n.href } : undefined;
  switch (n.kind) {
    case 'approval_requested':
      return {
        title: 'Approval requested',
        body: `${who} wants to apply a plan to ${n.where}.`,
        tone: 'warning',
        toast: true,
        sticky: true,
        action: review
      };
    case 'approval_resolved':
      return {
        title: 'Approval handled',
        body: `${who} handled a plan for ${n.where}.`,
        tone: 'info',
        toast: false,
        sticky: false,
        action: open
      };
    case 'plan_approved':
      return {
        title: 'Plan approved',
        body: `${who} approved your plan for ${n.where}. It is being applied.`,
        tone: 'success',
        toast: true,
        sticky: false,
        action: open
      };
    case 'plan_cancelled':
      return {
        title: 'Plan rejected',
        body: `${who} rejected your plan for ${n.where}.`,
        tone: 'warning',
        toast: true,
        sticky: false,
        action: open
      };
    case 'plan_applied':
      return {
        title: 'Plan applied',
        body: `Your plan for ${n.where} was applied.`,
        tone: 'success',
        toast: true,
        sticky: false,
        action: open
      };
    case 'plan_failed':
      return {
        title: 'Apply failed',
        body: n.detail
          ? `Your plan for ${n.where} failed: ${n.detail}`
          : `Your plan for ${n.where} failed.`,
        tone: 'error',
        toast: true,
        sticky: true,
        action: open
      };
    case 'session_ended':
      return {
        title: 'OpenCode session ended',
        body: `Your session on ${n.where} ${sessionEnd[n.detail ?? ''] ?? 'ended'}.`,
        tone: n.detail === 'failed' ? 'error' : n.detail === 'succeeded' ? 'success' : 'info',
        toast: true,
        sticky: n.detail === 'waiting_approval',
        action: open
      };
  }
}
