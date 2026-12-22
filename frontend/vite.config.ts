import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'
import { svelte } from '@sveltejs/vite-plugin-svelte'
import tailwindcss from '@tailwindcss/vite'
import wails from '@wailsio/runtime/plugins/vite'

const projectRoot = fileURLToPath(new URL('.', import.meta.url))
// The editor library is linked from its sibling repo via a file: dependency.
const editorLibPath = fileURLToPath(new URL('../../text-rich-editor/editor-ts', import.meta.url))

// https://vite.dev/config/
export default defineConfig({
  server: {
    host: '127.0.0.1',
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    fs: {
      // Vite's dev server must be allowed to read the linked library outside
      // this project root.
      allow: [projectRoot, editorLibPath],
    },
  },
  plugins: [tailwindcss(), svelte(), wails('./bindings')],
  // Wails expects the build output in frontend/dist
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
  // Wails serves the files from the root of the embedded filesystem
  base: './',
  // Prevent Vite from clearing the terminal (Wails shows its own output)
  clearScreen: false,
  resolve: {
    // Without this, Vitest resolves the Svelte server build and `mount()`
    // fails to render components in the tests.
    conditions: ['browser'],
  },
  test: {
    environment: 'jsdom',
    globals: true,
    include: ['src/**/*.{test,spec}.{ts,js}'],
    setupFiles: ['./src/test-setup.ts'],
  },
})
