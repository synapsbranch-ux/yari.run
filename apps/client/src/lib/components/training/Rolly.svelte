<script lang="ts">
  import { cn } from '#lib/utils.js';
  import type { Mood } from '#lib/training/types';

  /**
   * Rolly, the on-call rubber duck who guides Training. Drawn in SVG so it stays sharp at every
   * size and needs no image assets. Moods change the eyes, brows and beak; `talking` moves the beak.
   */
  let {
    mood = 'idle',
    talking = false,
    class: className
  }: { mood?: Mood; talking?: boolean; class?: string } = $props();

  const closedEyes = $derived(mood === 'happy' || mood === 'proud');
  const pupil = $derived(
    mood === 'thinking'
      ? { dx: -1.6, dy: -2.2, r: 3 }
      : mood === 'panic'
        ? { dx: 0, dy: 0, r: 1.8 }
        : { dx: 0.6, dy: 0.4, r: 3.2 }
  );
  const eyeR = $derived(mood === 'panic' ? 7.4 : 6.2);
  const open = $derived(talking || mood === 'panic' || mood === 'happy');
</script>

<svg
  viewBox="0 0 120 120"
  role="img"
  aria-label="Rolly, the training guide"
  class={cn('rolly', `rolly-${mood}`, talking && 'rolly-talking', className)}
