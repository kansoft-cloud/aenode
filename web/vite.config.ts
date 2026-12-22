import { resolve } from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { createLogger, defineConfig, loadEnv } from "vite"

const TRANSIENT_WS_ERROR_CODES = new Set([
  "ECONNREFUSED",
  "ECONNRESET",
  "EPIPE",
  "EADDRNOTAVAIL",
])

function isTransientWsProxyError(msg: string, err: unknown): boolean {
  if (!msg.includes("ws proxy") || typeof err !== "object" || err === null) {
    return false
  }
  const code = (err as { code?: unknown }).code
  return typeof code === "string" && TRANSIENT_WS_ERROR_CODES.has(code)
}

const logger = createLogger()
const originalError = logger.error.bind(logger)
logger.error = (msg, options) => {
  // Ignore transient WS proxy drops during backend restarts or client sleep/network changes.
  if (isTransientWsProxyError(msg, options?.error)) return
  originalError(msg, options)
}

// https://vite.dev/config/
export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, resolve(import.meta.dirname, ".."), "")
  const backendPort = env.PORT?.trim() || "8080"

  return {
    base: "./",
    customLogger: logger,
    plugins: [react(), tailwindcss()],
    resolve: {
      alias: {
        "@": resolve(import.meta.dirname, "./src"),
      },
    },
    build: {
      rollupOptions: {
        output: {
          manualChunks(id) {
            if (!id.includes("node_modules")) return
            if (
              id.includes("/react/") ||
              id.includes("/react-dom/") ||
              id.includes("/react-router/")
            ) {
              return "react-vendor"
            }
            if (
              id.includes("/@base-ui/") ||
              id.includes("/radix-ui/") ||
              id.includes("/@radix-ui/") ||
              id.includes("/lucide-react/") ||
              id.includes("/vaul/") ||
              id.includes("/sonner/")
            ) {
              return "ui-vendor"
            }
            if (
              id.includes("/@dnd-kit/") ||
              id.includes("/react-day-picker/") ||
              id.includes("/date-fns/")
            ) {
              return "dnd-vendor"
            }
          },
        },
      },
    },
    server: {
      proxy: {
        "/api": {
          target: `http://127.0.0.1:${backendPort}`,
          changeOrigin: true,
          ws: true,
        },
      },
    },
  }
})
