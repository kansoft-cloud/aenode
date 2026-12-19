import * as React from "react"
import { AlertTriangle, RotateCw } from "lucide-react"

interface ErrorBoundaryState {
  hasError: boolean
}

function isVietnameseLocale(): boolean {
  const lang =
    document.documentElement.lang ||
    document.documentElement.dataset.bootLocale ||
    navigator.language ||
    ""
  return lang.toLowerCase().startsWith("vi")
}

export class AppErrorBoundary extends React.Component<
  { children: React.ReactNode },
  ErrorBoundaryState
> {
  state: ErrorBoundaryState = { hasError: false }

  static getDerivedStateFromError(): ErrorBoundaryState {
    return { hasError: true }
  }

  componentDidCatch() {
    window.__AE_HIDE_SPLASH__?.()
  }

  render() {
    if (!this.state.hasError) {
      return this.props.children
    }

    const isVi = isVietnameseLocale()
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background p-6 text-foreground">
        <div className="flex w-full max-w-sm flex-col items-center gap-4 rounded-xl border bg-card p-6 text-center shadow-sm">
          <div className="flex size-11 items-center justify-center rounded-lg bg-destructive/10 text-destructive">
            <AlertTriangle className="size-5" />
          </div>
          <div className="flex flex-col gap-1">
            <h1 className="text-base font-semibold">
              {isVi ? "Đã xảy ra lỗi giao diện" : "Something went wrong"}
            </h1>
            <p className="text-sm text-muted-foreground">
              {isVi
                ? "Không thể hiển thị trang. Vui lòng tải lại."
                : "Failed to render the page. Please reload."}
            </p>
          </div>
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-opacity hover:opacity-90"
          >
            <RotateCw className="size-4" />
            <span>{isVi ? "Tải lại trang" : "Reload"}</span>
          </button>
        </div>
      </div>
    )
  }
}
