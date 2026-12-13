import { describe, expect, it } from 'vitest';
import { SLUG_PATTERN, slugify } from './slug';

describe('slugify', () => {
  it('produces slugs the API accepts', () => {
    for (const name of ['Kestrel Studio', '  Mango Shop!! ', 'Café Été', 'a'.repeat(80), 'x-']) {
      expect(slugify(name)).toMatch(SLUG_PATTERN);
    }
  });
  it('keeps readable words', () => {
    expect(slugify('Kestrel Studio')).toBe('kestrel-studio');
    expect(slugify('Café Été')).toBe('cafe-ete');
  });
  it('returns an empty string when nothing usable is left', () => {
    expect(slugify('!!!')).toBe('');
  });
});
