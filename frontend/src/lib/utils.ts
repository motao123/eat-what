import { clsx, type ClassValue } from "clsx"
import { twMerge } from "tailwind-merge"

export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs))
}

// 把字段安全地取成数组。后端现在直接返回 JSON 数组，但为兼容旧数据/缓存，
// 仍接受 JSON 字符串形式。无法解析时回退到 fallback。
export function asArray<T = unknown>(value: unknown, fallback: T[] = []): T[] {
  if (Array.isArray(value)) return value as T[]
  if (typeof value === "string") {
    try {
      const parsed = JSON.parse(value)
      return Array.isArray(parsed) ? (parsed as T[]) : fallback
    } catch {
      return fallback
    }
  }
  return fallback
}

// 把设置值安全地取成字符串（settings 接口的值类型为 unknown）。
export function asString(value: unknown, fallback = ""): string {
  if (typeof value === "string") return value
  if (typeof value === "number" || typeof value === "boolean") return String(value)
  return fallback
}

export function isSafeImageUrl(value: string | undefined): boolean {
  if (!value) return false
  const raw = value.trim()
  if (raw.startsWith("/uploads/")) {
    return !raw.includes("..") && /\.(jpe?g|png|webp)(\?|$)/i.test(raw)
  }
  try {
    const url = new URL(raw)
    return url.protocol === "https:" && /\.(jpe?g|png|webp)(\?|$)/i.test(url.pathname)
  } catch {
    return false
  }
}

export function safeExternalUrl(value: string | undefined): string | null {
  if (!value) return null
  try {
    const url = new URL(value.trim())
    return url.protocol === "https:" ? url.toString() : null
  } catch {
    return null
  }
}

export const ALLOWED_IMAGE_TYPES = ["image/jpeg", "image/png", "image/webp"] as const
export const MAX_UPLOAD_SIZE = 5 * 1024 * 1024

export function validateUploadImage(file: File): string | null {
  if (!ALLOWED_IMAGE_TYPES.includes(file.type as (typeof ALLOWED_IMAGE_TYPES)[number])) {
    return "仅支持 JPG/PNG/WebP 图片"
  }
  if (file.size > MAX_UPLOAD_SIZE) {
    return "图片不能超过 5MB"
  }
  return null
}
