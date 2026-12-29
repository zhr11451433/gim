<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { searchUsersApi } from '@/api/friend'
import { USER_SEX_LABEL_MAP, type UserSex } from '@/types/account'
import type { FriendRelationStatus, SearchUserItem } from '@/types/friend'

// 弹窗组件入参：由外层 HomeView 统一控制显示与隐藏
const props = defineProps<{
  visible: boolean
}>()

// 向父容器 HomeView 抛出的事件：关闭弹窗、点击“+ 加好友”、点击“发消息”
const emit = defineEmits<{
  close: []
  'add-friend': [user: SearchUserItem]
  'start-chat': [user: SearchUserItem]
}>()

// 输入框 DOM 引用，用于弹窗打开后自动聚焦，省去用户再次点击
const searchInputRef = ref<HTMLInputElement | null>(null)

// 当前搜索输入框的值与最近一次实际发起查询的关键词（用于空态提示“未找到与「xxx」匹配的用户”）
const keyword = ref<string>('')
const lastSearchedKeyword = ref<string>('')

// 搜索请求状态：是否加载中、是否已执行过查询、接口错误文案、查询结果列表
const loading = ref<boolean>(false)
const hasSearched = ref<boolean>(false)
const errorMessage = ref<string>('')
const results = ref<SearchUserItem[]>([])

// 记录头像图片加载失败的用户 ID，失败时自动降级展示彩色首字头像
const failedAvatarIds = ref<Set<number>>(new Set())

// 递增请求序号：防止连续快速搜索时，先发出但慢返回的旧响应覆盖新结果（竞态保护）
let latestRequestId = 0

// 无头像时的柔和底色池，根据用户 ID 取模分配，保证同一用户每次看到的颜色一致
const AVATAR_BG_PALETTE = [
  '#ff7b5c',
  '#3b82f6',
  '#10b981',
  '#8b5cf6',
  '#f59e0b',
  '#ec4899',
] as const

const getAvatarBg = (userId: number): string => {
  return AVATAR_BG_PALETTE[userId % AVATAR_BG_PALETTE.length] ?? '#ff7b5c'
}

// 取用户昵称首字符作为无头像时的兜底文字（兼容中英文与空串）
const getAvatarText = (userName: string): string => {
  const trimmed = userName.trim()
  return trimmed ? trimmed.slice(0, 1).toUpperCase() : 'G'
}

// 手机号脱敏显示：11 位手机号将中间 4 位替换为 ****（如 13800138000 -> 138****8000）
const maskPhoneNumber = (phone: string): string => {
  const trimmed = phone.trim()
  if (trimmed.length === 11) {
    return `${trimmed.slice(0, 3)}****${trimmed.slice(7)}`
  }
  if (trimmed.length >= 7) {
    return `${trimmed.slice(0, 3)}****${trimmed.slice(-4)}`
  }
  return trimmed
}

// 根据性别枚举返回对应的标签样式类名（男=蓝、女=珊瑚粉、保密=浅灰）
const getSexBadgeClass = (sex: UserSex): string => {
  if (sex === 1) {
    return 'sex-badge-male'
  }
  if (sex === 2) {
    return 'sex-badge-female'
  }
  return 'sex-badge-secret'
}

// 读取目标用户与当前用户的关系状态；后端暂未返回 relation_status 时默认按陌生人处理
const getRelationStatus = (user: SearchUserItem): FriendRelationStatus => {
  return user.relation_status ?? 'stranger'
}

const hasValidAvatar = (user: SearchUserItem): boolean => {
  return Boolean(user.avatar) && !failedAvatarIds.value.has(user.id)
}

const handleAvatarError = (userId: number): void => {
  const next = new Set(failedAvatarIds.value)
  next.add(userId)
  failedAvatarIds.value = next
}

// 重置弹窗内部状态（每次关闭或清空关键词时调用）
const resetModalState = (): void => {
  latestRequestId += 1
  keyword.value = ''
  lastSearchedKeyword.value = ''
  loading.value = false
  hasSearched.value = false
  errorMessage.value = ''
  results.value = []
  failedAvatarIds.value = new Set()
}

