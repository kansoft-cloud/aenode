import * as React from "react"
import { CalendarIcon, Clock2Icon } from "lucide-react"
import { enUS, vi } from "react-day-picker/locale"
import { Button } from "@/components/ui/button"
import { Calendar } from "@/components/ui/calendar"
import { Input } from "@/components/ui/input"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { ToggleGroup, ToggleGroupItem } from "@/components/ui/toggle-group"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import type { ScheduleSpec, ServerTimeInfo } from "../types"

const WEEKDAY_KEYS = [1, 2, 3, 4, 5, 6, 7] as const

export const TOGGLE_ITEM_SELECTED_CLASS =
  "bg-background data-[state=on]:border-primary! data-[state=on]:bg-primary! data-[state=on]:text-primary-foreground! data-[state=on]:hover:bg-primary/90!"

export function WeekdayToggleGroup({
  days,
  onChange,
}: {
  days?: number[]
  onChange: (nextDays: number[] | undefined) => void
}) {
  const { t } = useI18n()
  const value = React.useMemo(() => (days ?? []).map(String), [days])

  return (
    <ToggleGroup
      type="multiple"
      variant="outline"
      size="sm"
      spacing={1}
      value={value}
      onValueChange={(next) => {
        const sorted = next
          .map((v) => Number(v))
          .filter((n) => Number.isInteger(n) && n >= 1 && n <= 7)
          .sort((a, b) => a - b)
        onChange(sorted.length > 0 ? sorted : undefined)
      }}
      className="flex-wrap"
    >
      {WEEKDAY_KEYS.map((d) => (
        <ToggleGroupItem
          key={d}
          value={String(d)}
          aria-label={t.automations.rules.weekdays[String(d) as "1"]}
          className={cn("h-7 min-w-8 px-2 text-xs", TOGGLE_ITEM_SELECTED_CLASS)}
        >
          {t.automations.rules.weekdays[String(d) as "1"]}
        </ToggleGroupItem>
      ))}
    </ToggleGroup>
  )
}

function parseOffsetMinutes(offset?: string): number {
  if (!offset) return -new Date().getTimezoneOffset()
  const m = /^([+-])(\d{2}):(\d{2})$/.exec(offset.trim())
  if (!m) return -new Date().getTimezoneOffset()
  const sign = m[1] === "-" ? -1 : 1
  return sign * (Number(m[2]) * 60 + Number(m[3]))
}

function formatOffset(offsetMin: number): string {
  const sign = offsetMin < 0 ? "-" : "+"
  const abs = Math.abs(offsetMin)
  const hh = String(Math.floor(abs / 60)).padStart(2, "0")
  const mm = String(abs % 60).padStart(2, "0")
  return `${sign}${hh}:${mm}`
}

function pad2(n: number): string {
  return String(n).padStart(2, "0")
}

function rfc3339ToParts(
  rfc?: string,
  offsetStr?: string
): { date: Date | undefined; dateStr: string; timeStr: string } {
  if (!rfc) return { date: undefined, dateStr: "", timeStr: "08:00" }
  const ms = Date.parse(rfc)
  if (!Number.isFinite(ms)) return { date: undefined, dateStr: "", timeStr: "08:00" }
  const offsetMin = parseOffsetMinutes(offsetStr)
  const shifted = new Date(ms + offsetMin * 60_000)
  const y = shifted.getUTCFullYear()
  const m = shifted.getUTCMonth() + 1
  const d = shifted.getUTCDate()
  return {
    date: new Date(y, m - 1, d),
    dateStr: `${y}-${pad2(m)}-${pad2(d)}`,
    timeStr: `${pad2(shifted.getUTCHours())}:${pad2(shifted.getUTCMinutes())}`,
  }
}

function getNodeTodayDate(serverTime?: ServerTimeInfo | null): { date: Date; dateStr: string } {
  const ms = serverTime?.time ? Date.parse(serverTime.time) : Date.now()
  const safeMs = Number.isFinite(ms) ? ms : Date.now()
  const offsetMin = parseOffsetMinutes(serverTime?.offset)
  const shifted = new Date(safeMs + offsetMin * 60_000)
  const y = shifted.getUTCFullYear()
  const m = shifted.getUTCMonth() + 1
  const d = shifted.getUTCDate()
  return {
    date: new Date(y, m - 1, d),
    dateStr: `${y}-${pad2(m)}-${pad2(d)}`,
  }
}

