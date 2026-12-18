import path from 'node:path'
import { fileURLToPath } from 'node:url'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'
import { defineConfig } from 'vite'

const dir = path.dirname(fileURLToPath(import.meta.url))

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: {
      '@': path.resolve(dir, 'src'),
    },
  },
  server: {
    proxy: {
      '/url': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/s/': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
    },
  },
})
