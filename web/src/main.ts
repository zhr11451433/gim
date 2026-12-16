// 前端应用顶层装配入口（对标 Go 后端的 main.go）
import { createApp } from 'vue'
import App from './App.vue'
import router from './router'
import './styles/base.css'

// 创建 Vue 实例 -> 挂载路由模块（类似 Gin 注册路由引擎）-> 渲染到 index.html 的 #app 节点
createApp(App).use(router).mount('#app')
