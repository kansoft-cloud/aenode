import { useI18n } from "@/i18n"
import { AutomationsTab } from "./components/automations-tab"

export function AutomationsPage() {
  const { t } = useI18n()

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-4 md:flex-none">
      <h1 className="shrink-0 text-xl font-bold tracking-tight">{t.nav.automations}</h1>
      <div className="-mx-4 -mt-1 min-h-0 flex-1 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-4 md:mx-0 md:mt-0 md:overflow-visible md:px-0 md:pt-0 md:pb-0">
        <AutomationsTab />
      </div>
    </div>
  )
}
