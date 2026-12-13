<script lang="ts">
  import { goto } from '$app/navigation';
  import Network from '@lucide/svelte/icons/network';
  import X from '@lucide/svelte/icons/x';
  import { cn } from '#lib/utils.js';
  import { workbench } from '#lib/workbench.svelte.js';
  import { SECTIONS } from './sections';

  let { active, orgSlug }: { active: string; orgSlug: string } = $props();

  let dragged = $state<string | null>(null);
  let over = $state<string | null>(null);

  function close(path: string) {
    const next = workbench.closeTab(path, active);
    if (next !== null) void goto(next || `/o/${orgSlug}`);
  }
</script>

<div
  role="tablist"
  aria-label="Open editors"
  class="flex h-9 shrink-0 [scrollbar-width:none] items-stretch overflow-x-auto border-b border-border bg-surface/60 max-md:hidden"
>
  {#each workbench.tabs as t (t.path)}
    {@const isActive = t.path === active}
    {@const Icon = t.kind === 'canvas' ? Network : SECTIONS.find((s) => s.id === t.kind)?.icon}
    <div
      role="presentation"
      draggable="true"
      ondragstart={(e) => {
        dragged = t.path;
        e.dataTransfer?.setData('text/plain', t.path);
        if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
      }}
      ondragover={(e) => {
        if (!dragged) return;
        e.preventDefault();
        over = t.path;
      }}
      ondragleave={() => (over = over === t.path ? null : over)}
      ondrop={(e) => {
        e.preventDefault();
        if (dragged) workbench.moveTab(dragged, t.path);
        dragged = over = null;
      }}
      ondragend={() => (dragged = over = null)}
      class={cn(
        'group relative flex max-w-56 min-w-0 shrink-0 items-center border-r border-border text-[13px] text-muted-foreground',
        isActive && 'bg-background text-foreground',
        isActive && 'before:absolute before:inset-x-0 before:top-0 before:h-px before:bg-primary',
        over === t.path && dragged !== t.path && 'bg-accent',
        dragged === t.path && 'opacity-50'
      )}
    >
      <a
        href={t.path}
        role="tab"
        aria-selected={isActive}
        class="flex min-w-0 items-center gap-1.5 py-1 pr-1 pl-3"
        onauxclick={(e) => {
          if (e.button === 1) {
            e.preventDefault();
            close(t.path);
          }
        }}
      >
        {#if Icon}<Icon class="size-3.5 shrink-0" />{/if}
        <span class="truncate">{t.title}</span>
      </a>
      <button
        type="button"
        aria-label="Close {t.title}"
        onclick={() => close(t.path)}
        class={cn(
          'mr-1.5 rounded p-0.5 opacity-0 group-hover:opacity-100 hover:bg-accent focus-visible:opacity-100',
          isActive && 'opacity-70'
        )}
      >
        <X class="size-3" />
      </button>
    </div>
  {/each}
  <!-- Dropping past the last tab moves it to the end. -->
  <div
    role="presentation"
    class="min-w-8 flex-1"
    ondragover={(e) => dragged && e.preventDefault()}
    ondrop={(e) => {
      e.preventDefault();
      if (dragged) workbench.moveTab(dragged, null);
      dragged = over = null;
    }}
  ></div>
</div>
