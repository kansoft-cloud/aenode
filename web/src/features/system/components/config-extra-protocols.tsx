import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import type { ControllerUIConfig } from "../lib/controller-config-schema"
import { RS485ConfigSection } from "./config-bus-sections"
import { CANConfigSection } from "./config-can-section"
import type { PointRequestTarget } from "./config-io-sections"

interface ConfigExtraProtocolsProps {
  showRs485: boolean
  openRs485: boolean
  showCan: boolean
  openCan: boolean
  isCustom: boolean
  uiConfig: ControllerUIConfig
  controllerId: string
  pointsVersion?: number
  onPatchConfig: (patch: Partial<ControllerUIConfig>) => void
  onRequestCreatePoint: (target: PointRequestTarget) => void
  onRemoveRs485?: () => void
  onRemoveCan?: () => void
  confirmRemoveTitle: string | null
  onCloseConfirmRemove: () => void
  onConfirmRemove: () => void
  confirmRemoveBus2: boolean
  onCloseConfirmRemoveBus2: () => void
  onConfirmRemoveBus2: () => void
}

export function ConfigExtraProtocols({
  showRs485,
  openRs485,
  showCan,
  openCan,
  isCustom,
  uiConfig,
  controllerId,
  pointsVersion,
  onPatchConfig,
  onRequestCreatePoint,
  onRemoveRs485,
  onRemoveCan,
  confirmRemoveTitle,
  onCloseConfirmRemove,
  onConfirmRemove,
  confirmRemoveBus2,
  onCloseConfirmRemoveBus2,
  onConfirmRemoveBus2,
}: ConfigExtraProtocolsProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  return (
    <>
      {showRs485 && (
        <RS485ConfigSection
          visible
          defaultOpen={openRs485}
          isCustom={isCustom}
          adapters={uiConfig.adapters}
          slaves={uiConfig.rs485_slaves}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChangeAdapters={(adapters) => onPatchConfig({ adapters })}
          onChangeSlaves={(rs485_slaves) => onPatchConfig({ rs485_slaves })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={onRemoveRs485}
        />
      )}

      {showCan && (
        <CANConfigSection
          visible
          defaultOpen={openCan}
          isCustom={isCustom}
          adapters={uiConfig.adapters}
          signals={uiConfig.can_signals}
          controllerId={controllerId}
          pointsVersion={pointsVersion}
          onChangeAdapters={(adapters) => onPatchConfig({ adapters })}
          onChangeSignals={(can_signals) => onPatchConfig({ can_signals })}
          onRequestCreatePoint={onRequestCreatePoint}
          onRemove={onRemoveCan}
        />
      )}

      <ConfirmSheet
        open={confirmRemoveTitle !== null}
        onClose={onCloseConfirmRemove}
        onConfirm={onConfirmRemove}
        variant="destructive"
        title={confirmRemoveTitle ?? ""}
        description={cfgT.removeModuleDesc}
        confirmLabel={t.common.delete}
      />

      <ConfirmSheet
        open={confirmRemoveBus2}
        onClose={onCloseConfirmRemoveBus2}
        onConfirm={onConfirmRemoveBus2}
        variant="destructive"
        title={cfgT.confirmRemoveBus2Title}
        description={cfgT.confirmRemoveBus2Desc}
        confirmLabel={t.common.delete}
      />
    </>
  )
}
