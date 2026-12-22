import * as React from "react"
import {
  CheckCircle2,
  Download,
  Monitor,
  RefreshCw,
  Smartphone,
} from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { installPwa, updatePwa, usePwa } from "@/shared/lib/pwa"

function renderBold(text: string): React.ReactNode {
  return text.split(/(\*\*[^*]+\*\*)/g).map((part, idx) =>
    part.startsWith("**") && part.endsWith("**") ? (
      <strong key={idx} className="font-semibold text-foreground">
        {part.slice(2, -2)}
      </strong>
    ) : (
      part
    )
  )
}

export function SettingsAppPage() {
  const { t } = useI18n()
  const { canInstall, isInstalled, hasUpdate, isIos } = usePwa()
  const [installing, setInstalling] = React.useState(false)
  const [updating, setUpdating] = React.useState(false)

  const handleInstall = async () => {
    setInstalling(true)
    try {
      const outcome = await installPwa()
      if (outcome === "accepted") {
        toast.success(t.settings.app.installSuccess)
      }
    } finally {
      setInstalling(false)
    }
  }

  const handleUpdate = async () => {
    setUpdating(true)
    try {
      await updatePwa()
    } catch {
      setUpdating(false)
      toast.error(t.settings.app.updateFailed)
    }
  }

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <h2 className="text-lg font-semibold tracking-tight">
          {t.settings.tabs.app}
        </h2>

        <Badge variant={isInstalled ? "default" : "secondary"}>
          {isInstalled
            ? t.settings.app.statusInstalled
            : t.settings.app.statusBrowser}
        </Badge>
      </div>

      <Separator />

      {(isInstalled || canInstall) && (
        <>
          <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
            <h3 className="text-sm font-medium">{t.settings.app.installTitle}</h3>

            <div className="flex min-w-0 max-w-lg flex-col items-start gap-2">
              {isInstalled ? (
                <div className="flex items-center gap-2 rounded-lg border bg-muted/40 px-3 py-2 text-sm text-foreground">
                  <CheckCircle2 className="size-4 shrink-0 text-primary dark:text-emerald-400" />
                  <span>{t.settings.app.alreadyInstalled}</span>
                </div>
              ) : (
                <Button
                  type="button"
                  disabled={installing}
                  onClick={() => void handleInstall()}
                >
                  {installing ? (
                    <Spinner data-icon="inline-start" />
                  ) : (
                    <Download data-icon="inline-start" />
                  )}
                  <span>{t.settings.app.installButton}</span>
                </Button>
              )}
            </div>
          </section>

          <Separator />
        </>
      )}

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <h3 className="text-sm font-medium">{t.settings.app.guideTitle}</h3>

        <div className="grid gap-3 @lg:grid-cols-2">
          <div
            className={`rounded-xl border p-4 ${
              isIos ? "border-primary/40 bg-primary/5" : "bg-muted/20"
            }`}
          >
            <div className="mb-2.5 flex items-center gap-2 text-sm font-medium">
              <Smartphone className="size-4 shrink-0 text-primary dark:text-emerald-400" />
              <span>{t.settings.app.iosTitle}</span>
            </div>
            <ol className="list-decimal space-y-1.5 pl-4 text-sm text-muted-foreground">
              <li>{renderBold(t.settings.app.iosStep1)}</li>
              <li>{renderBold(t.settings.app.iosStep2)}</li>
              <li>{renderBold(t.settings.app.iosStep3)}</li>
            </ol>
          </div>

          <div
            className={`rounded-xl border p-4 ${
              !isIos ? "border-primary/40 bg-primary/5" : "bg-muted/20"
            }`}
          >
            <div className="mb-2.5 flex items-center gap-2 text-sm font-medium">
              <Monitor className="size-4 shrink-0 text-primary dark:text-emerald-400" />
              <span>{t.settings.app.chromeTitle}</span>
            </div>
            <ol className="list-decimal space-y-1.5 pl-4 text-sm text-muted-foreground">
              <li>{renderBold(t.settings.app.chromeStep1)}</li>
              <li>{renderBold(t.settings.app.chromeStep2)}</li>
              <li>{renderBold(t.settings.app.chromeStep3)}</li>
            </ol>
          </div>
        </div>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <h3 className="text-sm font-medium">{t.settings.app.updateTitle}</h3>

        <div className="flex min-w-0 max-w-lg flex-col items-start gap-2">
          <Button
            type="button"
            variant={hasUpdate ? "default" : "outline"}
            disabled={updating}
            onClick={() => void handleUpdate()}
          >
            {updating ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <RefreshCw data-icon="inline-start" />
            )}
            <span>
              {hasUpdate
                ? t.settings.app.installUpdate
                : t.settings.app.checkUpdate}
            </span>
          </Button>

          {hasUpdate && (
            <p className="text-xs font-medium text-primary dark:text-emerald-400">
              {t.settings.app.updateAvailableHint}
            </p>
          )}
        </div>
      </section>
    </div>
  )
}
