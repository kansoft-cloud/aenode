import * as React from "react"
import {
  AlertTriangle,
  DatabaseBackup,
  Download,
  FileArchive,
  Upload,
} from "lucide-react"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { withBasePath } from "@/shared/lib/base-path"
import {
  downloadBackupArchive,
  fetchHealthStartedAt,
  uploadBackupArchive,
} from "../settings-api"

const RESTART_POLL_INITIAL_DELAY_MS = 600
const RESTART_POLL_INTERVAL_MS = 500
const RESTART_POLL_TIMEOUT_MS = 30_000
const RESTART_MIN_TOAST_MS = 1500

export function BackupPanel() {
  const { t, tError } = useI18n()
  const [exporting, setExporting] = React.useState(false)
  const [selectedFile, setSelectedFile] = React.useState<File | null>(null)
  const [confirmOpen, setConfirmOpen] = React.useState(false)
  const [importing, setImporting] = React.useState(false)
  const [restarting, setRestarting] = React.useState(false)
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

  const handleImport = async () => {
    if (!selectedFile) return
    setImporting(true)
    try {
      const prevStartedAt = await fetchHealthStartedAt().catch(() => null)
      await uploadBackupArchive(selectedFile)
      toast.success(t.system.backup.importSuccess)
      setSelectedFile(null)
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

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <div className="flex items-center gap-2.5">
            <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-emerald-500/15 text-emerald-600 dark:text-emerald-400">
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

        <div className="flex min-w-0 max-w-lg items-center">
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
          <label className="flex cursor-pointer flex-col items-center justify-center gap-2 rounded-lg border border-dashed bg-muted/20 px-4 py-5 text-center transition-colors hover:bg-muted/40">
            <FileArchive className="size-5 text-muted-foreground" />
            <span className="max-w-full truncate text-xs font-medium text-foreground">
              {selectedFile ? selectedFile.name : ".db.gz / .gz"}
            </span>
            <input
              type="file"
              accept=".gz,.db.gz"
              className="sr-only"
              onChange={(e) => setSelectedFile(e.target.files?.[0] ?? null)}
            />
          </label>

          <Alert>
            <AlertTriangle className="size-4" />
            <AlertDescription className="text-xs">
              {t.system.backup.importConfirm}
            </AlertDescription>
          </Alert>

          <div className="flex justify-end">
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
