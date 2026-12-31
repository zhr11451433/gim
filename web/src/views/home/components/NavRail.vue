<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { USER_SEX_LABEL_MAP, type UserProfile } from '@/types/account'
import type { NavTab } from '@/types/chat'

// defineProps 声明父组件（HomeView）传入的只读数据，类似 Go 函数的入参结构体
const props = defineProps<{
  profile: UserProfile | null
  activeTab: NavTab
  totalUnread: number
  pendingFriendRequests: number
  loggingOut: boolean
}>()

// defineEmits 声明子组件向上触发的事件签名（单向数据流：子组件不直接改父状态，只发事件通知）
const emit = defineEmits<{
  'update:activeTab': [tab: NavTab]
  'edit-profile': []
  logout: []
}>()

// 控制点击左上角头像时弹出的个人名片浮层显隐
const showProfilePopover = ref<boolean>(false)

// 绑定头像与浮层的包裹节点引用，用于判断鼠标是否点击了外部区域
const avatarAreaRef = ref<HTMLElement | null>(null)

// 计算用户无头像时的首字母占位字符
const avatarInitial = computed<string>(() => {
  const name = props.profile?.user_name?.trim()
  return name ? name.slice(0, 1).toUpperCase() : 'G'
})

// 将后端的 0/1/2 性别枚举转换为中文展示文案
const sexLabel = computed<string>(() => {
  if (!props.profile) {
    return '保密'
  }
  return USER_SEX_LABEL_MAP[props.profile.sex] ?? '保密'
})

const toggleProfilePopover = (): void => {
  showProfilePopover.value = !showProfilePopover.value
}

const selectTab = (tab: NavTab): void => {
  showProfilePopover.value = false
  emit('update:activeTab', tab)
}

const handleEditProfile = (): void => {
  showProfilePopover.value = false
  emit('edit-profile')
}

const handleLogout = (): void => {
  emit('logout')
}

