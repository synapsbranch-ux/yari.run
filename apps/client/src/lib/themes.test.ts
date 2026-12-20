import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { DEFAULT_THEME, THEMES, themeById } from './themes';

describe('themes', () => {
  it('falls back to the default theme for unknown ids', () => {
    expect(themeById('nope').id).toBe(DEFAULT_THEME);
    expect(themeById(null).id).toBe(DEFAULT_THEME);
  });

  it('has a CSS block for every theme', () => {
    const css = readFileSync(new URL('../app.css', import.meta.url), 'utf8');
    for (const t of THEMES) expect(css).toContain(`[data-theme='${t.id}']`);
  });
});
