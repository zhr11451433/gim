<script setup lang="ts">
import { onBeforeUnmount, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { updatePasswordApi } from '@/api/account'
import type { ForgotPasswordForm, UpdatePasswordReq } from '@/types/account'

// 获取路由实例，用于密码重置成功后自动跳转回 /login 登录页
const router = useRouter()

// 忘记密码页表单响应式状态，与页面上 3 个输入框双向绑定
const form = reactive<ForgotPasswordForm>({
  phoneNumber: '',
  newPassword: '',
  code: '',
})

// 控制新密码输入框明文/密文切换的布尔状态
const showPassword = ref<boolean>(false)

// 控制提交请求期间的加载锁状态，防止用户快速重复点击
const loading = ref<boolean>(false)

// 标记密码更新成功后的短暂跳转等待态，避免在跳回登录页前被再次点击提交
const redirecting = ref<boolean>(false)

// 错误提示文案（红色横幅，用于前置校验提醒或展示后端 400 错误文案）
const errorMessage = ref<string>('')

// 普通/成功信息提示文案（黑白极简横幅，用于提示测试验证码 000000 或密码更新成功反馈）
const infoMessage = ref<string>('')

// 发送验证码按钮的 60 秒倒计时状态
const countdown = ref<number>(0)

// 保存倒计时与延迟跳转两个定时器句柄，组件卸载时统一清理（类似 Go 中的 defer 释放资源）
let countdownTimer: number | null = null
let redirectTimer: number | null = null

const togglePasswordVisibility = (): void => {
  showPassword.value = !showPassword.value
}

// 用户重新输入任意字段时，自动收起上一次的红色错误提示
const clearError = (): void => {
  if (errorMessage.value) {
    errorMessage.value = ''
  }
}

const stopCountdownTimer = (): void => {
  if (countdownTimer !== null) {
    window.clearInterval(countdownTimer)
    countdownTimer = null
  }
}

const stopRedirectTimer = (): void => {
  if (redirectTimer !== null) {
    window.clearTimeout(redirectTimer)
    redirectTimer = null
  }
}

// 宽松版 11 位纯数字手机号校验正则，与注册页保持一致
const PHONE_NUMBER_REGEX = /^\d{11}$/

// 点击 Code 输入框右侧 Send 按钮的交互逻辑（与注册页完全一致）：
// 1. 未填手机号 -> 提示“请先输入手机号”
// 2. 非 11 位纯数字 -> 提示“手机号格式错误”
// 3. 格式合法 -> 提示测试验证码为 000000，并开启 60 秒重发倒计时
const handleSendCode = (): void => {
  if (countdown.value > 0 || redirecting.value) {
    return
  }

  const phone = form.phoneNumber.trim()
  if (!phone) {
    infoMessage.value = ''
    errorMessage.value = '请先输入手机号'
    return
  }

  if (!PHONE_NUMBER_REGEX.test(phone)) {
    infoMessage.value = ''
    errorMessage.value = '手机号格式错误'
    return
  }

  errorMessage.value = ''
  infoMessage.value = '验证码已发送，当前测试验证码为：000000'

  countdown.value = 60
  stopCountdownTimer()
  countdownTimer = window.setInterval(() => {
    countdown.value -= 1
    if (countdown.value <= 0) {
      countdown.value = 0
      stopCountdownTimer()
    }
  }, 1000)
}

// 重置密码提交主流程：前置非空与手机号格式校验 -> 调后端 POST /account/updatepassword -> 提示成功并跳回登录页
const handleResetSubmit = async (): Promise<void> => {
  if (loading.value || redirecting.value) {
    return
  }

  const phone = form.phoneNumber.trim()
  const code = form.code.trim()

  // 与注册页一致：手机号、新密码、验证码有任意未填时提醒用户补齐必填项
  if (!phone || !form.newPassword || !code) {
    errorMessage.value = '请完整填写所有必填项'
    return
  }

  if (!PHONE_NUMBER_REGEX.test(phone)) {
    errorMessage.value = '手机号格式错误'
    return
  }

  loading.value = true
  errorMessage.value = ''

  try {
    // 构造严格匹配 Go 后端 UpdatePasswordReq 的 JSON 请求体
    const payload: UpdatePasswordReq = {
      phone_number: phone,
      password: form.newPassword,
      code,
    }

    const resp = await updatePasswordApi(payload)

    // 后端更新成功后展示提示，停顿 1.2 秒让用户看清反馈后自动跳回登录页用新密码登录
    redirecting.value = true
    infoMessage.value = `${resp.status}，正在返回登录页...`
    stopRedirectTimer()
    redirectTimer = window.setTimeout(() => {
      void router.push('/login')
    }, 1200)
  } catch (err: unknown) {
    errorMessage.value = err instanceof Error ? err.message : '密码重置失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

// 组件卸载前钩子：无论自动跳转还是手动点击 Back To Login 离开，都清理所有未结束的定时器
onBeforeUnmount(() => {
  stopCountdownTimer()
  stopRedirectTimer()
})
</script>

<template>
  <main class="forgot-page">
    <section class="forgot-container">
      <div class="brand-logo">GIM</div>
      <h1 class="forgot-title">FORGOT YOUR PASSWORD?</h1>

      <form class="forgot-form" novalidate @submit.prevent="handleResetSubmit">
        <div v-if="errorMessage" class="error-banner" role="alert">
          {{ errorMessage }}
        </div>
        <div v-else-if="infoMessage" class="info-banner" role="status">
          {{ infoMessage }}
        </div>

        <div class="field-group">
          <div class="input-field">
            <input
              id="fp-phone"
              v-model="form.phoneNumber"
              class="field-control"
              type="tel"
              placeholder=" "
              autocomplete="tel"
              required
              @input="clearError"
            />
            <label class="field-label" for="fp-phone">Phone Number*</label>
          </div>

          <div class="input-field">
            <input
              id="fp-password"
              v-model="form.newPassword"
              class="field-control field-control-password"
              :type="showPassword ? 'text' : 'password'"
              placeholder=" "
              autocomplete="new-password"
              required
              @input="clearError"
            />
            <label class="field-label" for="fp-password">New Password*</label>
            <button
              class="password-toggle"
              type="button"
              :aria-label="showPassword ? 'Hide password' : 'Show password'"
              @click="togglePasswordVisibility"
            >
              <svg
                v-if="!showPassword"
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path d="M1 12s4-7 11-7 11 7 11 7-4 7-11 7-11-7-11-7z" />
                <circle cx="12" cy="12" r="3" />
              </svg>
              <svg
                v-else
                width="18"
                height="18"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                stroke-width="1.6"
                stroke-linecap="round"
                stroke-linejoin="round"
              >
                <path
                  d="M17.94 17.94A10.07 10.07 0 0 1 12 19c-7 0-11-7-11-7a18.45 18.45 0 0 1 5.06-5.94"
                />
                <path
                  d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 7 11 7a18.5 18.5 0 0 1-2.16 3.19"
                />
                <path d="M14.12 14.12a3 3 0 1 1-4.24-4.24" />
                <line x1="1" y1="1" x2="23" y2="23" />
              </svg>
            </button>
          </div>

          <div class="input-field">
            <input
              id="fp-code"
              v-model="form.code"
              class="field-control field-control-code"
              type="text"
              inputmode="numeric"
              placeholder=" "
              autocomplete="one-time-code"
              required
              @input="clearError"
            />
            <label class="field-label" for="fp-code">Code*</label>
            <button
              class="send-code-button"
              type="button"
              :disabled="countdown > 0 || redirecting"
              @click="handleSendCode"
            >
              {{ countdown > 0 ? `${countdown}s` : 'Send' }}
            </button>
          </div>
        </div>

        <button class="submit-button" type="submit" :disabled="loading || redirecting">
          {{ loading ? 'Resetting password...' : 'Reset Password' }}
        </button>
      </form>

      <div class="back-wrapper">
        <RouterLink class="inline-link" to="/login">Back To Login</RouterLink>
      </div>
    </section>
  </main>
</template>

<style scoped>
.forgot-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  background-color: #ffffff;
}

.forgot-container {
  width: 100%;
  max-width: 348px;
  text-align: center;
}

.brand-logo {
  margin: 0 0 22px;
  font-family: 'Oswald', 'Bahnschrift', 'Arial Narrow', sans-serif;
  font-stretch: condensed;
  font-size: 42px;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.02em;
  text-transform: uppercase;
  color: #000000;
  user-select: none;
}

.forgot-title {
  margin: 0 0 24px;
  font-family: 'Oswald', 'Bahnschrift', 'Arial Narrow', sans-serif;
  font-stretch: condensed;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 0.01em;
  text-transform: uppercase;
  color: #000000;
}

.forgot-form {
  display: flex;
  flex-direction: column;
  width: 100%;
}

.error-banner {
  margin-bottom: 12px;
  padding: 11px 14px;
  border: 1px solid #d32f2f;
  background-color: #fff5f5;
  color: #c62828;
  font-size: 12.5px;
  font-weight: 500;
  line-height: 1.4;
  text-align: left;
}

.info-banner {
  margin-bottom: 12px;
  padding: 11px 14px;
  border: 1px solid #111111;
  background-color: #f7f7f7;
  color: #111111;
  font-size: 12.5px;
  font-weight: 600;
  line-height: 1.4;
  text-align: left;
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.input-field {
  position: relative;
  width: 100%;
  height: 54px;
  text-align: left;
}

.field-control {
  width: 100%;
  height: 100%;
  padding: 22px 14px 6px;
  border: 1px solid #e5e5e5;
  border-radius: 0;
  background-color: #ffffff;
  font-family: inherit;
  font-size: 14px;
  line-height: 1.4;
  color: #000000;
  outline: none;
  transition: border-color 0.15s ease;
}

.field-control-password {
  padding-right: 44px;
}

.field-control-code {
  padding-right: 92px;
}

.field-control:focus {
  border-color: #333333;
}

.field-control:-webkit-autofill,
.field-control:-webkit-autofill:hover,
.field-control:-webkit-autofill:focus {
  -webkit-box-shadow: 0 0 0 1000px #ffffff inset;
  -webkit-text-fill-color: #000000;
}

.field-label {
  position: absolute;
  left: 14px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 13px;
  font-weight: 400;
  line-height: 1;
  color: #767676;
  pointer-events: none;
  transition:
    top 0.15s ease,
    transform 0.15s ease,
    font-size 0.15s ease,
    font-weight 0.15s ease,
    color 0.15s ease;
}

.field-control:focus + .field-label,
.field-control:not(:placeholder-shown) + .field-label,
.field-control:-webkit-autofill + .field-label {
  top: 10px;
  transform: translateY(0);
  font-size: 11px;
  font-weight: 700;
  color: #000000;
}

.password-toggle {
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: none;
  background: transparent;
  color: #555555;
  cursor: pointer;
  transition: color 0.15s ease;
}

.password-toggle:hover {
  color: #000000;
}

.send-code-button {
  position: absolute;
  right: 10px;
  top: 50%;
  transform: translateY(-50%);
  min-width: 68px;
  height: 32px;
  padding: 0 12px;
  border: 1px solid #111111;
  border-radius: 0;
  background-color: #ffffff;
  color: #111111;
  font-family: inherit;
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0.02em;
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease,
    border-color 0.15s ease;
}

.send-code-button:hover:not(:disabled) {
  background-color: #000000;
  border-color: #000000;
  color: #ffffff;
}

.send-code-button:disabled {
  background-color: #f5f5f5;
  border-color: #d6d6d6;
  color: #8c8c8c;
  cursor: not-allowed;
}

.submit-button {
  width: 100%;
  height: 48px;
  margin-top: 22px;
  border: none;
  border-radius: 0;
  background-color: #000000;
  color: #ffffff;
  font-family: inherit;
  font-size: 14px;
  font-weight: 700;
  letter-spacing: 0.01em;
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    opacity 0.15s ease;
}

.submit-button:hover:not(:disabled) {
  background-color: #222222;
}

.submit-button:active:not(:disabled) {
  background-color: #333333;
}

.submit-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.back-wrapper {
  margin: 18px 0 0;
}

.inline-link {
  font-size: 12.5px;
  font-weight: 700;
  color: #000000;
  text-decoration: underline;
  text-underline-offset: 2px;
  cursor: pointer;
  transition: opacity 0.15s ease;
}

.inline-link:hover {
  opacity: 0.7;
}
</style>
