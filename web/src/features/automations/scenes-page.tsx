import { useI18n } from "@/i18n"
import { ScenesTab } from "./components/scenes-tab"

export function ScenesPage() {
  const { t } = useI18n()

  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-xl font-bold tracking-tight">{t.nav.scenes}</h1>
      <ScenesTab />
    </div>
  )
}
