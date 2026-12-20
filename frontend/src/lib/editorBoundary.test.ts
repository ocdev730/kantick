/// <reference types="node" />
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { describe, expect, it } from 'vitest';

const ALLOWED_SPECIFIERS = new Set([
  'text-rich-editor-ts',
  'text-rich-editor-ts/controller',
  'text-rich-editor-ts/editor.css',
  'text-rich-editor-ts/plugins/codeHighlight',
  'text-rich-editor-ts/plugins/imageTools',
  'text-rich-editor-ts/html',
  'text-rich-editor-ts/codeFormat',
]);

function sourceFiles(directory: string): string[] {
  const files: string[] = [];
  for (const entry of readdirSync(directory)) {
    const full = join(directory, entry);
    if (statSync(full).isDirectory()) {
      files.push(...sourceFiles(full));
    } else if (
      (entry.endsWith('.ts') || entry.endsWith('.svelte')) &&
      !entry.endsWith('.test.ts')
    ) {
      files.push(full);
    }
  }
  return files;
}

describe('editor library boundary', () => {
  it('only imports the public app-facing editor subpaths', () => {
    const src = resolve(process.cwd(), 'src');
    const offenders: string[] = [];
    const importPattern = /(?:from|import)\s*\(?\s*['"](text-rich-editor-ts[^'"]*)['"]/g;
    for (const file of sourceFiles(src)) {
      const source = readFileSync(file, 'utf8');
      for (const match of source.matchAll(importPattern)) {
        const specifier = match[1];
        if (specifier && !ALLOWED_SPECIFIERS.has(specifier)) {
          offenders.push(`${file.replace(src, 'src')}: ${specifier}`);
        }
      }
    }
    expect(offenders).toEqual([]);
  });
});
