import { useI18n } from "@/i18n"
import { ControllersTab } from "./components/controllers-tab"

export function ControllersPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-xl font-bold tracking-tight">{t.nav.controllers}</h1>
      <ControllersTab />
    </div>
  )
}