const handleClose = (): void => {
  emit('close')
}

const handleClearKeyword = (): void => {
  resetModalState()
  void nextTick(() => {
    searchInputRef.value?.focus()
  })
}

// 发起好友搜索请求：GET /friend/search?keyword=xxx&limit=20
const handleSearch = async (): Promise<void> => {
  const trimmed = keyword.value.trim()
  if (!trimmed) {
    errorMessage.value = '请输入完整手机号或用户昵称'
    return
  }

  const requestId = ++latestRequestId
  loading.value = true
  errorMessage.value = ''
  lastSearchedKeyword.value = trimmed

  try {
    const resp = await searchUsersApi({ keyword: trimmed, limit: 20 })
    // 若在等待期间用户发起了更新的搜索或关闭了弹窗，直接丢弃本次过期的返回结果
    if (requestId !== latestRequestId) {
      return
    }
    results.value = resp.users ?? []
    hasSearched.value = true
    failedAvatarIds.value = new Set()
  } catch (err: unknown) {
    if (requestId !== latestRequestId) {
      return
    }
    results.value = []
    hasSearched.value = false
    errorMessage.value = err instanceof Error ? err.message : '搜索失败，请稍后重试'
  } finally {
    if (requestId === latestRequestId) {
      loading.value = false
    }
  }
}

const handleAddFriend = (user: SearchUserItem): void => {
  emit('add-friend', user)
}

const handleStartChat = (user: SearchUserItem): void => {
  emit('start-chat', user)
}

// 监听全局 ESC 键：弹窗可见时按下 ESC 快捷关闭
const handleKeydown = (event: KeyboardEvent): void => {
  if (props.visible && event.key === 'Escape') {
    handleClose()
  }
}

// 监听弹窗显隐变化：打开时重置旧状态并自动聚焦输入框；关闭时递增序号使在途请求自动失效
watch(
  () => props.visible,
  (isVisible) => {
    if (isVisible) {
      resetModalState()
      void nextTick(() => {
        searchInputRef.value?.focus()
      })
    } else {
      latestRequestId += 1
    }
  },
)

onMounted(() => {
  document.addEventListener('keydown', handleKeydown)
})

