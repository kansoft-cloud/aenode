import * as React from "react"
import { Check, Copy } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Textarea } from "@/components/ui/textarea"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { copyText } from "@/shared/lib/clipboard"
import { parseControllerUIConfig, type ControllerUIConfig } from "../lib/controller-config-schema"
import type { BoardProfileTemplate, IOPointItem } from "../types"
import type { PointRequestTarget } from "./config-io-sections"
import { IoPointUpsertSheet } from "./io-point-upsert-sheet"

interface ConfigCardDialogsProps {
  controllerId: string
  boardProfile: string
  customBoardName: string
  applyConfirmOpen: boolean
  onCloseApplyConfirm: () => void
  onConfirmApply: () => void
  pendingProfile: BoardProfileTemplate | null
  onClosePendingProfile: () => void
  onConfirmProfile: (tpl: BoardProfileTemplate) => void
  jsonOpen: boolean
  onJsonOpenChange: (open: boolean) => void
  jsonDraft: string
  onJsonDraftChange: (v: string) => void
  onApplyJson: (next: ControllerUIConfig) => void
  createPointTarget: PointRequestTarget | null
  onCloseCreatePoint: () => void
  onPointCreated: (pt: IOPointItem) => void
}

export function ConfigCardDialogs({
  controllerId,
  boardProfile,
  customBoardName,
  applyConfirmOpen,
  onCloseApplyConfirm,
  onConfirmApply,
  pendingProfile,
  onClosePendingProfile,
  onConfirmProfile,
  jsonOpen,
  onJsonOpenChange,
  jsonDraft,
  onJsonDraftChange,
  onApplyJson,
  createPointTarget,
  onCloseCreatePoint,
  onPointCreated,
}: ConfigCardDialogsProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [copiedJson, setCopiedJson] = React.useState(false)

  return (
    <>
      <ConfirmSheet
        open={applyConfirmOpen}
        onClose={onCloseApplyConfirm}
        onConfirm={onConfirmApply}
        variant="default"
        title={cfgT.applyConfirmTitle}
        description={cfgT.applyConfirmDesc}
        confirmLabel={cfgT.apply}
      />

      <ConfirmSheet
        open={pendingProfile !== null}
        onClose={onClosePendingProfile}
        onConfirm={() => pendingProfile && onConfirmProfile(pendingProfile)}
        variant="default"
        title={cfgT.switchProfileTitle}
        description={cfgT.switchProfileDesc.replace(
          "{{name}}",
          pendingProfile
            ? pendingProfile.is_custom || pendingProfile.id === "custom"
              ? customBoardName
              : pendingProfile.name
            : ""
        )}
        confirmLabel={cfgT.switchProfileConfirm}
      />

      <Dialog open={jsonOpen} onOpenChange={onJsonOpenChange}>
        <DialogContent className="max-w-2xl">
          <DialogHeader>
            <DialogTitle>{cfgT.advancedJson}</DialogTitle>
            <DialogDescription>{cfgT.advancedJsonDesc}</DialogDescription>
          </DialogHeader>
          <Textarea
            rows={14}
            value={jsonDraft}
            onChange={(e) => onJsonDraftChange(e.target.value)}
            className="font-mono text-xs"
          />
          <DialogFooter className="gap-2">
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                void copyText(jsonDraft).then((ok) => {
                  if (!ok) return
                  setCopiedJson(true)
                  setTimeout(() => setCopiedJson(false), 1500)
                })
              }}
            >
              {copiedJson ? <Check data-icon="inline-start" /> : <Copy data-icon="inline-start" />}
              <span>{copiedJson ? cfgT.copied : cfgT.copyJson}</span>
            </Button>
            <Button
              type="button"
              onClick={() => {
                try {
                  JSON.parse(jsonDraft)
                  onApplyJson(parseControllerUIConfig(jsonDraft, boardProfile))
                  onJsonOpenChange(false)
                } catch {
                  toast.error(cfgT.invalidJson)
                }
              }}
            >
              {cfgT.applyJsonToForm}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <IoPointUpsertSheet
        open={createPointTarget !== null}
        onClose={onCloseCreatePoint}
        controllerId={controllerId}
        onSaved={(created) => {
          if (created) onPointCreated(created)
        }}
      />
    </>
  )
}
