import * as React from "react"
import { Cable, FlaskConical, GripVertical, Pencil, Send, Trash2, Zap } from "lucide-react"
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
import { Slider } from "@/components/ui/slider"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { IO_ROLE_ICON, useIORoleLabel } from "@/shared/lib/io-role"
import { useLivePoint } from "@/shared/lib/realtime-store"
import {
  getIOPointDisplayInfo,
  parseIOValue,
  type ButtonConfig,
  type IODataType,
  type LevelConfig,
} from "@/shared/lib/io-point-display"
import type { IOPointItem, IOPointOrderItem } from "../types"

interface ControllerIOPointCardProps {
  pt: IOPointItem
  writing: boolean
  simulating?: boolean
  simulationMode?: boolean
  canOperate?: boolean
  writeValue: string
  onWriteValueChange: (val: string) => void
  onWrite: (pt: IOPointItem, value: unknown) => Promise<boolean | void>
  onSimulate?: (pt: IOPointItem, value: unknown) => Promise<boolean | void>
  onEdit?: (pt: IOPointItem) => void
  onDelete?: (id: string) => void
  onConfirmButton: (pt: IOPointItem, value: unknown, onSent: () => void) => void
}

export function ControllerIOPointCard({
  pt,
  writing,
  simulating = false,
  simulationMode = false,
  canOperate = true,
  writeValue,
  onWriteValueChange,
  onWrite,
  onSimulate,
  onEdit,
  onDelete,
  onConfirmButton,
}: ControllerIOPointCardProps) {
  const { t } = useI18n()
  const getRoleLabel = useIORoleLabel()
  const live = useLivePoint(pt.id)

  const effectivePt = React.useMemo<IOPointItem>(() => {
    if (!live) return pt
    return {
      ...pt,
      last_value: live.lastValue,
      value: live.value,
      last_seen_at: live.reportedAt ?? pt.last_seen_at,
    }
  }, [pt, live])

  const valueLabels = React.useMemo(
    () => ({
      on: t.automations.rules.onLabel,
      off: t.automations.rules.offLabel,
      alarmActive: t.system.controllers.io.defaultAlarmActive,
      alarmInactive: t.system.controllers.io.defaultAlarmInactive,
    }),
    [t]
  )

  const isWritable = effectivePt.access_mode === "read_write"
  const dataType = (effectivePt.data_type || "boolean") as IODataType
  const info = getIOPointDisplayInfo(effectivePt, valueLabels)
  const isSwitch = effectivePt.role === "switch_control"
  const isSelect = effectivePt.role === "select_control" && info.selectOptions.length > 0
  const isLevel = effectivePt.role === "level_control"
  const isButton = effectivePt.role === "button_control"
  const hideLeftValue = isWritable && (isSelect || isLevel || isButton)
  const RoleIcon = (effectivePt.role && IO_ROLE_ICON[effectivePt.role]) || Cable

  return (
    <div
      role={onEdit ? "button" : undefined}
      tabIndex={onEdit ? 0 : undefined}
      onClick={onEdit ? () => onEdit(effectivePt) : undefined}
      onKeyDown={
        onEdit
          ? (e) => {
              if (e.target === e.currentTarget && (e.key === "Enter" || e.key === " ")) {
                e.preventDefault()
                onEdit(effectivePt)
              }
            }
          : undefined
      }
      className={cn(
        "group/io flex flex-col justify-between gap-2.5 rounded-lg border border-border/60 bg-muted/40 p-3 transition-colors",
        onEdit && "cursor-pointer hover:border-primary/45 hover:bg-muted/65"
      )}
    >
      <div className="flex items-center justify-between gap-2">
        <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
          <RoleIcon className="size-4" />
        </div>

        <div className="min-w-0 flex-1 space-y-0.5">
          <p className="truncate text-sm font-medium">{effectivePt.name}</p>
          <p className="truncate text-xs text-muted-foreground">
            {getRoleLabel(effectivePt.role)}
          </p>
        </div>

        {(simulationMode || onDelete) && (
          <div
            className="flex shrink-0 items-center gap-1 transition-opacity sm:opacity-60 sm:group-hover/io:opacity-100"
            onClick={(e) => e.stopPropagation()}
          >
            {simulationMode && onSimulate && (
              <SimulateValuePopover
                pt={effectivePt}
                dataType={dataType}
                busy={simulating}
                onSimulate={onSimulate}
              />
            )}
            {onDelete && (
              <Button
                type="button"
                size="icon-sm"
                variant="destructive"
                aria-label={t.common.delete}
                onClick={() => onDelete(effectivePt.id)}
              >
                <Trash2 />
              </Button>
            )}
          </div>
        )}
      </div>

      <div className="flex items-center justify-between gap-2 border-t border-border/50 pt-2">
        {!hideLeftValue && (
          <span className="truncate text-xs font-semibold text-foreground">
            {info.display}
          </span>
        )}

        {isWritable && (
          <div
            className={
              isSelect || isLevel
                ? "flex w-full items-center gap-2"
                : "ml-auto flex shrink-0 items-center gap-1"
            }
            onClick={(e) => e.stopPropagation()}
          >
            {isSwitch ? (
              <>
                {writing && <Spinner className="size-3.5 text-muted-foreground" />}
                <Switch
                  checked={info.isSwitchOn}
                  disabled={!canOperate || writing}
                  aria-label={effectivePt.name}
                  onCheckedChange={(checked) => {
                    const nextRaw = checked ? info.switchOnRaw : info.switchOffRaw
                    void onWrite(effectivePt, parseIOValue(nextRaw, dataType))
                  }}
                />
              </>
            ) : isSelect ? (
              <Select
                value={effectivePt.last_value ?? ""}
                disabled={!canOperate || writing}
                onValueChange={(v) => {
                  if (v != null) {
                    void onWrite(effectivePt, parseIOValue(v, dataType))
                  }
                }}
              >
                <SelectTrigger className="w-full">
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
            ) : isLevel ? (
              <LevelControlRow
                config={info.levelConfig}
                unit={effectivePt.unit}
                busy={!canOperate || writing}
                placeholder={t.system.controllers.io.value}
                editLabel={t.common.edit}
                onCommit={(val) =>
                  void onWrite(effectivePt, dataType === "integer" ? Math.round(val) : val)
                }
              />
            ) : isButton ? (
              <ButtonControlRow
                config={info.buttonConfig}
                busy={!canOperate || writing}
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
            ) : (
              <>
                <Input
                  value={writeValue}
                  onChange={(e) => onWriteValueChange(e.target.value)}
                  placeholder={t.system.controllers.io.value}
                  disabled={!canOperate || writing}
                  className="h-7 w-20 px-2 text-xs"
                />
                <Button
                  type="button"
                  size="icon-xs"
                  disabled={!canOperate || writing}
                  onClick={() => void onWrite(effectivePt, parseIOValue(writeValue, dataType))}
                >
                  <Send />
                </Button>
              </>
            )}
          </div>
        )}
      </div>
    </div>
  )
}

