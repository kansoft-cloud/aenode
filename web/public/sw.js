const SW_VERSION = "__AE_SW_VERSION__"

function getCachePrefix() {
  const scope = (self.registration && self.registration.scope) || `${self.location.origin}/`
  const scopePath = new URL(scope).pathname
  return `ae-shell:${scopePath}:`
}

function getCacheName() {
  return `${getCachePrefix()}${SW_VERSION}`
}

const OFFLINE_HTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>Automation Engine - Offline</title>
<style>
  :root { color-scheme: light dark; }
  body {
    margin: 0; min-height: 100dvh; display: flex; align-items: center; justify-content: center;
    padding: 24px; font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    background: #ffffff; color: #171717; text-align: center;
  }
  @media (prefers-color-scheme: dark) {
    body { background: #0a0a0a; color: #fafafa; }
    p { color: #a3a3a3; }
  }
  .card { max-width: 320px; display: flex; flex-direction: column; align-items: center; gap: 12px; }
  h1 { margin: 0; font-size: 16px; font-weight: 600; }
  p { margin: 0; font-size: 13px; color: #737373; }
  button {
    appearance: none; border: 0; border-radius: 8px; padding: 8px 16px;
    background: #059669; color: #ffffff; font: inherit; font-size: 13px; font-weight: 500; cursor: pointer;
  }
</style>
</head>
<body>
  <div class="card">
    <h1>Automation Engine</h1>
    <p id="msg">Cannot reach node server. Check your connection and try again.</p>
    <button id="reload-btn" type="button" onclick="location.reload()">Reload</button>
  </div>
  <script>
    ;(function () {
      var locale = null
      try {
        locale = localStorage.getItem("ae_locale")
      } catch (_) {}
      if (locale !== "vi" && locale !== "en") {
        var lang = (navigator.language || "").toLowerCase()
        locale = lang.indexOf("vi") === 0 ? "vi" : "en"
      }
      if (locale === "vi") {
        document.title = "Automation Engine - Ngoại tuyến"
        document.getElementById("msg").textContent = "Không thể kết nối máy chủ node. Kiểm tra mạng và thử lại."
        document.getElementById("reload-btn").textContent = "Tải lại"
      }
    })()
  </script>
</body>
</html>`

const STATIC_ICON_RE =
  /\/(favicon\.ico|pwa-\d+x\d+\.png|maskable-icon-\d+x\d+\.png|apple-touch-icon(?:-\d+x\d+)?\.png)$/

function isCacheableStatic(pathname) {
  return pathname.includes("/assets/") || STATIC_ICON_RE.test(pathname)
}

function isGatewayOfflineStatus(status) {
  return status === 502 || status === 503 || status === 504
}

function offlineResponse() {
  return new Response(OFFLINE_HTML, {
    status: 503,
    headers: { "Content-Type": "text/html; charset=utf-8" },
  })
}

self.addEventListener("install", (event) => {
  event.waitUntil(self.skipWaiting())
})

self.addEventListener("message", (event) => {
  if (event.data && event.data.type === "SKIP_WAITING") {
    self.skipWaiting()
  }
})

self.addEventListener("activate", (event) => {
  const prefix = getCachePrefix()
  const currentCache = getCacheName()
  event.waitUntil(
    caches
      .keys()
      .then((keys) =>
        Promise.all(
          keys
            .filter(
              (key) =>
                (key.startsWith(prefix) && key !== currentCache) ||
                key === "ae-shell-v1"
            )
            .map((key) => caches.delete(key))
        )
      )
      .then(() => self.clients.claim())
  )
})

self.addEventListener("fetch", (event) => {
  const { request } = event
  if (request.method !== "GET") return

  const url = new URL(request.url)
  if (url.origin !== self.location.origin) return

  if (
    url.pathname.includes("/api/") ||
    url.pathname.endsWith("/health") ||
    url.pathname.endsWith("/manifest.webmanifest")
  ) {
    return
  }

  if (isCacheableStatic(url.pathname)) {
    event.respondWith(
      caches.open(getCacheName()).then(async (cache) => {
        const cached = await cache.match(request)
        if (cached) return cached
        const response = await fetch(request)
        const contentType = (response.headers.get("content-type") || "").toLowerCase()
        if (
          response &&
          response.status === 200 &&
          response.type === "basic" &&
          !contentType.includes("text/html")
        ) {
          cache.put(request, response.clone())
        }
        return response
      })
    )
    return
  }

  if (request.mode === "navigate") {
    event.respondWith(
      fetch(request)
        .then((response) => {
          if (isGatewayOfflineStatus(response.status)) {
            return offlineResponse()
          }
          return response
        })
        .catch(() => offlineResponse())
    )
  }
})
