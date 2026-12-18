import { Clock, Layers, Power } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { useI18n } from "@/i18n"
import { DetailList, DetailRow } from "@/shared/components/detail-list"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { StatusBadge } from "@/shared/components/status-badge"
import { formatDateTimeFull, formatDurationMs } from "@/shared/lib/format"
import type { ActivityActionSnapshot, ActivityConditionSnapshot, ActivityLogItem } from "../types"

interface ActivityLogDetailSheetProps {
  item: ActivityLogItem | null
  onClose: () => void
  statusTone: (status: string) => "danger" | "success" | "neutral"
  renderStatusLabel: (status: string) => string
  renderSourceLabel: (sourceType: string) => string
  renderTargetText: (item: ActivityLogItem) => string
  renderActionLabel: (actionType: string) => string
}

function parseBoolish(val: unknown): boolean | null {
  if (typeof val === "boolean") return val
  if (typeof val === "number") {
    if (val === 1) return true
    if (val === 0) return false
  }
  if (typeof val === "string") {
    const s = val.trim().toLowerCase()
    if (s === "true" || s === "1" || s === "on") return true
    if (s === "false" || s === "0" || s === "off") return false
  }
  return null
}

function stepIcon(type: string) {
  if (type === "delay" || type === "wait_for_condition") {
    return <Clock className="size-3.5 shrink-0 text-muted-foreground" />
  }
  if (type === "run_scene") {
    return <Layers className="size-3.5 shrink-0 text-muted-foreground" />
  }
  return <Power className="size-3.5 shrink-0 text-muted-foreground" />
}

