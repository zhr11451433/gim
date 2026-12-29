<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getProfileApi, logoutApi } from '@/api/account'
import type { UserProfile } from '@/types/account'
import type { SearchUserItem } from '@/types/friend'
import {
  createDemoFriends,
  createDemoSessions,
  formatNowTime,
  type ChatMessage,
  type ChatSession,
  type FriendItem,
  type NavTab,
} from '@/types/chat'
import { clearToken } from '@/utils/token'
import AddFriendModal from './components/AddFriendModal.vue'
import ChatStage from './components/ChatStage.vue'
import NavRail from './components/NavRail.vue'
import SessionListPanel from './components/SessionListPanel.vue'

// 聊天工作台主壳容器：
// 职责：拉取当前登录用户的真实资料（GET /account/profile），协调左/中/右三栏子组件的状态流转
const router = useRouter()

// 当前登录用户真实资料（用于左上角头像展示、个人名片浮层与右侧自己消息的头像）
const profile = ref<UserProfile | null>(null)
const loggingOut = ref<boolean>(false)

// 左侧导航当前激活项：chat(聊天界面) / favorites(收藏) / friends(好友列表)
const activeTab = ref<NavTab>('chat')

// 前端演示会话与好友列表（后续后端好友、会话与消息接口就绪后直接替换为接口数据）
const sessions = ref<ChatSession[]>(createDemoSessions())
const friends = ref<FriendItem[]>(createDemoFriends())

// 当前选中的会话 ID（初始为 null，默认展示干净的空态插画；点击左侧演示会话即进入聊天窗口）
const activeSessionId = ref<string | null>(null)

// 控制“添加好友”居中搜索弹窗的显隐状态
const showAddFriendModal = ref<boolean>(false)

// 顶部轻量提示条状态（用于提示待开发模块入口或接口异常）
const toastMessage = ref<string>('')
let toastTimer: number | null = null

// 计算当前选中的会话对象，传给右侧 ChatStage 渲染
const activeSession = computed<ChatSession | null>(() => {
  if (!activeSessionId.value) {
    return null
  }
  return sessions.value.find((item) => item.id === activeSessionId.value) ?? null
})

// 汇总所有会话的未读角标总数，显示在左侧“聊天界面”图标右上角
const totalUnread = computed<number>(() => {
  return sessions.value.reduce((sum, item) => sum + item.unreadCount, 0)
})

const showToast = (message: string): void => {
  toastMessage.value = message
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer)
  }
  toastTimer = window.setTimeout(() => {
    toastMessage.value = ''
    toastTimer = null
  }, 2600)
}

// 将新发送的消息追加到指定会话，并同步刷新中栏预览文案、时间与排序置顶
const appendSelfMessage = (
  sessionId: string,
  msg: ChatMessage,
  previewText: string,
): void => {
  const index = sessions.value.findIndex((item) => item.id === sessionId)
  if (index < 0) {
    return
  }
  const target = sessions.value[index]
  if (!target) {
    return
  }
  target.messages.push(msg)
  target.lastMessage = previewText
  target.lastTime = msg.timeText

  // 若不是第一条会话，将刚发过消息的会话提升到列表顶部（主流 IM 行为）
  if (index > 0) {
    sessions.value.splice(index, 1)
    sessions.value.unshift(target)
  }
}

// 选中左侧某个会话时，自动清空该会话的未读红点
const handleSelectSession = (sessionId: string): void => {
  activeSessionId.value = sessionId
  const target = sessions.value.find((item) => item.id === sessionId)
  if (target) {
    target.unreadCount = 0
  }
}

// 在好友列表中点击某个好友时，切回聊天页签并直接打开对应私聊会话
const handleStartFriendChat = (friend: FriendItem): void => {
  activeTab.value = 'chat'
  handleSelectSession(friend.sessionId)
}

// 处理右侧聊天框发送文字消息（当前前端本地演示上屏，后续接入 WebSocket 实时发送）
const handleSendText = (content: string): void => {
  if (!activeSessionId.value) {
    return
  }
  const msg: ChatMessage = {
    id: `local-${Date.now()}`,
    senderRole: 'self',
    senderName: profile.value?.user_name || '我',
    msgType: 'text',
    content,
    timeText: formatNowTime(),
  }
  appendSelfMessage(activeSessionId.value, msg, content)
}

