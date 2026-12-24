import * as React from "react"
import { SlidersHorizontal } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  getIOAlarmSeverityStyle,
  getIOPointDisplayInfo,
  getIOStatusColorStyle,
  type IOValueLabels,
} from "@/shared/lib/io-point-display"
import { IO_ROLE_ICON } from "@/shared/lib/io-role"
import type { OperationDeviceItem, PointRef } from "../types"
import {
  PointControlWidget,
  PointReadonlyValue,
  SmoothLoadingIcon,
  useLiveOperationPoint,
  useMinLoading,
} from "./operation-point-control"

interface OperationDeviceCardProps {
  device: OperationDeviceItem
  cardRef?: React.RefCallback<HTMLDivElement>
  writingPointId: string | null
  canOperate?: boolean
  valueLabels: IOValueLabels
  onOpenDetail: (device: OperationDeviceItem) => void
  onWrite: (pt: PointRef, nextValue: unknown) => Promise<boolean | void>
  onConfirmButton: (pt: PointRef, value: unknown, onSent: () => void) => void
}

export function OperationDeviceCard({
  device,
  cardRef,
  writingPointId,
  canOperate = true,
  valueLabels,
  onOpenDetail,
  onWrite,
  onConfirmButton,
}: OperationDeviceCardProps) {
  const { t } = useI18n()
  const fallbackPoint: PointRef = { id: "", name: "" }
  const liveCtrl = useLiveOperationPoint(device.primary_control ?? fallbackPoint)
  const liveState = useLiveOperationPoint(device.primary_state ?? fallbackPoint)

  const ctrlInfo = device.primary_control
    ? getIOPointDisplayInfo(liveCtrl, valueLabels)
    : null
  const stateInfo = device.primary_state
    ? getIOPointDisplayInfo(liveState, valueLabels)
    : null

  const isActive = Boolean(
    device.is_online &&
      device.primary_control?.role === "switch_control" &&
      ctrlInfo?.isSwitchOn
  )
  const isAlarm = Boolean(
    device.is_online &&
      device.primary_state?.role === "alarm" &&
      stateInfo?.isAlarmActive
  )

  const primaryRole = device.primary_control?.role || device.primary_state?.role
  const isSensor = primaryRole === "sensor"
  const isValueControl =
    device.primary_control?.role === "select_control" ||
    device.primary_control?.role === "level_control"
  const isStatus = device.primary_state?.role === "status" && Boolean(stateInfo?.hasValue)
  const alarmStyle = isAlarm ? getIOAlarmSeverityStyle(stateInfo?.alarmSeverity) : null
  const statusStyle =
    device.is_online && isStatus ? getIOStatusColorStyle(stateInfo?.statusColor) : null
  const isWriting = Boolean(
    device.primary_control && writingPointId === device.primary_control.id
  )
  const isSpinning = useMinLoading(isWriting, 200)
  const [displayActive, setDisplayActive] = React.useState(isActive)
  if (!isSpinning && displayActive !== isActive) {
    setDisplayActive(isActive)
  }
  const showRunningBorder = !isAlarm && displayActive
  const showSensorBorder = Boolean(device.is_online && isSensor && !isAlarm && !showRunningBorder)
  const showControlBorder = Boolean(
    device.is_online && isValueControl && !isAlarm && !showRunningBorder
  )
  const trackedValue = isSensor
    ? liveState.value
    : isValueControl
      ? liveCtrl.value
      : undefined
  const [valuePulsing, setValuePulsing] = React.useState(false)
  const prevTrackedValRef = React.useRef(trackedValue)

  React.useEffect(() => {
    if ((!isSensor && !isValueControl) || !device.is_online) {
      prevTrackedValRef.current = trackedValue
      return
    }
    if (trackedValue === prevTrackedValRef.current) return
    prevTrackedValRef.current = trackedValue
    let raf2 = 0
    let timer = 0
    const raf1 = window.requestAnimationFrame(() => {
      setValuePulsing(false)
      raf2 = window.requestAnimationFrame(() => {
        setValuePulsing(true)
        timer = window.setTimeout(() => setValuePulsing(false), 950)
      })
    })
    return () => {
      window.cancelAnimationFrame(raf1)
      window.cancelAnimationFrame(raf2)
      window.clearTimeout(timer)
    }
  }, [isSensor, isValueControl, device.is_online, trackedValue])

  const RoleIcon = (primaryRole && IO_ROLE_ICON[primaryRole]) || SlidersHorizontal
  const isReadonlyPrimaryState = Boolean(
    device.primary_state && !device.primary_state.role?.includes("control")
  )

  return (
    <Card
      ref={cardRef}
      size="sm"
      onClick={() => onOpenDetail(device)}
      className={cn(
        "min-h-[116px] cursor-pointer justify-between transition-colors hover:bg-muted/30",
        alarmStyle?.cardClass,
        showRunningBorder && "ring-2 ring-primary/70",
        showControlBorder && "ring-2 ring-primary/60",
        showControlBorder && valuePulsing && "control-pulse",
        showSensorBorder && "ring-2 ring-(--sensor)/60",
        showSensorBorder && valuePulsing && "sensor-pulse",
        !isAlarm && !showRunningBorder && !showSensorBorder && !showControlBorder && statusStyle?.ring,
        !device.is_online && "opacity-75"
      )}
    >
      <CardContent className="flex min-h-10 items-center justify-between gap-2">
        <div
          className={cn(
            "relative flex size-10 shrink-0 items-center justify-center rounded-lg transition-colors",
            alarmStyle
              ? alarmStyle.iconBg
              : displayActive || showControlBorder
                ? "bg-primary/15 text-primary"
                : device.is_online && isSensor
                  ? "bg-(--sensor)/15 text-(--sensor)"
                  : statusStyle
                    ? statusStyle.iconBg
                    : "bg-muted text-muted-foreground"
          )}
        >
          {showRunningBorder && <span aria-hidden className="step-icon-ring" />}
          <span className="relative z-10 flex items-center justify-center">
            <SmoothLoadingIcon
              icon={RoleIcon}
              loading={isSpinning}
              className="size-4"
            />
          </span>
        </div>

        {!device.is_online ? (
          <Badge variant="secondary">{t.common.offline}</Badge>
        ) : device.primary_control ? (
          <PointControlWidget
            compact
            pt={device.primary_control}
            disabled={!canOperate}
            writing={isWriting}
            valueLabels={valueLabels}
            onWrite={onWrite}
            onConfirmButton={onConfirmButton}
          />
        ) : device.primary_state && isReadonlyPrimaryState ? (
          <PointReadonlyValue
            pt={device.primary_state}
            valueLabels={valueLabels}
            size="sm"
          />
        ) : null}
      </CardContent>

      <CardHeader className="mt-auto gap-0.5">
        <CardTitle className={cn("truncate", !device.is_online && "text-muted-foreground")}>
          {device.name}
        </CardTitle>
        {device.zone?.name && (
          <CardDescription className="truncate text-xs">{device.zone.name}</CardDescription>
        )}
      </CardHeader>
    </Card>
  )
}
