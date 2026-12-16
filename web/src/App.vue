<script setup lang="ts">
// 根组件仅负责渲染当前 URL 匹配到的路由页面（如 /login 渲染 LoginView，/home 渲染 HomeView）
import { RouterView } from 'vue-router'
</script>

<template>
  <RouterView />
</template>
