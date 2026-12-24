import type { StatusTone } from "@/shared/components/status-badge"
import { getIOPointDisplayInfo } from "@/shared/lib/io-point-display"
import type {
  ActionItem,
  AutomationTriggerItem,
  ConditionItem,
  NamedRef,
  SceneItem,
  SceneRunState,
  SceneStepState,
} from "../types"

export interface SceneStatusEventPayload {
  scene_id?: string
  status?: string
  current_step?: number
  total_steps?: number
  remaining_sec?: number
  error?: string
  steps?: SceneStepState[]
  started_at?: string
  finished_at?: string
  duration_ms?: number
}

export function applySceneStatusEvent(
  scene: SceneItem,
  payload: SceneStatusEventPayload | null | undefined
): SceneItem {
  if (!payload?.scene_id || payload.scene_id !== scene.id) {
    return scene
  }

  const nextStep =
    typeof payload.current_step === "number" ? payload.current_step : scene.current_step
  const totalSteps =
    typeof payload.total_steps === "number" ? payload.total_steps : scene.actions.length
  const nextSteps = payload.steps ?? scene.last_run?.steps

  switch (payload.status) {
    case "started":
    case "step":
    case "resumed":
    case "checking_controllers": {
      const runStatus = payload.status === "checking_controllers" ? "checking_controllers" : "running"
      const nextRun: SceneRunState = {
        status: runStatus,
        current_step: nextStep,
        total_steps: totalSteps,
        remaining_sec: payload.remaining_sec,
        started_at: payload.started_at ?? scene.last_run?.started_at,
        steps: nextSteps,
      }
      return {
        ...scene,
        is_running: true,
        is_paused: false,
        current_step: nextStep,
        remaining_sec: payload.remaining_sec,
        last_run: nextRun,
      }
    }
    case "paused": {
      const nextRun: SceneRunState = {
        status: "paused",
        current_step: nextStep,
        total_steps: totalSteps,
        remaining_sec: payload.remaining_sec,
        started_at: payload.started_at ?? scene.last_run?.started_at,
        steps: nextSteps,
      }
      return {
        ...scene,
        is_running: true,
        is_paused: true,
        current_step: nextStep,
        remaining_sec: payload.remaining_sec,
        last_run: nextRun,
      }
    }
    case "completed":
    case "stopped":
    case "error": {
      const nextRun: SceneRunState = {
        status: payload.status,
        current_step: nextStep,
        total_steps: totalSteps,
        started_at: payload.started_at ?? scene.last_run?.started_at,
        finished_at: payload.finished_at ?? new Date().toISOString(),
        duration_ms: payload.duration_ms,
        error: payload.error,
        steps: nextSteps,
      }
      return {
        ...scene,
        is_running: false,
        is_paused: false,
        current_step: 0,
        remaining_sec: undefined,
        last_run: nextRun,
      }
    }
    case "reset":
      return {
        ...scene,
        is_running: false,
        is_paused: false,
        current_step: 0,
        remaining_sec: undefined,
        last_run: null,
      }
    default:
      return scene
  }
}

export function countTextSize(count: number): string {
  if (count >= 1000) return "text-xs"
  if (count >= 100) return "text-sm"
  return "text-base"
}

export function formatDeviceLabel(
  device?: { name: string },
  target?: { name: string },
  fallback?: string,
  pointId?: string
): string {
  const devName = device?.name?.trim() || ""
  const ptName = target?.name?.trim() || ""
  if (
    pointId?.trim() &&
    devName &&
    ptName &&
    devName.toLowerCase() !== ptName.toLowerCase()
  ) {
    return `${devName} · ${ptName}`
  }
  return devName || ptName || fallback || "Device"
}

export function formatCountdownSec(sec: number): string {
  const total = Math.max(0, Math.round(sec))
  if (total < 60) return `${total}s`
  const pad = (n: number) => String(n).padStart(2, "0")
  const hours = Math.floor(total / 3600)
  const mins = Math.floor((total % 3600) / 60)
  const secs = total % 60
  if (hours > 0) return `${hours}:${pad(mins)}:${pad(secs)}`
  return `${pad(mins)}:${pad(secs)}`
}

export function formatDurationHuman(
  sec: number | undefined,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): string {
  const s = t.automations.scenes.actionSummary
  const raw = Math.max(0, Math.round((sec ?? 0) * 1000) / 1000)
  if (raw < 60) return `${raw} ${s.sec}`
  const totalSec = Math.round(raw)
  const hours = Math.floor(totalSec / 3600)
  const mins = Math.floor((totalSec % 3600) / 60)
  const secs = totalSec % 60
  const parts: string[] = []
  if (hours > 0) parts.push(`${hours} ${s.hour}`)
  if (mins > 0) parts.push(`${mins} ${s.min}`)
  if (secs > 0) parts.push(`${secs} ${s.sec}`)
  return parts.join(" ")
}

