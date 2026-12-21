import * as React from "react"
import { FileCode2, Upload, X } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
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
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { uploadControllerFirmware } from "../system-api"

const MAX_FIRMWARE_BYTES = 4 * 1024 * 1024

function formatFileSize(bytes: number): string {
  if (bytes >= 1024 * 1024) {
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
  }
  return `${Math.max(1, Math.round(bytes / 1024))} KB`
}

type Props = {
  open: boolean
  onOpenChange: (open: boolean) => void
  controllerId: string
  isOnline: boolean
  currentVersion?: string
  onDispatched: () => void
}

export function ControllerFirmwareDialog({
  open,
  onOpenChange,
  controllerId,
  isOnline,
  currentVersion,
  onDispatched,
}: Props) {
  const { t } = useI18n()
  const fwText = t.system.controllers.firmwareUpdate
  const inputRef = React.useRef<HTMLInputElement>(null)
  const [file, setFile] = React.useState<File | null>(null)
  const [fileError, setFileError] = React.useState<string | null>(null)
  const [dragging, setDragging] = React.useState(false)
  const [uploading, setUploading] = React.useState(false)

  const resetState = () => {
    setFile(null)
    setFileError(null)
    setDragging(false)
    if (inputRef.current) {
      inputRef.current.value = ""
    }
  }

  const handleOpenChange = (nextOpen: boolean) => {
    if (uploading) return
    if (!nextOpen) {
      resetState()
    }
    onOpenChange(nextOpen)
  }

  const selectFile = (candidate: File | null) => {
    if (!candidate) return
    if (!candidate.name.toLowerCase().endsWith(".bin")) {
      setFile(null)
      setFileError(fwText.extError)
      return
    }
    if (candidate.size === 0 || candidate.size > MAX_FIRMWARE_BYTES) {
      setFile(null)
      setFileError(fwText.sizeError)
      return
    }
    setFile(candidate)
    setFileError(null)
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    if (uploading) return
    selectFile(e.dataTransfer.files?.[0] ?? null)
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!file || uploading) return
    if (!isOnline) {
      toast.error(fwText.offlineError)
      return
    }

    setUploading(true)
    try {
      await uploadControllerFirmware(controllerId, file)
      toast.success(fwText.dispatched)
      resetState()
      onDispatched()
      onOpenChange(false)
    } catch (err) {
      toast.error(err instanceof Error ? err.message : fwText.uploadError)
    } finally {
      setUploading(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={(e) => void handleSubmit(e)} className="flex flex-col gap-4">
          <DialogHeader>
            <DialogTitle>{fwText.title}</DialogTitle>
            <DialogDescription>{fwText.description}</DialogDescription>
          </DialogHeader>

          {currentVersion && (
            <div className="flex items-center gap-2 text-xs text-muted-foreground">
              <span>{fwText.currentVersion}</span>
              <Badge variant="secondary" className="font-mono">
                {currentVersion}
              </Badge>
            </div>
          )}

          <div className="flex flex-col gap-1.5">
            <input
              ref={inputRef}
              id="controller-firmware-file"
              type="file"
              accept=".bin,application/octet-stream"
              className="sr-only"
              disabled={uploading}
              onChange={(e) => selectFile(e.target.files?.[0] ?? null)}
            />

            {file ? (
              <div className="flex items-center gap-3 rounded-lg border bg-muted/30 p-3">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-md bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                  <FileCode2 className="size-4" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium text-foreground">{file.name}</p>
                  <p className="text-xs text-muted-foreground">{formatFileSize(file.size)}</p>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  disabled={uploading}
                  aria-label={fwText.removeFile}
                  onClick={resetState}
                >
                  <X className="size-4" />
                </Button>
              </div>
            ) : (
              <label
                htmlFor="controller-firmware-file"
                onDragOver={(e) => {
                  e.preventDefault()
                  if (!uploading) setDragging(true)
                }}
                onDragLeave={() => setDragging(false)}
                onDrop={handleDrop}
                className={cn(
                  "flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border border-dashed px-4 py-6 text-center transition-colors",
                  dragging
                    ? "border-primary bg-primary/14 dark:border-emerald-400/70 dark:bg-emerald-500/14"
                    : "border-border hover:border-primary/55 hover:bg-muted/30",
                  fileError && "border-destructive",
                  uploading && "pointer-events-none opacity-60"
                )}
              >
                <div className="flex size-9 items-center justify-center rounded-full bg-muted text-muted-foreground">
                  <Upload className="size-4" />
                </div>
                <div className="flex flex-col gap-0.5">
                  <span className="text-sm font-medium text-foreground">{fwText.dropPrompt}</span>
                  <span className="text-xs text-muted-foreground">{fwText.dropHint}</span>
                </div>
              </label>
            )}

            {fileError && <p className="text-xs text-destructive">{fileError}</p>}
          </div>

          <DialogFooter>
            <Button
              type="button"
              variant="outline"
              disabled={uploading}
              onClick={() => handleOpenChange(false)}
            >
              {t.common.cancel}
            </Button>
            <Button type="submit" disabled={!file || uploading || !isOnline}>
              {uploading ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <Upload data-icon="inline-start" />
              )}
              <span>{uploading ? fwText.uploading : fwText.submit}</span>
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
