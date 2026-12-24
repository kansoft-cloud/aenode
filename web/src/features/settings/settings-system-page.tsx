import { useI18n } from "@/i18n"
import { SystemUpdatePanel } from "./components/system-update-panel"

export function SettingsSystemPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h2 className="text-lg font-semibold tracking-tight">
        {t.settings.tabs.system}
      </h2>
      <SystemUpdatePanel />
    </div>
  )
}
