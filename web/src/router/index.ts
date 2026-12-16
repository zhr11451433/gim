// 前端路由配置层（对标 Go 后端的 route/router.go）
// 职责：管理浏览器 URL 路径与页面视图组件（View）的映射关系，以及登录态访问拦截
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import LoginView from '@/views/account/LoginView.vue'
import { CURRENT_USER_STORAGE_KEY } from '@/types/account'

// 路由表定义：RouteRecordRaw[] 是 vue-router 提供的路由配置数组类型
const routes: RouteRecordRaw[] = [
  {
    path: '/',
    // 访问根路径时默认重定向到登录页
    redirect: '/login',
  },
  {
    path: '/login',
    name: 'login',
    component: LoginView,
  },
  {
    path: '/register',
    name: 'register',
    // 注册页按需懒加载，与登录页同为公开路由（无需 requiresAuth 鉴权标记）
    component: () => import('@/views/account/RegisterView.vue'),
  },
  {
    path: '/forgot-password',
    name: 'forgot-password',
    // 忘记密码页按需懒加载，公开路由
    component: () => import('@/views/account/ForgotPasswordView.vue'),
  },
  {
    path: '/home',
    name: 'home',
    // 路由懒加载：只有登录成功真正跳转到 /home 时才加载该组件代码，减小首屏体积
    component: () => import('@/views/home/HomeView.vue'),
    // 自定义路由元信息：标记该页面必须登录后才能访问
    meta: {
      requiresAuth: true,
    },
  },
]

// 创建路由实例，createWebHistory 使用浏览器原生 History 模式（URL 干净无 '#' 号）
const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 全局前置路由守卫（完全可以理解为 Gin 里的认证鉴权 Middleware）
// 每次页面跳转前都会先经过这里：to 是目标路由，_from 是来源路由（加下划线表示暂不使用该参数）
router.beforeEach((to, _from) => {
  const hasLoginUser = Boolean(sessionStorage.getItem(CURRENT_USER_STORAGE_KEY))

  // 如果目标页面需要登录（requiresAuth 为真），但本地没有登录信息，则强制拦截回登录页
  if (to.meta.requiresAuth && !hasLoginUser) {
    return '/login'
  }

  // 返回 true 或不返回任何值表示放行（类似 Gin 中的 c.Next()）
  return true
})

export default router
