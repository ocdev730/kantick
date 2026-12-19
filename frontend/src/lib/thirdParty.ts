/**
 * Runtime third-party libraries bundled into the shipped app, with the exact
 * versions used at build time. Keep in sync with frontend/package-lock.json
 * and go.mod (see thirdParty.test.ts).
 *
 * Only direct/bundled components are listed here. Transitive Go modules stay in
 * THIRD_PARTY_NOTICES.md (the full legal notice shown collapsed in About).
 */
export type ThirdPartyGroup = 'frontend' | 'go';

export interface ThirdPartyLibrary {
  name: string;
  version: string;
  group: ThirdPartyGroup;
}

export const THIRD_PARTY_LIBRARIES: ThirdPartyLibrary[] = [
  // Frontend runtime / vendored sources
  { name: 'Chart.js', version: '4.6.3', group: 'frontend' },
  { name: 'country-flag-emoji-polyfill', version: '0.1.10', group: 'frontend' },
  { name: 'date-fns', version: '4.4.0', group: 'frontend' },
  { name: 'DOMPurify', version: '3.5.1', group: 'frontend' },
  { name: 'emojibase', version: '18.0.0', group: 'frontend' },
  { name: 'emojibase-data', version: '18.0.0', group: 'frontend' },
  { name: 'Svelte', version: '5.61.1', group: 'frontend' },

  // Direct / vendored Go modules linked into the executable
  { name: 'github.com/wailsapp/wails/v2', version: 'v2.17.3', group: 'go' },
  { name: 'modernc.org/sqlite', version: 'v1.64.0', group: 'go' },
  { name: 'github.com/wailsapp/go-webview2', version: 'v1.0.23', group: 'go' },
];
