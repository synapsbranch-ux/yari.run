import { redirect } from '@sveltejs/kit';
import { platform } from '#lib/platform.js';

// The Capacitor shell opens the phone layout. Everywhere else, +page.svelte picks the organization.
export function load() {
  if (platform === 'capacitor') redirect(307, '/m');
}
