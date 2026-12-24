import { useI18n } from "@/i18n"
import { ControlTab } from "./components/control-tab"

export function OperationsPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-xl font-bold tracking-tight">{t.nav.operations}</h1>
      <ControlTab />
    </div>
  )
}
