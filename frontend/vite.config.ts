import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  // `npm run dev` forwards API calls to the Go server
  server: { proxy: { '/api': 'http://localhost:8080' } },
})
