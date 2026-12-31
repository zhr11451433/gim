<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { USER_SEX_LABEL_MAP, type UserSex } from '@/types/account'
import {
  formatDateTime,
  getFriendDisplayName,
  getUserAvatarBg,
  getUserAvatarText,
  maskPhoneNumber,
  type FriendProfileItem,
} from '@/types/friend'

// 入参：当前选中的真实好友资料，以及保存备注/删除好友的提交中状态
const props = defineProps<{
  friend: FriendProfileItem
  savingRemark: boolean
  deleting: boolean
}>()

// 向上抛出改备注、删好友、发消息事件，保持子组件纯粹展示与交互
const emit = defineEmits<{
  'update-remark': [payload: { friendId: number; remark: string }]
  'delete-friend': [friend: FriendProfileItem]
  'start-chat': [friend: FriendProfileItem]
}>()

// 头像加载失败标记（切换好友时重置）
const avatarLoadFailed = ref<boolean>(false)

// 手机号默认脱敏显示；用户可在好友详情里主动点击小眼睛切换查看完整手机号
const showFullPhone = ref<boolean>(false)

// 备注名原地编辑态与输入框内容
const isEditingRemark = ref<boolean>(false)
const remarkDraft = ref<string>('')
const remarkError = ref<string>('')
const remarkInputRef = ref<HTMLInputElement | null>(null)

// 删除好友二次确认开关，防止用户误触直接解除好友关系
const confirmingDelete = ref<boolean>(false)

const displayName = computed<string>(() => getFriendDisplayName(props.friend))

