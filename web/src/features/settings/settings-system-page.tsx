import * as React from "react"
import { RotateCcw } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { useAuth } from "@/features/auth/auth-context"
import { resetAllControllerNetworkMetrics } from "@/features/system/system-api"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { hasPermission } from "@/shared/lib/permissions"
import { SystemUpdatePanel } from "./components/system-update-panel"

export function SettingsSystemPage() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canResetNetwork =
    hasPermission(user?.role?.permissions, "controller", "manage") ||
    hasPermission(user?.role?.permissions, "system", "manage")

  const [confirmResetOpen, setConfirmResetOpen] = React.useState(false)
  const [resetting, setResetting] = React.useState(false)

  const handleConfirmReset = async () => {
    setResetting(true)
    try {
      await resetAllControllerNetworkMetrics()
      toast.success(t.settings.systemNetwork.resetSuccess)
      setConfirmResetOpen(false)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setResetting(false)
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <h2 className="hidden text-lg font-semibold tracking-tight md:block">
        {t.settings.tabs.system}
      </h2>
      <SystemUpdatePanel />

      {canResetNetwork && (
        <Card size="sm">
          <CardHeader>
            <CardTitle className="text-base">{t.settings.systemNetwork.title}</CardTitle>
            <CardDescription>{t.settings.systemNetwork.description}</CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onClick={() => setConfirmResetOpen(true)}
            >
              <RotateCcw data-icon="inline-start" />
              <span>{t.settings.systemNetwork.resetButton}</span>
            </Button>
          </CardContent>
        </Card>
      )}

      <ConfirmSheet
        open={confirmResetOpen}
        onClose={() => setConfirmResetOpen(false)}
        onConfirm={() => void handleConfirmReset()}
        title={t.settings.systemNetwork.confirmTitle}
        description={t.settings.systemNetwork.confirmDescription}
        confirmLabel={t.settings.systemNetwork.resetButton}
        variant="destructive"
        loading={resetting}
      />
    </div>
  )
}
