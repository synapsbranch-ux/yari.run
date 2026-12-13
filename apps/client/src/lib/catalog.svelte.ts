import type { ProviderInfo } from '#lib/data/types';

/** Provider names from the Provider Catalog, filled by the root layout. */
let names = $state<Record<string, string>>({});

export function setCatalogNames(list: ProviderInfo[]) {
  names = Object.fromEntries(list.map((p) => [p.id, p.name]));
}

export function providerLabel(id: string): string {
  return names[id] ?? id;
}
