import * as React from "react"
import {
  DatabaseBackup,
  Download,
  FileArchive,
  Upload,
  X,
} from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { withBasePath } from "@/shared/lib/base-path"
import { formatBytes } from "@/shared/lib/format"
import {
  downloadBackupArchive,
  fetchHealthStartedAt,
  uploadBackupArchive,
} from "../settings-api"
import { CloudBackupSection } from "./cloud-backup-section"

const RESTART_POLL_INITIAL_DELAY_MS = 600
const RESTART_POLL_INTERVAL_MS = 500
const RESTART_POLL_TIMEOUT_MS = 30_000
const RESTART_MIN_TOAST_MS = 1500

export function BackupPanel() {
  const { t, tError } = useI18n()
  const [exporting, setExporting] = React.useState(false)
  const [selectedFile, setSelectedFile] = React.useState<File | null>(null)
  const [fileError, setFileError] = React.useState<string | null>(null)
  const [dragging, setDragging] = React.useState(false)
  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [importing, setImporting] = React.useState(false)
  const [restarting, setRestarting] = React.useState(false)
  const fileInputRef = React.useRef<HTMLInputElement>(null)
  const mountedRef = React.useRef(true)

  React.useEffect(() => {
    mountedRef.current = true
    return () => {
      mountedRef.current = false
    }
  }, [])

  const handleExport = async () => {
    setExporting(true)
    try {
      await downloadBackupArchive()
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setExporting(false)
    }
  }

  const waitForRestartAndReload = async (prevStartedAt: string | null) => {
    const sleep = (ms: number) =>
      new Promise<void>((resolve) => setTimeout(resolve, ms))

    const started = Date.now()
    await sleep(RESTART_POLL_INITIAL_DELAY_MS)
    let sawDown = false

    while (mountedRef.current && Date.now() - started < RESTART_POLL_TIMEOUT_MS) {
      try {
        const nextStartedAt = await fetchHealthStartedAt()
        if (
          sawDown ||
          !prevStartedAt ||
          (nextStartedAt && nextStartedAt !== prevStartedAt)
        ) {
          const remaining = RESTART_MIN_TOAST_MS - (Date.now() - started)
          if (remaining > 0) {
            await sleep(remaining)
          }
          if (!mountedRef.current) return
          window.location.replace(withBasePath("/"))
          return
        }
      } catch {
        sawDown = true
      }
      await sleep(RESTART_POLL_INTERVAL_MS)
    }

    if (mountedRef.current) {
      setRestarting(false)
      toast.error(t.system.backup.importRestartTimeout)
    }
  }

  const clearFile = () => {
    setSelectedFile(null)
    setFileError(null)
    setDragging(false)
    if (fileInputRef.current) {
      fileInputRef.current.value = ""
    }
  }

  const selectFile = (candidate: File | null) => {
    if (!candidate) return
    if (!candidate.name.toLowerCase().endsWith(".gz")) {
      setSelectedFile(null)
      if (fileInputRef.current) fileInputRef.current.value = ""
      setFileError(t.system.backup.importExtError)
      return
    }
    if (candidate.size === 0) {
      setSelectedFile(null)
      if (fileInputRef.current) fileInputRef.current.value = ""
      setFileError(t.system.backup.importEmptyError)
      return
    }
    setSelectedFile(candidate)
    setFileError(null)
  }

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    if (importing || restarting) return
    selectFile(e.dataTransfer.files?.[0] ?? null)
  }

  const handleImport = async () => {
    if (!selectedFile) return
    setImporting(true)
    try {
      const prevStartedAt = await fetchHealthStartedAt().catch(() => null)
      await uploadBackupArchive(selectedFile)
      toast.success(t.system.backup.importSuccess)
      clearFile()
      setConfirmOpen(false)
      setRestarting(true)
      void waitForRestartAndReload(prevStartedAt)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setImporting(false)
    }
  }

  return (
    <div className="flex flex-col gap-5">
      <Separator />

      <CloudBackupSection disabled={exporting || importing || restarting} />

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <div className="flex items-center gap-2.5">
            <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
              <DatabaseBackup className="size-4" />
            </div>
            <h3 className="text-sm font-medium">
              {t.system.backup.exportTitle}
            </h3>
          </div>
          <p className="text-sm text-muted-foreground">
            {t.system.backup.exportDesc}
          </p>
        </div>

        <div className="flex min-w-0 max-w-lg items-center justify-end">
          <Button
            type="button"
            onClick={() => void handleExport()}
            disabled={exporting || importing || restarting}
          >
            {exporting ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <Download data-icon="inline-start" />
            )}
            <span>{t.system.backup.exportBtn}</span>
          </Button>
        </div>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <div className="flex items-center gap-2.5">
            <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-destructive/10 text-destructive">
              <Upload className="size-4" />
            </div>
            <h3 className="text-sm font-medium">
              {t.system.backup.importTitle}
            </h3>
          </div>
          <p className="text-sm text-muted-foreground">
            {t.system.backup.importDesc}
          </p>
        </div>

        <div className="flex min-w-0 max-w-lg flex-col gap-3">
          <input
            ref={fileInputRef}
            id="backup-restore-file"
            type="file"
            accept=".gz,.db.gz"
            className="sr-only"
            disabled={importing || restarting}
            onChange={(e) => selectFile(e.target.files?.[0] ?? null)}
          />

          <div
            onDragOver={(e) => {
              e.preventDefault()
              if (!importing && !restarting) setDragging(true)
            }}
            onDragLeave={(e) => {
              if (!e.currentTarget.contains(e.relatedTarget as Node | null)) {
                setDragging(false)
              }
            }}
            onDrop={handleDrop}
            className={cn(
              "rounded-lg border border-dashed transition-colors",
              dragging
                ? "border-primary bg-primary/14 dark:border-emerald-400/70 dark:bg-emerald-500/14"
                : "border-border bg-muted/20 hover:border-primary/65 hover:bg-muted/30",
              fileError && "border-destructive",
              (importing || restarting) && "pointer-events-none opacity-60"
            )}
          >
            {selectedFile ? (
              <div className="flex items-center gap-3 px-4 py-4">
                <div className="flex size-9 shrink-0 items-center justify-center rounded-md bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                  <FileArchive className="size-4" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium text-foreground">
                    {selectedFile.name}
                  </p>
                  <p className="text-xs text-muted-foreground">
                    {formatBytes(selectedFile.size)} ·{" "}
                    {t.system.backup.importReplaceHint}
                  </p>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  disabled={importing || restarting}
                  aria-label={t.system.backup.importRemoveFile}
                  onClick={clearFile}
                >
                  <X className="size-4" />
                </Button>
              </div>
            ) : (
              <label
                htmlFor="backup-restore-file"
                className="flex cursor-pointer flex-col items-center justify-center gap-2 px-4 py-6 text-center"
              >
                <div className="flex size-9 items-center justify-center rounded-full bg-muted text-muted-foreground">
                  <FileArchive className="size-4" />
                </div>
                <div className="flex flex-col gap-0.5">
                  <span className="text-sm font-medium text-foreground">
                    {t.system.backup.importDropPrompt}
                  </span>
                  <span className="text-xs text-muted-foreground">
                    {t.system.backup.importDropHint}
                  </span>
                </div>
              </label>
            )}
          </div>

          {fileError && <p className="text-xs text-destructive">{fileError}</p>}

          <div className="flex items-center justify-end">
            <Button
              type="button"
              variant="destructive"
              disabled={!selectedFile || importing || restarting}
              onClick={() => setConfirmOpen(true)}
            >
              {importing || restarting ? (
                <Spinner data-icon="inline-start" />
              ) : (
                <Upload data-icon="inline-start" />
              )}
              <span>{t.system.backup.importBtn}</span>
            </Button>
          </div>
        </div>
      </section>

      <ConfirmSheet
        open={confirmOpen}
        onClose={() => setConfirmOpen(false)}
        onConfirm={() => void handleImport()}
        title={t.system.backup.importTitle}
        description={t.system.backup.importConfirm}
        loading={importing}
      />
    </div>
  )
}
