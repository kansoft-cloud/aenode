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
import { getIOPointDisplayInfo, type IOValueLabels } from "@/shared/lib/io-point-display"
import { IO_ROLE_ICON } from "@/shared/lib/io-role"
import type { OperationDeviceItem, PointRef } from "../types"
import {
  PointControlWidget,
  PointReadonlyValue,
  useLiveOperationPoint,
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

  return (
    <Card
      ref={cardRef}
      size="sm"
      onClick={() => onOpenDetail(device)}
      className={cn(
        "cursor-pointer justify-between transition-colors",
        !isAlarm && !isActive && "hover:ring-primary/50",
        isAlarm && "ring-destructive/50 bg-destructive/[0.04] hover:ring-destructive",
        !isAlarm && isActive && "ring-emerald-700/60 bg-emerald-600/12 hover:ring-emerald-700 dark:ring-emerald-400/55 dark:bg-emerald-500/10 dark:hover:ring-emerald-400",
        !device.is_online && "opacity-75"
      )}
    >
      <CardHeader className="items-center gap-2.5">
        <div className="flex min-w-0 items-center gap-2.5">
          <div
            className={cn(
              "flex size-9 shrink-0 items-center justify-center rounded-lg",
              isAlarm
                ? "bg-destructive/15 text-destructive"
                : isActive
                  ? "bg-primary text-primary-foreground"
                  : "bg-muted text-muted-foreground"
            )}
          >
            <RoleIcon className="size-4" />
          </div>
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
          <Tooltip>
            <TooltipTrigger asChild>
              <span
                aria-label={device.is_online ? t.common.online : t.common.offline}
                className="inline-flex size-4 items-center justify-center"
              >
                <span
                  className={cn(
                    "size-2 rounded-full",
                    device.is_online
                      ? "bg-emerald-600 shadow-[0_0_0_3px_rgba(5,150,105,0.24)] dark:bg-emerald-500"
                      : "bg-muted-foreground/40"
                  )}
                />
              </span>
            </TooltipTrigger>
            <TooltipContent>
              {device.is_online ? t.common.online : t.common.offline}
            </TooltipContent>
          </Tooltip>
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
    </Card>
  )
}
