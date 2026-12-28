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
 * 注册页表单 UI 绑定状态（注册阶段仅需手机号、密码、验证码，昵称放到注册后的资料完善页设置）
 */
export interface RegisterForm {
  phoneNumber: string
  password: string
  code: string
}

/**
 * 忘记密码页表单 UI 绑定状态
 */
export interface ForgotPasswordForm {
  phoneNumber: string
  newPassword: string
  code: string
}

/**
 * 用户性别枚举值（严格对齐 Go 后端 domain.go：0=保密/未知、1=男、2=女）
 * 使用 TS 字面量联合类型，编译期即可防止传入 0/1/2 以外的非法数字
 */
export type UserSex = 0 | 1 | 2

/**
 * 性别单选按钮组选项结构
 */
export interface SexOption {
  value: UserSex
  label: string
}

/**
 * 性别选择器展示顺序：男 / 女 / 保密
 */
export const USER_SEX_OPTIONS: readonly SexOption[] = [
  { value: 1, label: '男' },
  { value: 2, label: '女' },
  { value: 0, label: '保密' },
]

/**
 * 性别枚举值到中文展示文案的映射表，供个人主页与聊天侧边栏复用
 */
export const USER_SEX_LABEL_MAP: Record<UserSex, string> = {
  0: '保密',
  1: '男',
  2: '女',
}

/**
 * 个人资料完善页表单 UI 绑定状态
 */
export interface ProfileSetupForm {
  nickName: string
  sex: UserSex
  signature: string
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
 * 对齐 Go 后端 handler.go 中 Login 返回的字段（含 JWT token）
 */
export interface LoginResp {
  status: string
  account_name: string
  account_id: number
  token: string
}

/**
 * POST /account/register 请求体结构（对齐 Go 后端去掉 user_name 后的 RegisterReq）
 */
export interface RegisterReq {
  phone_number: string
  password: string
  code: string
}

/**
 * POST /account/register 成功响应体结构（HTTP 200）
 * 注册即登录：后端已直接签发 JWT token，与 LoginResp 字段保持一致
 */
export interface RegisterResp {
  status: string
  account_name: string
  account_id: number
  token: string
}

/**
 * POST /account/updatepassword 请求体结构
 */
export interface UpdatePasswordReq {
  phone_number: string
  password: string
  code: string
}

/**
 * POST /account/updatepassword 成功响应体结构（HTTP 200）
 */
export interface UpdatePasswordResp {
  status: string
}

/**
 * 用户个人资料领域模型（对齐 Go 后端 ProfileResp 的 json tag）
 */
export interface UserProfile {
  id: number
  user_name: string
  phone_number: string
  avatar: string
  signature: string
  sex: UserSex
}

/**
 * GET /account/profile 成功响应体结构（HTTP 200）
 */
export interface GetProfileResp {
  profile: UserProfile
}

/**
 * POST /account/updateprofile 请求体结构
 * TS 的可选属性 '?' 与 Go 后端的指针字段（*string / *uint8）语义一一对应：
 * 未传的字段在 JSON 中省略（Go 收到 nil，不修改该列），传入具体值则更新对应字段
 */
export interface UpdateProfileReq {
  user_name?: string
  signature?: string
  avatar?: string
  sex?: UserSex
}

/**
 * POST /account/updateprofile 成功响应体结构（HTTP 200）
 */
export interface UpdateProfileResp {
  status: string
  new_profile: UserProfile
}

/**
 * POST /account/logout 成功响应体结构（HTTP 200）
 */
export interface LogoutResp {
  status: string
}

/**
 * GET /account/check-username 成功响应体结构（HTTP 200）
 * 对应 Go 后端布隆过滤器 + MySQL 二次确认返回的可用状态（true=可用，false=已被占用）
 */
export interface CheckUserNameResp {
  available: boolean
}

/**
 * Go 后端统一错误响应体结构
 * 普通业务 Handler 返回 {"error": "..."}，JWTAuth 中间件 401 返回 {"message": "..."}
 */
export interface ApiErrorResp {
  error?: string
  message?: string
}
