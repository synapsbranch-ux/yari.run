<script lang="ts">
  import { untrack } from 'svelte';
  import { CanvasState, setCanvasState } from '#lib/canvas.svelte.js';
  import Board from '#lib/components/canvas/Board.svelte';
  import type { Edge, Service } from '#lib/data/types';
  import { isDatabase } from '#lib/training/engine.js';
  import type { SimService, World } from '#lib/training/types';

  /**
   * The real canvas, fed from the simulation. Staged creates show as drafts and staged deletes
   * as dashed nodes, exactly like on a project canvas.
   */
  let { world, selectedId = $bindable(null) }: { world: World; selectedId?: string | null } =
    $props();

  const canvas = new CanvasState();
  canvas.environmentId = 'training';
  setCanvasState(canvas);

  function subtitle(s: SimService) {
    if (s.status === 'draft') return undefined;
    const errors = s.errorRate >= 0.05 ? ` · ${Math.round(s.errorRate * 100)}% errors` : '';
    if (isDatabase(s)) {
      const disk = s.diskGb > 0 ? ` · disk ${Math.round((s.diskUsedGb / s.diskGb) * 100)}%` : '';
      return `${s.region}${disk}${errors}`;
    }
    if (s.kind === 'bucket' || s.kind === 'cdn')
      return `${s.region === 'fra' ? 'global' : s.region}${errors}`;
    return `${s.version} · ${s.replicas}× · ${s.region}${errors}`;
  }

  function toService(s: SimService): Service {
    return {
      id: s.id,
      environmentId: 'training',
      name: s.name,
      kind: s.kind,
      provider: s.provider,
      status: s.status,
      domain: subtitle(s),
      region: s.region
    };
  }

  // Staged creates join the layout as draft nodes, so they land next to what they connect to.
  const services = $derived(
    [
      ...world.services,
      ...world.staged.flatMap((c) => (c.type === 'create' ? [c.service] : []))
    ].map(toService)
  );
  const edges = $derived<Edge[]>(
    [
      ...world.edges,
      ...world.staged.flatMap((c) =>
        c.type === 'connect'
          ? [{ id: `staged_${c.from}_${c.to}`, from: c.from, to: c.to, variable: c.variable }]
          : []
      )
    ].map((e) => ({
      id: e.id,
      environmentId: 'training',
      // On the real canvas an edge points from the consumer to what it consumes.
      from: e.to,
      to: e.from,
      variables: [{ name: e.variable, fromOutput: 'url', secret: true }]
    }))
  );

  $effect(() => {
    canvas.deletions = world.staged.flatMap((c) => {
      if (c.type !== 'delete') return [];
      const s = world.services.find((x) => x.id === c.id);
      return s ? [toService(s)] : [];
    });
  });

  // Fit the view again when nodes come or go. The canvas refits whenever its dock changes.
  const count = $derived(services.length);
  let seen = 0;
  $effect(() => {
    const n = count;
    const changed = seen !== 0 && n !== seen;
    seen = n;
    if (!changed) return;
    // Wait for the new nodes to be measured before fitting.
    const t = setTimeout(
      () => untrack(() => (canvas.dock = canvas.dock === 'service' ? 'agent' : 'service')),
      150
    );
    return () => clearTimeout(t);
  });

  // Selection flows both ways between the canvas and the inspector.
  $effect(() => {
    selectedId = canvas.selectedId;
  });
  $effect(() => {
    const id = selectedId;
    untrack(() => {
      if (canvas.selectedId !== id) canvas.selectedId = id;
    });
  });
</script>

<Board {services} {edges} />
