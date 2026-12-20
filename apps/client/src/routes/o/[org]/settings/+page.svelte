<script lang="ts">
  import { useQueryClient } from '@tanstack/svelte-query';
  import Plus from '@lucide/svelte/icons/plus';
  import Trash2 from '@lucide/svelte/icons/trash-2';
  import HarnessMark from '#lib/components/agent/HarnessMark.svelte';
  import PageHeader from '#lib/components/common/PageHeader.svelte';
  import { Button } from '#lib/components/ui/button/index.js';
  import * as Dialog from '#lib/components/ui/dialog/index.js';
  import { Input } from '#lib/components/ui/input/index.js';
  import { joinCommand, splitCommand } from '#lib/argv.js';
  import { data } from '#lib/data/index.js';
  import { harnessesQuery, keys } from '#lib/data/queries.js';
  import type { Harness, HarnessProtocol } from '#lib/data/types';
  import { getOrgContext } from '#lib/org-context.js';

  const ctx = getOrgContext();
  const client = useQueryClient();
  const harnesses = harnessesQuery(() => ctx.org?.id);

  const builtIns = $derived((harnesses.data?.harnesses ?? []).filter((h) => h.builtIn));
  const custom = $derived((harnesses.data?.harnesses ?? []).filter((h) => !h.builtIn));

  const PROTOCOLS: { value: HarnessProtocol; label: string; hint: string }[] = [
    {
      value: 'openai',
      label: 'OpenAI compatible',
      hint: 'Sets OPENAI_BASE_URL and OPENAI_API_KEY. The model name is in YARI_MODEL.'
    },
    {
      value: 'anthropic',
      label: 'Anthropic',
      hint: 'Sets ANTHROPIC_BASE_URL and ANTHROPIC_AUTH_TOKEN. The model name is in YARI_MODEL.'
    },
    {
      value: 'gemini',
      label: 'Gemini',
      hint: 'Sets GOOGLE_GEMINI_BASE_URL and GEMINI_API_KEY. The model name is in YARI_MODEL.'
    }
  ];

  // Add a harness
  let addOpen = $state(false);
  let name = $state('');
  let image = $state('');
  let commandLine = $state('');
  let protocol = $state<HarnessProtocol>('openai');
  let busy = $state(false);
  let error = $state('');

  const parsed = $derived(splitCommand(commandLine));
  const ready = $derived(
    !!name.trim() && !!image.trim() && parsed.argv.length > 0 && !parsed.error
  );

  function openAdd() {
    name = '';
    image = '';
    commandLine = '';
    protocol = 'openai';
    error = '';
    addOpen = true;
  }

  async function add(e: SubmitEvent) {
    e.preventDefault();
    if (!ctx.org || !ready) return;
    busy = true;
    error = '';
    try {
      await data.createHarness({
        organizationId: ctx.org.id,
        name: name.trim(),
        image: image.trim(),
        command: parsed.argv,
        protocol
      });
      await client.invalidateQueries({ queryKey: keys.harnesses(ctx.org.id) });
      addOpen = false;
    } catch (err) {
      error = err instanceof Error ? err.message : String(err);
    } finally {
      busy = false;
    }
  }

  // Remove a harness
  let removing = $state<Harness | null>(null);
  let removeOpen = $state(false);
  let removeError = $state('');

  async function remove() {
    if (!ctx.org || !removing) return;
    removeError = '';
    try {
      await data.deleteHarness(removing.id);
      await client.invalidateQueries({ queryKey: keys.harnesses(ctx.org.id) });
      removeOpen = false;
    } catch (err) {
      removeError = err instanceof Error ? err.message : String(err);
    }
  }

  const field =
    'h-9 w-full rounded-md border border-input bg-transparent px-2.5 text-sm focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50';
</script>

<svelte:head><title>Settings · yari.run</title></svelte:head>

<PageHeader title="Settings" description="Organization-wide settings." />

