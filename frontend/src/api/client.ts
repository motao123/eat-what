import axios from "axios"
import type { ApiResponse } from "@/types"
import { clearAdminToken, clearAppToken, getAdminToken, getAppToken } from "./authTokens"

const client = axios.create({
  baseURL: "/api",
  timeout: 10000,
})

client.interceptors.request.use((config) => {
  const appToken = getAppToken()
  if (appToken) {
    config.headers["X-App-Token"] = appToken
  }

  const token = getAdminToken()
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

client.interceptors.response.use(
  (res) => res,
  (err) => {
    if (err.response?.status === 401) {
      const url = err.config?.url || ""
      if (url.startsWith("/admin/") || err.config?.headers?.Authorization) {
        clearAdminToken()
        window.dispatchEvent(new Event("admin-auth-expired"))
      } else {
        clearAppToken()
        window.dispatchEvent(new Event("app-auth-expired"))
      }
    }
    return Promise.reject(err)
  },
)

export async function api<T>(method: string, url: string, data?: unknown): Promise<T> {
  const res = await client.request<ApiResponse<T>>({
    method,
    url,
    data,
    params: method === "GET" ? data : undefined,
  })
  if (res.data.code !== 0) {
    throw new Error(res.data.message)
  }
  return res.data.data
}

export function getUploadErrorMessage(err: unknown, fallback = "上传失败"): string {
  if (axios.isAxiosError(err) && err.response?.data?.message) {
    return err.response.data.message
  }
  if (err instanceof Error && err.message) {
    return err.message
  }
  return fallback
}

export default client
