import * as React from "react"
import { toast } from "sonner"
import { useI18n } from "@/i18n"
import { isAbortError, type CursorPage } from "@/shared/lib/api-client"

export interface ReloadOptions {
  silent?: boolean
}

export interface UseCursorListResult<T> {
  items: T[]
  setItems: React.Dispatch<React.SetStateAction<T[]>>
  loading: boolean
  loadingMore: boolean
  hasMore: boolean
  error: string | null
  loadMore: () => Promise<void>
  reload: (opts?: ReloadOptions) => Promise<void>
}

export function useCursorList<T>(
  fetcher: (cursor?: string, signal?: AbortSignal) => Promise<CursorPage<T>>,
  deps: React.DependencyList = [],
  enabled = true
): UseCursorListResult<T> {
  const [items, setItems] = React.useState<T[]>([])
  const [loading, setLoading] = React.useState(enabled)
  const [loadingMore, setLoadingMore] = React.useState(false)
  const [hasMore, setHasMore] = React.useState(false)
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [error, setError] = React.useState<string | null>(null)

  const { tError } = useI18n()
  const reqSeqRef = React.useRef(0)
  const loadingMoreRef = React.useRef(false)
  const abortRef = React.useRef<AbortController | null>(null)
  const fetcherRef = React.useRef(fetcher)
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    fetcherRef.current = fetcher
    tErrorRef.current = tError
  }, [fetcher, tError])

  const reload = React.useCallback(async (opts?: ReloadOptions) => {
    const silent = Boolean(opts?.silent)
    abortRef.current?.abort()
    if (!enabled) {
      abortRef.current = null
      setItems([])
      setHasMore(false)
      setNextCursor(undefined)
      setLoading(false)
      return
    }
    const controller = new AbortController()
    abortRef.current = controller
    const seq = ++reqSeqRef.current
    loadingMoreRef.current = false
    if (!silent) {
      setLoading(true)
      setError(null)
    }
    try {
      const page = await fetcherRef.current(undefined, controller.signal)
      if (seq !== reqSeqRef.current) return
      setItems(page.items)
      setHasMore(page.has_more)
      setNextCursor(page.next_cursor)
      setError(null)
    } catch (err) {
      if (isAbortError(err) || seq !== reqSeqRef.current) return
      const msg = tErrorRef.current(err)
      toast.error(msg)
      if (!silent) {
        setError(msg)
      }
    } finally {
      if (seq === reqSeqRef.current) {
        setLoading(false)
      }
    }
  }, [enabled])

  React.useEffect(() => {
    let cancelled = false
    queueMicrotask(() => {
      if (!cancelled) void reload()
    })
    return () => {
      cancelled = true
      abortRef.current?.abort()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reload, ...deps])

  const loadMore = React.useCallback(async () => {
    if (!enabled || !hasMore || !nextCursor || loading || loadingMoreRef.current) {
      return
    }
    const seq = reqSeqRef.current
    loadingMoreRef.current = true
    setLoadingMore(true)
    try {
      const page = await fetcherRef.current(nextCursor, abortRef.current?.signal)
      if (seq !== reqSeqRef.current) return
      setItems((prev) => [...prev, ...page.items])
      setHasMore(page.has_more)
      setNextCursor(page.next_cursor)
    } catch (err) {
      if (isAbortError(err) || seq !== reqSeqRef.current) return
      const msg = tErrorRef.current(err)
      toast.error(msg)
      setError(msg)
    } finally {
      loadingMoreRef.current = false
      if (seq === reqSeqRef.current) {
        setLoadingMore(false)
      }
    }
  }, [enabled, hasMore, nextCursor, loading])

  return {
    items,
    setItems,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload,
  }
}

export function useInfiniteScrollTrigger(
  onLoadMore: () => void,
  enabled: boolean
): (node: HTMLElement | null) => void {
  const onLoadMoreRef = React.useRef(onLoadMore)
  React.useEffect(() => {
    onLoadMoreRef.current = onLoadMore
  }, [onLoadMore])
  const observerRef = React.useRef<IntersectionObserver | null>(null)

  React.useEffect(() => {
    return () => {
      observerRef.current?.disconnect()
    }
  }, [])

  return React.useCallback(
    (node: HTMLElement | null) => {
      observerRef.current?.disconnect()
      observerRef.current = null
      if (!node || !enabled) return

      observerRef.current = new IntersectionObserver(
        (entries) => {
          if (entries.some((entry) => entry.isIntersecting)) {
            onLoadMoreRef.current()
          }
        },
        { rootMargin: "200px" }
      )
      observerRef.current.observe(node)
    },
    [enabled]
  )
}

export function isNearScrollBottom(
  el: HTMLElement,
  thresholdPx = 120
): boolean {
  return el.scrollHeight - el.scrollTop - el.clientHeight <= thresholdPx
}
