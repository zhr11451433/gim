<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { getProfileApi, logoutApi } from '@/api/account'
import {
  acceptFriendRequestApi,
  deleteFriendApi,
  listFriendsApi,
  listReceivedRequestsApi,
  rejectFriendRequestApi,
  updateFriendRemarkApi,
} from '@/api/friend'
import type { UserProfile } from '@/types/account'
import {
  createDemoSessions,
  formatNowTime,
  type ChatMessage,
  type ChatSession,
  type NavTab,
} from '@/types/chat'
import {
  getFriendDisplayName,
  getUserAvatarBg,
  getUserAvatarText,
  type ContactsStageView,
  type FriendProfileItem,
  type ReceivedRequestItem,
  type SearchUserItem,
} from '@/types/friend'
import { clearToken } from '@/utils/token'
import AddFriendModal from './components/AddFriendModal.vue'
import ChatStage from './components/ChatStage.vue'
import FriendDetailPanel from './components/FriendDetailPanel.vue'
import FriendRequestsPanel from './components/FriendRequestsPanel.vue'
import NavRail from './components/NavRail.vue'
import SessionListPanel from './components/SessionListPanel.vue'

// 聊天工作台主壳容器：
// 职责：拉取当前用户资料与真实好友模块数据，统一协调左/中/右三栏子组件及弹窗的状态流转
const router = useRouter()

// 当前登录用户真实资料
const profile = ref<UserProfile | null>(null)
const loggingOut = ref<boolean>(false)

// 左侧导航当前激活项：chat(聊天界面) / favorites(收藏) / friends(好友列表)
const activeTab = ref<NavTab>('chat')

// 前端演示会话列表（后续后端会话与消息模块就绪后直接替换为真实接口数据）
const sessions = ref<ChatSession[]>(createDemoSessions())
const activeSessionId = ref<string | null>(null)

// 真实好友模块状态：好友列表、收到的好友申请列表、待处理角标计数与加载/提交锁
const friends = ref<FriendProfileItem[]>([])
const friendsLoading = ref<boolean>(false)
const receivedRequests = ref<ReceivedRequestItem[]>([])
const requestsLoading = ref<boolean>(false)
const pendingRequestCount = ref<number>(0)
const handlingRequestId = ref<number | null>(null)
const savingRemark = ref<boolean>(false)
const deletingFriend = ref<boolean>(false)

// 通讯录页签下右侧主舞台的当前视图状态（空态 / 新的朋友 / 好友详情）
const contactsView = ref<ContactsStageView>('none')
const selectedFriendId = ref<number | null>(null)

// 控制“添加好友”居中搜索弹窗显隐
const showAddFriendModal = ref<boolean>(false)

// 顶部轻量提示条状态
const toastMessage = ref<string>('')
let toastTimer: number | null = null

const activeSession = computed<ChatSession | null>(() => {
  if (!activeSessionId.value) {
    return null
  }
  return sessions.value.find((item) => item.id === activeSessionId.value) ?? null
})

const totalUnread = computed<number>(() => {
  return sessions.value.reduce((sum, item) => sum + item.unreadCount, 0)
})

// 提取所有真实好友的用户 ID 传给搜索弹窗，用于自动识别搜索结果中的“已是好友”
const friendIds = computed<number[]>(() => {
  return friends.value.map((item) => item.user_id)
})

