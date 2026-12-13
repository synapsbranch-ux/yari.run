/** Shared styles and folded state of the side bar trees. */
export const treeRow =
  'flex h-[22px] w-full items-center gap-1.5 pr-2 text-left text-[13px] text-foreground/85 hover:bg-accent/70 focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring focus-visible:ring-inset';

/** Small icon button for pane and view headers. */
export const paneAction =
  'flex size-[22px] items-center justify-center rounded-[4px] text-muted-foreground hover:bg-accent hover:text-foreground';

class TreeState {
  toggled = $state<Record<string, boolean>>({});
  /** Set by "Collapse all": tree nodes without an explicit choice start folded. */
  folded = $state(false);
  isOpen(id: string, byDefault: boolean) {
    const v = this.toggled[id];
    if (v !== undefined) return v;
    return this.folded && !id.startsWith('pane:') ? false : byDefault;
  }
  toggle(id: string, byDefault: boolean) {
    this.toggled[id] = !this.isOpen(id, byDefault);
  }
  /** Folds every tree node, keeping pane sections as they are. */
  collapseAll() {
    this.toggled = Object.fromEntries(
      Object.entries(this.toggled).filter(([k]) => k.startsWith('pane:'))
    );
    this.folded = true;
  }
}

/** One tree state for the app, so folding survives navigation and the mobile drawer. */
export const tree = new TreeState();
