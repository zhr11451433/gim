<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { checkUserNameApi, getProfileApi, updateProfileApi } from '@/api/account'
import { uploadImageApi } from '@/api/upload'
import {
  USER_SEX_OPTIONS,
  type ProfileSetupForm,
  type UpdateProfileReq,
  type UserSex,
} from '@/types/account'
import {
  ALLOWED_IMAGE_EXTENSIONS,
  MAX_IMAGE_SIZE,
  getFileExtension,
} from '@/types/upload'

// 昵称实时查重状态联合类型（类似 Go 里枚举常量）：
// idle=初始/无需检测, checking=防抖等待或请求中, available=可用, taken=已被占用, invalid=长度超限, error=网络/服务异常
type NickNameCheckStatus = 'idle' | 'checking' | 'available' | 'taken' | 'invalid' | 'error'

// 获取路由实例，保存个人资料成功后进入聊天占位页 /home
const router = useRouter()

// 表单响应式状态：绑定 Nickname、Sex（默认 0=保密）与 Bio / Signature 三个输入控件
const form = reactive<ProfileSetupForm>({
  nickName: '',
  sex: 0,
  signature: '',
})

// 隐藏的 <input type="file"> 原生 DOM 引用，点击上方圆形头像时通过代码触发选图弹窗
const fileInputRef = ref<HTMLInputElement | null>(null)

// 头像展示地址（优先展示上传中的本地预览或后端返回的 /files/images/... 访问路径；为空时显示默认相机图标）
const avatarPreviewUrl = ref<string>('')

// 分别记录“进入页面时数据库已有的旧头像 URL”和“本次新上传成功拿到的头像 URL”
// 作用：1. 新图上传失败时回滚预览到上一张有效头像；2. 仅在本次新上传成功时才把 avatar 字段传给后端更新
const initialAvatarUrl = ref<string>('')
const uploadedAvatarUrl = ref<string>('')

// 记录浏览器通过 URL.createObjectURL 生成的临时内存预览地址，组件销毁或换图时及时释放防内存泄漏
let localObjectUrl: string | null = null

// 页面初始化拉取资料状态、头像上传状态、保存提交加载状态与顶部错误提示
const loadingProfile = ref<boolean>(false)
const uploadingAvatar = ref<boolean>(false)
const saving = ref<boolean>(false)
const errorMessage = ref<string>('')

// 记录用户进入页面时原本已设置好的非占位昵称（若输入与自己原昵称一致，则无需调公开查重接口，避免误报重名）
const initialNickName = ref<string>('')

// 昵称实时查重的当前状态与输入框下方提示文案
const nameCheckStatus = ref<NickNameCheckStatus>('idle')
const nameCheckTip = ref<string>('')

// 防抖定时器句柄与单调递增的请求序号（防并发乱序覆盖，类似版本号校验）
let debounceTimer: number | null = null
let checkRequestSeq = 0
let avatarUploadSeq = 0

// 计算属性：当页面还在拉资料、正在上传头像、正在提交、正在查重，或昵称已判定重复/超长时，禁止点击保存按钮
const isSaveDisabled = computed<boolean>(() => {
  return (
    loadingProfile.value ||
    uploadingAvatar.value ||
    saving.value ||
    nameCheckStatus.value === 'checking' ||
    nameCheckStatus.value === 'taken' ||
    nameCheckStatus.value === 'invalid'
  )
})

const clearError = (): void => {
  if (errorMessage.value) {
    errorMessage.value = ''
  }
}

// 切换性别选项（1=男、2=女、0=保密）
const handleSexSelect = (sex: UserSex): void => {
  clearError()
  form.sex = sex
}

const stopDebounceTimer = (): void => {
  if (debounceTimer !== null) {
    window.clearTimeout(debounceTimer)
    debounceTimer = null
  }
}

// 真正发起后端查重请求：通过比对 reqSeq 与最新 checkRequestSeq，丢弃已经过期的旧网络响应
const runCheckUserName = async (nickName: string, reqSeq: number): Promise<void> => {
  try {
    const resp = await checkUserNameApi(nickName)
    // 如果请求返回时用户又继续打字触发了更新的序号，直接丢弃本次过期结果
    if (reqSeq !== checkRequestSeq) {
      return
    }
    if (resp.available) {
      nameCheckStatus.value = 'available'
      nameCheckTip.value = '昵称可用'
    } else {
      nameCheckStatus.value = 'taken'
      nameCheckTip.value = '用户名称重复，请更换其他昵称'
    }
  } catch (err: unknown) {
    if (reqSeq !== checkRequestSeq) {
      return
    }
    nameCheckStatus.value = 'error'
    nameCheckTip.value = err instanceof Error ? err.message : '昵称检测失败，请稍后重试'
  }
}

