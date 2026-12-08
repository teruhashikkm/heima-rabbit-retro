import { fileURLToPath, URL } from 'node:url'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueDevTools from 'vite-plugin-vue-devtools'

// https://vite.dev/config/
export default defineConfig({
  plugins: [
    vue(),
    vueDevTools(),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        additionalData : `
          @use "@/styles/element-plus/index.scss" as *;
          @use "@/styles/var.scss" as *;
        `
      }
    }
  },
  server: {
    proxy: {
      '/api': { target: 'http://127.0.0.1:9999' , changeOrigin: true },
      // '/api': { target: 'http://pcapi-xiaotuxian-front-devtest.itheima.net' , changeOrigin: true }
      '/images': {
        target: 'http://127.0.0.1:9999',
        changeOrigin: true,
      },
    }
  }
})
