/**
 * Training progress, kept in this browser only. It is a personal practice record, so it does not
 * go to the API.
 */
import type { Score } from './types';

const KEY = 'yari.training.v1';

export interface Progress {
  stars: number;
  best: number;
  plays: number;
}

function load(): Record<string, Progress> {
  if (typeof localStorage === 'undefined') return {};
  try {
    const raw = JSON.parse(localStorage.getItem(KEY) ?? '{}');
    return raw && typeof raw === 'object' ? raw : {};
  } catch {
    return {};
  }
}

let state = $state<Record<string, Progress>>(load());

export const progress = {
  get all() {
    return state;
  },
  of(id: string): Progress {
    return state[id] ?? { stars: 0, best: 0, plays: 0 };
  },
  get totalStars() {
    return Object.values(state).reduce((n, p) => n + p.stars, 0);
  },
  reset() {
    state = {};
    save();
  }
};

function save() {
  if (typeof localStorage === 'undefined') return;
  localStorage.setItem(KEY, JSON.stringify(state));
}

/** Records a finished game. Returns true when it is a new best score. */
export function recordResult(id: string, s: Score): boolean {
  const before = state[id] ?? { stars: 0, best: 0, plays: 0 };
  const best = s.stars > 0 && s.total > before.best;
  state = {
    ...state,
    [id]: {
      stars: Math.max(before.stars, s.stars),
      best: s.stars > 0 ? Math.max(before.best, s.total) : before.best,
      plays: before.plays + 1
    }
  };
  save();
  return best;
}
