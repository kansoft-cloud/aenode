import { useI18n } from "@/i18n"
import { useWsStatus } from "@/shared/lib/ws-client"

export function WsStatusBadge() {
  const { t } = useI18n()
  const status = useWsStatus()

  const config: {
    dot: string
    ping?: string
    text: string
    cls: string
  } =
    status === "connected"
      ? {
          dot: "bg-emerald-700 dark:bg-emerald-400",
          ping: "bg-emerald-500/75",
          text: t.ws.connected,
          cls: "text-foreground",
        }
      : status === "connecting" || status === "reconnecting"
        ? {
            dot: "bg-amber-500",
            ping: "bg-amber-400/75",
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
      <span className="relative flex size-2">
        {config.ping && (
          <span
            className={`absolute inline-flex size-full animate-ping rounded-full ${config.ping}`}
          />
        )}
        <span className={`relative inline-flex size-2 rounded-full ${config.dot}`} />
      </span>
      <span>{config.text}</span>
    </div>
  )
}