// Nickname 输入框实时事件处理：每次敲字先取消上一次未触发的防抖定时器并递增序号，停顿 350ms 后再发查重请求
const handleNickNameInput = (): void => {
  clearError()
  stopDebounceTimer()
  checkRequestSeq += 1
  const currentSeq = checkRequestSeq

  const trimmed = form.nickName.trim()
  if (!trimmed) {
    nameCheckStatus.value = 'idle'
    nameCheckTip.value = ''
    return
  }

  // 如果用户改回了自己原本已拥有的昵称，直接跳过查重
  if (initialNickName.value && trimmed === initialNickName.value) {
    nameCheckStatus.value = 'idle'
    nameCheckTip.value = ''
    return
  }

  // 按 Unicode 字符数前置校验长度，超限时直接在前端提示，避免发无效请求
  if (Array.from(trimmed).length > 32) {
    nameCheckStatus.value = 'invalid'
    nameCheckTip.value = '昵称不能超过 32 个字符'
    return
  }

  nameCheckStatus.value = 'checking'
  nameCheckTip.value = '正在检查昵称...'
  debounceTimer = window.setTimeout(() => {
    void runCheckUserName(trimmed, currentSeq)
  }, 350)
}

const revokeLocalPreview = (): void => {
  if (localObjectUrl) {
    URL.revokeObjectURL(localObjectUrl)
    localObjectUrl = null
  }
}

// 点击圆形头像或“Upload Avatar”区域时，调起系统文件选择框
const triggerAvatarPicker = (): void => {
  if (uploadingAvatar.value || saving.value) {
    return
  }
  fileInputRef.value?.click()
}

// 处理用户选中本地头像图片：前置后缀与体积校验 -> 本地即时预览 -> 调用 POST /upload/image -> 切换为后端 /files/... 真实回显
const handleAvatarFileChange = async (event: Event): Promise<void> => {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  // 立即清空 input.value，确保用户失败重试或再次选择同名文件时依然能触发 change 事件
  input.value = ''
  if (!file) {
    return
  }

  clearError()

  // 前置校验文件非空、体积上限（5MB）与后缀白名单，与 Go 后端 image_service.go 保持对齐
  if (file.size <= 0) {
    errorMessage.value = '文件不能为空'
    return
  }
  if (file.size > MAX_IMAGE_SIZE) {
    errorMessage.value = '头像图片不能超过 5MB'
    return
  }
  const ext = getFileExtension(file.name)
  if (!ALLOWED_IMAGE_EXTENSIONS.includes(ext)) {
    errorMessage.value = '仅支持 jpg、jpeg、png、gif、webp 格式的图片'
    return
  }

  // 先用本地内存 URL 立即渲染预览，提升交互响应速度
  revokeLocalPreview()
  localObjectUrl = URL.createObjectURL(file)
  avatarPreviewUrl.value = localObjectUrl

  avatarUploadSeq += 1
  const currentSeq = avatarUploadSeq
  uploadingAvatar.value = true

  try {
    const res = await uploadImageApi(file)
    // 如果期间用户又触发了新的上传或离开了页面，丢弃本次过期结果
    if (currentSeq !== avatarUploadSeq) {
      return
    }
    uploadedAvatarUrl.value = res.url
    // 上传成功后改用后端返回的 /files/images/... 公开路径展示，顺便直接验证 GET /files/*key 回显链路
    revokeLocalPreview()
    avatarPreviewUrl.value = res.url
  } catch (err: unknown) {
    if (currentSeq !== avatarUploadSeq) {
      return
    }
    // 上传失败（如把文本改后缀成 .jpg 被后端魔数检测拦下）：回滚为上一次有效头像并展示后端报错
    revokeLocalPreview()
    avatarPreviewUrl.value = uploadedAvatarUrl.value || initialAvatarUrl.value
    errorMessage.value = err instanceof Error ? err.message : '头像上传失败，请稍后重试'
  } finally {
    if (currentSeq === avatarUploadSeq) {
      uploadingAvatar.value = false
    }
  }
}