export function ActivityLogDetailSheet({
  item,
  onClose,
  statusTone,
  renderStatusLabel,
  renderSourceLabel,
  renderTargetText,
  renderActionLabel,
}: ActivityLogDetailSheetProps) {
  const { locale, t, tErrorCode } = useI18n()

  const formatStepLabel = (act: ActivityActionSnapshot): string => {
    const target = act.target_name?.trim() || ""

    if (act.type === "delay") {
      if (act.value_label) return `${renderActionLabel("delay")} ${act.value_label}`
      const sec = Number(act.value)
      if (Number.isFinite(sec) && sec > 0) {
        return `${renderActionLabel("delay")} ${formatDurationMs(sec * 1000, locale)}`
      }
      return renderActionLabel("delay")
    }

    if (act.type === "wait_for_condition") {
      return target
        ? `${renderActionLabel("wait_for_condition")} · ${target}`
        : renderActionLabel("wait_for_condition")
    }

    if (act.type === "run_scene") {
      return target
        ? `${renderActionLabel("run_scene")} · ${target}`
        : renderActionLabel("run_scene")
    }

    if (act.type === "device_control" || act.type === "iopoint_write") {
      const name = target || renderActionLabel(act.type)
      if (act.value_label) return `${name}: ${act.value_label}`
      const boolVal = parseBoolish(act.value)
      if (boolVal !== null) {
        return `${boolVal ? t.system.logs.turnOn : t.system.logs.turnOff} ${name}`
      }
      if (act.value !== undefined && act.value !== null && String(act.value) !== "") {
        return `${t.system.logs.setValue} ${name} = ${String(act.value)}`
      }
      return name
    }

    return target || renderActionLabel(act.type)
  }

  const buildStepSummary = (actions: ActivityActionSnapshot[]): string => {
    const order = ["success", "failed", "stopped", "skipped"] as const
    const counts: Record<string, number> = {}
    for (const a of actions) {
      counts[a.status] = (counts[a.status] ?? 0) + 1
    }
    return order
      .filter((k) => (counts[k] ?? 0) > 0)
      .map((k) => `${counts[k]} ${renderStatusLabel(k).toLowerCase()}`)
      .join(" · ")
  }

  const formatConditionLabel = (cond: ActivityConditionSnapshot): string => {
    if (cond.target_name) return cond.target_name
    if (cond.type === "schedule") {
      const spec =
        cond.expected_value && typeof cond.expected_value === "object"
          ? (cond.expected_value as { mode?: string; time?: string; interval_sec?: number; at?: string })
          : undefined
      if (spec?.mode === "cron" && spec.time) {
        return `${t.automations.rules.conditionTypes.schedule}: ${spec.time}`
      }
      if (spec?.mode === "interval" && spec.interval_sec) {
        return `${t.automations.rules.conditionTypes.schedule}: ${formatDurationMs(spec.interval_sec * 1000, locale)}`
      }
      if (spec?.mode === "once" && spec.at) {
        return `${t.automations.rules.conditionTypes.schedule}: ${formatDateTimeFull(spec.at, locale)}`
      }
      return t.automations.rules.conditionTypes.schedule
    }
    if (cond.start_time && cond.end_time) {
      const range = `${cond.start_time} - ${cond.end_time}`
      if (cond.days && cond.days.length > 0 && cond.days.length < 7) {
        const daysStr = cond.days
          .map((d) => t.automations.rules.weekdays[String(d) as "1"] ?? String(d))
          .join(", ")
        return `${range} (${daysStr})`
      }
      return range
    }
    return cond.type
  }

  const topErrorText =
    item && (item.error_code || item.error_message)
      ? tErrorCode(item.error_code, item.error_message)
      : ""

  const failedSteps = (item?.details?.actions ?? []).filter(
    (a) => a.status === "failed" && (a.error_code || a.error_message)
  )
  const isDuplicateStepError =
    Boolean(topErrorText) &&
    failedSteps.length > 0 &&
    failedSteps.every((a) => {
      if (item?.error_code && a.error_code) {
        return a.error_code === item.error_code
      }
      return tErrorCode(a.error_code, a.error_message) === topErrorText
    })

  const showDistinctAction =
    item !== null &&
    Boolean(item.target_name) &&
    item.target_name !== item.source_name

  return (
    <ResponsiveSheet
      open={item !== null}
      onClose={onClose}
      title={t.system.logs.detailTitle}
      size="md"
    >
      {item && (
        <div className="flex flex-col gap-4 text-sm">
          {/* Header summary */}
          <div className="flex items-center justify-between gap-2">
            <div className="flex min-w-0 items-center gap-2">
              <Badge variant="outline" className="shrink-0 text-xs font-medium">
                {renderSourceLabel(item.source_type)}
              </Badge>
              <span className="truncate text-sm font-semibold">{item.source_name}</span>
            </div>
            <StatusBadge
              tone={statusTone(item.status)}
              label={renderStatusLabel(item.status)}
            />
          </div>

          {/* Metadata box */}
          <DetailList>
            <DetailRow
              label={t.system.logs.time}
              value={formatDateTimeFull(item.created_at, locale)}
              valueClassName="tabular-nums"
            />
            <DetailRow
              label={t.system.logs.duration}
              value={formatDurationMs(item.duration_ms, locale, true)}
              valueClassName="tabular-nums"
            />
            {showDistinctAction && (
              <DetailRow
                label={t.system.logs.action}
                value={renderTargetText(item)}
              />
            )}
          </DetailList>

          {topErrorText && !isDuplicateStepError && (
            <div className="flex flex-col gap-1 rounded-lg border border-destructive/30 bg-destructive/5 px-3.5 py-2.5">
              <span className="text-xs font-medium text-destructive">
                {t.system.logs.reason}
              </span>
              <p className="text-sm break-words whitespace-pre-wrap">{topErrorText}</p>
            </div>
          )}

          {item.details?.conditions && item.details.conditions.length > 0 && (
            <div className="flex flex-col gap-2">
              <span className="text-xs font-medium text-muted-foreground">
                {t.system.logs.conditionsTitle} ({item.details.conditions.length})
              </span>
              <div className="divide-y rounded-lg border">
                {item.details.conditions.map((cond, idx) => (
                  <div
                    key={`${cond.type}-${idx}`}
                    className="flex items-center justify-between gap-2 px-3 py-2"
                  >
                    <span className="min-w-0 truncate text-sm">
                      {formatConditionLabel(cond)}
                      {cond.actual_label ? ` (${cond.actual_label})` : ""}
                    </span>
                    <StatusBadge
                      tone={cond.met ? "success" : "neutral"}
                      label={cond.met ? t.system.logs.conditionMet : t.system.logs.conditionNotMet}
                    />
                  </div>
                ))}
              </div>
            </div>
          )}

          {item.details?.actions && item.details.actions.length > 0 && (
            <div className="flex flex-col gap-2">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-medium text-muted-foreground">
                  {t.system.logs.actionsTitle} ({item.details.actions.length})
                </span>
                <span className="text-xs text-muted-foreground">
                  {buildStepSummary(item.details.actions)}
                </span>
              </div>
              <div className="max-h-[45vh] divide-y overflow-y-auto rounded-lg border">
                {item.details.actions.map((act, idx) => (
                  <div
                    key={`${act.type}-${idx}`}
                    className={`flex flex-col gap-1 px-3 py-2 ${
                      act.status === "skipped" ? "opacity-60" : ""
                    }`}
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex min-w-0 items-center gap-2">
                        <span className="w-5 shrink-0 text-right text-xs text-muted-foreground tabular-nums">
                          {idx + 1}
                        </span>
                        {stepIcon(act.type)}
                        <span className="min-w-0 truncate text-sm font-medium">
                          {formatStepLabel(act)}
                        </span>
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        {typeof act.duration_ms === "number" && (
                          <span className="text-xs text-muted-foreground tabular-nums">
                            {formatDurationMs(act.duration_ms, locale, true)}
                          </span>
                        )}
                        <StatusBadge
                          tone={statusTone(act.status)}
                          label={renderStatusLabel(act.status)}
                        />
                      </div>
                    </div>
                    {(act.error_code || act.error_message) && (
                      <span className="pl-7 text-xs text-destructive">
                        {tErrorCode(act.error_code, act.error_message)}
                      </span>
                    )}
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}
    </ResponsiveSheet>
  )
}
