function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof Element)) return false
  return (
    target.closest(
      'input, textarea, [contenteditable=""], [contenteditable="true"]'
    ) !== null
  )
}

function findInternalAnchor(target: EventTarget | null): HTMLAnchorElement | null {
  if (!(target instanceof Element)) return null
  const anchor = target.closest("a[href]") as HTMLAnchorElement | null
  if (!anchor || anchor.hasAttribute("download") || anchor.target === "_blank") {
    return null
  }
  try {
    const url = new URL(anchor.href, window.location.href)
    return url.origin === window.location.origin ? anchor : null
  } catch {
    return null
  }
}

function isBlockedShortcut(e: KeyboardEvent): boolean {
  if (e.key === "F12") return true

  const key = e.key.toLowerCase()
  const hasMod = e.ctrlKey || e.metaKey
  if (!hasMod) return false

  // DevTools shortcuts: Ctrl+Shift+I/J/C (Win/Linux) & Cmd+Opt+I/J/C (macOS)
  const isDevToolsMod = (e.ctrlKey && e.shiftKey) || (e.metaKey && e.altKey)
  if (isDevToolsMod && (key === "i" || key === "j" || key === "c")) {
    return true
  }

  // Save, Print, View Source
  if (!e.shiftKey && !e.altKey && (key === "s" || key === "p" || key === "u")) {
    return true
  }

  return false
}

export function initNativeFeel(): void {
  if (!import.meta.env.PROD) return

  document.documentElement.dataset.appNative = "true"

  const viewportMeta = document.querySelector('meta[name="viewport"]')
  if (viewportMeta) {
    viewportMeta.setAttribute(
      "content",
      "width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no, viewport-fit=cover"
    )
  }

  document.addEventListener("contextmenu", (e) => {
    if (!isEditableTarget(e.target)) {
      e.preventDefault()
    }
  })

  document.addEventListener("dragstart", (e) => {
    if (!isEditableTarget(e.target)) {
      e.preventDefault()
    }
  })

  document.addEventListener(
    "click",
    (e) => {
      if ((e.ctrlKey || e.metaKey || e.shiftKey) && findInternalAnchor(e.target)) {
        e.preventDefault()
      }
    },
    true
  )

  const blockMiddleClick = (e: MouseEvent) => {
    if (e.button === 1 && findInternalAnchor(e.target)) {
      e.preventDefault()
    }
  }
  document.addEventListener("auxclick", blockMiddleClick, true)
  document.addEventListener("mousedown", blockMiddleClick, true)

  // Bubble phase so React dropzones calling preventDefault() still work.
  window.addEventListener("dragover", (e) => {
    if (e.defaultPrevented) return
    e.preventDefault()
    if (e.dataTransfer) {
      e.dataTransfer.dropEffect = "none"
    }
  })

  window.addEventListener("drop", (e) => {
    if (e.defaultPrevented) return
    e.preventDefault()
  })

  const preventGesture = (e: Event) => {
    e.preventDefault()
  }
  document.addEventListener("gesturestart", preventGesture, { passive: false })

  window.addEventListener(
    "keydown",
    (e) => {
      if (isBlockedShortcut(e)) {
        e.preventDefault()
        e.stopPropagation()
      }
    },
    true
  )
}
