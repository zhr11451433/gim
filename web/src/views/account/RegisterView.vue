<script setup lang="ts">
import { onBeforeUnmount, reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { registerApi } from '@/api/account'
import {
  CURRENT_USER_STORAGE_KEY,
  type RegisterForm,
  type RegisterReq,
  type SessionUser,
} from '@/types/account'

// 获取路由实例，用于注册成功后通过代码跳转到与登录共用的 /home 占位页
const router = useRouter()

// 注册页表单响应式状态，字段受 RegisterForm 接口约束，配合 v-model 与 4 个输入框双向绑定
const form = reactive<RegisterForm>({
  phoneNumber: '',
  nickName: '',
  password: '',
  code: '',
})

// 控制密码输入框明文/密文切换的布尔状态
const showPassword = ref<boolean>(false)

// 控制注册请求发送期间的加载状态，防止重复点击提交
const loading = ref<boolean>(false)

// 错误提示文案（红色横幅，展示前端前置校验或后端返回的“用户已存在”/“密码格式错误”等提示）
const errorMessage = ref<string>('')

// 普通信息提示文案（黑白极简横幅，用于在点击 Send 后告知用户测试验证码为 000000）
const infoMessage = ref<string>('')

// 发送验证码按钮的倒计时秒数（大于 0 时按钮置灰并显示剩余秒数，等于 0 时可点击）
const countdown = ref<number>(0)

// 保存浏览器 setInterval 定时器句柄，组件销毁前需要清理以防内存泄漏（类似 Go 中 defer ticker.Stop()）
let countdownTimer: number | null = null

const togglePasswordVisibility = (): void => {
  showPassword.value = !showPassword.value
}

// 用户重新输入内容时，自动收起红色错误提示框
const clearError = (): void => {
  if (errorMessage.value) {
    errorMessage.value = ''
  }
}

// 清理倒计时定时器的辅助函数
const stopCountdownTimer = (): void => {
  if (countdownTimer !== null) {
    window.clearInterval(countdownTimer)
    countdownTimer = null
  }
}

// 宽松版手机号校验正则：^ 表示开头，\d{11} 表示连续 11 位纯数字（0-9），$ 表示结尾
const PHONE_NUMBER_REGEX = /^\d{11}$/

// 点击 Code 输入框右侧 Send 按钮的交互逻辑：
// 1. 未填手机号 -> 提示“请先输入手机号”
// 2. 非 11 位纯数字 -> 提示“手机号格式错误”
// 3. 格式合法 -> 直接提示测试验证码为 000000，并启动 60 秒重发倒计时
const handleSendCode = (): void => {
  if (countdown.value > 0) {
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

// 注册表单提交主流程：前置校验 -> 构造后端 JSON 请求体 -> 调用 Axios 注册接口 -> 写入会话并跳转到 /home
const handleRegisterSubmit = async (): Promise<void> => {
  const phone = form.phoneNumber.trim()
  const nickName = form.nickName.trim()
  const code = form.code.trim()

  if (!phone || !nickName || !form.password || !code) {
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
    // 将前端小驼峰表单状态映射为 Go 后端 RegisterReq 结构体约定的下划线 JSON 字段
    const payload: RegisterReq = {
      user_name: nickName,
      phone_number: phone,
      password: form.password,
      code,
    }

    // 调用后端 POST /account/register；若后端返回 400（如“用户已存在”、“密码格式错误”），拦截器会自动抛出 Error
    const resp = await registerApi(payload)

    // 组装占位主页所需的会话信息（包含后端返回的 "注册成功" 状态与当前注册的昵称）
    const sessionUser: SessionUser = {
      status: resp.status,
      account_name: nickName,
    }
    sessionStorage.setItem(CURRENT_USER_STORAGE_KEY, JSON.stringify(sessionUser))

    // 注册成功，跳转到与登录成功共用的 /home 占位页
    await router.push('/home')
  } catch (err: unknown) {
    errorMessage.value = err instanceof Error ? err.message : '注册失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

// 组件卸载前钩子（例如跳转到 /home 或切回 /login 时触发）：确保倒计时定时器被干净释放
onBeforeUnmount(() => {
  stopCountdownTimer()
})
</script>

<template>
  <main class="register-page">
    <section class="register-container">
      <div class="brand-logo">GIM</div>
      <h1 class="register-title">GIM SIGNUP</h1>
      <p class="register-subtitle">A simple IM project implemented in GO</p>

      <form class="register-form" novalidate @submit.prevent="handleRegisterSubmit">
        <div v-if="errorMessage" class="error-banner" role="alert">
          {{ errorMessage }}
        </div>
        <div v-else-if="infoMessage" class="info-banner" role="status">
          {{ infoMessage }}
        </div>

        <div class="field-group">
          <div class="input-field">
            <input
              id="reg-phone"
              v-model="form.phoneNumber"
              class="field-control"
              type="tel"
              placeholder=" "
              autocomplete="tel"
              required
              @input="clearError"
            />
            <label class="field-label" for="reg-phone">Phone*</label>
          </div>

          <div class="input-field">
            <input
              id="reg-nickname"
              v-model="form.nickName"
              class="field-control"
              type="text"
              placeholder=" "
              autocomplete="nickname"
              required
              @input="clearError"
            />
            <label class="field-label" for="reg-nickname">Nick Name*</label>
          </div>

          <div class="input-field">
            <input
              id="reg-password"
              v-model="form.password"
              class="field-control field-control-password"
              :type="showPassword ? 'text' : 'password'"
              placeholder=" "
              autocomplete="new-password"
              required
              @input="clearError"
            />
            <label class="field-label" for="reg-password">Password*</label>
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
              id="reg-code"
              v-model="form.code"
              class="field-control field-control-code"
              type="text"
              inputmode="numeric"
              placeholder=" "
              autocomplete="one-time-code"
              required
              @input="clearError"
            />
            <label class="field-label" for="reg-code">Code*</label>
            <button
              class="send-code-button"
              type="button"
              :disabled="countdown > 0"
              @click="handleSendCode"
            >
              {{ countdown > 0 ? `${countdown}s` : 'Send' }}
            </button>
          </div>
        </div>

        <button class="submit-button" type="submit" :disabled="loading">
          {{ loading ? 'Creating account...' : 'Create Account' }}
        </button>
      </form>

      <p class="login-prompt">
        Already have an account?
        <RouterLink class="inline-link" to="/login">Log in</RouterLink>
      </p>
    </section>
  </main>
</template>

<style scoped>
.register-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  background-color: #ffffff;
}

.register-container {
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

.register-title {
  margin: 0 0 16px;
  font-family: 'Oswald', 'Bahnschrift', 'Arial Narrow', sans-serif;
  font-stretch: condensed;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 0.01em;
  text-transform: uppercase;
  color: #000000;
}

.register-subtitle {
  margin: 0 0 26px;
  font-size: 13px;
  font-weight: 400;
  line-height: 1.55;
  color: #444444;
}

.register-form {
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

.login-prompt {
  margin: 18px 0 0;
  font-size: 12.5px;
  font-weight: 400;
  color: #444444;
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