// 点击页面其他空白处时自动收起个人名片浮层
const handleDocumentClick = (event: MouseEvent): void => {
  if (!showProfilePopover.value) {
    return
  }
  const target = event.target as Node | null
  if (avatarAreaRef.value && target && !avatarAreaRef.value.contains(target)) {
    showProfilePopover.value = false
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
  <aside class="nav-rail">
    <div ref="avatarAreaRef" class="avatar-slot">
      <button
        class="avatar-button"
        type="button"
        title="查看个人资料与账号操作"
        @click="toggleProfilePopover"
      >
        <img
          v-if="profile?.avatar"
          :src="profile.avatar"
          :alt="profile.user_name"
          class="avatar-img"
        />
        <span v-else class="avatar-fallback">{{ avatarInitial }}</span>
        <span class="online-dot" aria-hidden="true"></span>
      </button>

      <div v-if="showProfilePopover" class="profile-popover" role="dialog">
        <div class="popover-header">
          <img
            v-if="profile?.avatar"
            :src="profile.avatar"
            :alt="profile.user_name"
            class="popover-avatar"
          />
          <span v-else class="popover-avatar-fallback">{{ avatarInitial }}</span>
          <div class="popover-meta">
            <div class="popover-name">{{ profile?.user_name || '加载中...' }}</div>
            <div class="popover-sub">
              <span>ID #{{ profile?.id ?? '-' }}</span>
              <span class="popover-dot">·</span>
              <span>{{ sexLabel }}</span>
            </div>
          </div>
        </div>

        <div class="popover-details">
          <div class="popover-row">
            <span class="popover-label">手机号</span>
            <span class="popover-value">{{ profile?.phone_number || '-' }}</span>
          </div>
          <div class="popover-row popover-row-signature">
            <span class="popover-label">签名</span>
            <span class="popover-value">
              {{ profile?.signature || '这个人很懒，什么都没写' }}
            </span>
          </div>
        </div>

        <div class="popover-actions">
          <button
            class="popover-btn popover-btn-edit"
            type="button"
            :disabled="loggingOut"
            @click="handleEditProfile"
          >
            编辑个人资料
          </button>
          <button
            class="popover-btn popover-btn-logout"
            type="button"
            :disabled="loggingOut"
            @click="handleLogout"
          >
            {{ loggingOut ? '退出中...' : '退出登录' }}
          </button>
        </div>
      </div>
    </div>

    <nav class="nav-items" aria-label="主导航">
      <button
        type="button"
        title="聊天界面"
        aria-label="聊天界面"
        :class="['nav-item', { 'nav-item-active': activeTab === 'chat' }]"
        @click="selectTab('chat')"
      >
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          :fill="activeTab === 'chat' ? 'currentColor' : 'none'"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path
            d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5z"
          />
        </svg>
        <span v-if="totalUnread > 0" class="unread-badge">
          {{ totalUnread > 99 ? '99+' : totalUnread }}
        </span>
      </button>

      <button
        type="button"
        title="收藏"
        aria-label="收藏"
        :class="['nav-item', { 'nav-item-active': activeTab === 'favorites' }]"
        @click="selectTab('favorites')"
      >
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          :fill="activeTab === 'favorites' ? 'currentColor' : 'none'"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <polygon
            points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"
          />
        </svg>
      </button>

      <button
        type="button"
        title="好友列表"
        aria-label="好友列表"
        :class="['nav-item', { 'nav-item-active': activeTab === 'friends' }]"
        @click="selectTab('friends')"
      >
        <svg
          width="22"
          height="22"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
          <path
            d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z"
          />
          <circle cx="12" cy="9" r="2.2" />
          <path d="M8.8 14.5c.7-1.3 1.9-2 3.2-2s2.5.7 3.2 2" />
        </svg>
        <span v-if="pendingFriendRequests > 0" class="unread-badge">
          {{ pendingFriendRequests > 99 ? '99+' : pendingFriendRequests }}
        </span>
      </button>
    </nav>
  </aside>
</template>

<style scoped>
.nav-rail {
  width: 68px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  background-color: #ffffff;
  border-right: 1px solid #f0f1f4;
  user-select: none;
}

.avatar-slot {
  position: relative;
  height: 64px;
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-button {
  position: relative;
  width: 42px;
  height: 42px;
  padding: 0;
  border: 2px solid #ffffff;
  border-radius: 50%;
  background-color: #f3f4f6;
  cursor: pointer;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.1);
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}

.avatar-button:hover {
  transform: scale(1.04);
  box-shadow: 0 4px 12px rgba(255, 107, 74, 0.24);
}

.avatar-img,
.avatar-fallback {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.avatar-img {
  object-fit: cover;
}

.avatar-fallback {
  background: linear-gradient(135deg, #ff7e5f 0%, #ff5e3a 100%);
  color: #ffffff;
  font-size: 16px;
  font-weight: 700;
}

.online-dot {
  position: absolute;
  right: -1px;
  bottom: -1px;
  width: 11px;
  height: 11px;
  border-radius: 50%;
  border: 2px solid #ffffff;
  background-color: #22c55e;
}

.profile-popover {
  position: absolute;
  top: 12px;
  left: 66px;
  width: 276px;
  padding: 18px;
  border-radius: 14px;
  border: 1px solid #e9ecf0;
  background-color: #ffffff;
  box-shadow:
    0 16px 40px rgba(15, 23, 42, 0.12),
    0 2px 8px rgba(15, 23, 42, 0.05);
  z-index: 40;
  text-align: left;
}

.popover-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding-bottom: 14px;
  border-bottom: 1px solid #f1f3f6;
}

.popover-avatar,
.popover-avatar-fallback {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  flex-shrink: 0;
}

.popover-avatar {
  object-fit: cover;
  border: 1px solid #eef0f3;
}

.popover-avatar-fallback {
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #ff7e5f 0%, #ff5e3a 100%);
  color: #ffffff;
  font-size: 18px;
  font-weight: 700;
}

.popover-meta {
  min-width: 0;
}

.popover-name {
  font-size: 15px;
  font-weight: 700;
  color: #111827;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.popover-sub {
  margin-top: 4px;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #6b7280;
}

.popover-dot {
  color: #cbd5e1;
}

.popover-details {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 14px 0;
  border-bottom: 1px solid #f1f3f6;
}

.popover-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-size: 12.5px;
}

.popover-row-signature {
  align-items: flex-start;
}

.popover-label {
  flex-shrink: 0;
  color: #8c95a6;
}

.popover-value {
  color: #1f2937;
  font-weight: 500;
  text-align: right;
  word-break: break-word;
}

.popover-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding-top: 14px;
}

.popover-btn {
  width: 100%;
  height: 36px;
  border-radius: 8px;
  font-family: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
}

.popover-btn-edit {
  border: 1px solid #ff6b4a;
  background-color: #ff6b4a;
  color: #ffffff;
}

.popover-btn-edit:hover:not(:disabled) {
  background-color: #f25a38;
  border-color: #f25a38;
}

.popover-btn-logout {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #4b5563;
}

.popover-btn-logout:hover:not(:disabled) {
  background-color: #fef2f2;
  border-color: #fecaca;
  color: #dc2626;
}

.popover-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.nav-items {
  margin-top: 12px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 14px;
  width: 100%;
}

.nav-item {
  position: relative;
  width: 44px;
  height: 44px;
  padding: 0;
  border: none;
  border-radius: 12px;
  background-color: transparent;
  color: #c2a7a0;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease,
    transform 0.12s ease;
}

.nav-item:hover {
  background-color: #fff4f1;
  color: #ff6b4a;
}

.nav-item-active {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.unread-badge {
  position: absolute;
  top: 4px;
  right: 3px;
  min-width: 16px;
  height: 16px;
  padding: 0 4px;
  border-radius: 999px;
  background-color: #ff6b4a;
  color: #ffffff;
  font-size: 10px;
  font-weight: 700;
  line-height: 16px;
  text-align: center;
  box-shadow: 0 0 0 2px #ffffff;
}
</style>
