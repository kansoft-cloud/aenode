import { useI18n } from "@/i18n"
import { AutomationsTab } from "./components/automations-tab"

export function AutomationsPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-xl font-bold tracking-tight">{t.nav.automations}</h1>
      <AutomationsTab />
    </div>
  )
}
