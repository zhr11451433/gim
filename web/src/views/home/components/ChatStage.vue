<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { uploadImageApi, uploadVideoApi } from '@/api/upload'
import type { UserProfile } from '@/types/account'
import type { ChatSession } from '@/types/chat'
import {
  ALLOWED_IMAGE_EXTENSIONS,
  ALLOWED_VIDEO_EXTENSIONS,
  MAX_IMAGE_SIZE,
  MAX_VIDEO_SIZE,
  getFileExtension,
} from '@/types/upload'

// 右侧聊天主舞台入参：当前选中的会话（为 null 时渲染空态插画）与当前登录用户资料
const props = defineProps<{
  session: ChatSession | null
  currentUser: UserProfile | null
}>()

const emit = defineEmits<{
  'send-text': [content: string]
  'send-media': [payload: { msgType: 'image' | 'video'; url: string }]
  'close-session': []
}>()

// 底部文本输入框内容与消息滚动容器 DOM 引用
const draftText = ref<string>('')
const messageListRef = ref<HTMLElement | null>(null)

// 隐藏的图片/视频文件选择器引用
const imageInputRef = ref<HTMLInputElement | null>(null)
const videoInputRef = ref<HTMLInputElement | null>(null)

// 上传中提示与报错提示（用于图片/视频真实走后端上传接口时的反馈）
const uploadingTip = ref<string>('')
const uploadError = ref<string>('')

// 点击聊天图片时的大图预览弹窗 URL（为空时关闭弹窗）
const previewImageUrl = ref<string>('')

// 当前登录用户无头像时的首字母占位
const selfInitial = computed<string>(() => {
  const name = props.currentUser?.user_name?.trim()
  return name ? name.slice(0, 1).toUpperCase() : '我'
})

// 将消息区滚动条平滑贴到底部最新一条消息
const scrollToBottom = async (): Promise<void> => {
  await nextTick()
  if (messageListRef.value) {
    messageListRef.value.scrollTop = messageListRef.value.scrollHeight
  }
}

// 监听切换会话或当前会话新增消息，自动滚到底部并清理上一个会话的上传错误提示
watch(
  () => [props.session?.id, props.session?.messages.length] as const,
  ([newId], [oldId]) => {
    if (newId !== oldId) {
      uploadError.value = ''
      draftText.value = ''
    }
    if (newId) {
      void scrollToBottom()
    }
  },
)

// 发送文字消息：去除纯空白后通知父组件写入当前会话
const handleSendText = (): void => {
  const text = draftText.value.trim()
  if (!text) {
    return
  }
  emit('send-text', text)
  draftText.value = ''
  uploadError.value = ''
}

// 主流桌面 IM 快捷键：直接按 Enter 发送，按 Shift + Enter 换行
const handleTextareaKeydown = (event: KeyboardEvent): void => {
  if (event.key === 'Enter' && !event.shiftKey && !event.isComposing) {
    event.preventDefault()
    handleSendText()
  }
}

const triggerImagePicker = (): void => {
  if (uploadingTip.value) {
    return
  }
  imageInputRef.value?.click()
}

const triggerVideoPicker = (): void => {
  if (uploadingTip.value) {
    return
  }
  videoInputRef.value?.click()
}

// 发送图片消息：前置校验后缀与 5MB 上限 -> 调真实 POST /upload/image -> 拿到 /files/images/... 上屏展示
const handleImageFileChange = async (event: Event): Promise<void> => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }

  uploadError.value = ''
  if (file.size <= 0) {
    uploadError.value = '图片文件不能为空'
    return
  }
  if (file.size > MAX_IMAGE_SIZE) {
    uploadError.value = '单张图片不能超过 5MB'
    return
  }
  const ext = getFileExtension(file.name)
  if (!ALLOWED_IMAGE_EXTENSIONS.includes(ext)) {
    uploadError.value = '仅支持 jpg、jpeg、png、gif、webp 格式的图片'
    return
  }

  uploadingTip.value = '正在上传图片...'
  try {
    const res = await uploadImageApi(file)
    emit('send-media', { msgType: 'image', url: res.url })
  } catch (err: unknown) {
    uploadError.value = err instanceof Error ? err.message : '图片上传失败，请稍后重试'
  } finally {
    uploadingTip.value = ''
  }
}