// 根据选中的好友 ID 查找对应的好友详情对象
const selectedFriend = computed<FriendProfileItem | null>(() => {
  if (selectedFriendId.value === null) {
    return null
  }
  return (
    friends.value.find((item) => item.user_id === selectedFriendId.value) ?? null
  )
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

// 拉取真实好友列表（GET /friend/list）
const loadFriends = async (silent = false): Promise<void> => {
  friendsLoading.value = true
  try {
    const resp = await listFriendsApi()
    friends.value = resp.friends ?? []
    // 若当前右侧正在查看的好友已不在列表中（例如对方刚刚删除了我），自动退出详情页
    if (
      selectedFriendId.value !== null &&
      !friends.value.some((item) => item.user_id === selectedFriendId.value)
    ) {
      selectedFriendId.value = null
      if (contactsView.value === 'detail') {
        contactsView.value = 'none'
      }
    }
  } catch (err: unknown) {
    if (!silent) {
      showToast(err instanceof Error ? err.message : '加载好友列表失败')
    }
  } finally {
    friendsLoading.value = false
  }
}

// 拉取我收到的好友申请列表与待处理角标数（GET /friend/requests）
const loadReceivedRequests = async (silent = false): Promise<void> => {
  requestsLoading.value = true
  try {
    const resp = await listReceivedRequestsApi()
    receivedRequests.value = resp.list ?? []
    pendingRequestCount.value = resp.pending_count ?? 0
  } catch (err: unknown) {
    if (!silent) {
      showToast(err instanceof Error ? err.message : '加载好友申请失败')
    }
  } finally {
    requestsLoading.value = false
  }
}

// 同时静默刷新好友列表与好友申请（用于进入工作台、切到好友页签、双向奔赴自动加好友等场景）
const refreshFriendData = async (silent = true): Promise<void> => {
  await Promise.all([loadFriends(silent), loadReceivedRequests(silent)])
}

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

  if (index > 0) {
    sessions.value.splice(index, 1)
    sessions.value.unshift(target)
  }
}

const handleSelectSession = (sessionId: string): void => {
  activeSessionId.value = sessionId
  const target = sessions.value.find((item) => item.id === sessionId)
  if (target) {
    target.unreadCount = 0
  }
}

// 统一构造某位真实好友对应的本地私聊演示会话 ID（后续接真实会话模块后可直接替换为后端 session_id）
const buildFriendSessionId = (friendId: number): string => {
  return `friend-${friendId}`
}

// 点击“发消息”时：若会话列表中尚无与该好友的私聊窗口则动态创建并置顶，随后切回聊天页签打开窗口
const openOrCreatePrivateSession = (
  userId: number,
  displayName: string,
): void => {
  const sessionId = buildFriendSessionId(userId)
  const existing = sessions.value.find((item) => item.id === sessionId)

  if (existing) {
    existing.name = displayName
    existing.avatarText = getUserAvatarText(displayName)
  } else {
    sessions.value.unshift({
      id: sessionId,
      name: displayName,
      isGroup: false,
      avatarText: getUserAvatarText(displayName),
      avatarBg: getUserAvatarBg(userId),
      lastMessage: '你们已成为好友，打个招呼吧',
      lastTime: formatNowTime(),
      unreadCount: 0,
      online: true,
      messages: [],
    })
  }

  activeTab.value = 'chat'
  handleSelectSession(sessionId)
}

// 中栏点击“新的朋友”：右侧主舞台切换为好友申请列表，并拉取最新申请数据
const handleOpenFriendRequests = (): void => {
  contactsView.value = 'requests'
  selectedFriendId.value = null
  void loadReceivedRequests(false)
}

// 中栏点击某位好友：右侧主舞台切换为好友详情资料卡
const handleSelectFriend = (friendId: number): void => {
  selectedFriendId.value = friendId
  contactsView.value = 'detail'
}

// 同意好友申请（POST /friend/request/accept）-> 同步刷新申请列表与好友列表
const handleAcceptRequest = async (requestId: number): Promise<void> => {
  if (handlingRequestId.value !== null) {
    return
  }
  handlingRequestId.value = requestId
  try {
    const resp = await acceptFriendRequestApi({ request_id: requestId })
    showToast(resp.status || '已同意好友申请')
    await refreshFriendData(true)
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '操作失败，请稍后重试')
    await loadReceivedRequests(true)
  } finally {
    handlingRequestId.value = null
  }
}

// 拒绝好友申请（POST /friend/request/reject）-> 同步刷新申请列表与红点计数
const handleRejectRequest = async (requestId: number): Promise<void> => {
  if (handlingRequestId.value !== null) {
    return
  }
  handlingRequestId.value = requestId
  try {
    const resp = await rejectFriendRequestApi({ request_id: requestId })
    showToast(resp.status || '已拒绝好友申请')
    await loadReceivedRequests(true)
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '操作失败，请稍后重试')
    await loadReceivedRequests(true)
  } finally {
    handlingRequestId.value = null
  }
}

// 修改好友备注名（POST /friend/remark）-> 实时更新详情、中栏好友列表及已打开的私聊标题
const handleUpdateRemark = async (payload: {
  friendId: number
  remark: string
}): Promise<void> => {
  if (savingRemark.value) {
    return
  }
  savingRemark.value = true
  try {
    const resp = await updateFriendRemarkApi({
      friend_id: payload.friendId,
      remark: payload.remark,
    })
    const target = friends.value.find((item) => item.user_id === payload.friendId)
    if (target) {
      target.remark = payload.remark
      const newDisplayName = getFriendDisplayName(target)
      const session = sessions.value.find(
        (item) => item.id === buildFriendSessionId(payload.friendId),
      )
      if (session) {
        session.name = newDisplayName
        session.avatarText = getUserAvatarText(newDisplayName)
      }
    }
    showToast(resp.status || '备注修改成功')
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '修改备注失败')
  } finally {
    savingRemark.value = false
  }
}