onBeforeUnmount(() => {
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div
    v-if="visible"
    class="modal-backdrop"
    role="dialog"
    aria-modal="true"
    aria-label="添加好友"
    @click.self="handleClose"
  >
    <div class="modal-card">
      <header class="modal-header">
        <div class="modal-title-wrap">
          <svg
            class="title-icon"
            width="19"
            height="19"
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
          <h2 class="modal-title">添加好友</h2>
        </div>

        <button
          class="close-btn"
          type="button"
          aria-label="关闭弹窗"
          @click="handleClose"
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
            <line x1="18" y1="6" x2="6" y2="18" />
            <line x1="6" y1="6" x2="18" y2="18" />
          </svg>
        </button>
      </header>

      <div class="search-row">
        <div class="search-input-wrap">
          <svg
            class="search-icon"
            width="16"
            height="16"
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

          <input
            ref="searchInputRef"
            v-model="keyword"
            class="search-input"
            type="text"
            placeholder="输入完整手机号或用户昵称"
            @input="errorMessage = ''"
            @keydown.enter.prevent="handleSearch"
          />

          <button
            v-if="keyword"
            class="clear-btn"
            type="button"
            aria-label="清空搜索词"
            @click="handleClearKeyword"
          >
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <line x1="18" y1="6" x2="6" y2="18" />
              <line x1="6" y1="6" x2="18" y2="18" />
            </svg>
          </button>
        </div>

        <button
          class="search-btn"
          type="button"
          :disabled="loading"
          @click="handleSearch"
        >
          {{ loading ? '搜索中' : '搜索' }}
        </button>
      </div>

      <div v-if="errorMessage" class="error-tip" role="alert">
        {{ errorMessage }}
      </div>

      <div class="result-body">
        <div v-if="loading" class="state-box">
          <span class="loading-spinner"></span>
          <p class="state-text">正在查找用户...</p>
        </div>

        <div v-else-if="!hasSearched" class="state-box">
          <div class="state-icon">
            <svg
              width="24"
              height="24"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <circle cx="11" cy="11" r="8" />
              <line x1="21" y1="21" x2="16.65" y2="16.65" />
            </svg>
          </div>
          <p class="state-text">支持输入完整手机号精准查找，或输入昵称模糊搜索</p>
        </div>

        <div v-else-if="results.length === 0" class="state-box">
          <div class="state-icon">
            <svg
              width="24"
              height="24"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="1.8"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
              <circle cx="8.5" cy="7" r="4" />
              <line x1="18" y1="8" x2="23" y2="13" />
              <line x1="23" y1="8" x2="18" y2="13" />
            </svg>
          </div>
          <p class="state-text">
            未找到与「{{ lastSearchedKeyword }}」匹配的用户
          </p>
          <p class="state-sub">搜索结果已自动过滤当前登录账号</p>
        </div>

        <template v-else>
          <div class="result-count">找到 {{ results.length }} 位用户</div>

          <div class="result-list">
            <div v-for="user in results" :key="user.id" class="user-row">
              <div class="user-left">
                <img
                  v-if="hasValidAvatar(user)"
                  :src="user.avatar"
                  :alt="user.user_name"
                  class="user-avatar-img"
                  @error="handleAvatarError(user.id)"
                />
                <div
                  v-else
                  class="user-avatar-fallback"
                  :style="{ backgroundColor: getAvatarBg(user.id) }"
                >
                  {{ getAvatarText(user.user_name) }}
                </div>

                <div class="user-info">
                  <div class="user-name-line">
                    <span class="user-name">{{ user.user_name }}</span>
                    <span :class="['sex-badge', getSexBadgeClass(user.sex)]">
                      {{ USER_SEX_LABEL_MAP[user.sex] }}
                    </span>
                  </div>
                  <div class="user-sub-line">
                    {{ maskPhoneNumber(user.phone_number) }} ·
                    {{ user.signature || '这个人很懒，什么都没写' }}
                  </div>
                </div>
              </div>

              <div class="user-action">
                <button
                  v-if="getRelationStatus(user) === 'stranger'"
                  class="action-btn action-btn-add"
                  type="button"
                  @click="handleAddFriend(user)"
                >
                  + 加好友
                </button>
                <button
                  v-else-if="getRelationStatus(user) === 'pending'"
                  class="action-btn action-btn-pending"
                  type="button"
                  disabled
                >
                  等待验证
                </button>
                <button
                  v-else
                  class="action-btn action-btn-chat"
                  type="button"
                  @click="handleStartChat(user)"
                >
                  发消息
                </button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 60;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background-color: rgba(15, 23, 42, 0.34);
  backdrop-filter: blur(2px);
}

.modal-card {
  width: 100%;
  max-width: 520px;
  padding: 22px 26px 24px;
  border-radius: 16px;
  background-color: #ffffff;
  box-shadow: 0 24px 60px rgba(15, 23, 42, 0.16);
}

.modal-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 18px;
}

.modal-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.title-icon {
  color: #ff6b4a;
  flex-shrink: 0;
}

.modal-title {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  color: #111827;
}

.close-btn {
  width: 30px;
  height: 30px;
  padding: 0;
  border: none;
  border-radius: 8px;
  background-color: transparent;
  color: #6b7280;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.close-btn:hover {
  background-color: #f3f4f6;
  color: #111827;
}

.search-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.search-input-wrap {
  flex: 1;
  min-width: 0;
  height: 42px;
  padding: 0 10px 0 13px;
  border: 1px solid transparent;
  border-radius: 10px;
  background-color: #f5f6f8;
  display: flex;
  align-items: center;
  gap: 8px;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.search-input-wrap:focus-within {
  border-color: #ff6b4a;
  background-color: #ffffff;
}

.search-icon {
  color: #6b7280;
  flex-shrink: 0;
}

.search-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  border: none;
  background-color: transparent;
  font-family: inherit;
  font-size: 14px;
  color: #111827;
  outline: none;
}

