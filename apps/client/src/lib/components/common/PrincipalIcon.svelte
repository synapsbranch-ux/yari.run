<script lang="ts" module>
  import type { PrincipalKind } from '#lib/data/types';

  /** Short label for a principal kind, as shown next to names. */
  export const principalKindLabel: Record<PrincipalKind, string> = {
    human: 'human',
    agent: 'agent',
    ci: 'CI',
    api_key: 'API key'
  };
</script>

<script lang="ts">
  import Bot from '@lucide/svelte/icons/bot';
  import KeyRound from '@lucide/svelte/icons/key-round';
  import User from '@lucide/svelte/icons/user';
  import Workflow from '@lucide/svelte/icons/workflow';

  let { kind, class: className = 'size-3.5' }: { kind: PrincipalKind; class?: string } = $props();
</script>

{#if kind === 'agent'}<Bot class={className} />
{:else if kind === 'ci'}<Workflow class={className} />
{:else if kind === 'api_key'}<KeyRound class={className} />
{:else}<User class={className} />{/if}