<div class="grid max-w-2xl gap-6">
  <section class="rounded-xl border border-border bg-card p-5">
    <dl class="grid grid-cols-[150px_1fr] gap-y-3 text-[13px]">
      <dt class="text-muted-foreground">Organization name</dt>
      <dd class="font-medium">{ctx.org?.name ?? ''}</dd>
      <dt class="text-muted-foreground">Slug</dt>
      <dd>
        <span class="font-mono">{ctx.org?.slug ?? ''}</span>
        <p class="mt-0.5 text-xs text-muted-foreground">Used in URLs, for example /o/{ctx.slug}.</p>
      </dd>
    </dl>
  </section>

  <section class="rounded-xl border border-border bg-card">
    <header class="flex items-start justify-between gap-4 border-b border-border px-5 py-4">
      <div>
        <h2 class="text-sm font-semibold">Agent harnesses</h2>
        <p class="mt-1 text-[13px] text-muted-foreground">
          The coding agents people can pick when they open a session. Each runs in its own terminal
          in the sandbox, through the yari gateway, with the same guardrails and approvals.
        </p>
      </div>
      <Button size="sm" onclick={openAdd}><Plus class="size-3.5" /> Add harness</Button>
    </header>

    {#if harnesses.isPending}
      <p class="px-5 py-4 text-sm text-muted-foreground">Loading...</p>
    {:else if harnesses.isError}
      <p class="px-5 py-4 text-sm text-destructive">
        Could not load harnesses: {harnesses.error.message}
      </p>
    {:else}
      <ul class="divide-y divide-border">
        {#each [...builtIns, ...custom] as h (h.id)}
          <li class="flex items-center gap-3 px-5 py-3">
            <HarnessMark id={h.id} name={h.name} class="size-5" />
            <div class="min-w-0 flex-1">
              <p class="flex items-center gap-2 text-[13px] font-medium">
                {h.name}
                {#if h.id === harnesses.data.defaultHarness}
                  <span class="rounded bg-muted px-1.5 py-0.5 text-[11px] text-muted-foreground">
                    Default
                  </span>
                {/if}
              </p>
              {#if h.builtIn}
                <p class="truncate text-xs text-muted-foreground">{h.description}</p>
              {:else}
                <p class="truncate font-mono text-[11.5px] text-muted-foreground" title={h.image}>
                  {h.image}
                </p>
                <p
                  class="truncate font-mono text-[11.5px] text-muted-foreground"
                  title={joinCommand(h.command)}
                >
                  $ {joinCommand(h.command)}
                </p>
              {/if}
            </div>
            {#if h.builtIn}
              <span class="text-xs text-muted-foreground">Built in</span>
            {:else}
              <Button
                size="icon"
                variant="ghost"
                aria-label="Remove {h.name}"
                title="Remove {h.name}"
                onclick={() => {
                  removing = h;
                  removeError = '';
                  removeOpen = true;
                }}
              >
                <Trash2 class="size-4" />
              </Button>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </section>
</div>

<Dialog.Root bind:open={addOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <form onsubmit={add} class="grid gap-4">
      <Dialog.Header>
        <Dialog.Title>Add a harness</Dialog.Title>
        <Dialog.Description>
          Any container image with a non-root user and /bin/sh. yari starts your command in the
          session terminal and points it at the gateway with a short-lived key.
        </Dialog.Description>
      </Dialog.Header>
      <label class="grid gap-1.5 text-sm">
        Name
        <Input bind:value={name} placeholder="Aider" maxlength={60} required />
      </label>
      <label class="grid gap-1.5 text-sm">
        Image
        <Input
          bind:value={image}
          placeholder="ghcr.io/acme/aider:0.86"
          class="font-mono text-xs"
          required
        />
        <span class="text-xs text-muted-foreground">
          Pin a tag or a digest. It is pulled on the sandbox host the first time it is used.
        </span>
      </label>
      <label class="grid gap-1.5 text-sm">
        Command
        <Input
          bind:value={commandLine}
          placeholder="aider --no-git"
          class="font-mono text-xs"
          required
        />
        {#if parsed.error}
          <span class="text-xs text-destructive">{parsed.error}</span>
        {:else}
          <span class="text-xs text-muted-foreground">
            Runs in /workspace/project, without a shell: wrap it in sh -c to use variables. The
            first instruction, if any, is in YARI_PROMPT and the rules in YARI_RULES_FILE.
          </span>
        {/if}
      </label>
      <label class="grid gap-1.5 text-sm">
        Model API
        <select class={field} bind:value={protocol}>
          {#each PROTOCOLS as p (p.value)}<option value={p.value}>{p.label}</option>{/each}
        </select>
        <span class="text-xs text-muted-foreground">
          {PROTOCOLS.find((p) => p.value === protocol)?.hint}
        </span>
      </label>
      {#if error}<p class="text-sm text-destructive">{error}</p>{/if}
      <Dialog.Footer>
        <Button type="button" variant="ghost" onclick={() => (addOpen = false)}>Cancel</Button>
        <Button
          type="submit"
          disabled={busy || !ready}
          title={ready ? undefined : 'Fill in the name, image and command'}
        >
          {busy ? 'Adding...' : 'Add harness'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<Dialog.Root bind:open={removeOpen}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Remove {removing?.name}?</Dialog.Title>
      <Dialog.Description>
        People can no longer pick it for new sessions. Running sessions keep going, and past
        sessions keep its name in their history.
      </Dialog.Description>
    </Dialog.Header>
    {#if removeError}<p class="text-sm text-destructive">{removeError}</p>{/if}
    <Dialog.Footer>
      <Button variant="ghost" onclick={() => (removeOpen = false)}>Cancel</Button>
      <Button variant="destructive" onclick={remove}>Remove harness</Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
