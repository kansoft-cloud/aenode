import * as React from "react"
import {
  AlertCircle,
  ArrowUpCircle,
  CheckCircle2,
  ExternalLink,
  RefreshCw,
} from "lucide-react"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormFieldsSkeleton } from "@/shared/components/skeletons"
import { withBasePath } from "@/shared/lib/base-path"
import { formatBytes } from "@/shared/lib/format"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  applySystemUpdate,
  checkSystemUpdate,
  fetchHealthStartedAt,
  getSystemUpdateStatus,
} from "../settings-api"
import type {
  SystemUpdateCheck,
  SystemUpdateProgress,
  SystemUpdateStatus,
} from "../types"

const RESTART_POLL_INITIAL_DELAY_MS = 800
const RESTART_POLL_INTERVAL_MS = 800
const RESTART_POLL_TIMEOUT_MS = 60_000

const ACTIVE_STAGES = new Set([
  "checking",
  "downloading",
  "verifying",
  "applying",
  "restarting",
])

export function SystemUpdatePanel() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "system", "manage")

  const [loading, setLoading] = React.useState(true)
  const [status, setStatus] = React.useState<SystemUpdateStatus | null>(null)
  const [checking, setChecking] = React.useState(false)
  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [startingApply, setStartingApply] = React.useState(false)
  const [restartingTimedOut, setRestartingTimedOut] = React.useState(false)

  const mountedRef = React.useRef(true)
  const pollingRestartRef = React.useRef(false)
  const prevStartedAtRef = React.useRef<string | null>(null)
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  React.useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
    }
  }, [])

  useDeferredEffect((signal) => {
    setLoading(true)
    getSystemUpdateStatus(signal)
      .then((res) => {
        if (!signal.aborted) setStatus(res)
      })
      .catch((err) => {
        if (!signal.aborted) toast.error(tErrorRef.current(err))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
  }, [])

  const startRestartPolling = React.useCallback(async () => {
    if (pollingRestartRef.current) return
    pollingRestartRef.current = true
    setRestartingTimedOut(false)

    const sleep = (ms: number) =>
      new Promise<void>((resolve) => setTimeout(resolve, ms))

    let prevStartedAt = prevStartedAtRef.current
    if (!prevStartedAt) {
      try {
        prevStartedAt = await fetchHealthStartedAt()
      } catch {
        prevStartedAt = null
      }
    }

    const started = Date.now()
    await sleep(RESTART_POLL_INITIAL_DELAY_MS)
    let sawDown = false

    while (mountedRef.current && Date.now() - started < RESTART_POLL_TIMEOUT_MS) {
      try {
        const nextStartedAt = await fetchHealthStartedAt()
        if (
          sawDown ||
          !prevStartedAt ||
          (nextStartedAt && nextStartedAt !== prevStartedAt)
        ) {
          if (!mountedRef.current) return
          window.location.replace(withBasePath("/settings/system"))
          return
        }
      } catch {
        sawDown = true
      }
      await sleep(RESTART_POLL_INTERVAL_MS)
    }

    pollingRestartRef.current = false
    if (mountedRef.current) {
      setRestartingTimedOut(true)
      toast.error(t.system.update.restartTimeout)
    }
  }, [t.system.update.restartTimeout])

  React.useEffect(() => {
    if (status?.progress.stage === "restarting") {
      void startRestartPolling()
    }
  }, [status?.progress.stage, startRestartPolling])

  useWsTopic(
    "system.update",
    (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as Partial<SystemUpdateProgress> | undefined
      if (!payload || !payload.stage) return
      setStatus((prev) =>
        prev
          ? {
              ...prev,
              progress: {
                ...prev.progress,
                ...payload,
              } as SystemUpdateProgress,
            }
          : prev
      )
    },
    { skipSnapshot: true }
  )

  const handleCheck = async () => {
    setChecking(true)
    try {
      const check: SystemUpdateCheck = await checkSystemUpdate()
      setStatus((prev) => (prev ? { ...prev, last_check: check } : prev))
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setChecking(false)
    }
  }

  const handleConfirmApply = async () => {
    setConfirmOpen(false)
    setStartingApply(true)
    try {
      try {
        prevStartedAtRef.current = await fetchHealthStartedAt()
      } catch {
        prevStartedAtRef.current = null
      }
      const force =
        Boolean(status?.last_check?.same_version_diff_hash) &&
        !status?.last_check?.has_update
      const progress = await applySystemUpdate(force)
      setStatus((prev) => (prev ? { ...prev, progress } : prev))
      toast.success(t.system.update.startedNotice)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setStartingApply(false)
    }
  }

  if (loading || !status) {
    return <FormFieldsSkeleton rows={4} />
  }

  const { node, last_check: lastCheck, progress } = status
  const isUpdating = ACTIVE_STAGES.has(progress.stage)
  const canApply =
    canManage &&
    Boolean(lastCheck && (lastCheck.has_update || lastCheck.same_version_diff_hash))

  const stageLabel =
    progress.stage !== "idle"
      ? (t.system.update.stages[
          progress.stage as keyof typeof t.system.update.stages
        ] ?? progress.stage)
      : ""

  return (
    <div className="flex flex-col gap-5">
      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <h3 className="text-sm font-medium">{t.system.update.nodeInfoTitle}</h3>

        <dl className="grid max-w-xl grid-cols-[auto_1fr] gap-x-6 gap-y-2 text-sm">
          <dt className="text-muted-foreground">{t.system.update.version}</dt>
          <dd className="font-mono font-medium">{node.version}</dd>

          {node.commit && (
            <>
              <dt className="text-muted-foreground">{t.system.update.commit}</dt>
              <dd className="font-mono">{node.commit}</dd>
            </>
          )}

          {node.build_date && (
            <>
              <dt className="text-muted-foreground">{t.system.update.buildDate}</dt>
              <dd className="font-mono">{node.build_date}</dd>
            </>
          )}

          <dt className="text-muted-foreground">{t.system.update.platform}</dt>
          <dd className="font-mono">
            {node.os}/{node.arch}
          </dd>
        </dl>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="flex flex-col gap-1">
          <h3 className="text-sm font-medium">{t.system.update.sectionTitle}</h3>
          <p className="text-xs text-muted-foreground">
            {t.system.update.sectionDesc}
          </p>
        </div>

        <div className="flex min-w-0 max-w-xl flex-col gap-4">
          <div className="flex flex-wrap items-center gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={checking || isUpdating}
              onClick={() => void handleCheck()}
            >
              {checking ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <RefreshCw data-icon="inline-start" />
              )}
              <span>
                {checking ? t.system.update.checking : t.system.update.checkButton}
              </span>
            </Button>

            {canApply && (
              <Button
                type="button"
                disabled={startingApply || isUpdating}
                onClick={() => setConfirmOpen(true)}
              >
                {startingApply ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <ArrowUpCircle data-icon="inline-start" />
                )}
                <span>
                  {lastCheck?.has_update
                    ? t.system.update.updateButton
                    : t.system.update.forceUpdateButton}
                </span>
              </Button>
            )}
          </div>

          {lastCheck && (
            <div className="flex flex-col gap-2 rounded-xl border bg-muted/20 p-4 text-sm">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="flex items-center gap-2">
                  <span className="font-mono">{lastCheck.current_version}</span>
                  <span className="text-muted-foreground">→</span>
                  <span className="font-mono font-semibold">
                    {lastCheck.latest_version}
                  </span>
                </div>

                {lastCheck.has_update ? (
                  <Badge variant="default">{t.system.update.statusAvailable}</Badge>
                ) : lastCheck.same_version_diff_hash ? (
                  <Badge variant="secondary">
                    {t.system.update.statusSameHashDiff}
                  </Badge>
                ) : (
                  <Badge variant="secondary" className="gap-1">
                    <CheckCircle2 className="size-3.5 text-primary" />
                    {t.system.update.statusUpToDate}
                  </Badge>
                )}
              </div>

              <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
                <span>
                  {t.system.update.checkedAt}:{" "}
                  {new Date(lastCheck.checked_at).toLocaleString()}
                </span>
                {lastCheck.release_url && (
                  <a
                    href={lastCheck.release_url}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-1 text-primary hover:underline"
                  >
                    <span>{t.system.update.viewRelease}</span>
                    <ExternalLink className="size-3" />
                  </a>
                )}
              </div>
            </div>
          )}

          {progress.stage !== "idle" && (
            <div className="flex flex-col gap-2 rounded-xl border bg-muted/20 p-4">
              <div className="flex items-center justify-between gap-2 text-sm">
                <div className="flex items-center gap-2 font-medium">
                  {isUpdating && <Spinner className="size-4" />}
                  <span>{stageLabel}</span>
                </div>
                {progress.stage === "downloading" && (
                  <span className="font-mono text-xs text-muted-foreground">
                    {progress.total_bytes > 0
                      ? `${progress.percent}% (${formatBytes(progress.downloaded_bytes)} / ${formatBytes(progress.total_bytes)})`
                      : formatBytes(progress.downloaded_bytes)}
                  </span>
                )}
              </div>

              {isUpdating && (
                <div className="h-2 w-full overflow-hidden rounded-full bg-muted">
                  <div
                    className="h-full bg-primary transition-all duration-150"
                    style={{
                      width: `${
                        progress.stage === "downloading"
                          ? Math.min(100, Math.max(2, progress.percent))
                          : 100
                      }%`,
                    }}
                  />
                </div>
              )}

              {progress.stage === "failed" && progress.error && (
                <Alert variant="destructive">
                  <AlertCircle className="size-4" />
                  <AlertDescription>{progress.error}</AlertDescription>
                </Alert>
              )}

              {restartingTimedOut && (
                <Alert variant="destructive">
                  <AlertCircle className="size-4" />
                  <AlertDescription>
                    {t.system.update.restartTimeout}
                  </AlertDescription>
                </Alert>
              )}
            </div>
          )}
        </div>
      </section>

      <ConfirmSheet
        open={confirmOpen}
        onClose={() => setConfirmOpen(false)}
        variant="default"
        title={t.system.update.confirmTitle}
        description={t.system.update.confirmDesc.replace(
          "{version}",
          lastCheck?.latest_version ?? ""
        )}
        confirmLabel={t.system.update.confirmAction}
        onConfirm={() => void handleConfirmApply()}
      />
    </div>
  )
}
