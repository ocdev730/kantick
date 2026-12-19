import { beforeEach } from 'vitest';
import { applyLocale } from './lib/i18n/index.svelte.ts';

// Components are asserted against the Spanish dictionary; pin it so tests do
// not depend on the jsdom machine language or the fallback locale.
beforeEach(() => {
  applyLocale('es');
});
