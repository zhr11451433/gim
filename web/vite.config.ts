import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Vite 工程配置：相当于前端的构建与开发服务器入口配置
export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      // 将 '@' 映射到 'src' 目录，后续跨层引用统一写成 '@/types/...'，避免 '../../' 相对路径混乱
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    // 预留给后续联调 Go 后端（config.yaml 中为 8080 端口）的反向代理，解决本地跨域问题
    proxy: {
      '/account': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
    },
  },
})
