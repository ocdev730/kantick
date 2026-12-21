import { describe, expect, it } from 'vitest';
import { truncateText } from './text';

describe('truncateText', () => {
  it('leaves short text untouched', () => {
    expect(truncateText('Hola', 10)).toBe('Hola');
  });

  it('truncates long text to the limit with an ellipsis', () => {
    expect(truncateText('A'.repeat(10), 4)).toBe('AAAA…');
  });

  it('counts code points instead of UTF-16 units', () => {
    expect(truncateText('😀😀😀😀', 2)).toBe('😀😀…');
    expect(truncateText('acción', 3)).toBe('acc…');
  });

  it('does not leave a trailing space before the ellipsis', () => {
    expect(truncateText('uno dos tres', 4)).toBe('uno…');
  });

  it('accepts a custom ellipsis', () => {
    expect(truncateText('abcdef', 3, '...')).toBe('abc...');
  });
});
