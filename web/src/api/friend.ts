// 好友模块接口调用层（对标 Go 后端 friend/handler.go 的全部 8 个受保护接口）
// 职责：只负责发起 HTTP 请求与约束入参/出参类型，JWT 请求头与错误提取均由 utils/request.ts 统一处理
import request from '@/utils/request'
import type {
  FriendActionResp,
  HandleFriendRequestReq,
  ListFriendsResp,
  ReceivedRequestsResp,
  SearchUsersParams,
  SearchUsersResp,
  SendFriendReq,
  SendFriendResp,
  UpdateRemarkReq,
} from '@/types/friend'

/**
 * 1. 搜索用户：GET /friend/search?keyword=xxx&limit=20
 */
export async function searchUsersApi(
  params: SearchUsersParams,
): Promise<SearchUsersResp> {
  const response = await request.get<SearchUsersResp>('/friend/search', {
    params,
  })
  return response.data
}

/**
 * 2. 发送好友申请：POST /friend/request
 */
export async function sendFriendRequestApi(
  req: SendFriendReq,
): Promise<SendFriendResp> {
  const response = await request.post<SendFriendResp>('/friend/request', req)
  return response.data
}

/**
 * 3. 查看我收到的好友申请列表：GET /friend/requests
 */
export async function listReceivedRequestsApi(): Promise<ReceivedRequestsResp> {
  const response = await request.get<ReceivedRequestsResp>('/friend/requests')
  return response.data
}

/**
 * 4. 同意好友申请：POST /friend/request/accept
 */
export async function acceptFriendRequestApi(
  req: HandleFriendRequestReq,
): Promise<FriendActionResp> {
  const response = await request.post<FriendActionResp>(
    '/friend/request/accept',
    req,
  )
  return response.data
}

/**
 * 5. 拒绝好友申请：POST /friend/request/reject
 */
export async function rejectFriendRequestApi(
  req: HandleFriendRequestReq,
): Promise<FriendActionResp> {
  const response = await request.post<FriendActionResp>(
    '/friend/request/reject',
    req,
  )
  return response.data
}

/**
 * 6. 查看我的好友列表：GET /friend/list
 */
export async function listFriendsApi(): Promise<ListFriendsResp> {
  const response = await request.get<ListFriendsResp>('/friend/list')
  return response.data
}

/**
 * 7. 修改好友备注名（传空串清空备注）：POST /friend/remark
 */
export async function updateFriendRemarkApi(
  req: UpdateRemarkReq,
): Promise<FriendActionResp> {
  const response = await request.post<FriendActionResp>('/friend/remark', req)
  return response.data
}

/**
 * 8. 双向删除好友：DELETE /friend/:id
 */
export async function deleteFriendApi(
  friendId: number,
): Promise<FriendActionResp> {
  const response = await request.delete<FriendActionResp>(`/friend/${friendId}`)
  return response.data
}