const displayPhone = computed<string>(() => {
  if (showFullPhone.value) {
    return props.friend.phone_number || '-'
  }
  return maskPhoneNumber(props.friend.phone_number || '-')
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

const startEditRemark = (): void => {
  remarkDraft.value = props.friend.remark
  remarkError.value = ''
  isEditingRemark.value = true
  void nextTick(() => {
    remarkInputRef.value?.focus()
  })
}

const cancelEditRemark = (): void => {
  isEditingRemark.value = false
  remarkError.value = ''
}

// 校验备注名字符数（与后端 utf8.RuneCountInString <= 32 对齐，允许传空串清空备注）
const submitEditRemark = (): void => {
  const trimmed = remarkDraft.value.trim()
  if (Array.from(trimmed).length > 32) {
    remarkError.value = '备注名不能超过 32 个字符'
    return
  }
  remarkError.value = ''
  emit('update-remark', {
    friendId: props.friend.user_id,
    remark: trimmed,
  })
}

// 切换到另一位好友时，重置本地临时 UI 状态（编辑态、明文手机号开关、删除确认条）
watch(
  () => props.friend.user_id,
  () => {
    avatarLoadFailed.value = false
    showFullPhone.value = false
    isEditingRemark.value = false
    remarkError.value = ''
    confirmingDelete.value = false
  },
)

// 当父组件保存备注完成（savingRemark 从 true 变回 false 且最新 remark 与草稿一致）时自动收起编辑框
watch(
  () => props.savingRemark,
  (saving, wasSaving) => {
    if (wasSaving && !saving && isEditingRemark.value) {
      if (props.friend.remark === remarkDraft.value.trim()) {
        isEditingRemark.value = false
      }
    }
  },
)
</script>

<template>
  <section class="detail-stage">
    <div class="detail-card">
      <div class="profile-header">
        <img
          v-if="friend.avatar && !avatarLoadFailed"
          :src="friend.avatar"
          :alt="displayName"
          class="detail-avatar-img"
          @error="avatarLoadFailed = true"
        />
        <div
          v-else
          class="detail-avatar-fallback"
          :style="{ backgroundColor: getUserAvatarBg(friend.user_id) }"
        >
          {{ getUserAvatarText(displayName) }}
        </div>

        <div class="profile-head-meta">
          <div class="profile-name-row">
            <h2 class="profile-name">{{ displayName }}</h2>
            <span :class="['sex-badge', getSexBadgeClass(friend.sex)]">
              {{ USER_SEX_LABEL_MAP[friend.sex] }}
            </span>
          </div>
          <div class="profile-sub-meta">
            <span>ID #{{ friend.user_id }}</span>
            <template v-if="friend.remark">
              <span class="meta-dot">·</span>
              <span>原昵称：{{ friend.user_name }}</span>
            </template>
          </div>
        </div>
      </div>

      <div class="info-section">
        <div class="info-row info-row-remark">
          <span class="info-label">备注名</span>
          <div v-if="!isEditingRemark" class="info-value-wrap">
            <span :class="['info-value', { 'info-muted': !friend.remark }]">
              {{ friend.remark || '未设置备注' }}
            </span>
            <button
              class="text-action-btn"
              type="button"
              @click="startEditRemark"
            >
              修改
            </button>
          </div>

          <div v-else class="remark-editor">
            <div class="remark-input-row">
              <input
                ref="remarkInputRef"
                v-model="remarkDraft"
                class="remark-input"
                type="text"
                maxlength="32"
                placeholder="输入备注名（留空清空）"
                @keydown.enter.prevent="submitEditRemark"
                @keydown.esc.prevent="cancelEditRemark"
              />
              <button
                class="remark-save-btn"
                type="button"
                :disabled="savingRemark"
                @click="submitEditRemark"
              >
                {{ savingRemark ? '保存中' : '保存' }}
              </button>
              <button
                class="remark-cancel-btn"
                type="button"
                :disabled="savingRemark"
                @click="cancelEditRemark"
              >
                取消
              </button>
            </div>
            <div v-if="remarkError" class="remark-error">{{ remarkError }}</div>
          </div>
        </div>

        <div class="info-row">
          <span class="info-label">手机号</span>
          <div class="info-value-wrap">
            <span class="info-value">{{ displayPhone }}</span>
            <button
              class="text-action-btn"
              type="button"
              @click="showFullPhone = !showFullPhone"
            >
              {{ showFullPhone ? '隐藏' : '查看' }}
            </button>
          </div>
        </div>

        <div class="info-row info-row-top">
          <span class="info-label">个性签名</span>
          <span
            :class="[
              'info-value',
              'info-signature',
              { 'info-muted': !friend.signature },
            ]"
          >
            {{ friend.signature || '这个人很懒，什么都没写' }}
          </span>
        </div>

        <div class="info-row">
          <span class="info-label">添加时间</span>
          <span class="info-value">{{ formatDateTime(friend.created_at) }}</span>
        </div>
      </div>

      <div v-if="confirmingDelete" class="delete-confirm-box" role="alert">
        <p class="confirm-text">
          确定删除好友「{{ displayName }}」吗？删除后将解除双向好友关系。
        </p>
        <div class="confirm-actions">
          <button
            class="confirm-cancel-btn"
            type="button"
            :disabled="deleting"
            @click="confirmingDelete = false"
          >
            取消
          </button>
          <button
            class="confirm-danger-btn"
            type="button"
            :disabled="deleting"
            @click="emit('delete-friend', friend)"
          >
            {{ deleting ? '删除中...' : '确认删除' }}
          </button>
        </div>
      </div>

      <div class="card-footer">
        <button
          class="primary-chat-btn"
          type="button"
          :disabled="deleting"
          @click="emit('start-chat', friend)"
        >
          发消息
        </button>
        <button
          class="danger-delete-btn"
          type="button"
          :disabled="deleting"
          @click="confirmingDelete = !confirmingDelete"
        >
          删除好友
        </button>
      </div>
    </div>
  </section>
</template>

<style scoped>
.detail-stage {
  flex: 1;
  min-width: 0;
  padding: 40px 24px;
  background-color: #f7f8fa;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow-y: auto;
}

.detail-card {
  width: 100%;
  max-width: 472px;
  padding: 28px 30px;
  border-radius: 16px;
  border: 1px solid #eceef2;
  background-color: #ffffff;
  box-shadow: 0 12px 32px rgba(15, 23, 42, 0.05);
}

.profile-header {
  display: flex;
  align-items: center;
  gap: 16px;
  padding-bottom: 22px;
  border-bottom: 1px solid #f1f3f6;
}

.detail-avatar-img,
.detail-avatar-fallback {
  width: 66px;
  height: 66px;
  border-radius: 50%;
  flex-shrink: 0;
}

.detail-avatar-img {
  object-fit: cover;
  border: 1px solid #eef0f3;
}

.detail-avatar-fallback {
  color: #ffffff;
  font-size: 24px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.profile-head-meta {
  flex: 1;
  min-width: 0;
}

.profile-name-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.profile-name {
  margin: 0;
  font-size: 19px;
  font-weight: 700;
  color: #111827;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sex-badge {
  flex-shrink: 0;
  padding: 2px 8px;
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

.profile-sub-meta {
  margin-top: 6px;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: #8c95a6;
  flex-wrap: wrap;
}

.meta-dot {
  color: #cbd5e1;
}

.info-section {
  padding: 18px 0;
  display: flex;
  flex-direction: column;
  gap: 15px;
  border-bottom: 1px solid #f1f3f6;
}

.info-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  font-size: 13.5px;
}

.info-row-top,
.info-row-remark {
  align-items: flex-start;
}

.info-label {
  width: 68px;
  flex-shrink: 0;
  color: #8c95a6;
  line-height: 1.6;
}

.info-value-wrap {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
}

.info-value {
  color: #111827;
  font-weight: 500;
  line-height: 1.6;
  word-break: break-word;
}

.info-signature {
  flex: 1;
  text-align: right;
}

.info-muted {
  color: #9ca3af;
  font-weight: 400;
}

.text-action-btn {
  padding: 2px 8px;
  border: none;
  border-radius: 6px;
  background-color: #f5f6f8;
  color: #4b5563;
  font-family: inherit;
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  flex-shrink: 0;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.text-action-btn:hover {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.remark-editor {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.remark-input-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.remark-input {
  flex: 1;
  min-width: 0;
  height: 32px;
  padding: 0 10px;
  border: 1px solid #ff6b4a;
  border-radius: 7px;
  background-color: #ffffff;
  font-family: inherit;
  font-size: 13px;
  color: #111827;
  outline: none;
}

.remark-save-btn,
.remark-cancel-btn {
  height: 32px;
  padding: 0 10px;
  border-radius: 7px;
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  flex-shrink: 0;
}

.remark-save-btn {
  border: none;
  background-color: #ff6b4a;
  color: #ffffff;
}

.remark-save-btn:hover:not(:disabled) {
  background-color: #f25a38;
}

.remark-cancel-btn {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #6b7280;
}

.remark-save-btn:disabled,
.remark-cancel-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.remark-error {
  font-size: 12px;
  color: #dc2626;
}

.delete-confirm-box {
  margin-top: 18px;
  padding: 14px 16px;
  border-radius: 10px;
  border: 1px solid #fecaca;
  background-color: #fef2f2;
}

.confirm-text {
  margin: 0 0 12px;
  font-size: 13px;
  line-height: 1.5;
  color: #991b1b;
}

.confirm-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}

.confirm-cancel-btn,
.confirm-danger-btn {
  height: 32px;
  padding: 0 14px;
  border-radius: 7px;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
}

.confirm-cancel-btn {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #4b5563;
}

.confirm-danger-btn {
  border: none;
  background-color: #dc2626;
  color: #ffffff;
}

.confirm-danger-btn:hover:not(:disabled) {
  background-color: #b91c1c;
}

.confirm-cancel-btn:disabled,
.confirm-danger-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.card-footer {
  margin-top: 22px;
  display: flex;
  gap: 12px;
}

.primary-chat-btn,
.danger-delete-btn {
  flex: 1;
  height: 40px;
  border-radius: 10px;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, border-color 0.15s ease, opacity 0.15s ease;
}

.primary-chat-btn {
  border: none;
  background: linear-gradient(135deg, #ff7b5c 0%, #ff5c3d 100%);
  color: #ffffff;
  box-shadow: 0 4px 12px rgba(255, 107, 74, 0.24);
}

.primary-chat-btn:hover:not(:disabled) {
  opacity: 0.92;
}

.danger-delete-btn {
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
  color: #6b7280;
}

.danger-delete-btn:hover:not(:disabled) {
  border-color: #fecaca;
  background-color: #fef2f2;
  color: #dc2626;
}

.primary-chat-btn:disabled,
.danger-delete-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
