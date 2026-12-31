<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { ChatSession, NavTab } from '@/types/chat'
import {
  getFriendDisplayName,
  getUserAvatarBg,
  getUserAvatarText,
  type ContactsStageView,
  type FriendProfileItem,
} from '@/types/friend'

// 中栏面板入参：根据 activeTab 展示会话列表、收藏占位或真实好友列表
const props = defineProps<{
  activeTab: NavTab
  sessions: ChatSession[]
  friends: FriendProfileItem[]
  friendsLoading: boolean
  pendingFriendRequests: number
  activeSessionId: string | null
  contactsView: ContactsStageView
  selectedFriendId: number | null
}>()

const emit = defineEmits<{
  'select-session': [sessionId: string]
  'select-friend': [friendId: number]
  'open-friend-requests': []
  'open-add-friend': []
  notify: [message: string]
}>()

// 控制顶部搜索栏的展开状态与实时关键词过滤
const showSearchBar = ref<boolean>(false)
const searchKeyword = ref<string>('')

// 控制右上角 '+' 号快捷菜单（添加好友 / 发起群聊）的展开状态
const showPlusMenu = ref<boolean>(false)
const plusMenuRef = ref<HTMLElement | null>(null)

// 记录头像图片加载失败的好友 ID，失败时自动降级展示首字彩色圆头像
const failedAvatarIds = ref<Set<number>>(new Set())

// 按关键词实时过滤会话列表（匹配会话名称或最后一条消息预览）
const filteredSessions = computed<ChatSession[]>(() => {
  const kw = searchKeyword.value.trim().toLowerCase()
  if (!kw) {
    return props.sessions
  }
  return props.sessions.filter(
    (item) =>
      item.name.toLowerCase().includes(kw) ||
      item.lastMessage.toLowerCase().includes(kw),
  )
})

// 按关键词实时过滤真实好友列表（支持匹配备注名、原昵称或手机号）
const filteredFriends = computed<FriendProfileItem[]>(() => {
  const kw = searchKeyword.value.trim().toLowerCase()
  if (!kw) {
    return props.friends
  }
  return props.friends.filter(
    (item) =>
      item.remark.toLowerCase().includes(kw) ||
      item.user_name.toLowerCase().includes(kw) ||
      item.phone_number.includes(kw),
  )
})

const hasValidFriendAvatar = (friend: FriendProfileItem): boolean => {
  return Boolean(friend.avatar) && !failedAvatarIds.value.has(friend.user_id)
}

const handleFriendAvatarError = (userId: number): void => {
  const next = new Set(failedAvatarIds.value)
  next.add(userId)
  failedAvatarIds.value = next
}

const toggleSearchBar = (): void => {
  showSearchBar.value = !showSearchBar.value
  if (!showSearchBar.value) {
    searchKeyword.value = ''
  }
}

const togglePlusMenu = (): void => {
  showPlusMenu.value = !showPlusMenu.value
}

const handleQuickAction = (action: 'add-friend' | 'create-group'): void => {
  showPlusMenu.value = false
  if (action === 'add-friend') {
    emit('open-add-friend')
    return
  }
  emit('notify', '创建群组模块待后端就绪后接入，入口已预留')
}

const handleFriendFeatureNotice = (label: string): void => {
  emit('notify', `${label}功能待后续后端接口完成后接入`)
}

const handleDocumentClick = (event: MouseEvent): void => {
  if (!showPlusMenu.value) {
    return
  }
  const target = event.target as Node | null
  if (plusMenuRef.value && target && !plusMenuRef.value.contains(target)) {
    showPlusMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleDocumentClick)
})

onBeforeUnmount(() => {
  document.removeEventListener('click', handleDocumentClick)
})
</script>

