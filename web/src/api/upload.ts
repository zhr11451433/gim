// 文件上传接口调用层（对标 Go 后端的 upload/handler.go）
// 职责：封装图片与视频的 multipart/form-data 上传请求，供头像上传及后续聊天发送媒体消息复用
import request from '@/utils/request'
import type { UploadResult } from '@/types/upload'

/**
 * 上传图片：POST /upload/image（受 JWT 保护）
 * 表单字段名固定为 'file'，对齐 Go 后端 c.Request.FormFile("file")
 * 单张图片最大 5MB，单独放宽超时到 15 秒避免慢网络触发全局 5 秒超时
 */
export async function uploadImageApi(file: File): Promise<UploadResult> {
  const formData = new FormData()
  formData.append('file', file)
  const response = await request.post<UploadResult>('/upload/image', formData, {
    timeout: 15000,
  })
  return response.data
}

/**
 * 上传视频：POST /upload/video（受 JWT 保护）
 * 表单字段名固定为 'file'；考虑到视频最大 15MB 且后端会调用 ffprobe 做容器探测（最长 8s），
 * 将本次请求超时放宽到 60 秒，供后续聊天主页面发视频消息直接调用
 */
export async function uploadVideoApi(file: File): Promise<UploadResult> {
  const formData = new FormData()
  formData.append('file', file)
  const response = await request.post<UploadResult>('/upload/video', formData, {
    timeout: 60000,
  })
  return response.data
}
