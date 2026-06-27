import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The built bundle is served by the Go dashboard server from web/dist. `base: './'` keeps asset
// URLs relative so it works regardless of mount path. In dev (`npm run dev`), /api is proxied to
// the Go server on :7777.
export default defineConfig({
  base: './',
  plugins: [react()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
  server: {
    port: 5273,
    proxy: {
      '/api': { target: 'http://localhost:7777', changeOrigin: true },
    },
  },
})