function datetimeLocalToRfc3339(localVal: string, offsetStr?: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})$/.exec(localVal.trim())
  if (!m) return ""
  const offsetMin = parseOffsetMinutes(offsetStr)
  const utcMs =
    Date.UTC(Number(m[1]), Number(m[2]) - 1, Number(m[3]), Number(m[4]), Number(m[5]), 0) -
    offsetMin * 60_000
  const shifted = new Date(utcMs + offsetMin * 60_000)
  return (
    `${shifted.getUTCFullYear()}-${pad2(shifted.getUTCMonth() + 1)}-${pad2(shifted.getUTCDate())}` +
    `T${pad2(shifted.getUTCHours())}:${pad2(shifted.getUTCMinutes())}:00${formatOffset(offsetMin)}`
  )
}

function defaultOnceAt(serverTime?: ServerTimeInfo | null): string {
  const baseMs = serverTime?.time ? Date.parse(serverTime.time) : Date.now()
  const target = new Date((Number.isFinite(baseMs) ? baseMs : Date.now()) + 3600_000)
  target.setUTCSeconds(0, 0)
  const { dateStr, timeStr } = rfc3339ToParts(target.toISOString(), serverTime?.offset)
  return dateStr
    ? datetimeLocalToRfc3339(`${dateStr}T${timeStr}`, serverTime?.offset)
    : target.toISOString()
}

type IntervalUnit = "sec" | "min" | "hour"

function inferIntervalUnit(sec: number): IntervalUnit {
  if (sec >= 3600 && sec % 3600 === 0) return "hour"
  if (sec >= 60 && sec % 60 === 0) return "min"
  return "sec"
}

function unitMultiplier(unit: IntervalUnit): number {
  if (unit === "hour") return 3600
  if (unit === "min") return 60
  return 1
}