>
  <!-- Shadow -->
  <ellipse cx="62" cy="113" rx="34" ry="4" class="fill-black/25" />

  <g class="rolly-body">
    <!-- Tail -->
    <path d="M96 78 C108 70 112 60 108 56 C104 66 98 70 92 72 Z" fill="#E9B308" />
    <!-- Body -->
    <ellipse cx="62" cy="88" rx="40" ry="24" fill="#FACC15" />
    <ellipse cx="58" cy="96" rx="30" ry="12" fill="#FDE68A" opacity="0.55" />
    <!-- Wing -->
    <path d="M70 80 C84 76 94 84 90 94 C84 100 72 98 66 90 Z" fill="#EAB308" />
    <!-- On-call badge on a lanyard -->
    <path d="M42 66 L50 86 M62 66 L54 86" stroke="#16A34A" stroke-width="2" fill="none" />
    <rect
      x="45"
      y="84"
      width="14"
      height="10"
      rx="2"
      fill="#F8FAFC"
      stroke="#0F172A"
      stroke-width="1"
    />
    <rect x="47.5" y="87" width="9" height="1.6" rx="0.8" fill="#16A34A" />
    <rect x="47.5" y="90" width="6" height="1.4" rx="0.7" fill="#94A3B8" />

    <g class="rolly-head">
      <!-- Head -->
      <circle cx="52" cy="46" r="27" fill="#FACC15" />
      <circle cx="44" cy="36" r="9" fill="#FEF08A" opacity="0.6" />
      <!-- Tuft -->
      <path d="M50 19 C48 12 54 9 56 14 C58 9 63 12 60 19" fill="#EAB308" />

      <!-- Headset band -->
      <path
        d="M26 44 C26 18 78 16 79 42"
        stroke="#27272A"
        stroke-width="4"
        fill="none"
        stroke-linecap="round"
      />
      <rect x="73" y="38" width="10" height="16" rx="4" fill="#27272A" />
      <rect x="75.5" y="41" width="5" height="10" rx="2" fill="#22C55E" class="rolly-led" />
      <!-- Mic boom -->
      <path
        d="M77 54 C76 66 68 70 60 69"
        stroke="#27272A"
        stroke-width="2.5"
        fill="none"
        stroke-linecap="round"
      />
      <circle cx="58.5" cy="69" r="3" fill="#3F3F46" />

      <!-- Cheeks -->
      {#if mood === 'happy' || mood === 'proud'}
        <ellipse cx="34" cy="55" rx="5" ry="3" fill="#FB923C" opacity="0.45" />
        <ellipse cx="68" cy="55" rx="5" ry="3" fill="#FB923C" opacity="0.45" />
      {/if}

      <!-- Eyes -->
      {#each [{ x: 41, y: 42 }, { x: 61, y: 41 }] as e, i (i)}
        {#if closedEyes}
          <path
            d="M{e.x - 5} {e.y + 1} Q{e.x} {e.y - 5} {e.x + 5} {e.y + 1}"
            stroke="#1C1917"
            stroke-width="2.6"
            fill="none"
            stroke-linecap="round"
          />
        {:else}
          <g class="rolly-eye">
            <circle cx={e.x} cy={e.y} r={eyeR} fill="#FFFFFF" />
            <circle cx={e.x + pupil.dx} cy={e.y + pupil.dy} r={pupil.r} fill="#1C1917" />
            <circle cx={e.x + pupil.dx + 1.1} cy={e.y + pupil.dy - 1.2} r="1" fill="#FFFFFF" />
          </g>
        {/if}
      {/each}

      <!-- Brows -->
      {#if mood === 'worried' || mood === 'panic'}
        <path d="M35 31 L46 34" stroke="#A16207" stroke-width="2.4" stroke-linecap="round" />
        <path d="M67 30 L56 33" stroke="#A16207" stroke-width="2.4" stroke-linecap="round" />
      {:else if mood === 'thinking'}
        <path d="M35 33 L46 32" stroke="#A16207" stroke-width="2.4" stroke-linecap="round" />
        <path
          d="M56 29 Q61 25 67 29"
          stroke="#A16207"
          stroke-width="2.4"
          fill="none"
          stroke-linecap="round"
        />
      {/if}

      <!-- Beak -->
      <g class="rolly-beak">
        <path d="M37 54 C40 48 62 47 66 53 C64 58 40 59 37 54 Z" fill="#F97316" />
        {#if open}
          <path
            d="M40 57 C44 66 60 66 63 57 C58 60 45 60 40 57 Z"
            fill="#EA580C"
            class="rolly-jaw"
          />
        {:else}
          <path d="M40 56 C46 59 58 59 63 56" stroke="#C2410C" stroke-width="1.4" fill="none" />
        {/if}
      </g>
    </g>
  </g>

  <!-- Mood extras -->
  {#if mood === 'panic'}
    <path d="M86 22 C82 30 84 34 88 34 C92 34 93 29 86 22 Z" fill="#7DD3FC" class="rolly-sweat" />
  {:else if mood === 'proud'}
    <path
      d="M92 18 L94 24 L100 26 L94 28 L92 34 L90 28 L84 26 L90 24 Z"
      fill="#22C55E"
      class="rolly-spark"
    />
  {:else if mood === 'thinking'}
    <g class="fill-muted-foreground">
      <circle cx="88" cy="20" r="2.2" /><circle cx="95" cy="14" r="2.8" /><circle
        cx="103"
        cy="8"
        r="3.4"
      />
    </g>
  {/if}
</svg>

<style>
  .rolly {
    overflow: visible;
  }
  .rolly-body {
    transform-origin: 60px 110px;
    animation: rolly-bob 3.2s ease-in-out infinite;
  }
  .rolly-panic .rolly-body {
    animation: rolly-shake 0.35s linear infinite;
  }
  .rolly-proud .rolly-body {
    animation: rolly-hop 1.4s ease-in-out infinite;
  }
  .rolly-head {
    transform-origin: 52px 70px;
  }
  .rolly-thinking .rolly-head {
    transform: rotate(-6deg);
  }
  .rolly-eye {
    transform-box: fill-box;
    transform-origin: center;
    animation: rolly-blink 5s infinite;
  }
  .rolly-talking .rolly-jaw {
    transform-box: fill-box;
    transform-origin: top;
    animation: rolly-talk 0.22s ease-in-out infinite alternate;
  }
  .rolly-led {
    animation: rolly-led 2s steps(2) infinite;
  }
  .rolly-sweat {
    animation: rolly-drip 1.2s ease-in infinite;
  }
  .rolly-spark {
    transform-box: fill-box;
    transform-origin: center;
    animation: rolly-twinkle 1.4s ease-in-out infinite;
  }
  @keyframes rolly-bob {
    0%,
    100% {
      transform: translateY(0) rotate(0deg);
    }
    50% {
      transform: translateY(-3px) rotate(-1.5deg);
    }
  }
  @keyframes rolly-shake {
    0%,
    100% {
      transform: translateX(0);
    }
    25% {
      transform: translateX(-1.5px) rotate(-1deg);
    }
    75% {
      transform: translateX(1.5px) rotate(1deg);
    }
  }
  @keyframes rolly-hop {
    0%,
    100% {
      transform: translateY(0);
    }
    40% {
      transform: translateY(-7px);
    }
  }
  @keyframes rolly-blink {
    0%,
    94%,
    100% {
      transform: scaleY(1);
    }
    97% {
      transform: scaleY(0.1);
    }
  }
  @keyframes rolly-talk {
    from {
      transform: scaleY(0.25);
    }
    to {
      transform: scaleY(1);
    }
  }
  @keyframes rolly-led {
    50% {
      opacity: 0.35;
    }
  }
  @keyframes rolly-drip {
    from {
      transform: translateY(0);
      opacity: 1;
    }
    to {
      transform: translateY(8px);
      opacity: 0;
    }
  }
  @keyframes rolly-twinkle {
    50% {
      transform: scale(0.6) rotate(20deg);
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .rolly * {
      animation: none !important;
    }
  }
</style>
