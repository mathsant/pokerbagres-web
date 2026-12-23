/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// In development Vite serves the front on :5173 and passes /api and /ws to
// the Go server on :8080 (R14). The build goes to dist/app, embedded by web/embed.go.
export default defineConfig({
  plugins: [react()],
  server: {
    host: true,
    proxy: {
      // As objects, so the Host stays that of the browser: the server refuses
      // writes whose Origin is another site.
      '/api': { target: 'http://localhost:8080' },
      '/ws': { target: 'ws://localhost:8080', ws: true },
    },
  },
  build: {
    outDir: 'dist/app',
    emptyOutDir: true,
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    include: ['src/**/*.test.{ts,tsx}'],
    css: { modules: { classNameStrategy: 'non-scoped' } },
  },
})
