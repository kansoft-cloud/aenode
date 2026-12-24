import * as React from "react"
import { Pencil, Send, SlidersHorizontal, Zap } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Separator } from "@/components/ui/separator"
import { Slider } from "@/components/ui/slider"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  getIOAlarmSeverityStyle,
  getIOPointDisplayInfo,
  getIOStatusColorStyle,
  parseIOValue,
  type ButtonConfig,
  type IODataType,
  type IOValueLabels,
  type LevelConfig,
} from "@/shared/lib/io-point-display"
import { useLivePoint } from "@/shared/lib/realtime-store"
import type { PointRef } from "../types"

export function useMinLoading(loading: boolean, minDurationMs = 200): boolean {
  const [holding, setHolding] = React.useState(false)
  const startedAtRef = React.useRef<number | null>(null)

  if (loading && !holding) {
    setHolding(true)
  }

  React.useEffect(() => {
    if (loading) {
      startedAtRef.current = Date.now()
      return
    }
    if (!holding) return
    const elapsed = startedAtRef.current ? Date.now() - startedAtRef.current : 0
    const remaining = Math.max(0, minDurationMs - elapsed)
    const timer = window.setTimeout(() => {
      startedAtRef.current = null
      setHolding(false)
    }, remaining)
    return () => window.clearTimeout(timer)
  }, [loading, holding, minDurationMs])

  return loading || holding
}

export function SmoothLoadingIcon({
  icon: Icon,
  loading,
  minDurationMs = 200,
  className = "size-4",
}: {
  icon: React.ComponentType<{ className?: string }>
  loading: boolean
  minDurationMs?: number
  className?: string
}) {
  const showSpinner = useMinLoading(loading, minDurationMs)

  return (
    <span className="relative inline-flex items-center justify-center">
      <Icon
        className={cn(
          className,
          "transition-all duration-200 ease-out",
          showSpinner ? "scale-75 opacity-0" : "scale-100 opacity-100"
        )}
      />
      <Spinner
        className={cn(
          className,
          "pointer-events-none absolute transition-all duration-200 ease-out",
          showSpinner ? "scale-100 opacity-100" : "scale-75 opacity-0"
        )}
      />
    </span>
  )
}

