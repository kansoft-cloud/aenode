import * as React from "react"
import { AlertTriangle, RotateCw, WifiOff } from "lucide-react"
import { useLocation } from "react-router"

const CHUNK_RELOAD_KEY = "ae_chunk_reload_at"
const CHUNK_RELOAD_COOLDOWN_MS = 15_000
const CHUNK_ERROR_RE =
  /Failed to fetch dynamically imported module|Importing a module script failed|error loading dynamically imported module|Unable to preload CSS|Loading chunk .* failed/i

export function isChunkLoadError(error: unknown): boolean {
  if (!(error instanceof Error)) return false
  return error.name === "ChunkLoadError" || CHUNK_ERROR_RE.test(error.message)
}

export function tryReloadOnceForChunkError(): boolean {
  if (typeof navigator !== "undefined" && navigator.onLine === false) {
    return false
  }
  try {
    const raw = window.sessionStorage.getItem(CHUNK_RELOAD_KEY)
    const last = raw ? Number(raw) : 0
    const now = Date.now()
    if (!Number.isFinite(last) || now - last > CHUNK_RELOAD_COOLDOWN_MS) {
      window.sessionStorage.setItem(CHUNK_RELOAD_KEY, String(now))
      window.location.reload()
      return true
    }
  } catch {
    // Ignore storage errors in restricted/incognito contexts
  }
  return false
}

function isVietnameseLocale(): boolean {
  const lang =
    document.documentElement.lang ||
    document.documentElement.dataset.bootLocale ||
    navigator.language ||
    ""
  return lang.toLowerCase().startsWith("vi")
}

interface AppErrorBoundaryState {
  hasError: boolean
  isChunkError: boolean
}

export class AppErrorBoundary extends React.Component<
  { children: React.ReactNode },
  AppErrorBoundaryState
