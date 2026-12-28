// 文件上传模块类型定义与前后端对齐的校验常量（对标 Go 后端的 upload/image_service.go 与 video_service.go）

/**
 * POST /upload/image 与 POST /upload/video 共用的成功响应结构
 * 严格对齐后端 upload.UploadResult 的 json tag
 */
export interface UploadResult {
  /** 后端生成的随机存储相对路径，例如 "images/a65f9647...png" */
  key: string
  /** 可直接赋给 <img> / <video> src 的公开访问路径，例如 "/files/images/a65f9647...png" */
  url: string
  /** 后端检测并确认的真实 MIME 类型，例如 "image/png" 或 "video/mp4" */
  content_type: string
}

/** 单张图片大小上限：5MB（对齐后端 image_service.go 的 maxImageSize = 5 << 20） */
export const MAX_IMAGE_SIZE = 5 * 1024 * 1024

/** 单个视频大小上限：15MB（对齐后端 video_service.go 的 maxVideoSize = 15 << 20） */
export const MAX_VIDEO_SIZE = 15 * 1024 * 1024

/** 允许上传的图片后缀白名单（对齐后端 allowedImageExt） */
export const ALLOWED_IMAGE_EXTENSIONS: readonly string[] = [
  '.jpg',
  '.jpeg',
  '.png',
  '.gif',
  '.webp',
]

/** 允许上传的视频后缀白名单（对齐后端 allowedVideoExt） */
export const ALLOWED_VIDEO_EXTENSIONS: readonly string[] = [
  '.mp4',
  '.webm',
  '.mov',
  '.avi',
  '.mkv',
]

/**
 * 提取文件名的规范小写后缀（例如 "Avatar.PNG" -> ".png"；无后缀返回 ""）
 */
export function getFileExtension(fileName: string): string {
  const dotIndex = fileName.lastIndexOf('.')
  if (dotIndex < 0) {
    return ''
  }
  return fileName.slice(dotIndex).toLowerCase()
}
