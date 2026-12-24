import { StrictMode } from "react"
import { createRoot } from "react-dom/client"

import "./index.css"
import "./custom.css"
import { initNativeFeel } from "@/app/init-native-feel"
import { AppRouter } from "@/app/router"
import { ThemeProvider } from "@/components/theme-provider"
import { Toaster } from "@/components/ui/sonner"
import { AuthProvider } from "@/features/auth/auth-context"
import { I18nProvider } from "@/i18n"
import {
  AppErrorBoundary,
  tryReloadOnceForChunkError,
} from "@/shared/components/app-error-boundary"
import { initPwa } from "@/shared/lib/pwa"

window.addEventListener("vite:preloadError", (event) => {
  if (tryReloadOnceForChunkError()) {
    event.preventDefault()
  }
})

if (import.meta.env.PROD) {
  initNativeFeel()
}
initPwa()

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AppErrorBoundary>
      <ThemeProvider>
        <I18nProvider>
          <AuthProvider>
            <AppRouter />
            <Toaster position="top-center" />
          </AuthProvider>
        </I18nProvider>
      </ThemeProvider>
    </AppErrorBoundary>
  </StrictMode>
)