function SimulateValuePopover({
  pt,
  dataType,
  busy,
  onSimulate,
}: {
  pt: IOPointItem
  dataType: IODataType
  busy: boolean
  onSimulate: (pt: IOPointItem, value: unknown) => Promise<boolean | void>
}) {
  const { t } = useI18n()
  const [open, setOpen] = React.useState(false)
  const [inputVal, setInputVal] = React.useState(() =>
    pt.last_value != null ? String(pt.last_value) : ""
  )

  const handleSubmit = async (val: unknown) => {
    const ok = await onSimulate(pt, val)
    if (ok !== false) setOpen(false)
  }

  return (
    <Popover
      open={open}
      onOpenChange={(next) => {
        setOpen(next)
        if (next) {
          setInputVal(pt.last_value != null ? String(pt.last_value) : "")
        }
      }}
    >
      <PopoverTrigger asChild>
        <Button
          type="button"
          size="icon-sm"
          variant="outline"
          aria-label={t.system.controllers.io.simulate}
          title={t.system.controllers.io.simulate}
        >
          {busy ? <Spinner className="size-3.5" /> : <FlaskConical />}
        </Button>
      </PopoverTrigger>
      <PopoverContent align="end" className="w-56 p-3">
        <div className="flex flex-col gap-2">
          <p className="text-xs font-medium">{t.system.controllers.io.simulate}</p>
          {dataType === "boolean" ? (
            <div className="grid grid-cols-2 gap-2">
              <Button
                type="button"
                size="sm"
                variant="outline"
                disabled={busy}
                onClick={() => void handleSubmit(false)}
              >
                {t.automations.rules.offLabel}
              </Button>
              <Button
                type="button"
                size="sm"
                disabled={busy}
                onClick={() => void handleSubmit(true)}
              >
                {t.automations.rules.onLabel}
              </Button>
            </div>
          ) : (
            <form
              className="flex items-center gap-1.5"
              onSubmit={(e) => {
                e.preventDefault()
                void handleSubmit(parseIOValue(inputVal, dataType))
              }}
            >
              <Input
                type={dataType === "integer" || dataType === "float" ? "number" : "text"}
                step={dataType === "float" ? "any" : dataType === "integer" ? "1" : undefined}
                value={inputVal}
                onChange={(e) => setInputVal(e.target.value)}
                placeholder={t.system.controllers.io.value}
                className="h-8 text-xs"
                autoFocus
              />
              <Button type="submit" size="sm" disabled={busy || !inputVal.trim()}>
                {busy ? <Spinner className="size-3.5" /> : <Send />}
              </Button>
            </form>
          )}
        </div>
      </PopoverContent>
    </Popover>
  )
}

