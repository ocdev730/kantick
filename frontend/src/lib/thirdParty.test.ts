/// <reference types="node" />
import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { THIRD_PARTY_LIBRARIES } from './thirdParty';

function findFile(candidates: string[]): string {
  const path = candidates.find((candidate) => existsSync(candidate));
  if (!path) throw new Error(`File not found in candidates: ${candidates.join(', ')}`);
  return path;
}

const FRONTEND_PACKAGES: Record<string, string> = {
  '@wailsio/runtime': '@wailsio/runtime',
  'Chart.js': 'chart.js',
  'country-flag-emoji-polyfill': 'country-flag-emoji-polyfill',
  'date-fns': 'date-fns',
  DOMPurify: 'dompurify',
  emojibase: 'emojibase',
  'emojibase-data': 'emojibase-data',
  Svelte: 'svelte',
};

describe('third-party libraries manifest', () => {
  it('lists each library only once and covers every frontend dependency', () => {
    const names = THIRD_PARTY_LIBRARIES.map((library) => library.name);
    expect(new Set(names).size).toBe(names.length);

    const packageJsonPath = findFile([
      resolve(process.cwd(), 'package.json'),
      resolve(process.cwd(), '../frontend/package.json'),
    ]);
    const packageJson = JSON.parse(readFileSync(packageJsonPath, 'utf8'));
    const dependencies = packageJson.dependencies ?? {};
    const runtimeDeps = Object.keys(dependencies).filter(
      (name) => !String(dependencies[name]).startsWith('file:'),
    );
    const listedNames = THIRD_PARTY_LIBRARIES.filter((library) => library.group === 'frontend').map(
      (library) => library.name,
    );
    for (const dep of runtimeDeps) {
      const displayName = Object.entries(FRONTEND_PACKAGES).find(([, pkg]) => pkg === dep)?.[0];
      expect(displayName, `missing display name for ${dep}`).toBeTruthy();
      expect(listedNames).toContain(displayName);
    }
  });

  it('lists only the 10 direct/bundled libraries shown in the main list', () => {
    expect(THIRD_PARTY_LIBRARIES.map((library) => library.name)).toEqual([
      '@wailsio/runtime',
      'Chart.js',
      'country-flag-emoji-polyfill',
      'date-fns',
      'DOMPurify',
      'emojibase',
      'emojibase-data',
      'Svelte',
      'github.com/wailsapp/wails/v3',
      'modernc.org/sqlite',
    ]);
  });

  it('matches the exact frontend versions in package-lock.json', () => {
    const lockPath = findFile([
      resolve(process.cwd(), 'package-lock.json'),
      resolve(process.cwd(), '../frontend/package-lock.json'),
    ]);
    const lock = JSON.parse(readFileSync(lockPath, 'utf8'));

    for (const library of THIRD_PARTY_LIBRARIES.filter((item) => item.group === 'frontend')) {
      const pkg = FRONTEND_PACKAGES[library.name];
      if (!pkg) throw new Error(`No package mapping for ${library.name}`);
      const locked = lock.packages?.[`node_modules/${pkg}`];
      expect(locked?.version, `version mismatch for ${library.name}`).toBe(library.version);
    }
  });

  it('matches the listed Go modules in go.mod', () => {
    const goModPath = findFile([
      resolve(process.cwd(), 'go.mod'),
      resolve(process.cwd(), '../go.mod'),
    ]);
    const source = readFileSync(goModPath, 'utf8');
    const modules = new Map<string, string>();
    let inRequireBlock = false;
    for (const raw of source.split(/\r?\n/)) {
      const line = raw.trim();
      if (line.startsWith('require (')) {
        inRequireBlock = true;
        continue;
      }
      if (inRequireBlock && line === ')') {
        inRequireBlock = false;
        continue;
      }
      if (!inRequireBlock || !line || line.startsWith('//')) continue;
      const [name, version] = line.split(/\s+/);
      modules.set(name, version);
    }

    const goEntries = THIRD_PARTY_LIBRARIES.filter((library) => library.group === 'go');
    expect(goEntries.length).toBeGreaterThan(0);
    for (const entry of goEntries) {
      expect(modules.get(entry.name), `version mismatch for ${entry.name}`).toBe(entry.version);
    }
  });
});