// 处理右侧聊天框发送图片/视频消息（文件已通过 POST /upload/image 或 /upload/video 真实落盘）
const handleSendMedia = (payload: { msgType: 'image' | 'video'; url: string }): void => {
  if (!activeSessionId.value) {
    return
  }
  const summary = payload.msgType === 'image' ? '[图片]' : '[视频]'
  const msg: ChatMessage = {
    id: `media-${Date.now()}`,
    senderRole: 'self',
    senderName: profile.value?.user_name || '我',
    msgType: payload.msgType,
    content: summary,
    mediaUrl: payload.url,
    timeText: formatNowTime(),
  }
  appendSelfMessage(activeSessionId.value, msg, summary)
}

const handleCloseSession = (): void => {
  activeSessionId.value = null
}

// 点击搜索结果中的“+ 加好友”（待后端好友申请接口就绪后替换为真实请求）
const handleAddFriendAction = (user: SearchUserItem): void => {
  showToast(`好友申请接口待后端接入（目标用户：${user.user_name} #${user.id}）`)
}

// 点击搜索结果中的“发消息”（后续接入真实好友会话后直接打开对应私聊窗口）
const handleStartChatFromSearch = (user: SearchUserItem): void => {
  showAddFriendModal.value = false
  showToast(`即将与 ${user.user_name} 发起私聊（私聊接口待后端接入）`)
}

// 从左上角头像弹层进入个人资料修改页（头像/昵称/性别/签名）
const handleEditProfile = async (): Promise<void> => {
  await router.push('/profile-setup')
}

// 从左上角头像弹层退出登录：调后端拉黑 JWT -> 清空本地 Token -> 返回登录页
const handleLogout = async (): Promise<void> => {
  if (loggingOut.value) {
    return
  }
  loggingOut.value = true
  try {
    await logoutApi()
  } catch {
    // 即使后端 Token 已过期或网络异常，仍执行本地清理并退出到登录页
  } finally {
    clearToken()
    loggingOut.value = false
    await router.push('/login')
  }
}

onMounted(async () => {
  try {
    const resp = await getProfileApi()
    profile.value = resp.profile
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '加载个人资料失败')
  }
})

onBeforeUnmount(() => {
  if (toastTimer !== null) {
    window.clearTimeout(toastTimer)
    toastTimer = null
  }
})
</script>

<template>
  <div class="im-shell">
    <div v-if="toastMessage" class="shell-toast" role="status">
      {{ toastMessage }}
    </div>

    <NavRail
      v-model:active-tab="activeTab"
      :profile="profile"
      :total-unread="totalUnread"
      :logging-out="loggingOut"
      @edit-profile="handleEditProfile"
      @logout="handleLogout"
    />

    <SessionListPanel
      :active-tab="activeTab"
      :sessions="sessions"
      :friends="friends"
      :active-session-id="activeSessionId"
      @select-session="handleSelectSession"
      @start-friend-chat="handleStartFriendChat"
      @open-add-friend="showAddFriendModal = true"
      @notify="showToast"
    />

    <ChatStage
      :session="activeSession"
      :current-user="profile"
      @send-text="handleSendText"
      @send-media="handleSendMedia"
      @close-session="handleCloseSession"
    />

    <AddFriendModal
      :visible="showAddFriendModal"
      @close="showAddFriendModal = false"
      @add-friend="handleAddFriendAction"
      @start-chat="handleStartChatFromSearch"
    />
  </div>
</template>

<style scoped>
.im-shell {
  position: relative;
  width: 100%;
  height: 100vh;
  display: flex;
  overflow: hidden;
  background-color: #ffffff;
}

.shell-toast {
  position: fixed;
  top: 18px;
  left: 50%;
  transform: translateX(-50%);
  padding: 9px 18px;
  border-radius: 999px;
  background-color: rgba(17, 24, 39, 0.88);
  color: #ffffff;
  font-size: 13px;
  font-weight: 500;
  box-shadow: 0 10px 28px rgba(15, 23, 42, 0.2);
  z-index: 80;
  pointer-events: none;
}
</style>
