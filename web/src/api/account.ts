// 账号模块接口调用层（对标 Go 后端的 repo 数据访问层）
// 职责：只负责收发 HTTP 数据并声明入参/出参类型，不包含任何页面 UI 逻辑
import request from '@/utils/request'
import type {
  CheckUserNameResp,
  GetProfileResp,
  LoginReq,
  LoginResp,
  LogoutResp,
  RegisterReq,
  RegisterResp,
  UpdatePasswordReq,
  UpdatePasswordResp,
  UpdateProfileReq,
  UpdateProfileResp,
} from '@/types/account'

/**
 * 调用后端登录接口 POST /account/login（公开路由）
 */
export async function loginApi(req: LoginReq): Promise<LoginResp> {
  const response = await request.post<LoginResp>('/account/login', req)
  return response.data
}

/**
 * 调用后端注册接口 POST /account/register（公开路由，注册即返回 JWT token）
 */
export async function registerApi(req: RegisterReq): Promise<RegisterResp> {
  const response = await request.post<RegisterResp>('/account/register', req)
  return response.data
}

/**
 * 调用后端忘记密码（重置密码）接口 POST /account/updatepassword（公开路由）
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

/**
 * 调用后端退出登录接口 POST /account/logout（受 JWT 保护，后端会将当前 token 加入 Redis 黑名单）
 */
export async function logoutApi(): Promise<LogoutResp> {
  const response = await request.post<LogoutResp>('/account/logout')
  return response.data
}

/**
 * 调用后端获取个人资料接口 GET /account/profile（受 JWT 保护，自动携带 Authorization 请求头）
 */
export async function getProfileApi(): Promise<GetProfileResp> {
  const response = await request.get<GetProfileResp>('/account/profile')
  return response.data
}

/**
 * 调用后端更新个人资料接口 POST /account/updateprofile（受 JWT 保护）
 */
export async function updateProfileApi(
  req: UpdateProfileReq,
): Promise<UpdateProfileResp> {
  const response = await request.post<UpdateProfileResp>(
    '/account/updateprofile',
    req,
  )
  return response.data
}

/**
 * 调用后端实时昵称查重接口 GET /account/check-username?user_name=...（公开路由）
 * 使用 Axios 的 params 传参会自动对中文与特殊字符做 URL 编码，避免手动拼字符串出错
 */
export async function checkUserNameApi(
  userName: string,
): Promise<CheckUserNameResp> {
  const response = await request.get<CheckUserNameResp>(
    '/account/check-username',
    {
      params: { user_name: userName },
    },
  )
  return response.data
}

// TODO: 头像文件上传接口预留位
// 待后端完成文件上传模块后，在此补充 uploadAvatarApi(file: File): Promise<{ url: string }>
// 前端选图后先上传拿 URL，再把 URL 传入上方的 updateProfileApi({ avatar: url })
