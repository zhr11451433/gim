// HTTP 请求基础设施层（对标 Go 后端的 database/ 等底层基础设施包）
// 职责：统一管理 Axios 实例、自动注入 JWT 请求头、统一处理业务错误与 401 登录过期
import axios, { type AxiosInstance } from 'axios'
import type { ApiErrorResp } from '@/types/account'
import { clearToken, getToken } from '@/utils/token'

// 创建全局复用的 Axios 实例
// baseURL 设为相对路径 '/'，走 vite.config.ts 的反向代理转发至 Go 8080 端口，避免浏览器 CORS 跨域拦截
const request: AxiosInstance = axios.create({
  baseURL: '/',
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 请求拦截器：在每次 HTTP 请求发出前执行（类似客户端侧的鉴权中间件）
// 1. 如果本地存在 JWT Token，自动按后端 middleware.JWTAuth 的约定注入 Authorization: Bearer <token>
// 2. 如果请求体是 FormData（图片/视频上传），删除默认的 application/json 头，
//    让浏览器自动生成带 boundary 分隔符的 multipart/form-data 请求头，否则 Gin 的 FormFile("file") 会解析失败
request.interceptors.request.use(
  (config) => {
    const token = getToken()
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    if (config.data instanceof FormData) {
      config.headers.delete('Content-Type')
    }
    return config
  },
  (error: unknown) => {
    return Promise.reject(error)
  },
)

// 响应拦截器：统一处理后端返回的 401 鉴权失败与 400/500 业务错误
request.interceptors.response.use(
  (response) => {
    return response
  },
  (error: unknown) => {
    let message = '请求失败，请稍后重试'

    if (axios.isAxiosError<ApiErrorResp>(error)) {
      const status = error.response?.status

      // 401 表示未携带 Token、Token 过期或已被退出拉入 Redis 黑名单
      if (status === 401) {
        clearToken()
        // 这里直接用 window.location 跳回登录页而不 import router，防止 utils/request 与 router 产生循环依赖
        if (window.location.pathname !== '/login') {
          window.location.replace('/login')
        }
        message = '登录状态已失效，请重新登录'
        return Promise.reject(new Error(message))
      }

      // 兼容业务 Handler 的 {"error": "..."} 与中间件的 {"message": "..."} 两种错误字段
      const backendError = error.response?.data?.error || error.response?.data?.message
      if (backendError) {
        message = backendError
      } else if (!error.response || (status !== undefined && status >= 500)) {
        message = '无法连接后端服务，请确认 Go 服务（8080 端口）已启动'
      }
    }

    return Promise.reject(new Error(message))
  },
)

export default request
