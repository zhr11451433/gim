<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { getProfileApi, logoutApi } from '@/api/account'
import type { UserProfile } from '@/types/account'
import { clearToken } from '@/utils/token'

// 获取路由控制器实例，用于退出登录后跳转回 /login
const router = useRouter()

// 保存通过 JWT 调后端 GET /account/profile 拉取到的真实数据库资料
const profile = ref<UserProfile | null>(null)
const loading = ref<boolean>(true)
const loggingOut = ref<boolean>(false)
const errorMessage = ref<string>('')

// 组件挂载时携带 JWT 请求后端个人资料接口，验证当前登录态与资料修改结果是否已落库
onMounted(async () => {
  loading.value = true
  errorMessage.value = ''
  try {
    const resp = await getProfileApi()
    profile.value = resp.profile
  } catch (err: unknown) {
    errorMessage.value = err instanceof Error ? err.message : '加载用户信息失败'
  } finally {
    loading.value = false
  }
})

// 退出登录：调用后端 POST /account/logout 将当前 JWT 写入 Redis 黑名单，随后清理本地 Token 并回登录页
const handleLogout = async (): Promise<void> => {
  if (loggingOut.value) {
    return
  }

  loggingOut.value = true
  try {
    await logoutApi()
  } catch {
    // 即使后端 Token 已过期或网络异常，仍执行本地清理并退出到登录页
  } finally {
    clearToken()
    loggingOut.value = false
    await router.push('/login')
  }
}
</script>

<template>
  <main class="home-page">
    <section class="home-container">
      <div class="brand-logo">GIM</div>
      <h1 class="home-title">CHAT WORKSPACE</h1>
      <p class="home-subtitle">
        JWT verified &amp; connected to Go backend (Chat Placeholder)
      </p>

      <div v-if="errorMessage" class="error-banner" role="alert">
        {{ errorMessage }}
      </div>

      <div v-if="loading" class="status-loading">Loading profile...</div>

      <div v-else-if="profile" class="account-card">
        <div class="account-row">
          <span class="account-label">ACCOUNT ID</span>
          <span class="account-value">#{{ profile.id }}</span>
        </div>
        <div class="account-row">
          <span class="account-label">NICKNAME</span>
          <span class="account-value">{{ profile.user_name }}</span>
        </div>
        <div class="account-row">
          <span class="account-label">PHONE</span>
          <span class="account-value">{{ profile.phone_number }}</span>
        </div>
        <div class="account-row account-row-signature">
          <span class="account-label">SIGNATURE</span>
          <span class="account-value">
            {{ profile.signature || '未设置个性签名' }}
          </span>
        </div>
      </div>

      <button
        class="logout-button"
        type="button"
        :disabled="loggingOut"
        @click="handleLogout"
      >
        {{ loggingOut ? 'Logging out...' : 'Log Out' }}
      </button>
    </section>
  </main>
</template>

<style scoped>
.home-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 48px 20px;
  background-color: #ffffff;
}

.home-container {
  width: 100%;
  max-width: 368px;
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

.home-title {
  margin: 0 0 14px;
  font-family: 'Oswald', 'Bahnschrift', 'Arial Narrow', sans-serif;
  font-stretch: condensed;
  font-size: 18px;
  font-weight: 700;
  line-height: 1.2;
  letter-spacing: 0.01em;
  text-transform: uppercase;
  color: #000000;
}

.home-subtitle {
  margin: 0 0 24px;
  font-size: 13px;
  font-weight: 400;
  line-height: 1.55;
  color: #444444;
}

.error-banner {
  margin-bottom: 14px;
  padding: 11px 14px;
  border: 1px solid #d32f2f;
  background-color: #fff5f5;
  color: #c62828;
  font-size: 12.5px;
  font-weight: 500;
  text-align: left;
}

.status-loading {
  margin-bottom: 22px;
  padding: 20px;
  border: 1px solid #e5e5e5;
  font-size: 13px;
  color: #767676;
}

.account-card {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 18px 16px;
  margin-bottom: 22px;
  border: 1px solid #e5e5e5;
  background-color: #fafafa;
  text-align: left;
}

.account-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  font-size: 13px;
}

.account-row-signature {
  align-items: flex-start;
}

.account-label {
  flex-shrink: 0;
  font-weight: 700;
  font-size: 11px;
  letter-spacing: 0.04em;
  color: #767676;
}

.account-value {
  font-weight: 600;
  color: #000000;
  text-align: right;
  word-break: break-word;
}

.logout-button {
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

.logout-button:hover:not(:disabled) {
  background-color: #222222;
}

.logout-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
</style>