// 页面挂载时自动携带 JWT 调用 GET /account/profile：
// 若后端返回的仍是注册自动生成的默认占位名（gim_<手机号>），则保持输入框为空，引导用户正式起昵称
onMounted(async () => {
  loadingProfile.value = true
  try {
    const resp = await getProfileApi()
    const defaultPlaceholderName = `gim_${resp.profile.phone_number}`
    const existingNickName =
      resp.profile.user_name === defaultPlaceholderName ? '' : resp.profile.user_name
    initialNickName.value = existingNickName
    form.nickName = existingNickName
    form.sex = resp.profile.sex
    form.signature = resp.profile.signature
    if (resp.profile.avatar) {
      initialAvatarUrl.value = resp.profile.avatar
      avatarPreviewUrl.value = resp.profile.avatar
    }
  } catch (err: unknown) {
    errorMessage.value = err instanceof Error ? err.message : '获取个人资料失败'
  } finally {
    loadingProfile.value = false
  }
})

// 点击 Save & Enter GIM：前置校验 -> 调用 POST /account/updateprofile -> 成功后进入 /home 聊天占位页
const handleSaveProfile = async (): Promise<void> => {
  if (saving.value || uploadingAvatar.value || nameCheckStatus.value === 'checking') {
    return
  }

  const nickName = form.nickName.trim()
  if (!nickName) {
    errorMessage.value = '请输入昵称'
    return
  }

  if (nameCheckStatus.value === 'taken') {
    errorMessage.value = '用户名称重复，请更换其他昵称'
    return
  }

  // 使用 Array.from 按 Unicode 字符数计算长度，与 Go 后端的 utf8.RuneCountInString 保持一致
  if (Array.from(nickName).length > 32) {
    errorMessage.value = '昵称不能超过 32 个字符'
    return
  }

  if (Array.from(form.signature).length > 128) {
    errorMessage.value = '个性签名不能超过 128 个字符'
    return
  }

  saving.value = true
  errorMessage.value = ''

  try {
    const payload: UpdateProfileReq = {
      user_name: nickName,
      sex: form.sex,
      signature: form.signature,
    }
    // 仅当本轮新上传了头像时才传 avatar 字段；未换头像时保持 undefined，后端 *string 为 nil 不覆盖原头像
    if (uploadedAvatarUrl.value) {
      payload.avatar = uploadedAvatarUrl.value
    }

    await updateProfileApi(payload)

    // 个人资料（含头像 URL）保存成功，正式进入聊天占位页
    await router.push('/home')
  } catch (err: unknown) {
    errorMessage.value = err instanceof Error ? err.message : '保存个人资料失败，请稍后重试'
  } finally {
    saving.value = false
  }
}

onBeforeUnmount(() => {
  stopDebounceTimer()
  checkRequestSeq += 1
  avatarUploadSeq += 1
  revokeLocalPreview()
})
</script>

