import type * as React from "react"
import { Navigate, useSearchParams } from "react-router"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { ActivityLogsTab } from "./components/activity-logs-tab"
import { LogsTab } from "./components/logs-tab"

function LogPageShell({
  title,
  children,
}: {
  title: string
  children: React.ReactNode
}) {
  return (
    <div className="flex h-[calc(100dvh-10.5rem)] flex-col gap-4 md:h-[calc(100dvh-6.5rem)]">
      <div className="flex shrink-0 flex-col gap-3">
        <h1 className="text-xl font-bold tracking-tight">{title}</h1>
      </div>
      <div className="flex min-h-0 flex-1 flex-col">{children}</div>
    </div>
  )
}

export function SystemLogsPage() {
  const { t } = useI18n()
  return (
    <LogPageShell title={t.system.logs.system}>
      <LogsTab />
    </LogPageShell>
  )
}

export function ActivityLogsPage() {
  const { t } = useI18n()
  return (
    <LogPageShell title={t.system.logs.automation}>
      <ActivityLogsTab />
    </LogPageShell>
  )
}

export function LogsRedirectPage() {
  const { user } = useAuth()
  const [searchParams] = useSearchParams()
  const perms = user?.role?.permissions
  const canReadSystem = hasPermission(perms, "system", "read")
  const canReadAutomation = hasPermission(perms, "automation", "read")

  if (searchParams.get("tab") === "automation" && canReadAutomation) {
    return <Navigate to="/logs/activity" replace />
  }
  if (canReadSystem) {
    return <Navigate to="/logs/system" replace />
  }
  return <Navigate to="/logs/activity" replace />
}