function parseBoolValue(val: unknown): boolean | null {
  if (typeof val === "boolean") return val
  if (val === "true") return true
  if (val === "false") return false
  return null
}

function resolveTargetDisplayInfo(
  value: unknown,
  target: NamedRef | undefined,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
) {
  if (!target || !(target.role || target.data_type || target.config || target.unit)) {
    return null
  }
  return getIOPointDisplayInfo(
    {
      role: target.role,
      data_type: target.data_type,
      unit: target.unit,
      config: target.config,
      value,
    },
    {
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.automations.rules.onLabel,
      alarmInactive: t.automations.rules.offLabel,
    }
  )
}

export function formatActionSummary(
  a: ActionItem,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): string {
  const s = t.automations.scenes.actionSummary
  if (a.type === "delay") {
    return s.wait.replace("{{duration}}", formatDurationHuman(a.duration_sec, t))
  }
  if (a.type === "wait_for_condition") {
    if (a.duration_sec && a.duration_sec > 0) {
      return s.waitConditionTimeout.replace(
        "{{duration}}",
        formatDurationHuman(a.duration_sec, t)
      )
    }
    return s.waitCondition
  }
  if (a.type === "run_scene") {
    return s.runScene.replace("{{name}}", a.scene?.name || a.target_id || "Scene")
  }
  if (a.type === "stop_scene") {
    const stopLabel = t.automations?.workflows?.stepTypes?.stop_scene ?? "Stop scene"
    return `${stopLabel}: ${a.scene?.name || a.target_id || "Scene"}`
  }
  const target =
    a.type === "device_control"
      ? formatDeviceLabel(a.device, a.target, a.target_id, a.point_id)
      : a.target?.name || a.target_id || "IO"
  const info = resolveTargetDisplayInfo(a.value, a.target, t)
  if (a.target?.role === "switch_control" || (!a.target?.role && parseBoolValue(a.value) !== null)) {
    const isOn = info ? info.isSwitchOn : parseBoolValue(a.value) === true
    return isOn ? s.turnOn.replace("{{target}}", target) : s.turnOff.replace("{{target}}", target)
  }
  const displayVal =
    info && info.hasValue && info.display !== "-" ? info.display : String(a.value ?? "")
  return s.setValue
    .replace("{{target}}", target)
    .replace("{{value}}", displayVal)
}

const CONDITION_OP_SYMBOL: Record<NonNullable<ConditionItem["operator"]>, string> = {
  eq: "=",
  neq: "≠",
  gt: ">",
  gte: "≥",
  lt: "<",
  lte: "≤",
  changed: "changed",
}

function formatWeekdayList(
  days: number[] | undefined,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): string {
  if (!days || days.length === 0 || days.length === 7) return ""
  const map = t.automations?.rules?.weekdays
  if (!map) return ""
  return days.map((d) => map[String(d)] ?? String(d)).join(", ")
}

