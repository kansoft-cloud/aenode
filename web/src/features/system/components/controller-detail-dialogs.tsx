import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { useI18n } from "@/i18n"
import type { ControllerItem } from "../types"
import { ControllerFirmwareDialog } from "./controller-firmware-dialog"

interface ControllerDetailDialogsProps {
  controller: ControllerItem | null
  edge?: { firmware_version?: string; ip_address?: string; mac_address?: string }
  firmwareDialogOpen: boolean
  onFirmwareOpenChange: (open: boolean) => void
  onFirmwareDispatched: () => void
  confirmAction: "disconnect" | "delete" | null
  onCloseConfirm: () => void
  onConfirmAction: () => void
  confirmLoading: boolean
}

export function ControllerDetailDialogs({
  controller,
  edge,
  firmwareDialogOpen,
  onFirmwareOpenChange,
  onFirmwareDispatched,
  confirmAction,
  onCloseConfirm,
  onConfirmAction,
  confirmLoading,
}: ControllerDetailDialogsProps) {
  const { t } = useI18n()
  return (
    <>
      {controller && (
        <ControllerFirmwareDialog
          open={firmwareDialogOpen}
          onOpenChange={onFirmwareOpenChange}
          controllerId={controller.id}
          isOnline={controller.is_online}
          currentVersion={edge?.firmware_version}
          onDispatched={onFirmwareDispatched}
        />
      )}

      <ConfirmSheet
        open={confirmAction !== null}
        onClose={onCloseConfirm}
        onConfirm={onConfirmAction}
        title={
          confirmAction === "disconnect"
            ? t.system.controllers.disconnect
            : t.common.delete
        }
        description={
          confirmAction === "disconnect"
            ? t.system.controllers.disconnectConfirm
            : t.system.controllers.deleteConfirm
        }
        loading={confirmLoading}
      />
    </>
  )
}
