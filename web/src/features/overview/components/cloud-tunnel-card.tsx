import * as React from "react"
import {
  Check,
  Clock,
  Cloud,
  CloudOff,
  Copy,
  ExternalLink,
  Settings,
} from "lucide-react"
import { useNavigate } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import {
  CloudLatencyBadge,
  useTunnelCountdown,
} from "@/shared/components/cloud-latency-badge"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { copyText } from "@/shared/lib/clipboard"
import type { OverviewCloud } from "../types"

interface CloudTunnelSectionProps {
  cloud: OverviewCloud
  canManage: boolean
  onExpired?: () => void | Promise<void>
}

function getCloudTone(status: string): StatusTone {
  if (status === "connected") return "success"
  if (status === "unauthorized") return "danger"
  if (status === "configured") return "warning"
  return "neutral"
}

export function CloudTunnelSection({
  cloud,
  canManage,
  onExpired,
}: CloudTunnelSectionProps) {
  const { t } = useI18n()
  const navigate = useNavigate()
  const [copied, setCopied] = React.useState(false)
  const countdown = useTunnelCountdown(
    cloud.url_expires_at,
    cloud.session_minutes,
    cloud.server_time,
    onExpired
  )

  const isConnected = cloud.status === "connected" || cloud.is_connected

  const handleCopy = async () => {
    if (!cloud.public_url) return
    const ok = await copyText(cloud.public_url)
    if (!ok) return
    setCopied(true)
    toast.success(t.system.logs.copied)
    window.setTimeout(() => setCopied(false), 1500)
  }

  const errorMessage =
    cloud.auth_error === "quota_exceeded"
      ? t.system.cloud.errorQuotaExceeded
      : cloud.auth_error === "node_disabled"
        ? t.system.cloud.errorNodeDisabled
        : cloud.auth_error === "server_id_mismatch"
          ? t.system.cloud.errorServerIdMismatch
          : cloud.auth_error === "invalid_token"
            ? t.system.cloud.errorInvalidToken
            : t.system.cloud.unauthorizedHint

  const expiryText = countdown.isPermanent
    ? t.system.cloud.permanent
    : countdown.isRotating
      ? t.system.cloud.rotating
      : countdown.label
        ? t.system.cloud.expiresIn.replace("{time}", countdown.label)
        : null

  if (!isConnected) {
    const isConnecting = cloud.status === "configured"
    const isUnauthorized = cloud.status === "unauthorized"
    const statusLabel = isUnauthorized
      ? t.system.cloud.unauthorized
      : isConnecting
        ? t.system.cloud.configured
        : t.system.cloud.unconfigured

    const description = isUnauthorized
      ? errorMessage
      : isConnecting
        ? t.system.cloud.connectingHint
        : t.system.cloud.unconfigured

    return (
      <div className="flex items-center justify-between gap-2 border-t pt-3">
        <div className="min-w-0 flex-1">
          <div className="flex flex-wrap items-center gap-1.5">
            {isConnecting ? (
              <Spinner className="size-3.5 shrink-0 text-(--status-warning)" />
            ) : (
              <CloudOff
                className={
                  isUnauthorized
                    ? "size-3.5 shrink-0 text-(--status-danger)"
                    : "size-3.5 shrink-0 text-muted-foreground"
                }
              />
            )}
            <span className="text-xs font-medium">{t.system.cloud.title}</span>
            <StatusBadge tone={getCloudTone(cloud.status)} label={statusLabel} />
          </div>
          <p
            title={description}
            className="mt-1 line-clamp-2 text-xs leading-snug text-muted-foreground"
          >
            {description}
          </p>
        </div>

        {canManage && (
          <Button
            type="button"
            variant="outline"
            size="xs"
            onClick={() => navigate("/settings/cloud")}
          >
            <Settings data-icon="inline-start" />
            <span>
              {cloud.status === "unconfigured"
                ? t.system.cloud.connect
                : t.system.cloud.configure}
            </span>
          </Button>
        )}
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-2 border-t pt-3">
      <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1.5">
        <div className="flex min-w-0 items-center gap-2">
          <Cloud className="size-3.5 shrink-0 text-(--status-good)" />
          <span className="text-xs font-medium">{t.system.cloud.title}</span>
          <StatusBadge
            tone="success"
            label={t.system.cloud.connected}
            pulse
          />
        </div>

        <div className="order-3 flex w-full items-center gap-1.5 text-xs text-muted-foreground sm:order-2 sm:ml-auto sm:w-auto">
          <CloudLatencyBadge
            latencyMs={cloud.latency_ms}
            isConnected={isConnected}
            showDot={false}
            className="text-xs font-semibold"
          />
          {expiryText && (
            <>
              <span aria-hidden>·</span>
              <span
                title={countdown.formattedExpiryTime ?? undefined}
                className="inline-flex items-center gap-1 text-xs tabular-nums"
              >
                <Clock className="size-3.5 shrink-0" />
                <span>{expiryText}</span>
              </span>
            </>
          )}
        </div>

        {canManage && (
          <Button
            type="button"
            variant="ghost"
            size="icon-xs"
            aria-label={t.system.cloud.configure}
            onClick={() => navigate("/settings/cloud")}
            className="order-2 shrink-0 sm:order-3"
          >
            <Settings className="size-3.5 text-muted-foreground" />
          </Button>
        )}
      </div>

      {cloud.public_url && (
        <div className="flex min-w-0 items-center justify-between gap-2 rounded-md border bg-muted/30 px-2.5 py-1.5">
          <a
            href={cloud.public_url}
            target="_blank"
            rel="noopener noreferrer"
            title={cloud.public_url}
            className="inline-flex min-w-0 flex-1 items-center gap-1.5 font-mono text-xs text-foreground hover:underline"
          >
            <span className="truncate">{cloud.public_url}</span>
            <ExternalLink className="size-3 shrink-0" />
          </a>
          <Button
            type="button"
            size="icon-xs"
            variant="ghost"
            aria-label={t.system.logs.copy}
            onClick={() => void handleCopy()}
          >
            {copied ? (
              <Check className="text-primary" />
            ) : (
              <Copy className="text-muted-foreground" />
            )}
          </Button>
        </div>
      )}
    </div>
  )
}