// 发送视频消息：前置校验后缀与 15MB 上限 -> 调真实 POST /upload/video（后端 ffprobe 探测）-> 拿到 /files/videos/... 上屏播放
const handleVideoFileChange = async (event: Event): Promise<void> => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) {
    return
  }

  uploadError.value = ''
  if (file.size <= 0) {
    uploadError.value = '视频文件不能为空'
    return
  }
  if (file.size > MAX_VIDEO_SIZE) {
    uploadError.value = '单个视频不能超过 15MB'
    return
  }
  const ext = getFileExtension(file.name)
  if (!ALLOWED_VIDEO_EXTENSIONS.includes(ext)) {
    uploadError.value = '仅支持 mp4、webm、mov、avi、mkv 格式的视频'
    return
  }

  uploadingTip.value = '正在上传并校验视频...'
  try {
    const res = await uploadVideoApi(file)
    emit('send-media', { msgType: 'video', url: res.url })
  } catch (err: unknown) {
    uploadError.value = err instanceof Error ? err.message : '视频上传失败，请稍后重试'
  } finally {
    uploadingTip.value = ''
  }
}

const openImagePreview = (url: string): void => {
  previewImageUrl.value = url
}

const closeImagePreview = (): void => {
  previewImageUrl.value = ''
}
</script>

