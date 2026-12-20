<script lang="ts">
  import '@xterm/xterm/css/xterm.css';
  import { onDestroy, onMount } from 'svelte';
  import RotateCw from '@lucide/svelte/icons/rotate-cw';
  import { Button } from '#lib/components/ui/button/index.js';
  import { data } from '#lib/data/index.js';
  import { theme } from '#lib/theme.svelte.js';
  import type { Terminal as XTerm } from '@xterm/xterm';
  import type { FitAddon as XFit } from '@xterm/addon-fit';

  /**
   * The session's real terminal: the harness's own terminal UI running in the sandbox PTY, relayed
   * by the API. Keystrokes go to the harness as typed; nothing is rewritten.
   */
  let { sessionId, onexit }: { sessionId: string; onexit?: (code: number) => void } = $props();

  let host = $state<HTMLDivElement | null>(null);
  let phase = $state<'connecting' | 'open' | 'closed' | 'exited'>('connecting');
  let message = $state('');

  let term: XTerm | null = null;
  let fit: XFit | null = null;
  let socket: WebSocket | null = null;
  let observer: ResizeObserver | null = null;
  const encoder = new TextEncoder();

  /** Resolves a CSS color (oklch included) to rgb() for xterm.js. */
  function cssColor(variable: string): string {
    const canvas = document.createElement('canvas');
    canvas.width = canvas.height = 1;
    const ctx = canvas.getContext('2d');
    if (!ctx || !host) return '#000';
    ctx.fillStyle = getComputedStyle(host).getPropertyValue(variable).trim() || '#000';
    ctx.fillRect(0, 0, 1, 1);
    const [r, g, b] = ctx.getImageData(0, 0, 1, 1).data;
    return `rgb(${r}, ${g}, ${b})`;
  }

  function applyTheme() {
    if (!term) return;
    term.options.theme = {
      background: cssColor('--background'),
      foreground: cssColor('--foreground'),
      cursor: cssColor('--primary'),
      selectionBackground: cssColor('--accent')
    };
  }

  function sendSize() {
    if (!term || socket?.readyState !== WebSocket.OPEN) return;
    socket.send(JSON.stringify({ type: 'resize', cols: term.cols, rows: term.rows }));
  }

  async function connect() {
    if (!term) return;
    phase = 'connecting';
    message = '';
    let url: string;
    try {
      url = await data.openTerminal(sessionId);
    } catch (err) {
      phase = 'closed';
      message = err instanceof Error ? err.message : 'Could not open the terminal.';
      return;
    }
    const ws = new WebSocket(url);
    ws.binaryType = 'arraybuffer';
    socket = ws;
    ws.onopen = () => {
      phase = 'open';
      term?.reset();
      sendSize();
      term?.focus();
    };
    ws.onmessage = (ev) => {
      if (typeof ev.data === 'string') {
        try {
          const ctl = JSON.parse(ev.data) as { type: string; code?: number };
          if (ctl.type === 'exit') {
            phase = 'exited';
            message = `The harness exited${ctl.code ? ` with code ${ctl.code}` : ''}.`;
            onexit?.(ctl.code ?? 0);
          }
        } catch {
          // Not a control message.
        }
        return;
      }
      term?.write(new Uint8Array(ev.data as ArrayBuffer));
    };
    ws.onclose = () => {
      if (socket !== ws) return;
      if (phase !== 'exited') {
        phase = 'closed';
        message = 'The terminal connection closed.';
      }
    };
  }

  onMount(() => {
    let disposed = false;
    void (async () => {
      const [{ Terminal }, { FitAddon }] = await Promise.all([
        import('@xterm/xterm'),
        import('@xterm/addon-fit')
      ]);
      if (disposed || !host) return;
      term = new Terminal({
        fontFamily: 'ui-monospace, SFMono-Regular, "JetBrains Mono", Menlo, Consolas, monospace',
        fontSize: 13,
        lineHeight: 1.15,
        cursorBlink: true,
        allowProposedApi: false,
        scrollback: 5000
      });
      fit = new FitAddon();
      term.loadAddon(fit);
      term.open(host);
      applyTheme();
      fit.fit();
      term.onData((d) => {
        if (socket?.readyState === WebSocket.OPEN) socket.send(encoder.encode(d));
      });
      term.onResize(() => sendSize());
      observer = new ResizeObserver(() => fit?.fit());
      observer.observe(host);
      await connect();
    })();
    return () => {
      disposed = true;
    };
  });

  // Follow the app theme.
  $effect(() => {
    void theme.id;
    queueMicrotask(applyTheme);
  });

  onDestroy(() => {
    observer?.disconnect();
    const ws = socket;
    socket = null;
    ws?.close();
    term?.dispose();
  });
</script>

<div class="relative flex h-full min-h-0 flex-col bg-background">
  <div bind:this={host} class="min-h-0 flex-1 px-2 pt-2" aria-label="Session terminal"></div>
  {#if phase !== 'open'}
    <div
      class="flex items-center justify-between gap-3 border-t border-border bg-surface px-3 py-2 text-xs"
      role="status"
    >
      <span class="text-muted-foreground">
        {phase === 'connecting' ? 'Connecting to the sandbox terminal...' : message}
      </span>
      {#if phase === 'closed'}
        <Button variant="outline" size="xs" onclick={() => connect()}>
          <RotateCw class="size-3" /> Reconnect
        </Button>
      {/if}
    </div>
  {/if}
</div>
