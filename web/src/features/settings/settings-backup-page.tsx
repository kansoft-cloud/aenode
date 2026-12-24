import { useI18n } from "@/i18n"
import { BackupPanel } from "./components/backup-panel"

export function SettingsBackupPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h2 className="hidden text-lg font-semibold tracking-tight md:block">
        {t.settings.tabs.backup}
      </h2>
      <BackupPanel />
    </div>
  )
}