<template>
  <main class="chat-stage">
    <div v-if="!session" class="empty-stage">
      <div class="empty-illustration" aria-hidden="true">
        <svg
          width="196"
          height="164"
          viewBox="0 0 220 180"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <ellipse cx="110" cy="154" rx="74" ry="12" fill="#E9EDF2" />
          <rect
            x="38"
            y="40"
            width="102"
            height="70"
            rx="16"
            fill="#FFFFFF"
            stroke="#E2E6EC"
            stroke-width="2"
          />
          <rect x="56" y="60" width="54" height="8" rx="4" fill="#E5E9F0" />
          <rect x="56" y="78" width="38" height="8" rx="4" fill="#EEF1F5" />
          <rect
            x="92"
            y="72"
            width="92"
            height="62"
            rx="16"
            fill="#FF6B4A"
          />
          <circle cx="122" cy="103" r="4.5" fill="#FFFFFF" />
          <circle cx="138" cy="103" r="4.5" fill="#FFFFFF" />
          <circle cx="154" cy="103" r="4.5" fill="#FFFFFF" />
          <circle cx="170" cy="44" r="10" fill="#FFE4DC" />
          <circle cx="48" cy="126" r="6" fill="#FFD3C7" />
        </svg>
      </div>
      <p class="empty-brand">GIM</p>
      <p class="empty-hint">选择一个左侧会话，开始即时沟通</p>
    </div>

    <div v-else class="chat-window">
      <header class="chat-header">
        <div class="chat-header-left">
          <div
            class="header-avatar"
            :style="{ backgroundColor: session.avatarBg }"
          >
            {{ session.avatarText }}
          </div>
          <div class="header-meta">
            <div class="header-title-row">
              <h2 class="header-title">{{ session.name }}</h2>
              <span v-if="session.isGroup && session.memberCount" class="header-count">
                ({{ session.memberCount }})
              </span>
            </div>
            <div class="header-sub">
              <span
                v-if="!session.isGroup && session.online"
                class="status-dot"
              ></span>
              <span>
                {{
                  session.isGroup
                    ? '群聊演示 · 图片/视频已直连后端上传'
                    : '在线 · 演示会话（图片/视频直连后端）'
                }}
              </span>
            </div>
          </div>
        </div>

        <button
          class="close-btn"
          type="button"
          title="收起会话"
          aria-label="收起会话"
          @click="emit('close-session')"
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

      <div ref="messageListRef" class="message-list">
        <div
          v-for="msg in session.messages"
          :key="msg.id"
          :class="[
            'message-row',
            msg.senderRole === 'self' ? 'message-row-self' : 'message-row-peer',
          ]"
        >
          <div
            v-if="msg.senderRole === 'peer'"
            class="msg-avatar"
            :style="{ backgroundColor: session.avatarBg }"
          >
            {{ msg.senderName.slice(0, 1).toUpperCase() }}
          </div>

          <div class="msg-body">
            <div v-if="msg.senderRole === 'peer' && session.isGroup" class="msg-sender">
              {{ msg.senderName }}
            </div>

            <div
              v-if="msg.msgType === 'text'"
              :class="[
                'msg-bubble',
                msg.senderRole === 'self' ? 'msg-bubble-self' : 'msg-bubble-peer',
              ]"
            >
              {{ msg.content }}
            </div>

            <div v-else-if="msg.msgType === 'image' && msg.mediaUrl" class="msg-media-wrap">
              <img
                :src="msg.mediaUrl"
                alt="聊天图片"
                class="msg-image"
                @click="openImagePreview(msg.mediaUrl)"
              />
            </div>

            <div v-else-if="msg.msgType === 'video' && msg.mediaUrl" class="msg-media-wrap">
              <video
                :src="msg.mediaUrl"
                class="msg-video"
                controls
                preload="metadata"
              ></video>
            </div>

            <span class="msg-time">{{ msg.timeText }}</span>
          </div>

          <div v-if="msg.senderRole === 'self'" class="msg-avatar-self">
            <img
              v-if="currentUser?.avatar"
              :src="currentUser.avatar"
              :alt="currentUser.user_name"
              class="msg-avatar-img"
            />
            <span v-else>{{ selfInitial }}</span>
          </div>
        </div>
      </div>

      <footer class="composer">
        <div class="composer-toolbar">
          <div class="toolbar-buttons">
            <button
              class="tool-btn"
              type="button"
              title="发送图片（直连后端 POST /upload/image）"
              :disabled="Boolean(uploadingTip)"
              @click="triggerImagePicker"
            >
              <svg
                width="19"
                height="19"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <rect x="3" y="3" width="18" height="18" rx="2" ry="2" />
                <circle cx="8.5" cy="8.5" r="1.5" />
                <polyline points="21 15 16 10 5 21" />
              </svg>
              <span>图片</span>
            </button>

            <button
              class="tool-btn"
              type="button"
              title="发送视频（直连后端 POST /upload/video）"
              :disabled="Boolean(uploadingTip)"
              @click="triggerVideoPicker"
            >
              <svg
                width="19"
                height="19"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.8"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <polygon points="23 7 16 12 23 17 23 7" />
                <rect x="1" y="5" width="15" height="14" rx="2" ry="2" />
              </svg>
              <span>视频</span>
            </button>

            <input
              ref="imageInputRef"
              class="file-input-hidden"
              type="file"
              accept=".jpg,.jpeg,.png,.gif,.webp,image/jpeg,image/png,image/gif,image/webp"
              @change="handleImageFileChange"
            />
            <input
              ref="videoInputRef"
              class="file-input-hidden"
              type="file"
              accept=".mp4,.webm,.mov,.avi,.mkv,video/mp4,video/webm,video/quicktime"
              @change="handleVideoFileChange"
            />
          </div>

          <span v-if="uploadingTip" class="upload-status">{{ uploadingTip }}</span>
          <span v-else-if="uploadError" class="upload-error" role="alert">
            {{ uploadError }}
          </span>
        </div>

        <textarea
          v-model="draftText"
          class="composer-textarea"
          rows="3"
          placeholder="输入消息，按 Enter 发送，Shift + Enter 换行..."
          @keydown="handleTextareaKeydown"
        ></textarea>

        <div class="composer-footer">
          <span class="shortcut-tip">Enter 发送 · Shift + Enter 换行</span>
          <button
            class="send-btn"
            type="button"
            :disabled="!draftText.trim() || Boolean(uploadingTip)"
            @click="handleSendText"
          >
            发送
          </button>
        </div>
      </footer>
    </div>

    <div
      v-if="previewImageUrl"
      class="lightbox-mask"
      role="dialog"
      @click="closeImagePreview"
    >
      <img
        :src="previewImageUrl"
        alt="图片大图预览"
        class="lightbox-image"
        @click.stop
      />
    </div>
  </main>
</template>

<style scoped>
.chat-stage {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  background-color: #f6f7f9;
  position: relative;
}

.empty-stage {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 32px;
  user-select: none;
}

.empty-illustration {
  margin-bottom: 12px;
}

.empty-brand {
  margin: 0 0 6px;
  font-family: 'Oswald', 'Bahnschrift', 'Inter', sans-serif;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: 0.04em;
  color: #1f2937;
}

.empty-hint {
  margin: 0;
  font-size: 13px;
  color: #8c95a6;
}

