<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { CURRENT_USER_STORAGE_KEY, type SessionUser } from '@/types/account'

// 获取路由控制器实例，用于执行代码触发的页面跳转（如返回登录页）
const router = useRouter()

// 保存当前登录或注册成功后的用户信息，使用统一的 SessionUser 类型同时兼容登录（含 account_id）与注册（不含 account_id）
const currentUser = ref<SessionUser | null>(null)

// onMounted 生命周期钩子：在页面 DOM 挂载完成后自动执行一次
onMounted(() => {
  const raw = sessionStorage.getItem(CURRENT_USER_STORAGE_KEY)
  if (!raw) {
    void router.replace('/login')
    return
  }

  try {
    // 将 JSON 字符串反序列化为 SessionUser 对象（类似 Go 中的 json.Unmarshal）
    currentUser.value = JSON.parse(raw) as SessionUser
  } catch {
    sessionStorage.removeItem(CURRENT_USER_STORAGE_KEY)
    void router.replace('/login')
  }
})

// 清理本地会话缓存并跳回登录页，方便注册成功后直接测试用新账号登录
const handleLogout = async (): Promise<void> => {
  sessionStorage.removeItem(CURRENT_USER_STORAGE_KEY)
  await router.push('/login')
}
</script>

<template>
  <main class="home-page">
    <section class="home-container">
      <div class="brand-logo">GIM</div>
      <h1 class="home-title">ACCOUNT VERIFIED</h1>
      <p class="home-subtitle">Connected to Go backend successfully (Placeholder Page)</p>

      <div v-if="currentUser" class="account-card">
        <div class="account-row">
          <span class="account-label">STATUS</span>
          <span class="account-value">{{ currentUser.status }}</span>
        </div>
        <div class="account-row">
          <span class="account-label">ACCOUNT NAME</span>
          <span class="account-value">{{ currentUser.account_name }}</span>
        </div>
        <div v-if="currentUser.account_id !== undefined" class="account-row">
          <span class="account-label">ACCOUNT ID</span>
          <span class="account-value">#{{ currentUser.account_id }}</span>
        </div>
      </div>

      <button class="logout-button" type="button" @click="handleLogout">
        Back to Login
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
  font-size: 13px;
}

.account-label {
  font-weight: 700;
  font-size: 11px;
  letter-spacing: 0.04em;
  color: #767676;
}

.account-value {
  font-weight: 600;
  color: #000000;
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
  transition: background-color 0.15s ease;
}

.logout-button:hover {
  background-color: #222222;
}
</style>
