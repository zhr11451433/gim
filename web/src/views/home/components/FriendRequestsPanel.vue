<script setup lang="ts">
import { computed, ref } from 'vue'
import { USER_SEX_LABEL_MAP, type UserSex } from '@/types/account'
import {
  FRIEND_REQUEST_STATUS,
  formatDateTime,
  getUserAvatarBg,
  getUserAvatarText,
  type ReceivedRequestItem,
} from '@/types/friend'

// 入参：由父容器 HomeView 统一维护的申请列表、加载状态与当前正在处理的 request_id
const props = defineProps<{
  requests: ReceivedRequestItem[]
  loading: boolean
  handlingRequestId: number | null
}>()

// 向上抛出刷新、同意、拒绝三个业务动作（单向数据流，接口调用与状态刷新统一收敛在 HomeView）
const emit = defineEmits<{
  refresh: []
  accept: [requestId: number]
  reject: [requestId: number]
}>()

// 记录头像加载失败的申请者用户 ID，失败时自动降级展示首字彩色圆头像
const failedAvatarIds = ref<Set<number>>(new Set())

// 统计当前列表中待处理申请的数量，展示在标题右侧
const pendingCount = computed<number>(() => {
  return props.requests.filter(
    (item) => item.status === FRIEND_REQUEST_STATUS.PENDING,
  ).length
})

const getSexBadgeClass = (sex: UserSex): string => {
  if (sex === 1) {
    return 'sex-badge-male'
  }
  if (sex === 2) {
    return 'sex-badge-female'
  }
  return 'sex-badge-secret'
}

const hasValidAvatar = (item: ReceivedRequestItem): boolean => {
  return Boolean(item.avatar) && !failedAvatarIds.value.has(item.from_user_id)
}

const handleAvatarError = (userId: number): void => {
  const next = new Set(failedAvatarIds.value)
  next.add(userId)
  failedAvatarIds.value = next
}
</script>

<template>
  <section class="requests-stage">
    <header class="stage-header">
      <div class="header-left">
        <h2 class="stage-title">新的朋友</h2>
        <span v-if="pendingCount > 0" class="pending-pill">
          {{ pendingCount }} 条待处理
        </span>
      </div>

      <button
        class="refresh-btn"
        type="button"
        :disabled="loading"
        @click="emit('refresh')"
      >
        <svg
          width="15"
          height="15"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        >
          <polyline points="23 4 23 10 17 10" />
          <polyline points="1 20 1 14 7 14" />
          <path
            d="M3.51 9a9 9 0 0 1 14.85-3.36L23 10M1 14l4.64 4.36A9 9 0 0 0 20.49 15"
          />
        </svg>
        <span>{{ loading ? '刷新中...' : '刷新' }}</span>
      </button>
    </header>

    <div class="stage-body">
      <div v-if="loading && requests.length === 0" class="empty-state">
        <span class="loading-spinner"></span>
        <p class="empty-title">正在加载好友申请...</p>
      </div>

      <div v-else-if="requests.length === 0" class="empty-state">
        <div class="empty-icon">
          <svg
            width="28"
            height="28"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.8"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path d="M16 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
            <circle cx="8.5" cy="7" r="4" />
            <line x1="20" y1="8" x2="20" y2="14" />
            <line x1="23" y1="11" x2="17" y2="11" />
          </svg>
        </div>
        <p class="empty-title">暂无收到的好友申请</p>
        <p class="empty-desc">
          当其他用户向你发送好友申请时，会第一时间出现在这里
        </p>
      </div>

      <div v-else class="requests-list">
        <article
          v-for="item in requests"
          :key="item.request_id"
          class="request-card"
        >
          <div class="card-left">
            <img
              v-if="hasValidAvatar(item)"
              :src="item.avatar"
              :alt="item.user_name"
              class="req-avatar-img"
              @error="handleAvatarError(item.from_user_id)"
            />
            <div
              v-else
              class="req-avatar-fallback"
              :style="{ backgroundColor: getUserAvatarBg(item.from_user_id) }"
            >
              {{ getUserAvatarText(item.user_name) }}
            </div>

            <div class="req-info">
              <div class="req-top-row">
                <span class="req-name">{{ item.user_name }}</span>
                <span :class="['sex-badge', getSexBadgeClass(item.sex)]">
                  {{ USER_SEX_LABEL_MAP[item.sex] }}
                </span>
                <span class="req-time">{{ formatDateTime(item.created_at) }}</span>
              </div>

              <div class="req-message">
                验证消息：{{ item.message || '请求添加你为好友' }}
              </div>

              <div v-if="item.signature" class="req-signature">
                签名：{{ item.signature }}
              </div>
            </div>
          </div>

          <div class="card-actions">
            <template v-if="item.status === FRIEND_REQUEST_STATUS.PENDING">
              <button
                class="btn-accept"
                type="button"
                :disabled="handlingRequestId === item.request_id"
                @click="emit('accept', item.request_id)"
              >
                {{ handlingRequestId === item.request_id ? '处理中' : '同意' }}
              </button>
              <button
                class="btn-reject"
                type="button"
                :disabled="handlingRequestId === item.request_id"
                @click="emit('reject', item.request_id)"
              >
                拒绝
              </button>
            </template>

            <span
              v-else-if="item.status === FRIEND_REQUEST_STATUS.ACCEPTED"
              class="status-tag status-tag-accepted"
            >
              已同意
            </span>
            <span v-else class="status-tag status-tag-rejected">已拒绝</span>
          </div>
        </article>
      </div>
    </div>
  </section>
