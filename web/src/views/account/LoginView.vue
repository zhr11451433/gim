<script setup lang="ts">
import { reactive, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { loginApi } from '@/api/account'
import {
  CURRENT_USER_STORAGE_KEY,
  type LoginForm,
  type LoginReq,
} from '@/types/account'

// 获取路由实例，用于登录成功后通过代码跳转到 /home 占位页
const router = useRouter()

// reactive 包装表单输入对象，配合模板中的 v-model 实现输入框与内存变量双向同步
const form = reactive<LoginForm>({
  phoneNumber: '',
  password: '',
})

// 控制密码明文/密文切换的 UI 状态
const showPassword = ref<boolean>(false)

// 控制请求发送期间的加载状态，防止用户快速连点触发多次重复请求
const loading = ref<boolean>(false)

// 保存前端校验或后端返回的错误提示文案（为空字符串时页面不渲染错误提示框）
const errorMessage = ref<string>('')

const togglePasswordVisibility = (): void => {
  showPassword.value = !showPassword.value
}

// 当用户重新修改输入内容时，自动清除上一次残留的错误提示
const clearError = (): void => {
  if (errorMessage.value) {
    errorMessage.value = ''
  }
}

// 登录表单提交主流程：前置非空校验 -> 构造后端请求体 -> 调用 Axios 接口 -> 存储会话并跳转
const handleLoginSubmit = async (): Promise<void> => {
  const phone = form.phoneNumber.trim()
  if (!phone || !form.password) {
    errorMessage.value = '请输入手机号和密码'
    return
  }

  loading.value = true
  errorMessage.value = ''

  try {
    // 将前端小驼峰表单状态映射为 Go 后端 LoginReq 结构体约定的下划线 JSON 字段
    const payload: LoginReq = {
      phone_number: phone,
      password: form.password,
    }

    // 等待后端返回结果；若 HTTP 状态码为 400/500，request.ts 拦截器会自动抛出带后端错误文案的 Error
    const resp = await loginApi(payload)

    // 将后端返回的账号名称与 ID 存入 sessionStorage（序列化为 JSON 字符串，类似 Go 的 json.Marshal）
    sessionStorage.setItem(CURRENT_USER_STORAGE_KEY, JSON.stringify(resp))

    // 验证通过，跳转到登录成功占位页
    await router.push('/home')
  } catch (err: unknown) {
    // 捕获拦截器统一包装后的 Error，直接展示后端返回的“用户不存在”/“密码错误”等提示
    errorMessage.value = err instanceof Error ? err.message : '登录失败，请稍后重试'
  } finally {
    // 无论请求成功还是失败，最后都恢复按钮可点击状态（类似 Go 中的 defer）
    loading.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <section class="login-container">
      <div class="brand-logo">GIM</div>
      <h1 class="login-title">GIM LOGIN</h1>
      <p class="login-subtitle">A simple IM project implemented in GO</p>

      <form class="login-form" novalidate @submit.prevent="handleLoginSubmit">
        <div v-if="errorMessage" class="error-banner" role="alert">
          {{ errorMessage }}
        </div>

        <div class="field-group">
          <div class="input-field">
            <input
              id="phone-number"
              v-model="form.phoneNumber"
              class="field-control"
              type="tel"
              placeholder=" "
              autocomplete="tel"
              required
              @input="clearError"
            />
            <label class="field-label" for="phone-number">Phone number*</label>
          </div>

          <div class="input-field">
            <input
              id="password"
              v-model="form.password"
              class="field-control field-control-password"
              :type="showPassword ? 'text' : 'password'"
              placeholder=" "
              autocomplete="current-password"
              required
              @input="clearError"
            />
            <label class="field-label" for="password">Password*</label>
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
        </div>

        <div class="forgot-wrapper">
          <RouterLink class="inline-link" to="/forgot-password">
            Forgot password?
          </RouterLink>
        </div>

        <button class="submit-button" type="submit" :disabled="loading">
          {{ loading ? 'Logging in...' : 'Log In' }}
        </button>
      </form>

      <p class="signup-prompt">
        Don't have an account?
        <RouterLink class="inline-link" to="/register">Sign up</RouterLink>
      </p>
    </section>
  </main>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  background-color: #ffffff;
}

.login-container {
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

.login-title {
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

.login-subtitle {
  margin: 0 0 26px;
  font-size: 13px;
  font-weight: 400;
  line-height: 1.55;
  color: #444444;
}

.login-form {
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

.forgot-wrapper {
  margin: 18px 0;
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

.submit-button {
  width: 100%;
  height: 48px;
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

.signup-prompt {
  margin: 18px 0 0;
  font-size: 12.5px;
  font-weight: 400;
  color: #444444;
}
</style>
