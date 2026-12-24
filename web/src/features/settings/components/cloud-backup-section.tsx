import * as React from "react"
import { Link } from "react-router"
import {
  AlertTriangle,
  Cloud,
  CloudUpload,
  RefreshCw,
} from "lucide-react"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { formatBytes, formatDateTimeShort } from "@/shared/lib/format"
import {
  getCloudBackupStatus,
  pushCloudBackup,
  updateCloudBackupSettings,
} from "../settings-api"
import type { CloudBackupStatus } from "../types"

function formatCountdown(seconds: number): string {
  const s = Math.max(0, Math.floor(seconds))
  const h = Math.floor(s / 3600)
  const m = Math.floor((s % 3600) / 60)
  const rem = s % 60
  if (h > 0) {
    return `${h}:${String(m).padStart(2, "0")}:${String(rem).padStart(2, "0")}`
  }
  return `${m}:${String(rem).padStart(2, "0")}`
}

export function CloudBackupSection({ disabled }: { disabled?: boolean }) {
  const { t, tError, locale } = useI18n()
  const c = t.system.backup.cloud

  const [status, setStatus] = React.useState<CloudBackupStatus | null>(null)
  const [loading, setLoading] = React.useState(true)
  const [refreshing, setRefreshing] = React.useState(false)
  const [savingAuto, setSavingAuto] = React.useState(false)
  const [pushing, setPushing] = React.useState(false)
  const [nowMs, setNowMs] = React.useState(() => Date.now())

  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  const loadStatus = React.useCallback(
    async (refresh = false, silent = false) => {
      if (refresh && !silent) setRefreshing(true)
      try {
        const data = await getCloudBackupStatus(refresh)
        setStatus(data)
      } catch (err) {
        toast.error(tErrorRef.current(err))
      } finally {
        setLoading(false)
        setRefreshing(false)
      }
    },
    []
  )

  useDeferredEffect((signal) => {
    getCloudBackupStatus(false, signal)
      .then((data) => {
        if (!signal.aborted) setStatus(data)
      })
      .catch((err) => {
        if (!signal.aborted) toast.error(tErrorRef.current(err))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
  }, [])

  const cooldownUntilMs = status?.policy?.manual_cooldown_until
    ? Date.parse(status.policy.manual_cooldown_until)
    : 0
  const cooldownSeconds =
    cooldownUntilMs > nowMs ? Math.ceil((cooldownUntilMs - nowMs) / 1000) : 0

  React.useEffect(() => {
    if (cooldownSeconds <= 0) return
    const timer = window.setInterval(() => setNowMs(Date.now()), 1000)
    return () => window.clearInterval(timer)
  }, [cooldownSeconds])

  const handleToggleAuto = async (checked: boolean) => {
    setSavingAuto(true)
    try {
      const updated = await updateCloudBackupSettings(checked)
      setStatus(updated)
      toast.success(c.settingsSaved)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingAuto(false)
    }
  }

  const handlePushNow = async () => {
    setPushing(true)
    try {
      const res = await pushCloudBackup()
      toast.success(res.deduplicated ? c.pushDeduplicated : c.pushSuccess)
      await loadStatus(true)
    } catch (err) {
      toast.error(tError(err))
      await loadStatus(false)
    } finally {
      setPushing(false)
    }
  }

  const planCode = status?.policy?.plan_code
  const planLabel =
    planCode === "enterprise"
      ? c.plans.enterprise
      : planCode === "pro"
        ? c.plans.pro
        : planCode === "free"
          ? c.plans.free
          : planCode || "—"

  const formatInterval = (hours: number) =>
    hours > 0 && hours % 24 === 0
      ? c.intervalDaysValue.replace("{days}", String(hours / 24))
      : c.intervalValue.replace("{hours}", String(hours))

  const sizeExceeded = Boolean(
    status?.policy &&
      status.policy.max_size_bytes > 0 &&
      status.last_size_bytes > 0 &&
      status.last_size_bytes > status.policy.max_size_bytes
  )

  return (
    <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
      <div className="flex flex-col gap-1">
        <div className="flex items-center gap-2.5">
          <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground">
            <Cloud className="size-4" />
          </div>
          <h3 className="text-sm font-medium">{c.title}</h3>
        </div>
        <p className="text-sm text-muted-foreground">{c.desc}</p>
      </div>

      <div className="flex min-w-0 max-w-lg flex-col gap-4">
        {loading ? (
          <div className="flex flex-col gap-2">
            <Skeleton className="h-9 w-full" />
            <Skeleton className="h-20 w-full" />
          </div>
        ) : !status?.cloud_linked ? (
          <Alert>
            <Cloud className="size-4" />
            <AlertDescription className="flex flex-col gap-2 text-xs">
              <span>{c.unlinked}</span>
              <div className="flex justify-end">
                <Button asChild size="sm" variant="outline">
                  <Link to="/settings/cloud">{c.goToCloud}</Link>
                </Button>
              </div>
            </AlertDescription>
          </Alert>
        ) : (
          <>
            {status.policy?.in_grace_period && (
              <Alert>
                <AlertTriangle className="size-4" />
                <AlertDescription className="text-xs">
                  {c.graceWarning}
                </AlertDescription>
              </Alert>
            )}

            {status.policy_error && (
              <Alert variant="destructive">
                <AlertTriangle className="size-4" />
                <AlertDescription className="text-xs">
                  {c.policyErrorPrefix} {status.policy_error}
                </AlertDescription>
              </Alert>
            )}

            <div className="rounded-lg border bg-muted/30 p-3.5">
              <div className="flex items-center justify-between gap-2">
                <div className="flex min-w-0 flex-wrap items-center gap-2">
                  <Badge variant="secondary">{planLabel}</Badge>
                  {status.policy && (
                    <span className="text-xs text-muted-foreground">
                      {c.retentionShort.replace(
                        "{count}",
                        String(status.policy.max_backups)
                      )}{" "}
                      · {formatInterval(status.policy.auto_interval_hours)}
                    </span>
                  )}
                </div>
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  className="size-7 shrink-0"
                  aria-label={c.refreshPolicy}
                  title={c.refreshPolicy}
                  disabled={refreshing || pushing || disabled}
                  onClick={() => void loadStatus(true)}
                >
                  {refreshing ? (
                    <Spinner className="size-3.5" />
                  ) : (
                    <RefreshCw className="size-3.5" />
                  )}
                </Button>
              </div>

              <Separator className="my-3" />

              <div className="flex items-center justify-between gap-4">
                <div className="flex flex-col gap-0.5">
                  <span className="text-sm font-medium">{c.autoLabel}</span>
                  <span className="text-xs text-muted-foreground">
                    {c.autoDesc}
                  </span>
                </div>
                <Switch
                  checked={status.auto_enabled}
                  disabled={savingAuto || disabled}
                  onCheckedChange={(checked) => void handleToggleAuto(checked)}
                />
              </div>
            </div>

            <div className="grid grid-cols-1 gap-3 rounded-lg border bg-muted/20 p-3.5 text-xs sm:grid-cols-3">
              <div className="flex flex-col gap-0.5">
                <span className="text-muted-foreground">
                  {c.lastPushedLabel}
                </span>
                <span className="font-medium text-foreground tabular-nums">
                  {status.last_pushed_at
                    ? formatDateTimeShort(status.last_pushed_at, locale)
                    : c.neverPushed}
                </span>
              </div>
              <div className="flex flex-col gap-0.5">
                <span className="text-muted-foreground">
                  {c.nextAutoLabel}
                </span>
                <span className="font-medium text-foreground tabular-nums">
                  {!status.auto_enabled
                    ? c.autoDisabledHint
                    : status.policy?.next_auto_due_at
                      ? formatDateTimeShort(
                          status.policy.next_auto_due_at,
                          locale
                        )
                      : "—"}
                </span>
              </div>
              <div className="flex flex-col gap-0.5">
                <span className="text-muted-foreground">{c.sizeCapLabel}</span>
                <span
                  className={
                    sizeExceeded
                      ? "font-medium text-destructive tabular-nums"
                      : "font-medium text-foreground tabular-nums"
                  }
                >
                  {status.last_size_bytes > 0
                    ? formatBytes(status.last_size_bytes)
                    : "—"}{" "}
                  /{" "}
                  {status.policy
                    ? formatBytes(status.policy.max_size_bytes)
                    : "—"}
                </span>
              </div>
            </div>

            <div className="flex items-center justify-end">
              <Button
                type="button"
                disabled={
                  pushing ||
                  status.in_progress ||
                  cooldownSeconds > 0 ||
                  status.policy?.enabled === false ||
                  disabled
                }
                onClick={() => void handlePushNow()}
              >
                {pushing || status.in_progress ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <CloudUpload data-icon="inline-start" />
                )}
                <span>
                  {cooldownSeconds > 0
                    ? c.cooldownBtn.replace(
                        "{time}",
                        formatCountdown(cooldownSeconds)
                      )
                    : c.pushNowBtn}
                </span>
              </Button>
            </div>

            {status.last_error && (
              <Alert variant="destructive">
                <AlertTriangle className="size-4" />
                <AlertDescription className="text-xs">
                  {status.last_error}
                </AlertDescription>
              </Alert>
            )}
          </>
        )}
      </div>
    </section>
  )
}
