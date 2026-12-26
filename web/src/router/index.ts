// 前端路由配置层（对标 Go 后端的 route/router.go）
// 职责：管理浏览器 URL 路径与页面视图组件（View）的映射关系，以及基于 JWT Token 的访问拦截
import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import LoginView from '@/views/account/LoginView.vue'
import { getToken } from '@/utils/token'

// 路由表定义：公开认证路由（/login、/register、/forgot-password）与受保护路由（/profile-setup、/home）清晰分离
const routes: RouteRecordRaw[] = [
  {
    path: '/',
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
    component: () => import('@/views/account/RegisterView.vue'),
  },
  {
    path: '/forgot-password',
    name: 'forgot-password',
    component: () => import('@/views/account/ForgotPasswordView.vue'),
  },
  {
    path: '/profile-setup',
    name: 'profile-setup',
    // 新用户注册后进入的个人资料完善页，需要已持有注册签发的 JWT Token 才能访问
    component: () => import('@/views/account/ProfileSetupView.vue'),
    meta: {
      requiresAuth: true,
    },
  },
  {
    path: '/home',
    name: 'home',
    // 聊天主界面占位页，登录直达或资料完善保存后进入
    component: () => import('@/views/home/HomeView.vue'),
    meta: {
      requiresAuth: true,
    },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

// 全局前置路由守卫（对标 Gin 的 JWTAuth 中间件）
// 校验本地是否存在 JWT Token；未持有 Token 访问受保护页面时强制拦截回登录页
router.beforeEach((to, _from) => {
  const hasToken = Boolean(getToken())

  if (to.meta.requiresAuth && !hasToken) {
    return '/login'
  }

  return true
})

export default router
