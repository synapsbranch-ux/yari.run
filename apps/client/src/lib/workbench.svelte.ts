import { untrack } from 'svelte';

/**
 * Layout state of the workbench: side bar, bottom panel and open editor tabs. Only layout
 * preferences are stored (in localStorage); nothing here is a secret or user data.
 */

const KEY = 'yari.workbench';

/** The side bar views, picked from the activity bar like an IDE's view containers. */
export type SideView = 'explorer' | 'connections' | 'approvals' | 'organization';
const VIEWS: SideView[] = ['explorer', 'connections', 'approvals', 'organization'];
export interface EditorTab {
  /** The route path, which is also the tab's identity. */
  path: string;
  title: string;
  /** Icon hint: 'canvas' for environments, otherwise the page section. */
  kind: string;
}

interface Stored {
  sidebarOpen: boolean;
  sidebarWidth: number;
  panelOpen: boolean;
  panelHeight: number;
  view: SideView;
  tabs: EditorTab[];
}

const MIN_SIDEBAR = 200;
const MAX_SIDEBAR = 480;
const MIN_PANEL = 120;
/** Dragging a sash below these sizes snaps the part closed, as in VS Code. */
const SNAP_SIDEBAR = 140;
const SNAP_PANEL = 70;

function read(): Partial<Stored> {
  try {
    return JSON.parse(localStorage.getItem(KEY) ?? '{}') as Partial<Stored>;
  } catch {
    return {};
  }
}

class Workbench {
  sidebarOpen = $state(true);
  sidebarWidth = $state(264);
  panelOpen = $state(false);
  panelHeight = $state(220);
  /** Below the large breakpoint the side bar floats over the editor and starts closed. */
  drawerOpen = $state(false);
  tabs = $state<EditorTab[]>([]);
  goToOpen = $state(false);
  /** 'goto' lists projects and pages; 'commands' lists workbench commands. */
  goToMode = $state<'goto' | 'commands'>('goto');
  view = $state<SideView>('explorer');
  panelMaximized = $state(false);
  newProjectOpen = $state(false);

  init() {
    const s = read();
    if (typeof s.sidebarOpen === 'boolean') this.sidebarOpen = s.sidebarOpen;
    if (typeof s.sidebarWidth === 'number')
      this.sidebarWidth = clamp(s.sidebarWidth, MIN_SIDEBAR, MAX_SIDEBAR);
    if (typeof s.panelOpen === 'boolean') this.panelOpen = s.panelOpen;
    if (typeof s.panelHeight === 'number') this.panelHeight = Math.max(MIN_PANEL, s.panelHeight);
    if (s.view && VIEWS.includes(s.view)) this.view = s.view;
    if (Array.isArray(s.tabs)) {
      const restored = s.tabs.filter(
        (t) => typeof t?.path === 'string' && t.path.startsWith('/') && typeof t.title === 'string'
      );
      // Keep the tab the page just opened, which may already be in the list.
      const opened = this.tabs.filter((t) => !restored.some((r) => r.path === t.path));
      this.tabs = [...restored, ...opened].slice(-12);
    }
  }

  save() {
    try {
      localStorage.setItem(
        KEY,
        JSON.stringify({
          sidebarOpen: this.sidebarOpen,
          sidebarWidth: this.sidebarWidth,
          panelOpen: this.panelOpen,
          panelHeight: this.panelHeight,
          view: this.view,
          tabs: this.tabs
        } satisfies Stored)
      );
    } catch {
      // Storage may be blocked; the layout still works for this run.
    }
  }

  toggleSidebar() {
    this.sidebarOpen = !this.sidebarOpen;
    this.save();
  }

  setSidebarWidth(px: number) {
    if (px < SNAP_SIDEBAR) {
      this.sidebarOpen = false;
    } else {
      this.sidebarOpen = true;
      this.sidebarWidth = clamp(px, MIN_SIDEBAR, MAX_SIDEBAR);
    }
    this.save();
  }

  /**
   * Activity bar click: shows a view, or hides the side bar when that view is already showing.
   * Below the large breakpoint the side bar is a drawer, so the view opens there instead.
   */
  showView(view: SideView, drawer: boolean) {
    if (drawer) {
      this.view = view;
      this.drawerOpen = true;
    } else if (this.view === view && this.sidebarOpen) {
      this.sidebarOpen = false;
    } else {
      this.view = view;
      this.sidebarOpen = true;
    }
    this.save();
  }

  openGoTo(mode: 'goto' | 'commands') {
    this.goToMode = mode;
    this.goToOpen = true;
  }

  togglePanel() {
    this.panelOpen = !this.panelOpen;
    if (!this.panelOpen) this.panelMaximized = false;
    this.save();
  }

  setPanelHeight(px: number, max: number) {
    this.panelMaximized = false;
    if (px < SNAP_PANEL) {
      this.panelOpen = false;
    } else {
      this.panelOpen = true;
      this.panelHeight = clamp(px, MIN_PANEL, Math.max(MIN_PANEL, max));
    }
    this.save();
  }

  /** Moves a tab to another position, for drag and drop in the tab strip. */
  moveTab(path: string, before: string | null) {
    const tab = this.tabs.find((t) => t.path === path);
    if (!tab || path === before) return;
    const rest = this.tabs.filter((t) => t.path !== path);
    const i = before === null ? rest.length : rest.findIndex((t) => t.path === before);
    rest.splice(i < 0 ? rest.length : i, 0, tab);
    this.tabs = rest;
    this.save();
  }

  closeOthers(path: string) {
    this.tabs = this.tabs.filter((t) => t.path === path);
    this.save();
  }

  /** Opens or refreshes the tab for a route. Keeps at most 12 tabs, dropping the oldest. */
  openTab(tab: EditorTab) {
    untrack(() => {
      const i = this.tabs.findIndex((t) => t.path === tab.path);
      if (i >= 0) {
        const cur = this.tabs[i];
        if (cur.title !== tab.title || cur.kind !== tab.kind) this.tabs[i] = tab;
        return;
      }
      this.tabs = [...this.tabs, tab].slice(-12);
      this.save();
    });
  }

  /** Closes a tab and returns the path to show next, if the closed tab was the active one. */
  closeTab(path: string, activePath: string): string | null {
    const i = this.tabs.findIndex((t) => t.path === path);
    if (i < 0) return null;
    this.tabs = this.tabs.filter((t) => t.path !== path);
    this.save();
    if (path !== activePath) return null;
    const next = this.tabs[Math.min(i, this.tabs.length - 1)];
    return next?.path ?? '';
  }
}

function clamp(v: number, min: number, max: number) {
  return Math.min(max, Math.max(min, v));
}

export const workbench = new Workbench();
