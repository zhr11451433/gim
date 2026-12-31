<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { searchUsersApi, sendFriendRequestApi } from '@/api/friend'
import { USER_SEX_LABEL_MAP, type UserSex } from '@/types/account'
import {
  getUserAvatarBg,
  getUserAvatarText,
  maskPhoneNumber,
  type FriendRelationStatus,
  type SearchUserItem,
} from '@/types/friend'

// 入参：弹窗显隐、当前已有真实好友 ID 列表（用于自动识别“已是好友”）、当前登录用户昵称（用于验证附言默认值）
const props = defineProps<{
  visible: boolean
  friendIds: number[]
  currentUserName: string
}>()

// 向父容器 HomeView 抛出的事件：关闭弹窗、自动成为好友后通知刷新、点击“发消息”、展示顶部提示条
const emit = defineEmits<{
  close: []
  'friend-added': []
  'start-chat': [user: SearchUserItem]
  notify: [message: string]
}>()

const searchInputRef = ref<HTMLInputElement | null>(null)
const requestInputRef = ref<HTMLInputElement | null>(null)

const keyword = ref<string>('')
const lastSearchedKeyword = ref<string>('')
const loading = ref<boolean>(false)
const hasSearched = ref<boolean>(false)
const errorMessage = ref<string>('')
const results = ref<SearchUserItem[]>([])
const failedAvatarIds = ref<Set<number>>(new Set())

// 内联验证附言展开态：记录当前正准备发送申请的目标用户 ID、附言内容与提交中状态
const expandingUserId = ref<number | null>(null)
const requestMessage = ref<string>('')
const sendingUserId = ref<number | null>(null)

// 本次会话内已发送申请/已自动成为好友的用户 ID 集合，避免刷新前重复点击发送
const localPendingIds = ref<Set<number>>(new Set())
const localFriendIds = ref<Set<number>>(new Set())

// 递增请求序号：防止连续快速搜索时，旧请求晚返回覆盖新搜索结果
let latestRequestId = 0

const getSexBadgeClass = (sex: UserSex): string => {
  if (sex === 1) {
    return 'sex-badge-male'
  }
  if (sex === 2) {
    return 'sex-badge-female'
  }
  return 'sex-badge-secret'
}

