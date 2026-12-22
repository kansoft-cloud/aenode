import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { formatCountdownSec } from "../lib/scene-status"
import type { StartupStatusSnapshot } from "../types"

interface StartupCheckBannerProps {
  status: StartupStatusSnapshot | null
  remainingSec: number
}

export function StartupCheckBanner({ status, remainingSec }: StartupCheckBannerProps) {
  const { t } = useI18n()

  const waitingCount =
    (status?.waiting_automations?.length ?? 0) + (status?.waiting_scenes?.length ?? 0)
  if (!status?.active || waitingCount === 0 || remainingSec <= 0) {
    return null
  }

  return (
    <Alert className="border-amber-500/40 bg-amber-500/10 text-amber-950 dark:text-amber-100">
      <Spinner className="text-amber-600 dark:text-amber-400" />
      <AlertTitle>{t.automations.scenes.startupCheckTitle}</AlertTitle>
      <AlertDescription>
        {t.automations.scenes.startupCheckDesc.replace(
          "{{time}}",
          formatCountdownSec(remainingSec)
        )}
      </AlertDescription>
    </Alert>
  )
}
