import os from 'node:os'
import { fileURLToPath } from 'node:url'
import { defineConfig, configDefaults } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

// One jsdom worker per 2 GB of RAM, and no more than the CPU threads less one.
const maxWorkers = Math.max(
  1,
  Math.min(os.availableParallelism() - 1, Math.floor(os.totalmem() / 2 ** 31)),
)

export default defineConfig({
  plugins: [vue()],
  test: {
    environment: 'jsdom',
    maxWorkers,
    exclude: [...configDefaults.exclude, 'e2e/**'],
    setupFiles: ['./src/test/setup.js'],
    root: fileURLToPath(new URL('./', import.meta.url)),
    // Inline pinia + its devtools-api dep so Vite resolves their package
    // export maps (raw Node ESM resolution picks a non-existent entry).
    server: {
      deps: {
        inline: ['pinia', '@vue/devtools-api'],
      },
    },
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  define: {
    VERSION: JSON.stringify('test'),
    BUILD_TIME: JSON.stringify('test'),
  },
})
