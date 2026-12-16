/// <reference types="vite/client" />

// 让 TypeScript 编译器识别 .vue 单文件组件，避免 import '*.vue' 时报类型找不到错误
declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<Record<string, unknown>, Record<string, unknown>, unknown>
  export default component
}
