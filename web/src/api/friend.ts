// 好友模块接口调用层（对标 Go 后端 friend/handler.go 的客户端映射）
// 职责：只负责发起 HTTP 请求与约束入参/出参类型，不包含任何页面状态或 UI 逻辑
import request from '@/utils/request'
import type { SearchUsersParams, SearchUsersResp } from '@/types/friend'

/**
 * 按完整手机号（后端优先精准查）或昵称关键词（后端模糊查）搜索用户
 * GET /friend/search?keyword=xxx&limit=20
 * 请求会自动经由 utils/request.ts 拦截器注入 Authorization: Bearer <token>
 */
export async function searchUsersApi(
  params: SearchUsersParams,
): Promise<SearchUsersResp> {
  // Axios 的 get<T>(url, { params }) 会自动把 params 对象编码为 URL Query 字符串（并处理中文转义）
  const response = await request.get<SearchUsersResp>('/friend/search', {
    params,
  })
  return response.data
}
