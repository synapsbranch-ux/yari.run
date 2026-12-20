<script lang="ts">
  import FlaskConical from '@lucide/svelte/icons/flask-conical';
  import Star from '@lucide/svelte/icons/star';
  import ProviderLogo from '#lib/components/common/ProviderLogo.svelte';
  import { providerLabel } from '#lib/catalog.svelte';
  import { cn } from '#lib/utils.js';
  import { progress } from '#lib/training/progress.svelte.js';
  import { CHAPTERS, SCENARIOS } from '#lib/training/scenarios.js';
  import type { Mood, Scenario } from '#lib/training/types';
  import Guide from './Guide.svelte';

  let { orgSlug }: { orgSlug: string } = $props();

  const maxStars = SCENARIOS.length * 3;
  const total = $derived(progress.totalStars);

  const greeting = $derived<{ mood: Mood; text: string }>(
    total === 0
      ? {
          mood: 'happy',
          text: "Welcome to Training. I'm Rolly, your on-call duck. Every scenario here is simulated: real yari.run screens, pretend clouds. Start with Hello, production."
        }
      : total >= maxStars
        ? {
            mood: 'proud',
            text: 'Every star. I would trust you with my pager. I would trust you with my bath.'
          }
        : {
            mood: 'idle',
            text: `${total} of ${maxStars} stars so far. Stars come from finishing, keeping uptime above 99%, and showing every good habit.`
          }
  );

  /** The providers a scenario uses, for the card. */
  function providers(s: Scenario) {
    const w = s.setup();
    return [
      ...new Set([...w.services.map((x) => x.provider), ...s.palette.map((p) => p.provider)])
    ];
  }
</script>

<svelte:head><title>Training · yari.run</title></svelte:head>

<div class="space-y-8">
  <header class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <div class="flex items-center gap-2">
        <h1 class="text-xl font-semibold tracking-tight">Training</h1>
        <span
          class="flex items-center gap-1 rounded-md border border-primary/40 bg-primary/10 px-1.5 py-0.5 text-[11px] font-semibold tracking-wide text-primary uppercase"
        >
          <FlaskConical class="size-3.5" /> Simulated
        </span>
      </div>
      <p class="mt-1 max-w-xl text-sm text-muted-foreground">
        Practice deploying, running and protecting production on the real yari.run canvas, against
        simulated providers. Nothing here touches your connections or your bill.
      </p>
    </div>
    <div class="flex items-center gap-1.5 text-sm text-muted-foreground">
      <Star class="size-4 fill-status-deploying text-status-deploying" />
      <span class="tabular-nums"><span class="text-foreground">{total}</span> / {maxStars}</span>
    </div>
  </header>

  <Guide line={greeting} class="max-w-2xl" />

  {#each CHAPTERS as ch (ch.id)}
    {@const list = SCENARIOS.filter((s) => s.chapter === ch.id)}
    <section>
      <div class="flex items-baseline gap-3">
        <h2 class="text-[15px] font-semibold">{ch.title}</h2>
        <p class="text-xs text-muted-foreground">{ch.blurb}</p>
      </div>
      <div class="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {#each list as s (s.id)}
          {@const p = progress.of(s.id)}
          <a
            href="/o/{orgSlug}/training/{s.id}"
            class="group flex flex-col rounded-xl border border-border bg-card p-4 transition-colors hover:border-primary/50"
          >
            <div class="flex items-start justify-between gap-2">
              <h3 class="text-[14px] font-medium group-hover:text-primary">{s.title}</h3>
              <span class="flex shrink-0 items-center gap-0.5" aria-label="{p.stars} of 3 stars">
                {#each [1, 2, 3] as i (i)}
                  <Star
                    class={cn(
                      'size-3.5',
                      i <= p.stars
                        ? 'fill-status-deploying text-status-deploying'
                        : 'text-muted-foreground/30'
                    )}
                  />
                {/each}
              </span>
            </div>
            <p class="mt-1 flex-1 text-[12.5px] leading-relaxed text-muted-foreground">
              {s.tagline}
            </p>
            <div class="mt-3 flex items-center justify-between gap-2">
              <span class="flex items-center gap-1.5">
                {#each providers(s) as prov (prov)}
                  <span title={providerLabel(prov)}>
                    <ProviderLogo provider={prov} class="size-4" />
                  </span>
                {/each}
              </span>
              <span class="flex items-center gap-2 text-[11px] text-muted-foreground">
                {#if p.best > 0}<span class="tabular-nums">Best {p.best}</span>{/if}
                <span>{['Easy', 'Medium', 'Hard'][s.difficulty - 1]}</span>
              </span>
            </div>
          </a>
        {/each}
      </div>
    </section>
  {/each}
</div>
