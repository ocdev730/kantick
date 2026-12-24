import { describe, expect, it } from 'vitest';
import { getRefreshRevision, requestRefresh } from './refresh.svelte.ts';

describe('refresh store', () => {
  it('bumps the revision on requestRefresh', () => {
    const before = getRefreshRevision();
    requestRefresh();
    expect(getRefreshRevision()).toBe(before + 1);
  });
});
