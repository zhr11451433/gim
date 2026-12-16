// 账号模块接口调用层（对标 Go 后端的 repo 数据访问层）
// 职责：只负责收发 HTTP 数据并声明入参/出参类型，不包含任何页面 UI 逻辑
import request from '@/utils/request'
import type {
  LoginReq,
  LoginResp,
  RegisterReq,
  RegisterResp,
  UpdatePasswordReq,
  UpdatePasswordResp,
} from '@/types/account'

/**
 * 调用后端登录接口 POST /account/login
 * async 函数在 TS 中始终返回 Promise<T>，调用方使用 await 即可像 Go 同步代码一样拿到 LoginResp
 */
export async function loginApi(req: LoginReq): Promise<LoginResp> {
  const response = await request.post<LoginResp>('/account/login', req)
  return response.data
}

/**
 * 调用后端注册接口 POST /account/register
 * 同样走统一的 request 实例：自动经过 Vite 反向代理解决跨域，并由响应拦截器统一提取后端 400 错误文案
 */
export async function registerApi(req: RegisterReq): Promise<RegisterResp> {
  const response = await request.post<RegisterResp>('/account/register', req)
  return response.data
}

/**
 * 调用后端忘记密码（重置密码）接口 POST /account/updatepassword
 * 成功时返回 { status: "密码更新成功" }；失败时由响应拦截器统一抛出后端具体错误原因
 */
export async function updatePasswordApi(
  req: UpdatePasswordReq,
): Promise<UpdatePasswordResp> {
  const response = await request.post<UpdatePasswordResp>(
    '/account/updatepassword',
    req,
  )
  return response.data
}
