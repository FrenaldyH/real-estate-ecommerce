import tailwindcss from '@tailwindcss/vite'
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react(), tailwindcss()],
  // Inlined data: files would be blocked by the Content-Security-Policy in the Caddyfile.
  build: { assetsInlineLimit: 0 },
  // In development Vite forwards API calls, in production Caddy does.
  // The browser therefore sees one origin and never needs CORS.
  // The original Host header must survive, because the API compares it with the Origin header.
  server: { proxy: { '/api': { target: process.env.API_URL ?? 'http://localhost:8080', changeOrigin: false } } },
})