<template>
  <section class="middle-panel">
    <header class="panel-header">
      <div class="brand-name">GIM</div>
      <div class="header-actions">
        <button
          type="button"
          title="搜索会话或好友"
          aria-label="搜索"
          :class="['icon-btn', { 'icon-btn-active': showSearchBar }]"
          @click="toggleSearchBar"
        >
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="2"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <circle cx="11" cy="11" r="8" />
            <line x1="21" y1="21" x2="16.65" y2="16.65" />
          </svg>
        </button>

        <div ref="plusMenuRef" class="plus-wrapper">
          <button
            type="button"
            title="添加好友或发起群聊"
            aria-label="更多操作"
            :class="['icon-btn', { 'icon-btn-active': showPlusMenu }]"
            @click="togglePlusMenu"
          >
            <svg
              width="19"
              height="19"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <line x1="12" y1="5" x2="12" y2="19" />
              <line x1="5" y1="12" x2="19" y2="12" />
            </svg>
          </button>

          <div v-if="showPlusMenu" class="plus-menu" role="menu">
            <button
              class="plus-menu-item"
              type="button"
              role="menuitem"
              @click="handleQuickAction('add-friend')"
            >
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
                <circle cx="8.5" cy="7" r="4" />
                <line x1="20" y1="8" x2="20" y2="14" />
                <line x1="23" y1="11" x2="17" y2="11" />
              </svg>
              <span>添加好友</span>
            </button>
            <button
              class="plus-menu-item"
              type="button"
              role="menuitem"
              @click="handleQuickAction('create-group')"
            >
              <svg
                width="16"
                height="16"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.9"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
                <circle cx="9" cy="7" r="4" />
                <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
                <path d="M16 3.13a4 4 0 0 1 0 7.75" />
              </svg>
              <span>发起群聊</span>
            </button>
          </div>
        </div>
      </div>
    </header>

    <div v-if="showSearchBar" class="search-bar">
      <input
        v-model="searchKeyword"
        class="search-input"
        type="text"
        placeholder="搜索备注、昵称、手机号或消息..."
      />
    </div>

    <div class="panel-body">
      <template v-if="activeTab === 'chat'">
        <div v-if="filteredSessions.length === 0" class="list-empty">
          暂无匹配的聊天会话
        </div>

        <button
          v-for="session in filteredSessions"
          :key="session.id"
          type="button"
          :class="[
            'session-item',
            { 'session-item-active': session.id === activeSessionId },
          ]"
          @click="emit('select-session', session.id)"
        >
          <div
            class="session-avatar"
            :style="{ backgroundColor: session.avatarBg }"
          >
            <span>{{ session.avatarText }}</span>
            <span
              v-if="!session.isGroup && session.online"
              class="session-online-dot"
            ></span>
          </div>

          <div class="session-content">
            <div class="session-top-row">
              <div class="session-title-wrap">
                <span class="session-name">{{ session.name }}</span>
                <span v-if="session.isGroup" class="group-tag">群</span>
              </div>
              <span class="session-time">{{ session.lastTime }}</span>
            </div>

            <div class="session-bottom-row">
              <span class="session-preview">{{ session.lastMessage }}</span>
              <span v-if="session.unreadCount > 0" class="session-unread">
                {{ session.unreadCount > 99 ? '99+' : session.unreadCount }}
              </span>
            </div>
          </div>
        </button>
      </template>

      <template v-else-if="activeTab === 'favorites'">
        <div class="placeholder-panel">
          <div class="placeholder-icon">
            <svg
              width="28"
              height="28"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.6"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <polygon
                points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"
              />
            </svg>
          </div>
          <p class="placeholder-title">暂无收藏内容</p>
          <p class="placeholder-desc">
            后续可在聊天中收藏重要的文字、图片与视频消息
          </p>
        </div>
      </template>

      <template v-else>
        <div class="friends-section">
          <button
            type="button"
            :class="[
              'friend-entry-item',
              { 'friend-entry-active': contactsView === 'requests' },
            ]"
            @click="emit('open-friend-requests')"
          >
            <span class="entry-icon entry-icon-coral">
              <svg
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
                <circle cx="8.5" cy="7" r="4" />
                <line x1="20" y1="8" x2="20" y2="14" />
                <line x1="23" y1="11" x2="17" y2="11" />
              </svg>
            </span>
            <div class="entry-text">
              <span class="entry-title">新的朋友</span>
              <span class="entry-sub">查看与处理好友申请</span>
            </div>
            <span v-if="pendingFriendRequests > 0" class="session-unread">
              {{ pendingFriendRequests > 99 ? '99+' : pendingFriendRequests }}
            </span>
          </button>

          <button
            class="friend-entry-item"
            type="button"
            @click="handleFriendFeatureNotice('我的群聊列表')"
          >
            <span class="entry-icon entry-icon-blue">
              <svg
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
                <circle cx="9" cy="7" r="4" />
                <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
                <path d="M16 3.13a4 4 0 0 1 0 7.75" />
              </svg>
            </span>
            <div class="entry-text">
              <span class="entry-title">我的群聊</span>
              <span class="entry-sub">管理已加入的群组</span>
            </div>
          </button>

          <div class="friends-group-label">
            好友列表 ({{ filteredFriends.length }})
          </div>

          <div v-if="friendsLoading && friends.length === 0" class="list-empty">
            正在加载好友列表...
          </div>

          <div v-else-if="friends.length === 0" class="list-empty">
            暂无好友，点击右上角「+」添加好友
          </div>

          <div v-else-if="filteredFriends.length === 0" class="list-empty">
            暂无匹配的好友
          </div>

          <button
            v-for="friend in filteredFriends"
            :key="friend.user_id"
            type="button"
            :class="[
              'friend-item',
              {
                'friend-item-active':
                  contactsView === 'detail' &&
                  selectedFriendId === friend.user_id,
              },
            ]"
            @click="emit('select-friend', friend.user_id)"
          >
            <img
              v-if="hasValidFriendAvatar(friend)"
              :src="friend.avatar"
              :alt="getFriendDisplayName(friend)"
              class="friend-avatar-img"
              @error="handleFriendAvatarError(friend.user_id)"
            />
            <div
              v-else
              class="session-avatar"
              :style="{ backgroundColor: getUserAvatarBg(friend.user_id) }"
            >
              <span>{{ getUserAvatarText(getFriendDisplayName(friend)) }}</span>
            </div>

            <div class="friend-meta">
              <div class="session-name">{{ getFriendDisplayName(friend) }}</div>
              <div class="session-preview">
                {{ friend.signature || '这个人很懒，什么都没写' }}
              </div>
            </div>
          </button>
        </div>
      </template>
    </div>
  </section>
