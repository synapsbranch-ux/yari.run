import { DEFAULT_THEME, themeById, type ThemeInfo } from './themes';

const KEY = 'yari.theme';

function readStored(): string | null {
  try {
    return localStorage.getItem(KEY);
  } catch {
    return null;
  }
}

/** The active theme. The preference is stored in localStorage; it is not a secret. */
class ThemeState {
  id = $state(DEFAULT_THEME);
  readonly info: ThemeInfo = $derived(themeById(this.id));
  /** 'dark' or 'light', for components that only need the color scheme. */
  readonly scheme = $derived(this.info.scheme);

  init() {
    this.apply(readStored());
  }

  set(id: string) {
    this.apply(id);
    try {
      localStorage.setItem(KEY, this.info.id);
    } catch {
      // Storage may be blocked. The theme still applies for this run.
    }
  }

  private apply(id: string | null) {
    const t = themeById(id);
    this.id = t.id;
    const html = document.documentElement;
    html.dataset.theme = t.id;
    html.classList.toggle('dark', t.scheme === 'dark');
  }
}

export const theme = new ThemeState();