export function ScheduleConditionFields({
  schedule,
  serverTime,
  onChange,
}: {
  schedule: ScheduleSpec
  serverTime?: ServerTimeInfo | null
  onChange: (next: ScheduleSpec) => void
}) {
  const { locale, t } = useI18n()
  const mode = schedule.mode || "cron"
  const [dateOpen, setDateOpen] = React.useState(false)
  const [unit, setUnit] = React.useState<IntervalUnit>(() =>
    inferIntervalUnit(schedule.interval_sec ?? 60)
  )

  const intervalSec = schedule.interval_sec ?? 60
  const displayAmount = Math.max(1, Math.round(intervalSec / unitMultiplier(unit)))

  const onceParts = React.useMemo(
    () => rfc3339ToParts(schedule.at, serverTime?.offset),
    [schedule.at, serverTime?.offset]
  )
  const nodeToday = React.useMemo(() => getNodeTodayDate(serverTime), [serverTime])
  const formattedOnceDate = React.useMemo(() => {
    if (!onceParts.date) return ""
    return new Intl.DateTimeFormat(locale === "vi" ? "vi-VN" : "en-US", {
      day: "2-digit",
      month: "2-digit",
      year: "numeric",
    }).format(onceParts.date)
  }, [locale, onceParts.date])

  return (
    <div className="order-4 col-span-full flex flex-col gap-2 @md:order-none @xl:flex-1">
      <div className="flex flex-wrap items-center gap-2">
        <Select
          value={mode}
          onValueChange={(nextMode) => {
            if (nextMode === "interval") {
              setUnit("min")
              onChange({ mode: "interval", interval_sec: 60 })
              return
            }
            if (nextMode === "once") {
              onChange({ mode: "once", at: defaultOnceAt(serverTime) })
              return
            }
            onChange({ mode: "cron", time: schedule.time || "08:00", days: schedule.days })
          }}
        >
          <SelectTrigger className="w-fit min-w-36">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value="cron">{t.automations.rules.scheduleModes.cron}</SelectItem>
              <SelectItem value="interval">{t.automations.rules.scheduleModes.interval}</SelectItem>
              <SelectItem value="once">{t.automations.rules.scheduleModes.once}</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>

        {mode === "cron" && (
          <InputGroup className="w-32">
            <InputGroupInput
              type="time"
              aria-label={t.automations.rules.scheduleModes.cron}
              value={schedule.time ?? "08:00"}
              onChange={(e) => onChange({ ...schedule, mode: "cron", time: e.target.value })}
              className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden [&::-webkit-calendar-picker-indicator]:appearance-none"
            />
            <InputGroupAddon>
              <Clock2Icon className="text-muted-foreground" />
            </InputGroupAddon>
          </InputGroup>
        )}

        {mode === "interval" && (
          <div className="flex items-center gap-1.5">
            <Input
              type="number"
              min={1}
              value={displayAmount}
              onChange={(e) => {
                const raw = Math.max(1, Math.floor(Number(e.target.value) || 1))
                onChange({
                  mode: "interval",
                  interval_sec: raw * unitMultiplier(unit),
                })
              }}
              className="w-24 tabular-nums"
            />
            <Select
              value={unit}
              onValueChange={(nextUnit) => {
                const u = nextUnit as IntervalUnit
                setUnit(u)
                onChange({
                  mode: "interval",
                  interval_sec: displayAmount * unitMultiplier(u),
                })
              }}
            >
              <SelectTrigger className="w-24">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="sec">{t.automations.rules.intervalUnits.sec}</SelectItem>
                  <SelectItem value="min">{t.automations.rules.intervalUnits.min}</SelectItem>
                  <SelectItem value="hour">{t.automations.rules.intervalUnits.hour}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </div>
        )}

        {mode === "once" && (
          <div className="flex flex-wrap items-center gap-2">
            <Popover open={dateOpen} onOpenChange={setDateOpen}>
              <PopoverTrigger asChild>
                <Button
                  type="button"
                  variant="outline"
                  className={cn(
                    "w-36 justify-start text-left font-normal tabular-nums",
                    !onceParts.date && "text-muted-foreground"
                  )}
                >
                  <CalendarIcon data-icon="inline-start" className="text-muted-foreground" />
                  <span>{formattedOnceDate || t.automations.rules.selectDate}</span>
                </Button>
              </PopoverTrigger>
              <PopoverContent className="w-auto p-0" align="start">
                <Calendar
                  mode="single"
                  selected={onceParts.date}
                  defaultMonth={onceParts.date ?? nodeToday.date}
                  disabled={{ before: nodeToday.date }}
                  locale={locale === "vi" ? vi : enUS}
                  onSelect={(date) => {
                    if (!date) return
                    const datePart = `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`
                    const rfc = datetimeLocalToRfc3339(
                      `${datePart}T${onceParts.timeStr}`,
                      serverTime?.offset
                    )
                    onChange({ mode: "once", at: rfc || undefined })
                    setDateOpen(false)
                  }}
                />
              </PopoverContent>
            </Popover>

            <InputGroup className="w-32">
              <InputGroupInput
                type="time"
                aria-label={t.automations.rules.scheduleModes.once}
                value={onceParts.timeStr}
                onChange={(e) => {
                  const nextTime = e.target.value
                  if (!nextTime) return
                  const datePart = onceParts.dateStr || nodeToday.dateStr
                  const rfc = datetimeLocalToRfc3339(
                    `${datePart}T${nextTime}`,
                    serverTime?.offset
                  )
                  onChange({ mode: "once", at: rfc || undefined })
                }}
                className="appearance-none [&::-webkit-calendar-picker-indicator]:hidden [&::-webkit-calendar-picker-indicator]:appearance-none"
              />
              <InputGroupAddon>
                <Clock2Icon className="text-muted-foreground" />
              </InputGroupAddon>
            </InputGroup>
          </div>
        )}
      </div>

      {mode === "cron" && (
        <div className="flex flex-wrap items-center gap-2">
          <WeekdayToggleGroup
            days={schedule.days}
            onChange={(nextDays) =>
              onChange({ ...schedule, mode: "cron", days: nextDays })
            }
          />
          {(!schedule.days || schedule.days.length === 0) && (
            <span className="text-xs text-muted-foreground">
              {t.automations.rules.everyDay}
            </span>
          )}
        </div>
      )}
    </div>
  )
}
