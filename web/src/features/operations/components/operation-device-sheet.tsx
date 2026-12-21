import { Settings2, SlidersHorizontal } from "lucide-react"
import { useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { useI18n } from "@/i18n"
import type { IOValueLabels } from "@/shared/lib/io-point-display"
import { IO_ROLE_ICON, useIORoleLabel } from "@/shared/lib/io-role"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { StatusBadge } from "@/shared/components/status-badge"
import type { OperationDeviceItem, PointRef } from "../types"
import { PointControlWidget, PointReadonlyValue } from "./operation-point-control"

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
            {uniquePoints.map((pt) => {
              const RoleIcon = (pt.role && IO_ROLE_ICON[pt.role]) || SlidersHorizontal
              const isControl = Boolean(pt.role?.includes("control"))
              const isInlineControl = pt.role === "switch_control"
              return (
                <div
                  key={pt.id}
                  className="flex flex-col gap-2.5 rounded-lg border border-border/60 bg-muted/30 p-3"
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex min-w-0 items-center gap-2.5">
                      <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                        <RoleIcon className="size-4" />
                      </div>
                      <div className="min-w-0">
                        <p className="truncate text-sm font-medium">{pt.name}</p>
                        <p className="truncate text-xs text-muted-foreground">
                          {getRoleLabel(pt.role)}
                          {pt.code ? ` · ${pt.code}` : ""}
                        </p>
                      </div>
                    </div>

                    {!isControl && (
                      <PointReadonlyValue pt={pt} valueLabels={valueLabels} />
                    )}
                    {isInlineControl && (
                      <PointControlWidget
                        pt={pt}
                        disabled={!device.is_online || !canOperate}
                        writing={writingPointId === pt.id}
                        valueLabels={valueLabels}
                        onWrite={onWrite}
                        onConfirmButton={onConfirmButton}
                      />
                    )}
                  </div>

                  {isControl && !isInlineControl && (
                    <PointControlWidget
                      pt={pt}
                      disabled={!device.is_online || !canOperate}
                      writing={writingPointId === pt.id}
                      valueLabels={valueLabels}
                      onWrite={onWrite}
                      onConfirmButton={onConfirmButton}
                    />
                  )}
                </div>
              )
            })}
          </div>
        </div>
      )}
    </ResponsiveSheet>
  )
}
