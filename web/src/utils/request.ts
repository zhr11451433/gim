// HTTP 请求基础设施层（对标 Go 后端的 database/ 等底层基础设施包）
// 职责：统一管理 Axios 实例、超时配置与错误拦截，业务层不直接引裸 axios
import axios, { type AxiosInstance } from 'axios'
import type { ApiErrorResp } from '@/types/account'

// 创建全局复用的 Axios 实例
// 注意 baseURL 设为相对路径 '/'，这样浏览器请求 http://localhost:5173/account/... 时属于同源请求，
// 不会触发浏览器 CORS 拦截，随后由 vite.config.ts 中的 server.proxy 转发给 8080 端口的 Go 服务
const request: AxiosInstance = axios.create({
  baseURL: '/',
  timeout: 5000,
  headers: {
    'Content-Type': 'application/json',
  },
})

// 响应拦截器：相当于是给所有 HTTP 响应套了一层统一的中间件（类似 Gin 的 Middleware）
request.interceptors.response.use(
  // 第一个回调处理 HTTP 2xx 成功响应：原样放行给上层 api 函数读取 response.data
  (response) => {
    return response
  },
  // 第二个回调处理非 2xx 响应（如后端的 400 参数/密码错误、500 异常）或网络断连
  (error: unknown) => {
    // 默认兜底错误文案
    let message = '请求失败，请稍后重试'

    // 判断是否为 Axios 产生的标准 HTTP 错误，并用泛型 <ApiErrorResp> 声明后端错误 JSON 的结构
    if (axios.isAxiosError<ApiErrorResp>(error)) {
      // 优先读取 Go 后端在 c.JSON(400, gin.H{"error": "..."}) 中返回的具体业务错误原因
      const backendError = error.response?.data?.error
      if (backendError) {
        message = backendError
      } else if (!error.response || error.response.status >= 500) {
        // 当 Go 后端未启动时，Vite 代理转发失败通常会返回 500/502 且没有后端 JSON 体
        message = '无法连接后端服务，请确认 Go 服务（8080 端口）已启动'
      }
    }

    // 统一包装为标准 Error 对象向上抛出，页面层 catch (err) 时只需读取 err.message 即可
    return Promise.reject(new Error(message))
  },
)

export default request
