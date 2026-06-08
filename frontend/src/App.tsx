import { BrowserRouter, Routes, Route } from "react-router-dom"
import { QueryClient, QueryClientProvider } from "@tanstack/react-query"
import { Toaster } from "react-hot-toast"
import { lazy, Suspense, useEffect } from "react"
import { useAppInfoStore } from "@/store/useAppInfoStore"
import AppGate from "@/components/AppGate"
import MainLayout from "@/layouts/MainLayout"
import AdminLayout from "@/layouts/AdminLayout"
import SubPageLayout from "@/layouts/SubPageLayout"

const DishDetail = lazy(() => import("@/pages/DishDetail"))
const Tomorrow = lazy(() => import("@/pages/Tomorrow"))
const Achievements = lazy(() => import("@/pages/Achievements"))
const CookMode = lazy(() => import("@/pages/CookMode"))
const AdminLogin = lazy(() => import("@/pages/admin/Login"))
const AdminDashboard = lazy(() => import("@/pages/admin/Dashboard"))
const AdminDishes = lazy(() => import("@/pages/admin/Dishes"))
const AdminDishEdit = lazy(() => import("@/pages/admin/DishEdit"))
const AdminSettings = lazy(() => import("@/pages/admin/Settings"))
const AdminAchievements = lazy(() => import("@/pages/admin/Achievements"))
const AdminQuotes = lazy(() => import("@/pages/admin/Quotes"))
const AdminRecords = lazy(() => import("@/pages/admin/Records"))

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30000,
      retry: 1,
    },
  },
})

export default function App() {
  const fetchAppInfo = useAppInfoStore((s) => s.fetch)
  const appName = useAppInfoStore((s) => s.appName)

  useEffect(() => { fetchAppInfo() }, [fetchAppInfo])
  useEffect(() => { document.title = appName }, [appName])

  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <Suspense fallback={<div className="p-8 text-center text-text2">加载中...</div>}>
          <Routes>
          <Route element={<AppGate><MainLayout /></AppGate>}>
            <Route path="/" />
            <Route path="/dishes" />
            <Route path="/history" />
            <Route path="/photo-wall" />
            <Route path="/favorites" />
            <Route path="/more" />
          </Route>
          <Route element={<AppGate><SubPageLayout /></AppGate>}>
            <Route path="/dishes/:id" element={<DishDetail />} />
            <Route path="/tomorrow" element={<Tomorrow />} />
            <Route path="/achievements" element={<Achievements />} />
          </Route>
          <Route path="/dishes/:id/cook" element={<AppGate><CookMode /></AppGate>} />
          <Route path="/admin" element={<AdminLayout />}>
            <Route path="login" element={<AdminLogin />} />
            <Route path="dashboard" element={<AdminDashboard />} />
            <Route path="dishes" element={<AdminDishes />} />
            <Route path="dishes/new" element={<AdminDishEdit />} />
            <Route path="dishes/:id" element={<AdminDishEdit />} />
          <Route path="settings" element={<AdminSettings />} />
          <Route path="achievements" element={<AdminAchievements />} />
          <Route path="quotes" element={<AdminQuotes />} />
          <Route path="records" element={<AdminRecords />} />
          </Route>
          </Routes>
        </Suspense>
      </BrowserRouter>
      <Toaster
        position="top-center"
        toastOptions={{
          duration: 2000,
          style: {
            borderRadius: "9999px",
            background: "#FFFFFF",
            color: "#1A1A2E",
            fontSize: "14px",
            padding: "10px 24px",
            boxShadow: "0 8px 32px rgba(0,0,0,.1)",
          },
        }}
      />
    </QueryClientProvider>
  )
}