<template>
  <main class="profile-setup-page">
    <section class="profile-card">
      <div class="avatar-anchor">
        <button
          class="avatar-circle"
          type="button"
          aria-label="Upload Avatar"
          :disabled="uploadingAvatar || saving"
          @click="triggerAvatarPicker"
        >
          <img
            v-if="avatarPreviewUrl"
            :src="avatarPreviewUrl"
            alt="Avatar preview"
            class="avatar-image"
          />
          <svg
            v-else
            class="camera-icon"
            width="34"
            height="34"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            stroke-width="1.6"
            stroke-linecap="round"
            stroke-linejoin="round"
          >
            <path
              d="M23 19a2 2 0 0 1-2 2H3a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h4l2-3h6l2 3h4a2 2 0 0 1 2 2z"
            />
            <circle cx="12" cy="13" r="4" />
          </svg>
          <span class="avatar-badge" aria-hidden="true">
            <svg
              width="14"
              height="14"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2.6"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <line x1="12" y1="5" x2="12" y2="19" />
              <line x1="5" y1="12" x2="19" y2="12" />
            </svg>
          </span>
        </button>
        <input
          ref="fileInputRef"
          class="file-input-hidden"
          type="file"
          accept=".jpg,.jpeg,.png,.gif,.webp,image/jpeg,image/png,image/gif,image/webp"
          @change="handleAvatarFileChange"
        />
      </div>

      <div class="avatar-caption" @click="triggerAvatarPicker">
        <p class="avatar-title">Upload Avatar</p>
        <p class="avatar-hint">
          {{
            uploadingAvatar
              ? 'Uploading...'
              : avatarPreviewUrl
                ? 'Tap to change photo'
                : 'Tap to choose photo'
          }}
        </p>
      </div>

      <h1 class="setup-title">Complete your profile</h1>
      <p class="setup-subtitle">One last step to join GIM</p>

      <form class="setup-form" novalidate @submit.prevent="handleSaveProfile">
        <div v-if="errorMessage" class="error-banner" role="alert">
          {{ errorMessage }}
        </div>

        <div class="form-item">
          <label class="form-label" for="profile-nickname">Nickname</label>
          <input
            id="profile-nickname"
            v-model="form.nickName"
            :class="[
              'form-input',
              {
                'form-input-error':
                  nameCheckStatus === 'taken' || nameCheckStatus === 'invalid',
                'form-input-success': nameCheckStatus === 'available',
              },
            ]"
            type="text"
            placeholder="Enter your nickname"
            :disabled="loadingProfile"
            @input="handleNickNameInput"
          />
          <p
            v-if="nameCheckTip"
            :class="['field-tip', `field-tip-${nameCheckStatus}`]"
            role="status"
          >
            {{ nameCheckTip }}
          </p>
        </div>

        <div class="form-item">
          <span class="form-label">Sex</span>
          <div class="sex-options" role="radiogroup" aria-label="Sex">
            <button
              v-for="option in USER_SEX_OPTIONS"
              :key="option.value"
              type="button"
              role="radio"
              :aria-checked="form.sex === option.value"
              :disabled="loadingProfile || saving"
              :class="[
                'sex-option',
                { 'sex-option-active': form.sex === option.value },
              ]"
              @click="handleSexSelect(option.value)"
            >
              {{ option.label }}
            </button>
          </div>
        </div>

        <div class="form-item">
          <label class="form-label" for="profile-signature">Bio / Signature</label>
          <textarea
            id="profile-signature"
            v-model="form.signature"
            class="form-textarea"
            rows="3"
            placeholder="Write something about yourself..."
            :disabled="loadingProfile"
            @input="clearError"
          ></textarea>
        </div>

        <button
          class="save-button"
          type="submit"
          :disabled="isSaveDisabled"
        >
          {{
            saving
              ? 'Saving...'
              : uploadingAvatar
                ? 'Uploading avatar...'
                : 'Save & Enter GIM'
          }}
        </button>
      </form>

      <p class="footer-note">You can update your profile anytime in settings</p>
    </section>
  </main>
</template>

<style scoped>
.profile-setup-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 84px 20px 48px;
  background:
    radial-gradient(circle at 18% 12%, rgba(203, 214, 255, 0.55), transparent 48%),
    radial-gradient(circle at 82% 10%, rgba(215, 222, 255, 0.48), transparent 46%),
    radial-gradient(circle at 50% 88%, rgba(255, 236, 214, 0.48), transparent 56%),
    #f8f9fc;
}

.profile-card {
  position: relative;
  width: 100%;
  max-width: 440px;
  padding: 72px 28px 28px;
  border-radius: 16px;
  border: 1px solid rgba(226, 232, 240, 0.85);
  background-color: #ffffff;
  box-shadow:
    0 12px 36px rgba(15, 23, 42, 0.06),
    0 1px 3px rgba(15, 23, 42, 0.04);
  text-align: center;
}

.avatar-anchor {
  position: absolute;
  top: -56px;
  left: 50%;
  transform: translateX(-50%);
}

