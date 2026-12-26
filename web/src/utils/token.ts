// JWT Token 本地存储工具层（单一数据源，供请求拦截器、路由守卫与各页面统一调用）
// 使用 localStorage 持久化存储，关闭标签页后在 Token 有效期内仍可保持登录态；
// 单独抽离成工具文件可避免 request.ts 与 router/index.ts 产生循环依赖

const ACCESS_TOKEN_KEY = 'gim_access_token'
const LEGACY_USER_KEY = 'gim_current_user'

/**
 * 读取本地保存的 JWT Token
 */
export function getToken(): string | null {
  return localStorage.getItem(ACCESS_TOKEN_KEY)
}

/**
 * 登录或注册成功后写入后端签发的 JWT Token
 */
export function setToken(token: string): void {
  localStorage.setItem(ACCESS_TOKEN_KEY, token)
}

/**
 * 退出登录或 Token 失效（401）时彻底清理本地凭证
 */
export function clearToken(): void {
  localStorage.removeItem(ACCESS_TOKEN_KEY)
  sessionStorage.removeItem(LEGACY_USER_KEY)
}
