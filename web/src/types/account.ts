// 账号模块领域类型与接口 DTO 定义（对标 Go 后端的 user_account/domain.go 与 Req / Resp 结构体）
// TS 的 interface 仅用于编译期静态类型校验，编译为浏览器 JS 后会被完全擦除，零运行时开销

/**
 * 登录页表单 UI 绑定状态（前端组件内部习惯使用小驼峰命名）
 */
export interface LoginForm {
  phoneNumber: string
  password: string
}

/**
 * 注册页表单 UI 绑定状态（前端组件内部使用小驼峰命名）
 */
export interface RegisterForm {
  phoneNumber: string
  nickName: string
  password: string
  code: string
}

/**
 * 忘记密码页表单 UI 绑定状态（前端组件内部使用小驼峰命名）
 */
export interface ForgotPasswordForm {
  phoneNumber: string
  newPassword: string
  code: string
}

/**
 * POST /account/login 请求体结构
 * 字段名严格对齐 Go 后端 LoginReq 的 json tag：`phone_number` 与 `password`
 */
export interface LoginReq {
  phone_number: string
  password: string
}

/**
 * POST /account/login 成功响应体结构（HTTP 200）
 * 字段名严格对齐 Go 后端 handler.go 中 Login 返回的字段
 */
export interface LoginResp {
  status: string
  account_name: string
  account_id: number
}

/**
 * POST /account/register 请求体结构
 * 字段名严格对齐 Go 后端 RegisterReq 的 json tag
 */
export interface RegisterReq {
  user_name: string
  phone_number: string
  password: string
  code: string
}

/**
 * POST /account/register 成功响应体结构（HTTP 200）
 * 对应 Go 后端 handler.go 中的 c.JSON(http.StatusOK, gin.H{"status": "注册成功"})
 */
export interface RegisterResp {
  status: string
}

/**
 * POST /account/updatepassword 请求体结构
 * 字段名严格对齐 Go 后端 UpdatePasswordReq 的 json tag：`phone_number`、`password`、`code`
 */
export interface UpdatePasswordReq {
  phone_number: string
  password: string
  code: string
}

/**
 * POST /account/updatepassword 成功响应体结构（HTTP 200）
 * 对应 Go 后端 handler.go 中的 c.JSON(http.StatusOK, gin.H{"status": "密码更新成功"})
 */
export interface UpdatePasswordResp {
  status: string
}

/**
 * 登录或注册成功后存入 sessionStorage 供占位主页展示的统一会话结构
 * account_id 后的 '?' 表示可选属性（类似 Go 中的指针字段 *uint64 或 omitempty）：
 * 登录成功时带有数据库返回的 account_id，注册成功时后端暂未返回 ID 则不传该字段
 */
export interface SessionUser {
  status: string
  account_name: string
  account_id?: number
}

/**
 * Go 后端统一错误响应体结构（HTTP 400 / 500）
 * 对应后端的 c.JSON(http.StatusBadRequest, gin.H{"error": "..."})
 */
export interface ApiErrorResp {
  error?: string
}

/**
 * 浏览器 sessionStorage 中存储当前已验证用户信息的键名常量
 */
export const CURRENT_USER_STORAGE_KEY = 'gim_current_user'
