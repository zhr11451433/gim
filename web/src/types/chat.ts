// 聊天主页面领域类型定义与前端演示数据工厂
// 说明：当前后端尚未开发会话/好友/消息表，先通过清晰的类型边界把 UI 骨架与交互闭环搭稳；
// 后续接入好友、群组、消息与 WebSocket 接口时，只需替换数据源，三栏子组件结构可平滑复用。
import type { UserSex } from '@/types/account'

/**
 * 左侧窄导航栏的 3 个主功能页签：
 * chat = 聊天界面, favorites = 收藏, friends = 好友列表
 */
export type NavTab = 'chat' | 'favorites' | 'friends'

/**
 * 聊天消息内容类型（对齐 doc.md 设计约定：文本 / 图片 / 视频）
 */
export type MessageType = 'text' | 'image' | 'video'

/**
 * 单条聊天消息结构
 */
export interface ChatMessage {
  /** 客户端或服务端生成的消息唯一 ID */
  id: string
  /** 发送方角色：self=当前登录用户自己，peer=对方/群成员 */
  senderRole: 'self' | 'peer'
  /** 发送者昵称 */
  senderName: string
  /** 消息类型：text / image / video */
  msgType: MessageType
  /** 文本消息正文，或媒体消息的简短摘要 */
  content: string
  /** 图片或视频消息的访问路径（如后端上传返回的 /files/images/... 或 /files/videos/...） */
  mediaUrl?: string
  /** 展示用时间字符串（例如 "20:19"） */
  timeText: string
}

/**
 * 中栏最近会话条目结构（私聊与群聊统一抽象，对齐 doc.md 会话模块规划）
 */
export interface ChatSession {
  id: string
  name: string
  isGroup: boolean
  /** 演示会话头像占位文字 */
  avatarText: string
  /** 演示会话头像底色 */
  avatarBg: string
  /** 列表第二行展示的最后一条消息预览 */
  lastMessage: string
  /** 列表右上角展示的最后活跃时间 */
  lastTime: string
  /** 未读消息数（为 0 时不显示红点角标） */
  unreadCount: number
  /** 私聊在线状态（演示用） */
  online?: boolean
  /** 群聊成员数（仅群聊有值） */
  memberCount?: number
  /** 该会话内的消息流 */
  messages: ChatMessage[]
}

/**
 * 好友列表条目结构（预留，后续直接对接后端好友列表接口）
 */
export interface FriendItem {
  id: string
  sessionId: string
  name: string
  phone: string
  signature: string
  sex: UserSex
  avatarText: string
  avatarBg: string
  online: boolean
}

/**
 * 生成当前时间 HH:mm 格式字符串，用于新发送消息的时间戳展示
 */
export function formatNowTime(): string {
  const now = new Date()
  const hours = String(now.getHours()).padStart(2, '0')
  const minutes = String(now.getMinutes()).padStart(2, '0')
  return `${hours}:${minutes}`
}

/**
 * 创建 2 条演示会话（1 个私聊 + 1 个群聊），用于预览三栏排版与聊天窗口交互
 * 在演示会话中点击底部图片/视频按钮，会真实调用后端 POST /upload/image 与 POST /upload/video 接口
 */
export function createDemoSessions(): ChatSession[] {
  return [
    {
      id: 'demo-direct-1',
      name: 'GIM 小助手',
      isGroup: false,
      avatarText: '助',
      avatarBg: '#ff6b4a',
      lastMessage: '欢迎来到 GIM！试试点击下方图片或视频按钮上传文件吧',
      lastTime: '20:19',
      unreadCount: 2,
      online: true,
      messages: [
        {
          id: 'm-101',
          senderRole: 'peer',
          senderName: 'GIM 小助手',
          msgType: 'text',
          content: '你好！这是 GIM 聊天主界面的演示私聊会话。',
          timeText: '20:18',
        },
        {
          id: 'm-102',
          senderRole: 'peer',
          senderName: 'GIM 小助手',
          msgType: 'text',
          content:
            '底部的图片与视频按钮已经直连你的 Go 后端上传接口（/upload/image 与 /upload/video），你可以直接发送一张图片或一段 MP4 实测上传与回显！',
          timeText: '20:19',
        },
      ],
    },
    {
      id: 'demo-group-1',
      name: 'GIM 研发测试群',
      isGroup: true,
      avatarText: '群',
      avatarBg: '#3b82f6',
      lastMessage: 'Alice: 后端图片与视频上传接口已经跑通了',
      lastTime: '昨天 19:40',
      unreadCount: 0,
      memberCount: 4,
      messages: [
        {
          id: 'm-201',
          senderRole: 'peer',
          senderName: 'Bob',
          msgType: 'text',
          content: 'JWT、个人资料和布隆过滤器昵称查重都联调完成了。',
          timeText: '昨天 19:35',
        },
        {
          id: 'm-202',
          senderRole: 'peer',
          senderName: 'Alice',
          msgType: 'text',
          content: '后端图片与视频上传接口已经跑通了，接下来准备对接好友与 WebSocket！',
          timeText: '昨天 19:40',
        },
      ],
    },
  ]
}

/**
 * 创建演示好友列表，方便预览左侧“好友列表”页签并一键跳转对应私聊
 */
export function createDemoFriends(): FriendItem[] {
  return [
    {
      id: 'friend-1',
      sessionId: 'demo-direct-1',
      name: 'GIM 小助手',
      phone: '13800138000',
      signature: 'GIM 实时通讯演示助手，随时测试消息与文件上传',
      sex: 0,
      avatarText: '助',
      avatarBg: '#ff6b4a',
      online: true,
    },
  ]
}
