import * as React from "react"
import {
  AlertCircle,
  Check,
  Cloud,
  CloudOff,
  Copy,
  ExternalLink,
  Globe,
  Layers,
  Link2,
  ShieldCheck,
  Sparkles,
  Unlink,
} from "lucide-react"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Field, FieldGroup } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { useWsStatus, useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  CloudLatencyBadge,
  useTunnelCountdown,
} from "@/shared/components/cloud-latency-badge"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormFieldsSkeleton } from "@/shared/components/skeletons"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { copyText } from "@/shared/lib/clipboard"
import { hasPermission } from "@/shared/lib/permissions"
import {
  getCloudConfig,
  saveCloudConfig,
  unlinkCloudConfig,
} from "../settings-api"
import type { CloudConfig } from "../types"

function getCloudTone(status: string): StatusTone {
  if (status === "connected") return "success"
  if (status === "unauthorized") return "danger"
  if (status === "configured") return "warning"
  return "neutral"
}

export function CloudPanel() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "system", "manage")
  const [cloud, setCloud] = React.useState<CloudConfig | null>(null)
  const [loading, setLoading] = React.useState(true)
  const [nodeToken, setNodeToken] = React.useState("")
  const [saving, setSaving] = React.useState(false)
  const [unlinkOpen, setUnlinkOpen] = React.useState(false)
  const [unlinking, setUnlinking] = React.useState(false)
  const [copied, setCopied] = React.useState(false)

  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  const mountedRef = React.useRef(true)
  React.useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
    }
  }, [])

  const refreshCloudConfig = React.useCallback(async () => {
    try {
      const next = await getCloudConfig()
      if (mountedRef.current) setCloud(next)
    } catch {
      // Keep current view; WS or next retry will update
    }
  }, [])

  useDeferredEffect((signal) => {
    void getCloudConfig(signal)
      .then((c) => {
        if (!signal.aborted) setCloud(c)
      })
      .catch((err) => {
        if (!signal.aborted) toast.error(tErrorRef.current(err))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
  }, [])

  const wsStatus = useWsStatus()

  React.useEffect(() => {
    if (cloud?.status !== "configured" || wsStatus === "connected") return
    let active = true
    let inFlight = false
    let controller: AbortController | null = null
    const timer = window.setInterval(() => {
      if (document.hidden || inFlight) return
      inFlight = true
      controller = new AbortController()
      void getCloudConfig(controller.signal)
        .then((next) => {
          if (active) setCloud(next)
        })
        .catch(() => {})
        .finally(() => {
          inFlight = false
          controller = null
        })
    }, 3000)
    return () => {
      active = false
      window.clearInterval(timer)
      controller?.abort()
    }
  }, [cloud?.status, wsStatus])

  useWsTopic(
    "system.cloud",
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as Partial<CloudConfig> | undefined
      if (!payload) return
      setCloud((prev) => (prev ? { ...prev, ...payload } : prev))
    },
    { skipSnapshot: true }
  )

  const handleSaveCloud = async (e: React.FormEvent) => {
    e.preventDefault()
    const trimmed = nodeToken.trim()
    if (!trimmed) return
    setSaving(true)
    try {
      const next = await saveCloudConfig({ node_token: trimmed })
      setCloud(next)
      setNodeToken("")
      toast.success(
        next.is_connected
          ? t.system.cloud.connectedSuccess
          : t.system.cloud.savedSuccess
      )
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const handleUnlink = async () => {
    setUnlinking(true)
    try {
      const next = await unlinkCloudConfig()
      setCloud(next)
      setNodeToken("")
      setUnlinkOpen(false)
      toast.success(t.system.cloud.unlinkedSuccess)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setUnlinking(false)
    }
  }

  const handleCopyPublicUrl = async () => {
    if (!cloud?.public_url) return
    const ok = await copyText(cloud.public_url)
    if (!ok) return
    setCopied(true)
    toast.success(t.system.logs.copied)
    window.setTimeout(() => setCopied(false), 1500)
  }

  const isConnected = cloud?.status === "connected" || Boolean(cloud?.is_connected)
  const hasCloudUrl = Boolean(cloud?.cloud_url)
  const countdown = useTunnelCountdown(
    cloud?.url_expires_at,
    cloud?.session_minutes,
    cloud?.server_time,
    refreshCloudConfig
  )
  const expiryLabel = countdown.isPermanent
    ? t.system.cloud.permanent
    : countdown.isRotating
      ? t.system.cloud.rotating
      : countdown.label
        ? t.system.cloud.expiresIn.replace("{time}", countdown.label)
        : "-"
  const unauthorizedMessage =
    cloud?.auth_error === "quota_exceeded"
      ? t.system.cloud.errorQuotaExceeded
      : cloud?.auth_error === "node_disabled"
        ? t.system.cloud.errorNodeDisabled
        : cloud?.auth_error === "server_id_mismatch"
          ? t.system.cloud.errorServerIdMismatch
          : cloud?.auth_error === "invalid_token"
            ? t.system.cloud.errorInvalidToken
            : t.system.cloud.unauthorizedHint
  const cloudStatusLabel =
    cloud?.status === "connected"
      ? t.system.cloud.connected
      : cloud?.status === "unauthorized"
        ? t.system.cloud.unauthorized
        : cloud?.status === "configured"
          ? t.system.cloud.configured
          : t.system.cloud.unconfigured

  const cloudSteps = [
    {
      title: t.system.cloud.promo.step1Title,
      desc: t.system.cloud.promo.step1Desc,
    },
    {
      title: t.system.cloud.promo.step2Title,
      desc: t.system.cloud.promo.step2Desc,
    },
    {
      title: t.system.cloud.promo.step3Title,
      desc: t.system.cloud.promo.step3Desc,
    },
  ]

  return (
    <div className="flex flex-col gap-5">
      {!loading && !isConnected && (
        <Card
          size="sm"
          className="border-primary/20 bg-gradient-to-b from-primary/12 via-primary/[0.04] to-card dark:from-primary/15 dark:via-primary/5 dark:to-card"
        >
          <CardContent className="flex flex-col gap-4">
            <div className="flex flex-col gap-4 @xl:flex-row @xl:items-start @xl:justify-between">
              <div className="flex min-w-0 flex-1 flex-col gap-2.5">
                <Badge
                  variant="secondary"
                  className="w-fit gap-1.5 border-primary/20 bg-primary/10 text-primary"
                >
                  <Sparkles className="size-3" />
                  <span>{t.system.cloud.promo.badge}</span>
                </Badge>
                <h3 className="text-base font-semibold tracking-tight text-foreground">
                  {t.system.cloud.promo.title}
                </h3>
                <p className="max-w-2xl text-sm text-muted-foreground">
                  {t.system.cloud.promo.description}
                </p>
                <div className="flex flex-wrap gap-2 pt-0.5">
                  <Badge variant="outline" className="gap-1.5 font-normal">
                    <Globe className="size-3.5 shrink-0 text-muted-foreground" />
                    <span>{t.system.cloud.promo.benefitRemote}</span>
                  </Badge>
                  <Badge variant="outline" className="gap-1.5 font-normal">
                    <ShieldCheck className="size-3.5 shrink-0 text-muted-foreground" />
                    <span>{t.system.cloud.promo.benefitBackup}</span>
                  </Badge>
                  <Badge variant="outline" className="gap-1.5 font-normal">
                    <Layers className="size-3.5 shrink-0 text-muted-foreground" />
                    <span>{t.system.cloud.promo.benefitFleet}</span>
                  </Badge>
                </div>
              </div>

              {hasCloudUrl && cloud?.cloud_url && (
                <div className="flex shrink-0 flex-col items-start gap-1.5 @xl:items-end">
                  <Button asChild size="sm">
                    <a
                      href={cloud.cloud_url}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      <span>{t.system.cloud.promo.openCloud}</span>
                      <ExternalLink data-icon="inline-end" />
                    </a>
                  </Button>
                  <span
                    title={cloud.cloud_url}
                    className="max-w-[240px] truncate font-mono text-[11px] text-muted-foreground"
                  >
                    {cloud.cloud_url}
                  </span>
                </div>
              )}
            </div>

            <Separator />

            <div className="grid gap-3 @xl:grid-cols-3">
              {cloudSteps.map((step, idx) => (
                <div key={step.title} className="flex items-start gap-2.5">
                  <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-muted text-[11px] font-semibold text-foreground tabular-nums">
                    {idx + 1}
                  </span>
                  <div className="flex min-w-0 flex-col gap-0.5">
                    <p className="text-xs font-semibold text-foreground">
                      {step.title}
                    </p>
                    <p className="text-xs text-muted-foreground">{step.desc}</p>
                  </div>
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="flex flex-col gap-2">
          <div className="flex items-center gap-2.5">
            <div
              className={`flex size-8 shrink-0 items-center justify-center rounded-lg ${
                isConnected
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted text-muted-foreground"
              }`}
            >
              {isConnected ? (
                <Cloud className="size-4" />
              ) : (
                <CloudOff className="size-4" />
              )}
            </div>
            <h3 className="text-sm font-medium">{t.system.cloud.title}</h3>
          </div>
          <p className="text-sm text-muted-foreground">
            {t.settings.descriptions.cloud}
          </p>
          {cloud && (
            <div>
              <StatusBadge
                tone={getCloudTone(cloud.status)}
                label={cloudStatusLabel}
                pulse={isConnected}
              />
            </div>
          )}
        </div>

        <div className="flex min-w-0 max-w-lg flex-col gap-3">
          {loading ? (
            <FormFieldsSkeleton rows={2} />
          ) : (
            <>
              <div className="rounded-lg border bg-muted/30 p-3">
                <div className="flex items-center justify-between gap-2">
                  <span className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                    <Link2 className="size-3.5" />
                    <span>{t.system.cloud.publicUrl}</span>
                  </span>
                  {cloud?.public_url && (
                    <div className="flex items-center gap-1">
                      <Button
                        type="button"
                        size="icon-xs"
                        variant="ghost"
                        aria-label={t.system.cloud.openUrl}
                        asChild
                      >
                        <a
                          href={cloud.public_url}
                          target="_blank"
                          rel="noopener noreferrer"
                        >
                          <ExternalLink className="text-muted-foreground" />
                        </a>
                      </Button>
                      <Button
                        type="button"
                        size="icon-xs"
                        variant="ghost"
                        aria-label={t.system.logs.copy}
                        onClick={() => void handleCopyPublicUrl()}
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
                <p className="mt-1.5 font-mono text-xs break-all text-foreground">
                  {cloud?.public_url || "-"}
                </p>
              </div>

              {isConnected && (
                <div className="grid gap-3 rounded-lg border bg-muted/20 p-3 sm:grid-cols-2">
                  {cloud?.node_name && (
                    <div className="flex flex-col gap-0.5">
                      <span className="text-xs text-muted-foreground">
                        {t.system.cloud.nodeName}
                      </span>
                      <span className="text-sm font-medium text-foreground">
                        {cloud.node_name}
                      </span>
                    </div>
                  )}
                  {cloud?.node_code && (
                    <div className="flex flex-col gap-0.5">
                      <span className="text-xs text-muted-foreground">
                        {t.system.cloud.nodeCode}
                      </span>
                      <span className="font-mono text-sm text-foreground">
                        {cloud.node_code}
                      </span>
                    </div>
                  )}
                  <div className="flex flex-col gap-0.5">
                    <span className="text-xs text-muted-foreground">
                      {t.system.cloud.latency}
                    </span>
                    <CloudLatencyBadge
                      latencyMs={cloud?.latency_ms}
                      isConnected={isConnected}
                    />
                  </div>
                  <div className="flex flex-col gap-0.5">
                    <span className="text-xs text-muted-foreground">
                      {t.system.cloud.tunnelExpiry}
                    </span>
                    <span
                      title={countdown.formattedExpiryTime ?? undefined}
                      className="text-sm font-medium text-foreground tabular-nums"
                    >
                      {expiryLabel}
                    </span>
                  </div>
                </div>
              )}

              {cloud?.status === "configured" && (
                <div className="flex items-center gap-2 text-xs text-muted-foreground">
                  <Spinner className="size-3.5" />
                  <span>{t.system.cloud.connectingHint}</span>
                </div>
              )}
            </>
          )}
        </div>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="flex flex-col gap-1">
          <h3 className="text-sm font-medium">
            {isConnected ? t.system.cloud.nodeInfo : t.system.cloud.connect}
          </h3>
          <p className="text-sm break-all text-muted-foreground">
            {cloud?.cloud_url || t.system.cloud.unconfigured}
          </p>
        </div>

        <div className="flex min-w-0 max-w-lg flex-col gap-4">
          {loading ? (
            <FormFieldsSkeleton rows={1} />
          ) : isConnected ? (
            <div className="flex flex-col gap-3">
              <p className="text-sm text-muted-foreground">
                {t.system.cloud.disconnectToChange}
              </p>
              {canManage && (
                <div className="flex items-center justify-end">
                  <Button
                    type="button"
                    variant="destructive"
                    onClick={() => setUnlinkOpen(true)}
                  >
                    <Unlink data-icon="inline-start" />
                    <span>{t.system.cloud.unlink}</span>
                  </Button>
                </div>
              )}
            </div>
          ) : (
            <>
              {!hasCloudUrl && (
                <Alert variant="destructive">
                  <AlertCircle />
                  <AlertDescription>
                    {t.system.cloud.missingCloudUrl}
                  </AlertDescription>
                </Alert>
              )}

              {hasCloudUrl && cloud?.status === "unauthorized" && (
                <Alert variant="destructive">
                  <AlertCircle />
                  <AlertDescription>
                    {unauthorizedMessage}
                  </AlertDescription>
                </Alert>
              )}

              <form onSubmit={(e) => void handleSaveCloud(e)}>
                <FieldGroup>
                  <Field>
                    <FormFieldLabel htmlFor="node-token" required>
                      {t.system.cloud.nodeToken}
                    </FormFieldLabel>
                    <Input
                      id="node-token"
                      type="password"
                      value={nodeToken}
                      onChange={(e) => setNodeToken(e.target.value)}
                      disabled={!canManage || !hasCloudUrl}
                      placeholder={
                        cloud?.token_prefix
                          ? `${cloud.token_prefix}••••••••`
                          : "ae-..."
                      }
                    />
                  </Field>

                  {canManage && (
                    <div className="flex flex-wrap items-center justify-end gap-2">
                      {cloud?.is_configured && (
                        <Button
                          type="button"
                          variant="destructive"
                          onClick={() => setUnlinkOpen(true)}
                        >
                          <Unlink data-icon="inline-start" />
                          <span>{t.system.cloud.unlink}</span>
                        </Button>
                      )}
                      <Button
                        type="submit"
                        disabled={saving || !nodeToken.trim() || !hasCloudUrl}
                      >
                        {saving && <Spinner data-icon="inline-start" />}
                        <span>{t.system.cloud.save}</span>
                      </Button>
                    </div>
                  )}
                </FieldGroup>
              </form>
            </>
          )}
        </div>
      </section>

      <ConfirmSheet
        open={unlinkOpen}
        onClose={() => setUnlinkOpen(false)}
        onConfirm={() => void handleUnlink()}
        title={t.system.cloud.unlink}
        description={t.system.cloud.unlinkConfirm}
        loading={unlinking}
      />
    </div>
  )
}