// 综合判断目标用户当前的关系状态：
// 1. 若已在真实好友列表中或刚触发双向奔赴自动通过 -> friend（发消息）
// 2. 若本次已发过申请或后端 409 告知已发送 -> pending（等待验证，禁用）
// 3. 否则回退使用后端未来可能返回的 relation_status，默认为 stranger（+ 加好友）
const getRelationStatus = (user: SearchUserItem): FriendRelationStatus => {
  if (
    props.friendIds.includes(user.id) ||
    localFriendIds.value.has(user.id)
  ) {
    return 'friend'
  }
  if (localPendingIds.value.has(user.id)) {
    return 'pending'
  }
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

const markLocalPending = (userId: number): void => {
  const next = new Set(localPendingIds.value)
  next.add(userId)
  localPendingIds.value = next
}

const markLocalFriend = (userId: number): void => {
  const next = new Set(localFriendIds.value)
  next.add(userId)
  localFriendIds.value = next
}

// 重置本次弹窗的搜索关键词与列表（保留 localPendingIds，避免关窗重搜同一个人又显示可点）
const resetSearchState = (): void => {
  latestRequestId += 1
  keyword.value = ''
  lastSearchedKeyword.value = ''
  loading.value = false
  hasSearched.value = false
  errorMessage.value = ''
  results.value = []
  failedAvatarIds.value = new Set()
  expandingUserId.value = null
  requestMessage.value = ''
}

const handleClose = (): void => {
  emit('close')
}

const handleClearKeyword = (): void => {
  resetSearchState()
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
  expandingUserId.value = null
  lastSearchedKeyword.value = trimmed

  try {
    const resp = await searchUsersApi({ keyword: trimmed, limit: 20 })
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

// 点击陌生人行的“+ 加好友”：在该行下方内联展开验证附言输入框
const openRequestComposer = (user: SearchUserItem): void => {
  if (expandingUserId.value === user.id) {
    expandingUserId.value = null
    return
  }
  expandingUserId.value = user.id
  requestMessage.value = props.currentUserName
    ? `你好，我是 ${props.currentUserName}`
    : ''
  errorMessage.value = ''
  void nextTick(() => {
    requestInputRef.value?.focus()
  })
}

const cancelRequestComposer = (): void => {
  expandingUserId.value = null
  requestMessage.value = ''
}

// 提交好友申请：POST /friend/request
const submitFriendRequest = async (user: SearchUserItem): Promise<void> => {
  if (sendingUserId.value !== null) {
    return
  }

  const trimmedMsg = requestMessage.value.trim()
  if (Array.from(trimmedMsg).length > 128) {
    errorMessage.value = '验证消息不能超过 128 个字符'
    return
  }

  sendingUserId.value = user.id
  errorMessage.value = ''

  try {
    const resp = await sendFriendRequestApi({
      to_user_id: user.id,
      message: trimmedMsg,
    })

    expandingUserId.value = null
    requestMessage.value = ''

    // 若对方此前已向我发过申请，后端直接双向同意并返回 auto_accepted: true
    if (resp.auto_accepted) {
      markLocalFriend(user.id)
      emit('friend-added')
      emit('notify', resp.status || '对方已向你发送申请，已自动成为好友')
      return
    }

    markLocalPending(user.id)
    emit('notify', resp.status || '好友申请已发送')
  } catch (err: unknown) {
    const msg = err instanceof Error ? err.message : '发送好友申请失败'
    errorMessage.value = msg

    // 针对后端 409 状态冲突做前端按钮态同步，避免用户重复点击
    if (msg.includes('已发送过好友申请')) {
      markLocalPending(user.id)
      expandingUserId.value = null
    } else if (msg.includes('已经是好友')) {
      markLocalFriend(user.id)
      expandingUserId.value = null
      emit('friend-added')
    }
  } finally {
    sendingUserId.value = null
  }
}

const handleStartChat = (user: SearchUserItem): void => {
  emit('start-chat', user)
}

const handleKeydown = (event: KeyboardEvent): void => {
  if (props.visible && event.key === 'Escape') {
    handleClose()
  }
}

// 若父组件删除了某位好友，同步清理 localFriendIds 缓存，防止搜回来仍错误显示“发消息”
watch(
  () => props.friendIds,
  (ids) => {
    const idSet = new Set(ids)
    const nextLocalFriends = new Set<number>()
    for (const id of localFriendIds.value) {
      if (idSet.has(id)) {
        nextLocalFriends.add(id)
      }
    }
    localFriendIds.value = nextLocalFriends
  },
)

watch(
  () => props.visible,
  (isVisible) => {
    if (isVisible) {
      resetSearchState()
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
            <div v-for="user in results" :key="user.id" class="user-item-block">
              <div class="user-row">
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
                    :style="{ backgroundColor: getUserAvatarBg(user.id) }"
                  >
                    {{ getUserAvatarText(user.user_name) }}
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
                    @click="openRequestComposer(user)"
                  >
                    {{ expandingUserId === user.id ? '收起' : '+ 加好友' }}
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

              <div v-if="expandingUserId === user.id" class="request-composer">
                <input
                  ref="requestInputRef"
                  v-model="requestMessage"
                  class="composer-input"
                  type="text"
                  maxlength="128"
                  placeholder="填写验证消息（最多 128 字，可留空）"
                  @keydown.enter.prevent="submitFriendRequest(user)"
                />
                <div class="composer-footer">
                  <span class="composer-count">
                    {{ Array.from(requestMessage).length }}/128
                  </span>
                  <div class="composer-btns">
                    <button
                      class="composer-cancel-btn"
                      type="button"
                      :disabled="sendingUserId === user.id"
                      @click="cancelRequestComposer"
                    >
                      取消
                    </button>
                    <button
                      class="composer-send-btn"
                      type="button"
                      :disabled="sendingUserId === user.id"
                      @click="submitFriendRequest(user)"
                    >
                      {{ sendingUserId === user.id ? '发送中...' : '发送申请' }}
                    </button>
                  </div>
                </div>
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
  max-height: 340px;
  overflow-y: auto;
}

.user-item-block {
  border-bottom: 1px solid #f1f3f6;
}

.user-item-block:last-child {
  border-bottom: none;
}

.user-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  padding: 13px 2px;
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

.request-composer {
  margin: 0 2px 14px;
  padding: 12px;
  border-radius: 10px;
  background-color: #f8f9fb;
  border: 1px solid #eceef2;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.composer-input {
  width: 100%;
  height: 36px;
  padding: 0 12px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background-color: #ffffff;
  font-family: inherit;
  font-size: 13px;
  color: #111827;
  outline: none;
  transition: border-color 0.15s ease;
}

.composer-input:focus {
  border-color: #ff6b4a;
}

.composer-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.composer-count {
  font-size: 11.5px;
  color: #9ca3af;
}

.composer-btns {
  display: flex;
  align-items: center;
  gap: 8px;
}

.composer-cancel-btn,
.composer-send-btn {
  height: 30px;
  padding: 0 13px;
  border-radius: 7px;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}

.composer-cancel-btn {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #6b7280;
}

.composer-send-btn {
  border: none;
  background-color: #ff6b4a;
  color: #ffffff;
}

.composer-send-btn:hover:not(:disabled) {
  background-color: #f25a38;
}

.composer-cancel-btn:disabled,
.composer-send-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