.chat-window {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.chat-header {
  height: 64px;
  padding: 0 22px;
  background-color: #ffffff;
  border-bottom: 1px solid #eceef2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
}

.chat-header-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.header-avatar {
  width: 38px;
  height: 38px;
  border-radius: 50%;
  flex-shrink: 0;
  color: #ffffff;
  font-size: 15px;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}

.header-meta {
  min-width: 0;
}

.header-title-row {
  display: flex;
  align-items: center;
  gap: 6px;
}

.header-title {
  margin: 0;
  font-size: 15px;
  font-weight: 700;
  color: #111827;
}

.header-count {
  font-size: 13px;
  font-weight: 500;
  color: #8c95a6;
}

.header-sub {
  margin-top: 2px;
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #8c95a6;
}

.status-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background-color: #22c55e;
}

.close-btn {
  width: 32px;
  height: 32px;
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

.message-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 22px 26px;
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.message-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
}

.message-row-peer {
  justify-content: flex-start;
}

.message-row-self {
  justify-content: flex-end;
}

.msg-avatar,
.msg-avatar-self {
  width: 36px;
  height: 36px;
  border-radius: 50%;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 14px;
  font-weight: 700;
  color: #ffffff;
  overflow: hidden;
}

.msg-avatar-self {
  background: linear-gradient(135deg, #ff7e5f 0%, #ff5e3a 100%);
}

.msg-avatar-img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.msg-body {
  max-width: 68%;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.message-row-peer .msg-body {
  align-items: flex-start;
}

.message-row-self .msg-body {
  align-items: flex-end;
}

.msg-sender {
  font-size: 11.5px;
  color: #8c95a6;
  padding-left: 2px;
}

.msg-bubble {
  padding: 10px 14px;
  border-radius: 14px;
  font-size: 14px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}

.msg-bubble-peer {
  background-color: #ffffff;
  color: #1f2937;
  border: 1px solid #eceef2;
  border-top-left-radius: 4px;
}

.msg-bubble-self {
  background-color: #ff6b4a;
  color: #ffffff;
  border-top-right-radius: 4px;
}

.msg-media-wrap {
  border-radius: 12px;
  overflow: hidden;
  border: 1px solid #e5e7eb;
  background-color: #ffffff;
}

.msg-image {
  display: block;
  max-width: 260px;
  max-height: 240px;
  object-fit: cover;
  cursor: zoom-in;
}

.msg-video {
  display: block;
  max-width: 320px;
  max-height: 240px;
  background-color: #000000;
}

.msg-time {
  font-size: 11px;
  color: #9ca3af;
  padding: 0 2px;
}

.composer {
  background-color: #ffffff;
  border-top: 1px solid #eceef2;
  padding: 10px 20px 14px;
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex-shrink: 0;
}

.composer-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.toolbar-buttons {
  display: flex;
  align-items: center;
  gap: 6px;
}

.tool-btn {
  height: 30px;
  padding: 0 10px;
  border: none;
  border-radius: 7px;
  background-color: transparent;
  color: #4b5563;
  font-family: inherit;
  font-size: 12.5px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  gap: 5px;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.tool-btn:hover:not(:disabled) {
  background-color: #fff1ed;
  color: #ff6b4a;
}

.tool-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.file-input-hidden {
  display: none;
}

.upload-status {
  font-size: 12px;
  font-weight: 500;
  color: #ff6b4a;
}

.upload-error {
  font-size: 12px;
  font-weight: 500;
  color: #dc2626;
}

.composer-textarea {
  width: 100%;
  min-height: 68px;
  max-height: 140px;
  padding: 4px 2px;
  border: none;
  background-color: transparent;
  font-family: inherit;
  font-size: 14px;
  line-height: 1.55;
  color: #111827;
  resize: none;
  outline: none;
}

.composer-textarea::placeholder {
  color: #9ca3af;
}

.composer-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.shortcut-tip {
  font-size: 12px;
  color: #9ca3af;
}

.send-btn {
  height: 34px;
  padding: 0 20px;
  border: none;
  border-radius: 8px;
  background-color: #ff6b4a;
  color: #ffffff;
  font-family: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: background-color 0.15s ease, opacity 0.15s ease;
}

.send-btn:hover:not(:disabled) {
  background-color: #f25a38;
}

.send-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.lightbox-mask {
  position: fixed;
  inset: 0;
  background-color: rgba(15, 23, 42, 0.78);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  z-index: 100;
  cursor: zoom-out;
}

.lightbox-image {
  max-width: 90vw;
  max-height: 88vh;
  border-radius: 10px;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.4);
  cursor: default;
}
</style>
