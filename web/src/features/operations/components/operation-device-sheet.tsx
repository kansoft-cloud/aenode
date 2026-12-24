import * as React from "react"
import { Settings2, SlidersHorizontal } from "lucide-react"
import { useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import {
  getIOAlarmSeverityStyle,
  getIOPointDisplayInfo,
  getIOStatusColorStyle,
  type IOValueLabels,
} from "@/shared/lib/io-point-display"
import { IO_ROLE_ICON, useIORoleLabel } from "@/shared/lib/io-role"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { StatusBadge } from "@/shared/components/status-badge"
import type { OperationDeviceItem, PointRef } from "../types"
import {
  PointControlWidget,
  PointReadonlyValue,
  SmoothLoadingIcon,
  useLiveOperationPoint,
  useMinLoading,
} from "./operation-point-control"

interface OperationDeviceSheetProps {
  device: OperationDeviceItem | null
  writingPointId: string | null
  canOperate?: boolean
  canEditDevice?: boolean
  valueLabels: IOValueLabels
  onClose: () => void
  onWrite: (pt: PointRef, nextValue: unknown) => Promise<boolean | void>
  onConfirmButton: (pt: PointRef, value: unknown, onSent: () => void) => void
}

export function OperationDeviceSheet({
  device,
  writingPointId,
  canOperate = true,
  canEditDevice = true,
  valueLabels,
  onClose,
  onWrite,
  onConfirmButton,
}: OperationDeviceSheetProps) {
  const { t } = useI18n()
  const navigate = useNavigate()
  const getRoleLabel = useIORoleLabel()

  const uniquePoints = device
    ? [device.primary_control, device.primary_state, ...device.other_points]
        .filter((p): p is PointRef => Boolean(p))
        .filter((p, idx, arr) => arr.findIndex((x) => x.id === p.id) === idx)
    : []

  const subtitle = device
    ? [device.zone?.name, device.type?.name, device.controller?.name]
        .filter(Boolean)
        .join(" · ")
    : ""

  return (
    <ResponsiveSheet
      open={device !== null}
      onClose={onClose}
      title={device?.name ?? ""}
      description={subtitle || undefined}
      size="md"
    >
      {device && (
        <div className="flex flex-col gap-3">
          <div className="flex items-center justify-between gap-2">
            <StatusBadge
              tone={device.is_online ? "success" : "neutral"}
              label={device.is_online ? t.common.online : t.common.offline}
              pulse={device.is_online}
            />
            {canEditDevice && (
              <Button
                type="button"
                size="icon-sm"
                variant="ghost"
                aria-label={t.operations.manage.editDevice}
                title={t.operations.manage.editDevice}
                onClick={() => {
                  onClose()
                  navigate(`/devices/${device.id}`)
                }}
              >
                <Settings2 />
              </Button>
            )}
          </div>

          <div className="flex flex-col gap-2.5">
            {uniquePoints.map((pt) => (
              <OperationSheetPointRow
                key={pt.id}
                pt={pt}
                deviceOnline={device.is_online}
                canOperate={canOperate}
                writing={writingPointId === pt.id}
                valueLabels={valueLabels}
                roleLabel={getRoleLabel(pt.role)}
                onWrite={onWrite}
                onConfirmButton={onConfirmButton}
              />
            ))}
          </div>
        </div>
      )}
    </ResponsiveSheet>
  )
}

function OperationSheetPointRow({
  pt,
  deviceOnline,
  canOperate,
  writing,
  valueLabels,
  roleLabel,
  onWrite,
  onConfirmButton,
}: {
  pt: PointRef
  deviceOnline: boolean
  canOperate: boolean
  writing: boolean
  valueLabels: IOValueLabels
  roleLabel: string
  onWrite: (pt: PointRef, nextValue: unknown) => Promise<boolean | void>
  onConfirmButton: (pt: PointRef, value: unknown, onSent: () => void) => void
}) {
  const livePt = useLiveOperationPoint(pt)
  const info = getIOPointDisplayInfo(livePt, valueLabels)
  const isActive = Boolean(deviceOnline && pt.role === "switch_control" && info.isSwitchOn)
  const isAlarm = Boolean(deviceOnline && pt.role === "alarm" && info.isAlarmActive)
  const alarmStyle = isAlarm ? getIOAlarmSeverityStyle(info.alarmSeverity) : null
  const isSensor = Boolean(deviceOnline && pt.role === "sensor")
  const isValueControl = Boolean(
    deviceOnline && (pt.role === "select_control" || pt.role === "level_control")
  )
  const isStatus = Boolean(deviceOnline && pt.role === "status" && info.hasValue)
  const isSpinning = useMinLoading(writing, 200)
  const [displayActive, setDisplayActive] = React.useState(isActive)
  if (!isSpinning && displayActive !== isActive) {
    setDisplayActive(isActive)
  }

  const RoleIcon = (pt.role && IO_ROLE_ICON[pt.role]) || SlidersHorizontal
  const isControl = Boolean(pt.role?.includes("control"))
  const isInlineControl = pt.role === "switch_control"

  return (
    <div className="flex flex-col gap-2.5 rounded-lg border border-border/60 bg-muted/30 p-3">
      <div className="flex items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2.5">
          <div
            className={cn(
              "relative flex size-8 shrink-0 items-center justify-center rounded-lg transition-colors duration-200",
              alarmStyle
                ? alarmStyle.iconBg
                : displayActive || isValueControl
                  ? "bg-primary/15 text-primary"
                  : isSensor
                    ? "bg-(--sensor)/15 text-(--sensor)"
                    : isStatus
                      ? getIOStatusColorStyle(info.statusColor).iconBg
                      : "bg-muted text-muted-foreground"
            )}
          >
            {displayActive && <span aria-hidden className="step-icon-ring" />}
            <span className="relative z-10 flex items-center justify-center">
              <SmoothLoadingIcon icon={RoleIcon} loading={isSpinning} className="size-4" />
            </span>
          </div>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium">{pt.name}</p>
            <p className="truncate text-xs text-muted-foreground">
              {roleLabel}
              {pt.code ? ` · ${pt.code}` : ""}
            </p>
          </div>
        </div>

        {!isControl && (
          <PointReadonlyValue pt={pt} valueLabels={valueLabels} className="max-w-[45%]" />
        )}
        {isInlineControl && (
          <PointControlWidget
            pt={pt}
            disabled={!deviceOnline || !canOperate}
            writing={writing}
            valueLabels={valueLabels}
            onWrite={onWrite}
            onConfirmButton={onConfirmButton}
          />
        )}
      </div>

      {isControl && !isInlineControl && (
        <PointControlWidget
          pt={pt}
          disabled={!deviceOnline || !canOperate}
          writing={writing}
          valueLabels={valueLabels}
          onWrite={onWrite}
          onConfirmButton={onConfirmButton}
        />
      )}
    </div>
  )
}
