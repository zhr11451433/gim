// 好友模块领域类型与接口 DTO 定义（对标 Go 后端的 friend/ 包）
// 直接复用 types/account.ts 的 UserProfile，与 Go 中 friend 复用 user_account.ProfileResp 的架构保持一致
import type { UserProfile } from '@/types/account'

/**
 * 搜索结果中当前用户与目标用户的好友关系状态枚举：
 * - stranger: 陌生人（展示“+ 加好友”，可点击）
 * - pending:  已发送申请待对方处理（展示“等待验证”，禁用防重复点击）
 * - friend:   已是好友（展示“发消息”，可点击发起私聊）
 */
export type FriendRelationStatus = 'stranger' | 'pending' | 'friend'

/**
 * 好友搜索结果单条用户数据结构
 * relation_status 设为可选属性（'?'）：
 * 当前后端 GET /friend/search 仅返回基础资料时默认按 'stranger' 处理；
 * 后续后端补齐好友关系表并返回 relation_status 字段后，前端无需改动即可自动展示对应按钮状态
 */
export interface SearchUserItem extends UserProfile {
  relation_status?: FriendRelationStatus
}

/**
 * GET /friend/search 查询参数结构（对齐 Go 后端 SearchUsersReq 的 form tag）
 */
export interface SearchUsersParams {
  keyword: string
  limit?: number
}

/**
 * GET /friend/search 成功响应体结构（HTTP 200）
 * 对应 Go 后端 friend/handler.go 中的 c.JSON(http.StatusOK, gin.H{"users": users})
 */
export interface SearchUsersResp {
  users: SearchUserItem[] | null
}