export function useOperationValueLabels(): IOValueLabels {
  const { t } = useI18n()
  return React.useMemo(
    () => ({
      on: t.operations.control.turnOn,
      off: t.operations.control.turnOff,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )
}

export function useLiveOperationPoint(pt: PointRef): PointRef {
  const live = useLivePoint(pt.id)
  return React.useMemo(
    () => (live !== undefined ? { ...pt, value: live.value } : pt),
    [live, pt]
  )
}

export function PointReadonlyValue({
  pt,
  valueLabels,
  size = "sm",
  className,
}: {
  pt: PointRef
  valueLabels: IOValueLabels
  size?: "sm" | "lg"
  className?: string
}) {
  const effectivePt = useLiveOperationPoint(pt)
  const info = getIOPointDisplayInfo(effectivePt, valueLabels)

  if (pt.role === "alarm" && info.hasValue) {
    return (
      <span
        title={info.display}
        className={cn(
          "min-w-0 truncate font-bold",
          size === "lg" ? "text-xl tracking-tight" : "text-base",
          info.isAlarmActive
            ? getIOAlarmSeverityStyle(info.alarmSeverity).text
            : "text-muted-foreground",
          className
        )}
      >
        {info.display}
      </span>
    )
  }

  if (pt.role === "status" && info.hasValue) {
    const statusStyle = getIOStatusColorStyle(info.statusColor)
    return (
      <span
        title={info.display}
        className={cn(
          "min-w-0 truncate font-bold",
          size === "lg" ? "text-xl tracking-tight" : "text-base",
          statusStyle.text,
          className
        )}
      >
        {info.display}
      </span>
    )
  }

  if (pt.role === "sensor") {
    return (
      <span
        title={info.display}
        className={cn(
          "min-w-0 truncate font-bold tabular-nums text-(--sensor)",
          size === "lg" ? "text-xl tracking-tight" : "text-lg",
          className
        )}
      >
        {info.display}
      </span>
    )
  }

  return (
    <span
      title={info.display}
      className={cn(
        "min-w-0 truncate font-bold tabular-nums",
        size === "lg" ? "text-xl tracking-tight" : "text-base",
        className
      )}
    >
      {info.display}
    </span>
  )
}

function ButtonPointControl({
  config,
  disabled,
  busy,
  compact = false,
  pressLabel,
  cooldownMessage,
  onTrigger,
}: {
  config: ButtonConfig
  disabled: boolean
  busy: boolean
  compact?: boolean
  pressLabel: string
  cooldownMessage: string
  onTrigger: (startCooldown: () => void) => void
}) {
  const [cooldownLeft, setCooldownLeft] = React.useState(0)

  React.useEffect(() => {
    if (cooldownLeft <= 0) return
    const timer = window.setInterval(() => {
      setCooldownLeft((prev) => (prev > 1 ? prev - 1 : 0))
    }, 1000)
    return () => window.clearInterval(timer)
  }, [cooldownLeft])

  const startCooldown = () => {
    if (config.cooldownSec > 0) {
      setCooldownLeft(config.cooldownSec)
    }
  }

  const handleClick = () => {
    if (cooldownLeft > 0) {
      toast.info(cooldownMessage.replace("{{sec}}", String(cooldownLeft)))
      return
    }
    onTrigger(startCooldown)
  }

  if (compact) {
    return (
      <Button
        type="button"
        size="icon-sm"
        variant="outline"
        disabled={disabled || busy}
        aria-label={pressLabel}
        title={cooldownLeft > 0 ? `${pressLabel} (${cooldownLeft}s)` : pressLabel}
        onClick={handleClick}
      >
        {busy ? (
          <Spinner />
        ) : cooldownLeft > 0 ? (
          <span className="text-xs font-semibold tabular-nums">{cooldownLeft}s</span>
        ) : (
          <Zap />
        )}
      </Button>
    )
  }

  return (
    <Button
      type="button"
      size="sm"
      variant="outline"
      disabled={disabled || busy}
      onClick={handleClick}
    >
      {busy ? <Spinner data-icon="inline-start" /> : <Zap data-icon="inline-start" />}
      <span>{cooldownLeft > 0 ? `${pressLabel} (${cooldownLeft}s)` : pressLabel}</span>
    </Button>
  )
}

function LevelPointControl({
  config,
  unit,
  disabled,
  busy,
  placeholder,
  onCommit,
  onInputSubmit,
}: {
  config: LevelConfig
  unit?: string
  disabled: boolean
  busy: boolean
  placeholder: string
  onCommit: (value: number) => Promise<boolean | void>
  onInputSubmit?: () => void
}) {
  const { min, max, step, current } = config
  const [draggingValue, setDraggingValue] = React.useState<number | null>(null)
  const [pendingValue, setPendingValue] = React.useState<number | null>(null)
  const shownValue = draggingValue ?? pendingValue ?? current
  const [inputVal, setInputVal] = React.useState(() =>
    shownValue !== null ? String(shownValue) : ""
  )
  const inputFocusedRef = React.useRef(false)

  React.useEffect(() => {
    if (!inputFocusedRef.current) {
      setInputVal(shownValue !== null ? String(shownValue) : "")
    }
  }, [shownValue])

  const sliderValue = Math.min(max, Math.max(min, shownValue ?? min))

  const commitValue = (val: number) => {
    setDraggingValue(null)
    setPendingValue(val)
    void onCommit(val).finally(() => setPendingValue(null))
  }

  const submitInput = () => {
    if (!inputVal.trim()) return
    const parsed = Number(inputVal)
    if (!Number.isFinite(parsed)) return
    const clamped = Math.min(max, Math.max(min, parsed))
    setInputVal(String(clamped))
    commitValue(clamped)
    onInputSubmit?.()
  }

  return (
    <div className="flex w-full flex-col gap-3">
      <div className="flex min-w-0 flex-col gap-2">
        <div className="flex min-w-0 items-baseline gap-1">
          <span className="truncate text-2xl leading-none font-bold tracking-tight text-foreground tabular-nums">
            {shownValue !== null ? shownValue : "-"}
          </span>
          {shownValue !== null && unit && (
            <span className="shrink-0 text-sm font-medium text-muted-foreground">
              {unit}
            </span>
          )}
        </div>
        <Slider
          min={min}
          max={max}
          step={step}
          value={[sliderValue]}
          disabled={disabled || busy}
          onValueChange={([v]) => setDraggingValue(v)}
          onValueCommit={([v]) => commitValue(v)}
          className="w-full"
        />
      </div>
      <Separator />
      <form
        className="flex items-center gap-1.5"
        onSubmit={(e) => {
          e.preventDefault()
          submitInput()
        }}
      >
        <Input
          type="number"
          min={min}
          max={max}
          step={step}
          value={inputVal}
          disabled={disabled || busy}
          onFocus={() => {
            inputFocusedRef.current = true
          }}
          onBlur={() => {
            inputFocusedRef.current = false
          }}
          onChange={(e) => setInputVal(e.target.value)}
          placeholder={placeholder}
          className="h-8 flex-1 text-xs tabular-nums"
        />
        <Button type="submit" size="icon-sm" disabled={disabled || busy}>
          <Send />
        </Button>
      </form>
    </div>
  )
}

export function PointControlWidget({
  pt,
  disabled,
  writing,
  compact = false,
  valueLabels,
  onWrite,
  onConfirmButton,
}: {
  pt: PointRef
  disabled: boolean
  writing: boolean
  compact?: boolean
  valueLabels: IOValueLabels
  onWrite: (pt: PointRef, nextValue: unknown) => Promise<boolean | void>
  onConfirmButton: (pt: PointRef, value: unknown, onSent: () => void) => void
}) {
  const { t } = useI18n()
  const effectivePt = useLiveOperationPoint(pt)
  const dataType = (effectivePt.data_type || "boolean") as IODataType
  const info = getIOPointDisplayInfo(effectivePt, valueLabels)
  const [draftOverride, setDraftOverride] = React.useState<string | null>(null)
  const [popoverOpen, setPopoverOpen] = React.useState(false)

  const stop = (e: React.SyntheticEvent) => e.stopPropagation()

  if (effectivePt.role === "switch_control") {
    return (
      <div className="flex shrink-0 items-center" onClick={stop}>
        <Switch
          checked={info.isSwitchOn}
          disabled={disabled || writing}
          aria-label={effectivePt.name}
          onCheckedChange={(checked) => {
            const nextRaw = checked ? info.switchOnRaw : info.switchOffRaw
            void onWrite(effectivePt, parseIOValue(nextRaw, dataType))
          }}
        />
      </div>
    )
  }

  if (effectivePt.role === "select_control" && info.selectOptions.length > 0) {
    const currentRaw = effectivePt.value !== undefined && effectivePt.value !== null
      ? String(effectivePt.value)
      : ""
    return (
      <div className={compact ? "w-28 min-w-0 shrink" : "w-full"} onClick={stop}>
        <Select
          value={currentRaw}
          disabled={disabled || writing}
          onValueChange={(v) => {
            if (v != null) {
              void onWrite(effectivePt, parseIOValue(v, dataType))
            }
          }}
        >
          <SelectTrigger
            size={compact ? "sm" : "default"}
            className={
              compact
                ? "w-full min-w-0 [&_[data-slot=select-value]]:block [&_[data-slot=select-value]]:min-w-0 [&_[data-slot=select-value]]:truncate"
                : "w-full"
            }
          >
            <SelectValue placeholder={t.system.controllers.io.value} />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              {info.selectOptions.map((opt) => (
                <SelectItem key={opt.value} value={opt.value}>
                  {opt.label || opt.value}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>
    )
  }

  if (effectivePt.role === "level_control") {
    if (compact) {
      const levelDisplay =
        info.levelConfig.current !== null
          ? `${info.levelConfig.current}${effectivePt.unit ? ` ${effectivePt.unit}` : ""}`
          : "--"
      return (
        <div className="shrink-0" onClick={stop}>
          <Popover open={popoverOpen} onOpenChange={setPopoverOpen}>
            <PopoverTrigger asChild>
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={disabled || writing}
                aria-label={effectivePt.name}
                className="max-w-[116px] tabular-nums"
              >
                <span className="truncate">{disabled ? "--" : levelDisplay}</span>
                <SlidersHorizontal data-icon="inline-end" />
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" className="w-64 p-3" onClick={stop}>
              <LevelPointControl
                config={info.levelConfig}
                unit={effectivePt.unit}
                disabled={disabled}
                busy={writing}
                placeholder={t.system.controllers.io.value}
                onCommit={(val) =>
                  onWrite(effectivePt, dataType === "integer" ? Math.round(val) : val)
                }
                onInputSubmit={() => setPopoverOpen(false)}
              />
            </PopoverContent>
          </Popover>
        </div>
      )
    }

    return (
      <div className="w-full" onClick={stop}>
        <LevelPointControl
          config={info.levelConfig}
          unit={effectivePt.unit}
          disabled={disabled}
          busy={writing}
          placeholder={t.system.controllers.io.value}
          onCommit={(val) =>
            onWrite(effectivePt, dataType === "integer" ? Math.round(val) : val)
          }
        />
      </div>
    )
  }

  if (effectivePt.role === "button_control") {
    return (
      <div className="flex shrink-0 items-center justify-end" onClick={stop}>
        <ButtonPointControl
          config={info.buttonConfig}
          disabled={disabled}
          busy={writing}
          compact={compact}
          pressLabel={t.system.controllers.io.press}
          cooldownMessage={t.system.controllers.io.pressCooldown}
          onTrigger={(startCooldown) => {
            const val = parseIOValue(info.buttonConfig.actionRaw, dataType)
            if (info.buttonConfig.confirmBeforeSend) {
              onConfirmButton(effectivePt, val, startCooldown)
            } else {
              void onWrite(effectivePt, val).then((ok) => {
                if (ok !== false) startCooldown()
              })
            }
          }}
        />
      </div>
    )
  }

  const inputValue =
    draftOverride ??
    (effectivePt.value !== undefined && effectivePt.value !== null
      ? String(effectivePt.value)
      : "")

  if (compact) {
    return (
      <div className="shrink-0" onClick={stop}>
        <Popover open={popoverOpen} onOpenChange={setPopoverOpen}>
          <PopoverTrigger asChild>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={disabled || writing}
              aria-label={effectivePt.name}
              className="max-w-[116px] tabular-nums"
            >
              <span className="truncate">{inputValue || "--"}</span>
              <Pencil data-icon="inline-end" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" className="w-44 p-2.5" onClick={stop}>
            <form
              className="flex items-center gap-1.5"
              onSubmit={(e) => {
                e.preventDefault()
                if (disabled || writing) return
                const parsed = parseIOValue(inputValue, dataType)
                setDraftOverride(null)
                setPopoverOpen(false)
                void onWrite(effectivePt, parsed)
              }}
            >
              <Input
                value={inputValue}
                disabled={disabled || writing}
                onChange={(e) => setDraftOverride(e.target.value)}
                placeholder={t.system.controllers.io.value}
                className="h-8 flex-1 text-xs tabular-nums"
                autoFocus
              />
              <Button type="submit" size="icon-sm" disabled={disabled || writing}>
                <Send />
              </Button>
            </form>
          </PopoverContent>
        </Popover>
      </div>
    )
  }

  return (
    <form
      className="flex items-center gap-1.5"
      onClick={stop}
      onSubmit={(e) => {
        e.preventDefault()
        if (disabled || writing) return
        const parsed = parseIOValue(inputValue, dataType)
        setDraftOverride(null)
        void onWrite(effectivePt, parsed)
      }}
    >
      <Input
        value={inputValue}
        disabled={disabled || writing}
        onChange={(e) => setDraftOverride(e.target.value)}
        placeholder={t.system.controllers.io.value}
        className="h-8 w-20 tabular-nums"
      />
      <Button type="submit" size="icon-sm" disabled={disabled || writing}>
        <Send />
      </Button>
    </form>
  )
}