.search-input::placeholder {
  color: #9ca3af;
}

.clear-btn {
  width: 22px;
  height: 22px;
  padding: 0;
  border: none;
  border-radius: 50%;
  background-color: #e5e7eb;
  color: #6b7280;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.clear-btn:hover {
  background-color: #d1d5db;
  color: #111827;
}

.search-btn {
  height: 42px;
  min-width: 72px;
  padding: 0 18px;
  border: none;
  border-radius: 10px;
  background: linear-gradient(135deg, #ff7b5c 0%, #ff5c3d 100%);
  color: #ffffff;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 4px 12px rgba(255, 107, 74, 0.28);
  transition: opacity 0.15s ease, transform 0.12s ease;
}

.search-btn:hover:not(:disabled) {
  opacity: 0.92;
}

.search-btn:active:not(:disabled) {
  transform: scale(0.98);
}

.search-btn:disabled {
  opacity: 0.65;
  cursor: not-allowed;
}

.error-tip {
  margin-top: 12px;
  padding: 9px 12px;
  border-radius: 8px;
  background-color: #fef2f2;
  color: #dc2626;
  font-size: 12.5px;
  line-height: 1.4;
}

.result-body {
  margin-top: 16px;
}

.state-box {
  padding: 36px 16px 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
}

.state-icon {
  width: 48px;
  height: 48px;
  margin-bottom: 12px;
  border-radius: 14px;
  background-color: #fff3ef;
  color: #ff6b4a;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.state-text {
  margin: 0;
  font-size: 13.5px;
  font-weight: 500;
  color: #4b5563;
}

.state-sub {
  margin: 6px 0 0;
  font-size: 12px;
  color: #9ca3af;
}

.loading-spinner {
  width: 24px;
  height: 24px;
  margin-bottom: 12px;
  border: 2.5px solid #ffe4dc;
  border-top-color: #ff6b4a;
  border-radius: 50%;
  animation: modal-spin 0.75s linear infinite;
}

@keyframes modal-spin {
  to {
    transform: rotate(360deg);
  }
}

.result-count {
  margin-bottom: 8px;
  font-size: 12.5px;
  color: #8c95a6;
}

.result-list {
  max-height: 316px;
  overflow-y: auto;
}

.user-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 13px 2px;
  border-bottom: 1px solid #f1f3f6;
}

.user-row:last-child {
  border-bottom: none;
  padding-bottom: 4px;
}

.user-left {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-avatar-img {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  object-fit: cover;
  flex-shrink: 0;
  border: 1px solid #f0f2f5;
}

.user-avatar-fallback {
  width: 44px;
  height: 44px;
  border-radius: 50%;
  flex-shrink: 0;
  color: #ffffff;
  font-size: 16px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.user-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.user-name-line {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.user-name {
  font-size: 15px;
  font-weight: 600;
  color: #111827;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sex-badge {
  flex-shrink: 0;
  padding: 2px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
  line-height: 1.3;
}

.sex-badge-female {
  background-color: #fff1ed;
  color: #e86b52;
}

.sex-badge-male {
  background-color: #eff6ff;
  color: #3b82f6;
}

.sex-badge-secret {
  background-color: #f3f4f6;
  color: #6b7280;
}

.user-sub-line {
  font-size: 12.5px;
  color: #8c95a6;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.user-action {
  flex-shrink: 0;
}

.action-btn {
  height: 32px;
  min-width: 82px;
  padding: 0 14px;
  border: none;
  border-radius: 999px;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.action-btn-add {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.action-btn-add:hover {
  background-color: #ffe3db;
}

.action-btn-pending {
  background-color: #f3f4f6;
  color: #9ca3af;
  cursor: not-allowed;
}

.action-btn-chat {
  background-color: #eef4ff;
  color: #2563eb;
}

.action-btn-chat:hover {
  background-color: #dbeafe;
}
</style>
