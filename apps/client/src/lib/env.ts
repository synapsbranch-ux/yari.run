/**
 * Build-time configuration. Vite reads PUBLIC_* variables from the repository root .env
 * (see vite.config.ts). Every value has a safe default so the app runs with no .env at all.
 */

export const DEFAULT_API_URL: string = import.meta.env.PUBLIC_API_URL || 'http://localhost:8080';

/** True in `vite dev` and false in a production build. Gates developer-only controls. */
export const IS_DEV_BUILD: boolean = import.meta.env.DEV;

/**
 * Development builds only: the identity sent as X-Yari-Dev-Subject until OIDC sign-in exists.
 * Production builds always get an empty string, and the API ignores the header outside dev.
 */
export const DEV_SUBJECT: string = import.meta.env.DEV
  ? (import.meta.env.PUBLIC_DEV_SUBJECT ?? '')
  : '';
