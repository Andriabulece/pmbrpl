import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

// Proxy /api ke backend Go saat pengembangan agar tidak terkena CORS.
const proxyTarget = process.env.VITE_API_PROXY_TARGET || 'http://localhost:8080'

export default defineConfig({
  plugins: [react()],
  server: {
    proxy: {
      '/api': {
        target: proxyTarget,
        changeOrigin: true,
      },
    },
  },
})