</template>

<style scoped>
.requests-stage {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background-color: #f7f8fa;
}

.stage-header {
  height: 64px;
  padding: 0 24px;
  background-color: #ffffff;
  border-bottom: 1px solid #eceef2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.stage-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: #111827;
}

.pending-pill {
  padding: 2px 9px;
  border-radius: 999px;
  background-color: #fff1ed;
  color: #ff6b4a;
  font-size: 12px;
  font-weight: 600;
}

.refresh-btn {
  height: 32px;
  padding: 0 12px;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background-color: #ffffff;
  color: #4b5563;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  cursor: pointer;
  transition: border-color 0.15s ease, color 0.15s ease, background-color 0.15s ease;
}

.refresh-btn:hover:not(:disabled) {
  border-color: #ff6b4a;
  color: #ff6b4a;
  background-color: #fff7f5;
}

.refresh-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.stage-body {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}

.empty-state {
  max-width: 360px;
  margin: 88px auto 0;
  text-align: center;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.empty-icon {
  width: 60px;
  height: 60px;
  margin-bottom: 14px;
  border-radius: 16px;
  background-color: #fff1ed;
  color: #ff6b4a;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.empty-title {
  margin: 0 0 6px;
  font-size: 15px;
  font-weight: 600;
  color: #1f2937;
}

.empty-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.55;
  color: #8c95a6;
}

.loading-spinner {
  width: 26px;
  height: 26px;
  margin-bottom: 12px;
  border: 2.5px solid #ffe4dc;
  border-top-color: #ff6b4a;
  border-radius: 50%;
  animation: req-spin 0.75s linear infinite;
}

@keyframes req-spin {
  to {
    transform: rotate(360deg);
  }
}

.requests-list {
  max-width: 740px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.request-card {
  padding: 16px 20px;
  border-radius: 12px;
  border: 1px solid #eceef2;
  background-color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  box-shadow: 0 2px 8px rgba(15, 23, 42, 0.03);
}

.card-left {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 14px;
}

.req-avatar-img,
.req-avatar-fallback {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  flex-shrink: 0;
}

.req-avatar-img {
  object-fit: cover;
  border: 1px solid #f0f2f5;
}

.req-avatar-fallback {
  color: #ffffff;
  font-size: 17px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.req-info {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.req-top-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.req-name {
  font-size: 15px;
  font-weight: 600;
  color: #111827;
}

.sex-badge {
  padding: 1px 7px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 500;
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

.req-time {
  font-size: 12px;
  color: #9ca3af;
}

.req-message {
  font-size: 13px;
  color: #374151;
  word-break: break-word;
}

.req-signature {
  font-size: 12px;
  color: #8c95a6;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.card-actions {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 8px;
}

.btn-accept,
.btn-reject {
  height: 34px;
  min-width: 66px;
  padding: 0 14px;
  border-radius: 8px;
  font-family: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
}

.btn-accept {
  border: none;
  background-color: #ff6b4a;
  color: #ffffff;
}

.btn-accept:hover:not(:disabled) {
  background-color: #f25a38;
}

.btn-reject {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #4b5563;
}

.btn-reject:hover:not(:disabled) {
  border-color: #d1d5db;
  background-color: #f9fafb;
}

.btn-accept:disabled,
.btn-reject:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.status-tag {
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12.5px;
  font-weight: 500;
}

.status-tag-accepted {
  background-color: #ecfdf5;
  color: #059669;
}

.status-tag-rejected {
  background-color: #f3f4f6;
  color: #9ca3af;
}
</style>
