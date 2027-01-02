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
    // 联调 Go 后端（config.yaml 中为 8080 端口）的反向代理，解决本地开发跨域问题
    proxy: {
      '/account': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      // 文件上传接口（POST /upload/image、POST /upload/video）
      '/upload': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      // 静态文件访问接口（GET /files/*key），供 <img> / <video> 标签直接加载后端存储的图片与视频
      '/files': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      // 好友模块接口（GET /friend/search 及后续好友申请/列表接口）
      '/friend': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
      },
      // WebSocket 长连接代理（ws: true 必须开启，否则无法转发 Upgrade 握手）
      '/ws': {
        target: 'http://127.0.0.1:8080',
        changeOrigin: true,
        ws: true,
      },
    },
  },
})
