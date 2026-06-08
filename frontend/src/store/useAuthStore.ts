import { create } from "zustand"
import { clearAdminToken, setAdminToken } from "@/api/authTokens"

interface AuthState {
  token: string | null
  isLoggedIn: boolean
  login: (token: string) => void
  logout: () => void
}

export const useAuthStore = create<AuthState>((set) => ({
  token: null,
  isLoggedIn: false,
  login: (token: string) => {
    setAdminToken(token)
    set({ token, isLoggedIn: true })
  },
  logout: () => {
    clearAdminToken()
    set({ token: null, isLoggedIn: false })
  },
}))
