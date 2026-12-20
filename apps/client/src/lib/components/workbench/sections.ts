import CircleCheckBig from '@lucide/svelte/icons/circle-check-big';
import FolderTree from '@lucide/svelte/icons/folder-tree';
import Gamepad2 from '@lucide/svelte/icons/gamepad-2';
import Gauge from '@lucide/svelte/icons/gauge';
import KeyRound from '@lucide/svelte/icons/key-round';
import Plug from '@lucide/svelte/icons/plug';
import ScrollText from '@lucide/svelte/icons/scroll-text';
import Settings from '@lucide/svelte/icons/settings';
import ShieldCheck from '@lucide/svelte/icons/shield-check';
import Users from '@lucide/svelte/icons/users';
import type { Component } from 'svelte';
import { scenarioById } from '#lib/training/scenarios';

/** The organization-level pages, in activity bar order. */
export interface Section {
  id: string;
  label: string;
  icon: Component;
  href: (org: string) => string;
}

export const SECTIONS: Section[] = [
  { id: 'projects', label: 'Projects', icon: FolderTree, href: (o) => `/o/${o}` },
  { id: 'connections', label: 'Connections', icon: Plug, href: (o) => `/o/${o}/connections` },
  { id: 'members', label: 'Members & Teams', icon: Users, href: (o) => `/o/${o}/members` },
  { id: 'roles', label: 'Roles', icon: ShieldCheck, href: (o) => `/o/${o}/roles` },
  { id: 'audit', label: 'Audit log', icon: ScrollText, href: (o) => `/o/${o}/audit` },
  { id: 'tokens', label: 'API tokens', icon: KeyRound, href: (o) => `/o/${o}/tokens` },
  { id: 'usage', label: 'Usage', icon: Gauge, href: (o) => `/o/${o}/usage` },
  { id: 'approvals', label: 'Approvals', icon: CircleCheckBig, href: (o) => `/o/${o}/approvals` },
  { id: 'training', label: 'Training', icon: Gamepad2, href: (o) => `/o/${o}/training` },
  { id: 'settings', label: 'Settings', icon: Settings, href: (o) => `/o/${o}/settings` }
];

/** Which section a path belongs to, and the title of its editor tab. */
export function describePath(path: string): { section: string; title: string; kind: string } {
  const env = path.match(/^\/o\/[^/]+\/w\/[^/]+\/p\/([^/]+)\/e\/([^/]+)/);
  if (env) return { section: 'projects', title: `${env[1]} · ${env[2]}`, kind: 'canvas' };
  // A training scenario fills the editor area like a canvas.
  const drill = path.match(/^\/o\/[^/]+\/training\/([^/]+)/);
  if (drill)
    return {
      section: 'training',
      title: scenarioById(drill[1])?.title ?? 'Training',
      kind: 'canvas'
    };
  const page = path.match(/^\/o\/[^/]+\/([^/]+)/)?.[1];
  const s = SECTIONS.find((x) => x.id === (page ?? 'projects'));
  return { section: s?.id ?? 'projects', title: s?.label ?? 'Projects', kind: s?.id ?? 'projects' };
}