// 双向删除好友（DELETE /friend/:id）-> 移除本地好友记录与对应私聊会话，关闭详情页
const handleDeleteFriend = async (friend: FriendProfileItem): Promise<void> => {
  if (deletingFriend.value) {
    return
  }
  deletingFriend.value = true
  try {
    const resp = await deleteFriendApi(friend.user_id)
    friends.value = friends.value.filter((item) => item.user_id !== friend.user_id)
    selectedFriendId.value = null
    contactsView.value = 'none'

    // 同步清理前端本地对应的私聊会话（与 doc.md 中“删除好友不保留会话”约定一致）
    const sessionId = buildFriendSessionId(friend.user_id)
    sessions.value = sessions.value.filter((item) => item.id !== sessionId)
    if (activeSessionId.value === sessionId) {
      activeSessionId.value = null
    }

    showToast(resp.status || '已删除好友')
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '删除好友失败')
  } finally {
    deletingFriend.value = false
  }
}

const handleStartChatWithFriend = (friend: FriendProfileItem): void => {
  openOrCreatePrivateSession(friend.user_id, getFriendDisplayName(friend))
}

const handleStartChatFromSearch = (user: SearchUserItem): void => {
  showAddFriendModal.value = false
  const existingFriend = friends.value.find((item) => item.user_id === user.id)
  const displayName = existingFriend
    ? getFriendDisplayName(existingFriend)
    : user.user_name
  openOrCreatePrivateSession(user.id, displayName)
}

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

const handleSendMedia = (payload: {
  msgType: 'image' | 'video'
  url: string
}): void => {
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

const handleEditProfile = async (): Promise<void> => {
  await router.push('/profile-setup')
}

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

// 切到“好友列表”页签时静默刷新一次好友列表与好友申请，在接入 WebSocket 推送前方便双开窗口实时联调
watch(activeTab, (tab) => {
  if (tab === 'friends') {
    void refreshFriendData(true)
  }
})

onMounted(async () => {
  try {
    const resp = await getProfileApi()
    profile.value = resp.profile
  } catch (err: unknown) {
    showToast(err instanceof Error ? err.message : '加载个人资料失败')
  }
  await refreshFriendData(true)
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
      :pending-friend-requests="pendingRequestCount"
      :logging-out="loggingOut"
      @edit-profile="handleEditProfile"
      @logout="handleLogout"
    />

    <SessionListPanel
      :active-tab="activeTab"
      :sessions="sessions"
      :friends="friends"
      :friends-loading="friendsLoading"
      :pending-friend-requests="pendingRequestCount"
      :active-session-id="activeSessionId"
      :contacts-view="contactsView"
      :selected-friend-id="selectedFriendId"
      @select-session="handleSelectSession"
      @select-friend="handleSelectFriend"
      @open-friend-requests="handleOpenFriendRequests"
      @open-add-friend="showAddFriendModal = true"
      @notify="showToast"
    />

    <template v-if="activeTab === 'friends'">
      <FriendRequestsPanel
        v-if="contactsView === 'requests'"
        :requests="receivedRequests"
        :loading="requestsLoading"
        :handling-request-id="handlingRequestId"
        @refresh="loadReceivedRequests(false)"
        @accept="handleAcceptRequest"
        @reject="handleRejectRequest"
      />

      <FriendDetailPanel
        v-else-if="contactsView === 'detail' && selectedFriend"
        :friend="selectedFriend"
        :saving-remark="savingRemark"
        :deleting="deletingFriend"
        @update-remark="handleUpdateRemark"
        @delete-friend="handleDeleteFriend"
        @start-chat="handleStartChatWithFriend"
      />

      <section v-else class="contacts-empty-stage">
        <div class="contacts-empty-box">
          <div class="contacts-empty-icon">
            <svg
              width="30"
              height="30"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.7"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
              <circle cx="9" cy="7" r="4" />
              <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
              <path d="M16 3.13a4 4 0 0 1 0 7.75" />
            </svg>
          </div>
          <p class="contacts-empty-title">通讯录与好友管理</p>
          <p class="contacts-empty-desc">
            选择左侧好友查看详细资料与修改备注，或点击「新的朋友」处理好友申请
          </p>
        </div>
      </section>
    </template>

    <ChatStage
      v-else
      :session="activeSession"
      :current-user="profile"
      @send-text="handleSendText"
      @send-media="handleSendMedia"
      @close-session="handleCloseSession"
    />

    <AddFriendModal
      :visible="showAddFriendModal"
      :friend-ids="friendIds"
      :current-user-name="profile?.user_name || ''"
      @close="showAddFriendModal = false"
      @friend-added="refreshFriendData(true)"
      @start-chat="handleStartChatFromSearch"
      @notify="showToast"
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

.contacts-empty-stage {
  flex: 1;
  min-width: 0;
  background-color: #f7f8fa;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
}

.contacts-empty-box {
  max-width: 320px;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.contacts-empty-icon {
  width: 64px;
  height: 64px;
  margin-bottom: 16px;
  border-radius: 18px;
  background-color: #fff1ed;
  color: #ff6b4a;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.contacts-empty-title {
  margin: 0 0 8px;
  font-size: 16px;
  font-weight: 700;
  color: #111827;
}

.contacts-empty-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: #8c95a6;
}
</style>
