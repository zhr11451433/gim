// 好友模块领域类型、接口 DTO 与公共展示辅助函数（对标 Go 后端的 friend/ 包）
import type { UserProfile, UserSex } from '@/types/account'

/**
 * 搜索结果中当前用户与目标用户的好友关系状态枚举：
 * - stranger: 陌生人（展示“+ 加好友”，可点击）
 * - pending:  已发送申请待对方处理（展示“等待验证”，禁用防重复点击）
 * - friend:   已是好友（展示“发消息”，可点击发起私聊）
 */
export type FriendRelationStatus = 'stranger' | 'pending' | 'friend'

/**
 * 好友申请记录状态枚举（严格对齐 Go 后端 friend/domain.go 的常量定义）
 * 0 = 待处理，1 = 已同意，2 = 已拒绝
 */
export type FriendRequestStatus = 0 | 1 | 2

export const FRIEND_REQUEST_STATUS = {
  PENDING: 0 as FriendRequestStatus,
  ACCEPTED: 1 as FriendRequestStatus,
  REJECTED: 2 as FriendRequestStatus,
} as const

/**
 * 好友搜索结果单条用户数据结构
 * 复用 types/account.ts 的 UserProfile，并预留可选 relation_status 字段
 */
export interface SearchUserItem extends UserProfile {
  relation_status?: FriendRelationStatus
}

/**
 * GET /friend/search 查询参数结构
 */
export interface SearchUsersParams {
  keyword: string
  limit?: number
}

/**
 * GET /friend/search 成功响应体结构（HTTP 200）
 */
export interface SearchUsersResp {
  users: SearchUserItem[] | null
}

/**
 * POST /friend/request 发送好友申请请求体结构
 * 不传 from_user_id，由后端直接从 JWT 上下文解析当前用户
 */
export interface SendFriendReq {
  to_user_id: number
  message: string
}

/**
 * POST /friend/request 成功响应体结构（HTTP 200）
 * auto_accepted 为 true 表示对方之前已向我发过申请，后端直接“双向奔赴”自动成为好友
 */
export interface SendFriendResp {
  status: string
  auto_accepted: boolean
}

/**
 * GET /friend/requests 返回的单条好友申请记录（对齐 Go 后端 ReceivedRequestItem）
 */
export interface ReceivedRequestItem {
  request_id: number
  from_user_id: number
  user_name: string
  avatar: string
  signature: string
  sex: UserSex
  message: string
  status: FriendRequestStatus
  created_at: string
  updated_at: string
}

/**
 * GET /friend/requests 成功响应体结构（HTTP 200）
 */
export interface ReceivedRequestsResp {
  list: ReceivedRequestItem[] | null
  pending_count: number
}

/**
 * POST /friend/request/accept 与 /friend/request/reject 共用请求体结构
 */
export interface HandleFriendRequestReq {
  request_id: number
}

/**
 * GET /friend/list 返回的单条真实好友记录（对齐 Go 后端 friend.FriendItem）
 */
export interface FriendProfileItem {
  user_id: number
  user_name: string
  phone_number: string
  avatar: string
  signature: string
  sex: UserSex
  remark: string
  created_at: string
}

/**
 * GET /friend/list 成功响应体结构（HTTP 200）
 */
export interface ListFriendsResp {
  friends: FriendProfileItem[] | null
}

/**
 * POST /friend/remark 修改好友备注名请求体结构（remark 传空串表示清空备注）
 */
export interface UpdateRemarkReq {
  friend_id: number
  remark: string
}

/**
 * 好友操作类接口通用成功响应（同意/拒绝/改备注/删除好友）
 */
export interface FriendActionResp {
  status: string
}

/**
 * 中栏“好友列表”页签下，右侧主舞台当前的视图模式：
 * - none:     未选择任何项（空态引导）
 * - requests: 正在查看“新的朋友”好友申请列表
 * - detail:   正在查看某位好友的详细资料卡
 */
export type ContactsStageView = 'none' | 'requests' | 'detail'

// 无头像时的柔和底色池，按用户 ID 取模分配，确保同一用户在不同列表中头像颜色保持一致
const AVATAR_BG_PALETTE = [
  '#ff7b5c',
  '#3b82f6',
  '#10b981',
  '#8b5cf6',
  '#f59e0b',
  '#ec4899',
] as const

/**
 * 根据用户 ID 返回稳定的兜底头像背景色
 */
export function getUserAvatarBg(userId: number): string {
  return AVATAR_BG_PALETTE[userId % AVATAR_BG_PALETTE.length] ?? '#ff7b5c'
}

/**
 * 提取昵称或备注名的首字符用于无头像兜底展示
 */
export function getUserAvatarText(name: string): string {
  const trimmed = name.trim()
  return trimmed ? trimmed.slice(0, 1).toUpperCase() : 'G'
}

/**
 * 好友展示名优先级：有备注名优先展示备注，否则回退展示好友原昵称
 */
export function getFriendDisplayName(friend: Pick<FriendProfileItem, 'remark' | 'user_name'>): string {
  const remark = friend.remark.trim()
  return remark || friend.user_name
}

/**
 * 手机号脱敏显示：11 位手机号将中间 4 位替换为 ****（如 13800138000 -> 138****8000）
 */
export function maskPhoneNumber(phone: string): string {
  const trimmed = phone.trim()
  if (trimmed.length === 11) {
    return `${trimmed.slice(0, 3)}****${trimmed.slice(7)}`
  }
  if (trimmed.length >= 7) {
    return `${trimmed.slice(0, 3)}****${trimmed.slice(-4)}`
  }
  return trimmed
}

/**
 * 将后端返回的 ISO 时间字符串格式化为友好的本地日期时间（例如 2026-12-31 11:20）
 */
export function formatDateTime(isoText: string): string {
  if (!isoText) {
    return '-'
  }
  const date = new Date(isoText)
  if (Number.isNaN(date.getTime())) {
    return isoText
  }
  const yyyy = date.getFullYear()
  const mm = String(date.getMonth() + 1).padStart(2, '0')
  const dd = String(date.getDate()).padStart(2, '0')
  const hh = String(date.getHours()).padStart(2, '0')
  const min = String(date.getMinutes()).padStart(2, '0')
  return `${yyyy}-${mm}-${dd} ${hh}:${min}`
}
