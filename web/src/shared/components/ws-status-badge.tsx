import { useI18n } from "@/i18n"
import { useWsStatus } from "@/shared/lib/ws-client"

export function WsStatusBadge() {
  const { t } = useI18n()
  const status = useWsStatus()

  const config =
    status === "connected"
      ? {
          dot: "bg-primary",
          text: t.ws.connected,
          cls: "text-foreground",
        }
      : status === "connecting" || status === "reconnecting"
        ? {
            dot: "bg-amber-500 animate-pulse",
            text:
              status === "connecting" ? t.ws.connecting : t.ws.reconnecting,
            cls: "text-amber-600 dark:text-amber-400",
          }
        : {
            dot: "bg-muted-foreground/50",
            text: t.ws.disconnected,
            cls: "text-muted-foreground",
          }

  return (
    <div
      className={`inline-flex items-center gap-1.5 rounded-full border bg-card px-2.5 py-1 text-xs font-medium ${config.cls}`}
    >
      <span className={`size-2 rounded-full ${config.dot}`} />
      <span>{config.text}</span>
    </div>
  )
}
