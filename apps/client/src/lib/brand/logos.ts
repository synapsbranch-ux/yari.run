/**
 * Official logos of the providers and agent harnesses yari.run works with. The marks are their
 * owners' trademarks, shown only to identify each one. See brand/README.md for where each file
 * comes from.
 */
const files = import.meta.glob('./logos/*.{svg,png}', {
  eager: true,
  query: '?url',
  import: 'default'
}) as Record<string, string>;

export interface BrandLogo {
  /** For light backgrounds, or both when there is no dark variant. */
  light: string;
  /** For dark backgrounds, when the owner publishes one. */
  dark?: string;
  /** A one-color mark: drawn in the current text color so it reads on every theme. */
  mono: boolean;
}

/** One-color marks (Vercel, GitHub, OpenAI Codex, ...). */
const MONO = new Set([
  'vercel',
  'railway',
  'render',
  'github',
  'ghcr',
  'codex',
  'copilot',
  'grok',
  'mistral-vibe',
  'openhands',
  'resend',
  'planetscale',
  'auth0',
  'koyeb',
  'sentry',
  'better-stack'
]);

function build(): Record<string, BrandLogo> {
  const out: Record<string, BrandLogo> = {};
  for (const [path, url] of Object.entries(files)) {
    const name = path.replace('./logos/', '').replace(/\.(svg|png)$/, '');
    const m = /^(.*)-(light|dark)$/.exec(name);
    const id = m ? m[1] : name;
    const entry = (out[id] ??= { light: url, mono: MONO.has(id) });
    if (m?.[2] === 'dark') entry.dark = url;
    else entry.light = url;
  }
  return out;
}

export const LOGOS: Record<string, BrandLogo> = build();