.avatar-circle {
  position: relative;
  width: 112px;
  height: 112px;
  padding: 0;
  border-radius: 50%;
  border: 4px solid #ffffff;
  background: linear-gradient(180deg, #eff6ff 0%, #dbeafe 100%);
  box-shadow: 0 6px 20px rgba(37, 99, 235, 0.14);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: transform 0.15s ease, box-shadow 0.15s ease;
}

.avatar-circle:hover:not(:disabled) {
  transform: translateY(-1px);
  box-shadow: 0 8px 24px rgba(37, 99, 235, 0.2);
}

.avatar-circle:disabled {
  opacity: 0.72;
  cursor: wait;
}

.avatar-image {
  width: 100%;
  height: 100%;
  border-radius: 50%;
  object-fit: cover;
  display: block;
}

.camera-icon {
  color: #2f4f80;
}

.avatar-badge {
  position: absolute;
  right: 2px;
  bottom: 2px;
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 2px solid #ffffff;
  background-color: #3874e8;
  color: #ffffff;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 2px 6px rgba(56, 116, 232, 0.35);
}

.file-input-hidden {
  display: none;
}

.avatar-caption {
  cursor: pointer;
  display: inline-block;
}

.avatar-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: #1e293b;
}

.avatar-hint {
  margin: 3px 0 0;
  font-size: 12.5px;
  color: #64748b;
}

.setup-title {
  margin: 22px 0 6px;
  font-size: 26px;
  font-weight: 700;
  line-height: 1.25;
  letter-spacing: -0.02em;
  color: #0f172a;
}

.setup-subtitle {
  margin: 0 0 24px;
  font-size: 13.5px;
  color: #64748b;
}

.setup-form {
  display: flex;
  flex-direction: column;
  text-align: left;
}

.error-banner {
  margin-bottom: 14px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid #f87171;
  background-color: #fef2f2;
  color: #b91c1c;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
}

.form-item {
  margin-bottom: 16px;
}

.form-label {
  display: block;
  margin-bottom: 7px;
  font-size: 13.5px;
  font-weight: 600;
  color: #1e293b;
}

.form-input,
.form-textarea {
  width: 100%;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  background-color: #ffffff;
  font-family: inherit;
  font-size: 14px;
  color: #0f172a;
  outline: none;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.form-input {
  height: 44px;
  padding: 0 12px;
}

.form-textarea {
  min-height: 92px;
  padding: 10px 12px;
  line-height: 1.5;
  resize: vertical;
}

.form-input::placeholder,
.form-textarea::placeholder {
  color: #9ca3af;
}

.form-input:focus,
.form-textarea:focus {
  border-color: #3874e8;
  box-shadow: 0 0 0 3px rgba(56, 116, 232, 0.12);
}

.form-input-error {
  border-color: #ef4444;
}

.form-input-error:focus {
  border-color: #dc2626;
  box-shadow: 0 0 0 3px rgba(239, 68, 68, 0.14);
}

.form-input-success {
  border-color: #22c55e;
}

.form-input-success:focus {
  border-color: #16a34a;
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.14);
}

.field-tip {
  margin: 6px 0 0;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.4;
}

.field-tip-checking {
  color: #64748b;
}

.field-tip-available {
  color: #16a34a;
}

.field-tip-taken,
.field-tip-invalid,
.field-tip-error {
  color: #dc2626;
}

.form-input:disabled,
.form-textarea:disabled {
  background-color: #f8fafc;
  color: #94a3b8;
}

.sex-options {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
}

.sex-option {
  height: 42px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  background-color: #ffffff;
  color: #334155;
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  transition:
    border-color 0.15s ease,
    background-color 0.15s ease,
    color 0.15s ease,
    box-shadow 0.15s ease;
}

.sex-option:hover:not(:disabled) {
  border-color: #94a3b8;
  background-color: #f8fafc;
}

.sex-option-active {
  border-color: #3874e8;
  background-color: #eff6ff;
  color: #1d4ed8;
  font-weight: 600;
  box-shadow: 0 0 0 3px rgba(56, 116, 232, 0.12);
}

.sex-option-active:hover:not(:disabled) {
  border-color: #2563eb;
  background-color: #dbeafe;
}

.sex-option:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.save-button {
  width: 100%;
  height: 42px;
  margin-top: 8px;
  border: 1px solid #d1d5db;
  border-radius: 8px;
  background: linear-gradient(180deg, #ffffff 0%, #f3f4f6 100%);
  color: #111827;
  font-family: inherit;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.05);
  transition:
    background 0.15s ease,
    border-color 0.15s ease,
    opacity 0.15s ease;
}

.save-button:hover:not(:disabled) {
  background: linear-gradient(180deg, #f9fafb 0%, #e5e7eb 100%);
  border-color: #9ca3af;
}

.save-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.footer-note {
  margin: 14px 0 0;
  font-size: 12px;
  color: #64748b;
}
</style>
