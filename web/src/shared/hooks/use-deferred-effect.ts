import * as React from "react"

export function useDeferredEffect(
  effect: (signal: AbortSignal) => void | Promise<void>,
  deps: React.DependencyList
) {
  React.useEffect(() => {
    let cancelled = false
    const controller = new AbortController()
    queueMicrotask(() => {
      if (cancelled) return
      void effect(controller.signal)
    })
    return () => {
      cancelled = true
      controller.abort()
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps)
}