> {
  state: AppErrorBoundaryState = { hasError: false, isChunkError: false }

  private removeOnlineListener: (() => void) | null = null

  static getDerivedStateFromError(error: unknown): AppErrorBoundaryState {
    return { hasError: true, isChunkError: isChunkLoadError(error) }
  }

  componentDidCatch(error: unknown) {
    window.__AE_HIDE_SPLASH__?.()
    if (isChunkLoadError(error)) {
      tryReloadOnceForChunkError()
    }
  }

  componentDidUpdate(_: { children: React.ReactNode }, prevState: AppErrorBoundaryState) {
    if (this.state.hasError && this.state.isChunkError && !prevState.hasError) {
      const onOnline = () => window.location.reload()
      window.addEventListener("online", onOnline)
      this.removeOnlineListener = () => window.removeEventListener("online", onOnline)
    } else if (!this.state.hasError && this.removeOnlineListener) {
      this.removeOnlineListener()
      this.removeOnlineListener = null
    }
  }

  componentWillUnmount() {
    this.removeOnlineListener?.()
    this.removeOnlineListener = null
  }

  render() {
    if (!this.state.hasError) {
      return this.props.children
    }

    const isVi = isVietnameseLocale()
    const isChunk = this.state.isChunkError
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background p-6 text-foreground">
        <div className="flex w-full max-w-sm flex-col items-center gap-4 rounded-xl border bg-card p-6 text-center shadow-sm">
          <div
            className={
              isChunk
                ? "flex size-11 items-center justify-center rounded-lg bg-amber-500/10 text-amber-600 dark:text-amber-400"
                : "flex size-11 items-center justify-center rounded-lg bg-destructive/10 text-destructive"
            }
          >
            {isChunk ? <WifiOff className="size-5" /> : <AlertTriangle className="size-5" />}
          </div>
          <div className="flex flex-col gap-1">
            <h1 className="text-base font-semibold">
              {isChunk
                ? isVi
                  ? "Không thể tải trang"
                  : "Cannot load page"
                : isVi
                  ? "Đã xảy ra lỗi giao diện"
                  : "Something went wrong"}
            </h1>
            <p className="text-sm text-muted-foreground">
              {isChunk
                ? isVi
                  ? "Kết nối tới máy chủ bị gián đoạn hoặc phiên bản đã thay đổi. Vui lòng thử lại."
                  : "Connection to the node was interrupted or the app was updated. Please try again."
                : isVi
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

interface RouteErrorBoundaryProps {
  resetKey: string
  children: React.ReactNode
}

interface RouteErrorBoundaryState {
  hasError: boolean
  isChunkError: boolean
  retryKey: number
}

class RouteErrorBoundaryInner extends React.Component<
  RouteErrorBoundaryProps,
  RouteErrorBoundaryState
> {
  state: RouteErrorBoundaryState = {
    hasError: false,
    isChunkError: false,
    retryKey: 0,
  }

  private removeOnlineListener: (() => void) | null = null

  static getDerivedStateFromError(error: unknown): Partial<RouteErrorBoundaryState> {
    return { hasError: true, isChunkError: isChunkLoadError(error) }
  }

  componentDidCatch(error: unknown) {
    if (isChunkLoadError(error)) {
      tryReloadOnceForChunkError()
    }
  }

  componentDidUpdate(
    prevProps: RouteErrorBoundaryProps,
    prevState: RouteErrorBoundaryState
  ) {
    if (this.state.hasError && prevProps.resetKey !== this.props.resetKey) {
      this.setState({ hasError: false, isChunkError: false })
      return
    }

    if (this.state.hasError && this.state.isChunkError && !prevState.hasError) {
      const onOnline = () => this.handleRetry()
      window.addEventListener("online", onOnline)
      this.removeOnlineListener = () => window.removeEventListener("online", onOnline)
    } else if (!this.state.hasError && this.removeOnlineListener) {
      this.removeOnlineListener()
      this.removeOnlineListener = null
    }
  }

  componentWillUnmount() {
    this.removeOnlineListener?.()
    this.removeOnlineListener = null
  }

  handleRetry = () => {
    this.setState((prev) => ({
      hasError: false,
      isChunkError: false,
      retryKey: prev.retryKey + 1,
    }))
  }

  render() {
    if (!this.state.hasError) {
      return (
        <React.Fragment key={this.state.retryKey}>
          {this.props.children}
        </React.Fragment>
      )
    }

    const isVi = isVietnameseLocale()
    const isChunk = this.state.isChunkError
    return (
      <div className="flex min-h-[45vh] items-center justify-center p-4">
        <div className="flex w-full max-w-sm flex-col items-center gap-4 rounded-xl border bg-card p-6 text-center shadow-sm">
          <div
            className={
              isChunk
                ? "flex size-11 items-center justify-center rounded-lg bg-amber-500/10 text-amber-600 dark:text-amber-400"
                : "flex size-11 items-center justify-center rounded-lg bg-destructive/10 text-destructive"
            }
          >
            {isChunk ? <WifiOff className="size-5" /> : <AlertTriangle className="size-5" />}
          </div>
          <div className="flex flex-col gap-1">
            <h2 className="text-base font-semibold">
              {isChunk
                ? isVi
                  ? "Không thể tải trang"
                  : "Cannot load page"
                : isVi
                  ? "Đã xảy ra lỗi giao diện"
                  : "Something went wrong"}
            </h2>
            <p className="text-sm text-muted-foreground">
              {isChunk
                ? isVi
                  ? "Kết nối tới máy chủ bị gián đoạn hoặc phiên bản đã thay đổi. Vui lòng thử lại."
                  : "Connection to the node was interrupted or the app was updated. Please try again."
                : isVi
                  ? "Không thể hiển thị trang. Vui lòng tải lại."
                  : "Failed to render the page. Please reload."}
            </p>
          </div>
          <button
            type="button"
            onClick={isChunk ? this.handleRetry : () => window.location.reload()}
            className="inline-flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-opacity hover:opacity-90"
          >
            <RotateCw className="size-4" />
            <span>
              {isChunk
                ? isVi
                  ? "Thử lại"
                  : "Try again"
                : isVi
                  ? "Tải lại trang"
                  : "Reload"}
            </span>
          </button>
        </div>
      </div>
    )
  }
}

export function RouteErrorBoundary({ children }: { children: React.ReactNode }) {
  const location = useLocation()
  return (
    <RouteErrorBoundaryInner resetKey={location.key}>
      {children}
    </RouteErrorBoundaryInner>
  )
}
