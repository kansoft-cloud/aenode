import * as React from "react"
import { SlidersHorizontal } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Separator } from "@/components/ui/separator"
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { StatusDot } from "@/shared/components/status-dot"
import { getIOPointDisplayInfo, type IOValueLabels } from "@/shared/lib/io-point-display"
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

  const isAlarmWarning = isAlarm && stateInfo?.alarmSeverity === "warning"
  const isAlarmDanger = isAlarm && !isAlarmWarning
  const primaryRole = device.primary_control?.role || device.primary_state?.role
  const isSensor = primaryRole === "sensor"
  const isWriting = Boolean(
    device.primary_control && writingPointId === device.primary_control.id
  )
  const isSpinning = useMinLoading(isWriting, 200)
  const [displayActive, setDisplayActive] = React.useState(isActive)
  if (!isSpinning && displayActive !== isActive) {
    setDisplayActive(isActive)
  }
  const showRunningBorder = !isAlarm && displayActive
  const RoleIcon = (primaryRole && IO_ROLE_ICON[primaryRole]) || SlidersHorizontal
  const subtitle = [device.zone?.name, device.type?.name].filter(Boolean).join(" · ")
  const isReadonlyPrimaryState = Boolean(
    device.primary_state && !device.primary_state.role?.includes("control")
  )
  const hasSeparateState = Boolean(
    isReadonlyPrimaryState &&
      (!device.primary_control || device.primary_state!.id !== device.primary_control.id)
  )
  const isFullWidthControl =
    device.primary_control?.role === "level_control" ||
    device.primary_control?.role === "select_control"
  const isInlineTopControl =
    device.primary_control?.role === "switch_control" ||
    device.primary_control?.role === "button_control"

  const iconBox = (
    <div
      className={cn(
        "relative flex size-9 shrink-0 items-center justify-center rounded-lg transition-colors duration-200",
        isAlarmDanger
          ? "bg-(--status-danger)/15 text-(--status-danger)"
          : isAlarmWarning
            ? "bg-(--status-warning)/15 text-(--status-warning)"
            : displayActive
              ? "bg-primary/15 text-primary"
              : isSensor
                ? "bg-(--sensor)/15 text-(--sensor)"
                : "bg-muted text-muted-foreground"
      )}
    >
      {showRunningBorder && <span aria-hidden className="device-icon-ring" />}
      <span className="relative z-10 flex items-center justify-center">
        <SmoothLoadingIcon icon={RoleIcon} loading={isSpinning} className="size-4" />
      </span>
    </div>
  )

  const offlineIndicator = !device.is_online ? (
    <Tooltip>
      <TooltipTrigger asChild>
        <span
          aria-label={t.common.offline}
          className="inline-flex size-4 items-center justify-center"
        >
          <StatusDot online={false} label={t.common.offline} />
        </span>
      </TooltipTrigger>
      <TooltipContent>{t.common.offline}</TooltipContent>
    </Tooltip>
  ) : null

  return (
    <Card
      ref={cardRef}
      size="sm"
      onClick={() => onOpenDetail(device)}
      className={cn(
        "cursor-pointer justify-between transition-colors",
        isFullWidthControl && "col-span-2 sm:col-span-1",
        !isAlarm && !displayActive && !isSensor && "hover:ring-primary/50",
        isAlarmDanger &&
          "ring-2 ring-(--status-danger)/70 bg-(--status-danger)/5 hover:ring-(--status-danger)",
        isAlarmWarning &&
          "ring-2 ring-(--status-warning)/70 bg-(--status-warning)/5 hover:ring-(--status-warning)",
        showRunningBorder && "ring-2 ring-primary/70 hover:ring-primary",
        !isAlarm &&
          !displayActive &&
          isSensor &&
          "ring-2 ring-(--sensor)/55 hover:ring-(--sensor)",
        !device.is_online && "opacity-75"
      )}
    >
      {/* Mobile compact 2-col tile */}
      <div className="flex flex-1 flex-col justify-between gap-2.5 px-3 sm:hidden">
        <div className="flex items-center justify-between gap-2">
          {iconBox}
          {isInlineTopControl && device.primary_control ? (
            <PointControlWidget
              pt={device.primary_control}
              disabled={!device.is_online || !canOperate}
              writing={writingPointId === device.primary_control.id}
              valueLabels={valueLabels}
              onWrite={onWrite}
              onConfirmButton={onConfirmButton}
            />
          ) : (
            <div className="flex items-center gap-1">
              {device.other_points.length > 0 && (
                <Badge
                  variant="secondary"
                  className="px-1.5 py-0 text-[10px] font-medium tabular-nums"
                >
                  +{device.other_points.length}
                </Badge>
              )}
              {offlineIndicator}
            </div>
          )}
        </div>

        <div className="flex flex-col gap-1.5">
          <div className="flex items-center justify-between gap-1.5">
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-semibold leading-tight">{device.name}</p>
              {subtitle && (
                <p className="truncate text-xs text-muted-foreground">{subtitle}</p>
              )}
            </div>
            {isInlineTopControl && (device.other_points.length > 0 || !device.is_online) && (
              <div className="flex shrink-0 items-center gap-1">
                {device.other_points.length > 0 && (
                  <Badge
                    variant="secondary"
                    className="px-1.5 py-0 text-[10px] font-medium tabular-nums"
                  >
                    +{device.other_points.length}
                  </Badge>
                )}
                {offlineIndicator}
              </div>
            )}
          </div>

          {isFullWidthControl && device.primary_control ? (
            <div className="flex flex-col gap-1.5 pt-0.5">
              {hasSeparateState && device.primary_state && (
                <div className="flex items-center justify-between gap-2 text-xs">
                  <span className="truncate text-muted-foreground">
                    {device.primary_state.name}
                  </span>
                  <PointReadonlyValue pt={device.primary_state} valueLabels={valueLabels} />
                </div>
              )}
              <PointControlWidget
                pt={device.primary_control}
                disabled={!device.is_online || !canOperate}
                writing={writingPointId === device.primary_control.id}
                valueLabels={valueLabels}
                onWrite={onWrite}
                onConfirmButton={onConfirmButton}
              />
            </div>
          ) : hasSeparateState && device.primary_state ? (
            <PointReadonlyValue pt={device.primary_state} valueLabels={valueLabels} size="sm" />
          ) : !device.primary_control && device.primary_state && isReadonlyPrimaryState ? (
            <PointReadonlyValue pt={device.primary_state} valueLabels={valueLabels} size="lg" />
          ) : device.primary_control && !isInlineTopControl ? (
            <PointControlWidget
              pt={device.primary_control}
              disabled={!device.is_online || !canOperate}
              writing={writingPointId === device.primary_control.id}
              valueLabels={valueLabels}
              onWrite={onWrite}
              onConfirmButton={onConfirmButton}
            />
          ) : null}
        </div>
      </div>

      {/* Desktop layout */}
      <div className="hidden sm:contents">
        <CardHeader className="items-center gap-2.5">
          <div className="flex min-w-0 items-center gap-2.5">
            {iconBox}
            <div className="min-w-0 flex-1">
              <CardTitle className="truncate">{device.name}</CardTitle>
              {subtitle && (
                <CardDescription className="truncate">{subtitle}</CardDescription>
              )}
            </div>
          </div>

          <CardAction className="flex items-center gap-1.5 self-center">
            {device.other_points.length > 0 && (
              <Badge
                variant="secondary"
                className="px-1.5 py-0 text-[10px] font-medium tabular-nums"
              >
                +{device.other_points.length}
              </Badge>
            )}
            {offlineIndicator}
          </CardAction>
        </CardHeader>

        <CardContent className="flex flex-col gap-2.5">
          <Separator />

          {device.primary_control ? (
            isFullWidthControl ? (
              <div className="flex flex-col gap-2">
                {hasSeparateState && device.primary_state && (
                  <div className="flex items-center justify-between gap-2 text-xs">
                    <span className="truncate text-muted-foreground">
                      {device.primary_state.name}
                    </span>
                    <PointReadonlyValue
                      pt={device.primary_state}
                      valueLabels={valueLabels}
                    />
                  </div>
                )}
                <PointControlWidget
                  pt={device.primary_control}
                  disabled={!device.is_online || !canOperate}
                  writing={writingPointId === device.primary_control.id}
                  valueLabels={valueLabels}
                  onWrite={onWrite}
                  onConfirmButton={onConfirmButton}
                />
              </div>
            ) : (
              <div className="flex items-center justify-between gap-3">
                {hasSeparateState && device.primary_state ? (
                  <div className="min-w-0 flex-1">
                    <span className="block truncate text-[11px] text-muted-foreground">
                      {device.primary_state.name}
                    </span>
                    <PointReadonlyValue
                      pt={device.primary_state}
                      valueLabels={valueLabels}
                      size="lg"
                      className="block"
                    />
                  </div>
                ) : (
                  <span className="min-w-0 truncate text-xs text-muted-foreground">
                    {device.primary_control.name}
                  </span>
                )}

                <PointControlWidget
                  pt={device.primary_control}
                  disabled={!device.is_online || !canOperate}
                  writing={writingPointId === device.primary_control.id}
                  valueLabels={valueLabels}
                  onWrite={onWrite}
                  onConfirmButton={onConfirmButton}
                />
              </div>
            )
          ) : device.primary_state ? (
            <div className="flex items-center justify-between gap-2">
              <span className="min-w-0 truncate text-xs text-muted-foreground">
                {device.primary_state.name}
              </span>
              {isReadonlyPrimaryState && (
                <PointReadonlyValue
                  pt={device.primary_state}
                  valueLabels={valueLabels}
                  size="lg"
                />
              )}
            </div>
          ) : (
            <span className="text-xs text-muted-foreground">
              {device.other_points.length} IO
            </span>
          )}
        </CardContent>
      </div>
    </Card>
  )
}
