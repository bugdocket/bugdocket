import path from 'node:path'
import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vitest/config'

const apiOrigin = process.env.BUGDOCKET_API_ORIGIN ?? 'http://127.0.0.1:8080'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { '@': path.resolve(import.meta.dirname, './src') },
  },
  server: {
    port: 5173,
    hmr: process.env.BUGDOCKET_API_ORIGIN ? false : undefined,
    proxy: {
      '/api': { target: apiOrigin, changeOrigin: true },
      '/openapi.yaml': { target: apiOrigin, changeOrigin: true },
      '/swagger': { target: apiOrigin, changeOrigin: true },
    },
  },
  test: {
    environment: 'jsdom',
    setupFiles: './src/test/setup.ts',
  },
})