</template>

<style scoped>
.middle-panel {
  width: 274px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background-color: #ffffff;
  border-right: 1px solid #eceef2;
  min-height: 0;
}

.panel-header {
  height: 64px;
  padding: 0 14px 0 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
}

.brand-name {
  font-family: 'Oswald', 'Bahnschrift', 'Inter', sans-serif;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 0.02em;
  color: #111827;
  user-select: none;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 6px;
}

.icon-btn {
  width: 32px;
  height: 32px;
  padding: 0;
  border: none;
  border-radius: 8px;
  background-color: transparent;
  color: #374151;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.icon-btn:hover,
.icon-btn-active {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.plus-wrapper {
  position: relative;
}

.plus-menu {
  position: absolute;
  top: 38px;
  right: 0;
  width: 148px;
  padding: 6px;
  border-radius: 10px;
  border: 1px solid #eceef2;
  background-color: #ffffff;
  box-shadow: 0 12px 28px rgba(15, 23, 42, 0.12);
  z-index: 30;
}

.plus-menu-item {
  width: 100%;
  height: 36px;
  padding: 0 10px;
  border: none;
  border-radius: 7px;
  background-color: transparent;
  color: #1f2937;
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 9px;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.plus-menu-item:hover {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.search-bar {
  padding: 0 14px 10px;
  flex-shrink: 0;
}

.search-input {
  width: 100%;
  height: 34px;
  padding: 0 12px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background-color: #f7f8fa;
  font-family: inherit;
  font-size: 13px;
  color: #111827;
  outline: none;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.search-input:focus {
  border-color: #ff6b4a;
  background-color: #ffffff;
}

.panel-body {
  flex: 1;
  overflow-y: auto;
  padding: 4px 8px 16px;
}

.list-empty {
  padding: 36px 12px;
  text-align: center;
  font-size: 13px;
  color: #9ca3af;
}

.session-item {
  width: 100%;
  padding: 11px 10px;
  border: none;
  border-radius: 10px;
  background-color: transparent;
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.14s ease;
}

.session-item:hover {
  background-color: #f6f7f9;
}

.session-item-active {
  background-color: #fff3ef;
}

.session-item-active:hover {
  background-color: #fff3ef;
}

.session-avatar {
  position: relative;
  width: 44px;
  height: 44px;
  border-radius: 50%;
  flex-shrink: 0;
  color: #ffffff;
  font-size: 16px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}

.friend-avatar-img {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
  border: 1px solid #f0f2f5;
}

.session-online-dot {
  position: absolute;
  right: 0;
  bottom: 0;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: 2px solid #ffffff;
  background-color: #22c55e;
}

.session-content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.session-top-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.session-title-wrap {
  display: flex;
  align-items: center;
  gap: 5px;
  min-width: 0;
}

.session-name {
  font-size: 14px;
  font-weight: 600;
  color: #111827;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.group-tag {
  flex-shrink: 0;
  padding: 1px 5px;
  border-radius: 4px;
  background-color: #eff6ff;
  color: #2563eb;
  font-size: 10px;
  font-weight: 600;
}

.session-time {
  flex-shrink: 0;
  font-size: 11px;
  color: #9ca3af;
}

.session-bottom-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.session-preview {
  font-size: 12.5px;
  color: #8c95a6;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.session-unread {
  flex-shrink: 0;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background-color: #ff6b4a;
  color: #ffffff;
  font-size: 11px;
  font-weight: 700;
  line-height: 18px;
  text-align: center;
}

.placeholder-panel {
  padding: 64px 20px;
  text-align: center;
}

.placeholder-icon {
  width: 56px;
  height: 56px;
  margin: 0 auto 14px;
  border-radius: 16px;
  background-color: #fff3ef;
  color: #ff6b4a;
  display: flex;
  align-items: center;
  justify-content: center;
}

.placeholder-title {
  margin: 0 0 6px;
  font-size: 14px;
  font-weight: 600;
  color: #1f2937;
}

.placeholder-desc {
  margin: 0;
  font-size: 12.5px;
  line-height: 1.55;
  color: #8c95a6;
}

.friends-section {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.friend-entry-item {
  width: 100%;
  padding: 10px;
  border: none;
  border-radius: 10px;
  background-color: transparent;
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.14s ease;
}

.friend-entry-item:hover {
  background-color: #f6f7f9;
}

.friend-entry-active,
.friend-entry-active:hover {
  background-color: #fff3ef;
}

.entry-icon {
  width: 40px;
  height: 40px;
  border-radius: 10px;
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: #ffffff;
}

.entry-icon-coral {
  background-color: #ff6b4a;
}

.entry-icon-blue {
  background-color: #3b82f6;
}

.entry-text {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.entry-title {
  font-size: 13.5px;
  font-weight: 600;
  color: #111827;
}

.entry-sub {
  font-size: 12px;
  color: #8c95a6;
}

.friends-group-label {
  padding: 14px 10px 6px;
  font-size: 11.5px;
  font-weight: 600;
  color: #9ca3af;
}

.friend-item {
  width: 100%;
  padding: 10px;
  border: none;
  border-radius: 10px;
  background-color: transparent;
  display: flex;
  align-items: center;
  gap: 12px;
  text-align: left;
  cursor: pointer;
  transition: background-color 0.14s ease;
}

.friend-item:hover {
  background-color: #f6f7f9;
}

.friend-item-active,
.friend-item-active:hover {
  background-color: #fff3ef;
}

.friend-meta {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
</style>
