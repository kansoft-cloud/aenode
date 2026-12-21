import * as React from "react"
import { Check, ClipboardPaste, Copy } from "lucide-react"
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
import { Spinner } from "@/components/ui/spinner"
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
  savingJson?: boolean
  onSaveJson: (next: ControllerUIConfig) => Promise<boolean>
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
  savingJson = false,
  onSaveJson,
  createPointTarget,
  onCloseCreatePoint,
  onPointCreated,
}: ConfigCardDialogsProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config
  const [copiedJson, setCopiedJson] = React.useState(false)
  const [jsonError, setJsonError] = React.useState<string | null>(null)

  const validateJsonDraft = (raw: string): { ok: true } | { ok: false; message: string } => {
    try {
      const parsed: unknown = JSON.parse(raw)
      if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) {
        return { ok: false, message: cfgT.invalidJson }
      }
      return { ok: true }
    } catch {
      return { ok: false, message: cfgT.invalidJson }
    }
  }

  const handlePasteJson = async () => {
    if (!navigator.clipboard?.readText) {
      toast.error(cfgT.pasteFailed)
      return
    }
    try {
      const text = await navigator.clipboard.readText()
      if (!text.trim()) {
        toast.error(cfgT.pasteFailed)
        return
      }
      onJsonDraftChange(text)
      const check = validateJsonDraft(text)
      setJsonError(check.ok ? null : check.message)
      toast.success(cfgT.pasted)
    } catch {
      toast.error(cfgT.pasteFailed)
    }
  }

  const handleSaveJson = async () => {
    const check = validateJsonDraft(jsonDraft)
    if (!check.ok) {
      setJsonError(check.message)
      toast.error(check.message)
      return
    }
    setJsonError(null)
    const ok = await onSaveJson(parseControllerUIConfig(jsonDraft, boardProfile))
    if (ok) {
      onJsonOpenChange(false)
    }
  }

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

      <Dialog
        open={jsonOpen}
        onOpenChange={(open) => {
          setJsonError(null)
          onJsonOpenChange(open)
        }}
      >
        <DialogContent className="flex max-h-[85dvh] max-w-2xl flex-col overflow-hidden">
          <DialogHeader className="shrink-0">
            <DialogTitle>{cfgT.advancedJson}</DialogTitle>
            <DialogDescription>{cfgT.advancedJsonDesc}</DialogDescription>
          </DialogHeader>
          <div className="flex min-h-0 flex-1 flex-col gap-2">
            <Textarea
              value={jsonDraft}
              onChange={(e) => {
                onJsonDraftChange(e.target.value)
                setJsonError(null)
              }}
              aria-invalid={Boolean(jsonError)}
              spellCheck={false}
              className="h-[48dvh] min-h-48 max-h-full field-sizing-fixed flex-1 resize-none overflow-y-auto font-mono text-xs"
            />
            {jsonError && (
              <p className="shrink-0 text-xs text-destructive">{jsonError}</p>
            )}
          </div>
          <DialogFooter className="shrink-0 flex-row flex-wrap items-center justify-between gap-2 sm:justify-between">
            <div className="flex items-center gap-2">
              <Button
                type="button"
                size="sm"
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
                size="sm"
                variant="outline"
                disabled={savingJson}
                onClick={() => void handlePasteJson()}
              >
                <ClipboardPaste data-icon="inline-start" />
                <span>{cfgT.pasteJson}</span>
              </Button>
            </div>
            <Button
              type="button"
              size="sm"
              disabled={savingJson || !jsonDraft.trim()}
              onClick={() => void handleSaveJson()}
            >
              {savingJson && <Spinner data-icon="inline-start" />}
              <span>{t.common.save}</span>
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