interface ButtonControlRowProps {
  config: ButtonConfig
  busy: boolean
  pressLabel: string
  onTrigger: (startCooldown: () => void) => void
}

function ButtonControlRow({
  config,
  busy,
  pressLabel,
  cooldownMessage,
  onTrigger,
}: ButtonControlRowProps & { cooldownMessage: string }) {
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

  return (
    <Button
      type="button"
      size="sm"
      variant="outline"
      disabled={busy}
      onClick={() => {
        if (cooldownLeft > 0) {
          toast.info(cooldownMessage.replace("{{sec}}", String(cooldownLeft)))
          return
        }
        onTrigger(startCooldown)
      }}
    >
      {busy ? <Spinner data-icon="inline-start" /> : <Zap data-icon="inline-start" />}
      <span>{cooldownLeft > 0 ? `${pressLabel} (${cooldownLeft}s)` : pressLabel}</span>
    </Button>
  )
}

interface LevelControlRowProps {
  config: LevelConfig
  unit?: string
  busy: boolean
  placeholder: string
  editLabel: string
  onCommit: (value: number) => void
}

function LevelControlRow({
  config,
  unit,
  busy,
  placeholder,
  editLabel,
  onCommit,
}: LevelControlRowProps) {
  const { min, max, step, current } = config
  const [draft, setDraft] = React.useState<number | null>(current)
  const [popoverOpen, setPopoverOpen] = React.useState(false)
  const [inputVal, setInputVal] = React.useState("")

  const [prevCurrent, setPrevCurrent] = React.useState<number | null>(current)
  if (current !== prevCurrent) {
    setPrevCurrent(current)
    setDraft(current)
  }

  const sliderValue = Math.min(max, Math.max(min, draft ?? min))

  const submitInput = () => {
    const parsed = Number(inputVal)
    if (!Number.isFinite(parsed)) return
    const clamped = Math.min(max, Math.max(min, parsed))
    setDraft(clamped)
    setPopoverOpen(false)
    onCommit(clamped)
  }

  return (
    <div className="flex w-full items-center gap-2.5">
      <div className="flex min-w-0 flex-1 flex-col gap-2">
        <span className="truncate text-xs font-semibold text-foreground tabular-nums">
          {draft !== null ? `${draft}${unit ? ` ${unit}` : ""}` : "-"}
        </span>
        <Slider
          min={min}
          max={max}
          step={step}
          value={[sliderValue]}
          disabled={busy}
          onValueChange={([v]) => setDraft(v)}
          onValueCommit={([v]) => onCommit(v)}
          className="w-full"
        />
      </div>
      <Popover
        open={popoverOpen}
        onOpenChange={(open) => {
          setPopoverOpen(open)
          if (open) setInputVal(draft !== null ? String(draft) : "")
        }}
      >
        <PopoverTrigger asChild>
          <Button
            type="button"
            size="icon-sm"
            variant="outline"
            disabled={busy}
            aria-label={editLabel}
            className="shrink-0"
          >
            <Pencil />
          </Button>
        </PopoverTrigger>
        <PopoverContent align="end" className="w-48 p-2.5">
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
              onChange={(e) => setInputVal(e.target.value)}
              placeholder={placeholder}
              className="h-8 text-xs"
              autoFocus
            />
            <Button type="submit" size="icon-sm" disabled={busy}>
              <Send />
            </Button>
          </form>
        </PopoverContent>
      </Popover>
    </div>
  )
}

export function ControllerIOPointReorderCard({
  pt,
  isDragging = false,
  className,
}: {
  pt: IOPointOrderItem
  isDragging?: boolean
  className?: string
}) {
  const getRoleLabel = useIORoleLabel()
  const RoleIcon = (pt.role && IO_ROLE_ICON[pt.role]) || Cable

  return (
    <div
      className={cn(
        "flex cursor-grab items-center justify-between gap-2.5 rounded-lg border border-border/60 bg-muted/40 p-3 transition-colors select-none active:cursor-grabbing",
        isDragging && "opacity-40",
        className
      )}
    >
      <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
        <RoleIcon className="size-4" />
      </div>

      <div className="min-w-0 flex-1 space-y-0.5">
        <p className="truncate text-sm font-medium">{pt.name}</p>
        <p className="truncate text-xs text-muted-foreground">
          {getRoleLabel(pt.role)} · {pt.code}
        </p>
      </div>

      <GripVertical className="size-4 shrink-0 text-muted-foreground" />
    </div>
  )
}
