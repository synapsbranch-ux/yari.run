/**
 * The themes the app ships with. Each id has a block of CSS variables in src/app.css
 * ([data-theme='<id>']). To add a theme: add the block there and an entry here.
 */
export interface ThemeInfo {
  id: string;
  name: string;
  scheme: 'dark' | 'light';
  /** Background, surface and accent colors, for the picker preview. */
  swatch: [string, string, string];
}

export const THEMES: ThemeInfo[] = [
  {
    id: 'dark',
    name: 'Dark',
    scheme: 'dark',
    swatch: ['oklch(0.215 0 0)', 'oklch(0.245 0 0)', 'oklch(0.77 0.15 162)']
  },
  {
    id: 'midnight',
    name: 'Midnight',
    scheme: 'dark',
    swatch: ['oklch(0.145 0 0)', 'oklch(0.18 0 0)', 'oklch(0.79 0.16 162)']
  },
  {
    id: 'light',
    name: 'Light',
    scheme: 'light',
    swatch: ['oklch(0.99 0 0)', 'oklch(0.965 0 0)', 'oklch(0.6 0.14 160)']
  }
];

export const DEFAULT_THEME = 'dark';

export function themeById(id: string | null | undefined): ThemeInfo {
  return THEMES.find((t) => t.id === id) ?? THEMES.find((t) => t.id === DEFAULT_THEME)!;
}