export function formatConditionSummary(
  c: ConditionItem,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any,
  triggers?: AutomationTriggerItem[]
): string {
  if (c.type === "trigger") {
    const idx = triggers?.findIndex((tr) => tr.id === c.target_id) ?? -1
    const matched = idx >= 0 ? triggers?.[idx] : undefined
    const fallbackName =
      idx >= 0
        ? (t.automations?.workflows?.triggerDefaultName ?? "Trigger {{n}}").replace(
            "{{n}}",
            String(idx + 1)
          )
        : c.target?.name || c.target_id || ""
    const trigName = matched?.name?.trim() || fallbackName
    const prefix = t.automations?.rules?.conditionTypes?.trigger ?? "Triggered by"
    return trigName ? `${prefix}: ${trigName}` : prefix
  }
  if (c.type === "schedule") {
    const spec = (c.schedule ??
      (c.value && typeof c.value === "object" ? c.value : undefined)) as
      | { mode?: string; time?: string; days?: number[]; interval_sec?: number; at?: string }
      | undefined
    if (!spec?.mode) return t.automations?.rules?.conditionTypes?.schedule ?? "Schedule"
    if (spec.mode === "cron") {
      const daysText = formatWeekdayList(spec.days, t)
      return daysText ? `${spec.time ?? "00:00"} (${daysText})` : (spec.time ?? "00:00")
    }
    if (spec.mode === "interval") {
      const sec = spec.interval_sec ?? 0
      const everyPrefix = t.automations?.rules?.everyIntervalPrefix ?? "Every"
      return sec > 0 ? `${everyPrefix} ${formatDurationHuman(sec, t)}` : everyPrefix
    }
    if (spec.mode === "once") {
      if (spec.at) {
        const d = new Date(spec.at)
        if (!Number.isNaN(d.getTime())) {
          return `${d.toLocaleDateString()} ${d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`
        }
      }
      return spec.time ?? t.automations?.rules?.scheduleModes?.once ?? "Once"
    }
  }
  if (c.type === "time_range") {
    const range = `${c.start_time ?? "00:00"}–${c.end_time ?? "23:59"}`
    const daysText = formatWeekdayList(c.days, t)
    return daysText ? `${range} (${daysText})` : range
  }
  const name =
    c.type === "device"
      ? formatDeviceLabel(c.device, c.target, c.target_id, c.point_id)
      : c.target?.name || c.target_id || "IO"
  if (c.operator === "changed") {
    return `${name} ${t.automations.rules.conditionChanged}`
  }
  const op = CONDITION_OP_SYMBOL[c.operator ?? "eq"] ?? "="
  const info = resolveTargetDisplayInfo(c.value, c.target, t)
  if (c.target?.role === "switch_control" || (!c.target?.role && parseBoolValue(c.value) !== null)) {
    const boolLabel =
      info && info.hasValue && info.display !== "-"
        ? info.display
        : parseBoolValue(c.value)
          ? t.automations.rules.onLabel
          : t.automations.rules.offLabel
    if (!c.operator || c.operator === "eq") {
      return `${name}: ${boolLabel}`
    }
    return `${name} ${op} ${boolLabel}`
  }
  const displayVal =
    info && info.hasValue && info.display !== "-" ? info.display : String(c.value ?? "")
  return `${name} ${op} ${displayVal}`.trim()
}

export interface SceneDisplayStatus {
  status: "running" | "checking_controllers" | "paused" | "completed" | "stopped" | "error" | "never_run"
  tone: StatusTone
  label: string
  pulse: boolean
}

export function getSceneDisplayStatus(
  scene: SceneItem,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): SceneDisplayStatus {
  const s = t.automations.scenes
  if (scene.is_paused) {
    return {
      status: "paused",
      tone: "warning",
      label: s.paused,
      pulse: false,
    }
  }
  if (scene.is_running) {
    if (scene.last_run?.status === "checking_controllers") {
      return {
        status: "checking_controllers",
        tone: "warning",
        label: s.checkingControllers,
        pulse: true,
      }
    }
    return {
      status: "running",
      tone: "success",
      label: s.running,
      pulse: true,
    }
  }

  switch (scene.last_run?.status) {
    case "completed":
      return { status: "completed", tone: "success", label: s.completed, pulse: false }
    case "stopped":
      return { status: "stopped", tone: "warning", label: s.stopped, pulse: false }
    case "error":
      return { status: "error", tone: "danger", label: s.error, pulse: false }
    default:
      return { status: "never_run", tone: "neutral", label: s.neverRun, pulse: false }
  }
}

export function formatRelativeTime(
  iso: string | undefined,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): string {
  if (!iso) return ""
  const ms = Date.parse(iso)
  if (Number.isNaN(ms)) return ""
  const diffSec = Math.max(0, Math.floor((Date.now() - ms) / 1000))
  const ta = t.automations.scenes.timeAgo
  if (diffSec < 60) return ta.justNow
  const mins = Math.floor(diffSec / 60)
  if (mins < 60) return ta.minutesAgo.replace("{{count}}", String(mins))
  const hours = Math.floor(mins / 60)
  if (hours < 24) return ta.hoursAgo.replace("{{count}}", String(hours))
  const days = Math.floor(hours / 24)
  return ta.daysAgo.replace("{{count}}", String(days))
}

const UUID_RE = /[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}/gi

export function formatStepError(
  step: SceneStepState,
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  t: any
): { title: string; detail: string } {
  const errDict = t.automations.scenes.errors as Record<string, string>
  const code = step.error_code || "execute_failed"
  const title = errDict[code] ?? errDict.execute_failed
  const raw = (step.error_message || "")
    .replace(UUID_RE, "")
    .replace(/\s{2,}/g, " ")
    .trim()
  const detail = step.target_name && raw && !raw.includes(step.target_name)
    ? `${step.target_name}: ${raw}`
    : raw || step.target_name || ""
  return { title, detail }
}
