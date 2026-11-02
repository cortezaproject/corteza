import os from 'node:os'
import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'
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
    globals: true,
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.ts'],
    exclude: ['**/node_modules/**'],
    // Styles a test reads back through getComputedStyle; every other stylesheet stays empty.
    css: { include: [/CFormSection\.vue/] },
  },
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  ssr: {
    noExternal: ['pinia'],
  },
})
