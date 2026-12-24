import { useI18n } from "@/i18n"
import { CloudPanel } from "./components/cloud-panel"

export function SettingsCloudPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h2 className="hidden text-lg font-semibold tracking-tight md:block">
        {t.settings.tabs.cloud}
      </h2>
      <CloudPanel />
    </div>
  )
}
