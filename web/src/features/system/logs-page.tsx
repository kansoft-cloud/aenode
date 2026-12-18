import * as React from "react"
import { ShieldAlert } from "lucide-react"
import { useSearchParams } from "react-router"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { EmptyState } from "@/shared/components/empty-state"
import { hasPermission } from "@/shared/lib/permissions"
import { ActivityLogsTab } from "./components/activity-logs-tab"
import { LogsTab } from "./components/logs-tab"

type LogKind = "system" | "automation"

export function LogsPage() {
  const { t } = useI18n()
  const { user } = useAuth()
  const [searchParams, setSearchParams] = useSearchParams()

  const perms = user?.role?.permissions
  const canReadSystem = hasPermission(perms, "system", "read")
  const canReadAutomation =
    hasPermission(perms, "automation", "read") ||
    hasPermission(perms, "device", "read")

  const availableTabs: LogKind[] = React.useMemo(() => {
    const list: LogKind[] = []
    if (canReadSystem) list.push("system")
    if (canReadAutomation) list.push("automation")
    return list
  }, [canReadSystem, canReadAutomation])

  const requestedTab = searchParams.get("tab")
  const activeTab: LogKind | null = React.useMemo(() => {
    if (availableTabs.length === 0) return null
    if (requestedTab === "system" || requestedTab === "automation") {
      if (availableTabs.includes(requestedTab)) return requestedTab
    }
    return availableTabs[0]
  }, [availableTabs, requestedTab])

  const handleTabChange = (next: string) => {
    if (next !== "system" && next !== "automation") return
    if (!availableTabs.includes(next)) return
    setSearchParams(
      (prev) => {
        const updated = new URLSearchParams(prev)
        updated.set("tab", next)
        return updated
      },
      { replace: true }
    )
  }

  const tabsNode =
    availableTabs.length > 1 && activeTab ? (
      <Tabs value={activeTab} onValueChange={handleTabChange}>
        <TabsList className="w-full sm:w-fit">
          <TabsTrigger value="system" className="flex-1 sm:flex-initial">
            {t.system.logs.system}
          </TabsTrigger>
          <TabsTrigger value="automation" className="flex-1 sm:flex-initial">
            {t.system.logs.automation}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    ) : null

  return (
    <div className="flex h-[calc(100dvh-10.5rem)] flex-col gap-4 md:h-[calc(100dvh-6.5rem)]">
      <div className="flex shrink-0 flex-col gap-3">
        <h1 className="text-xl font-bold tracking-tight">{t.nav.logs}</h1>
      </div>

      {!activeTab ? (
        <EmptyState icon={ShieldAlert} title={t.system.logs.noPermission} />
      ) : activeTab === "system" ? (
        <div className="flex min-h-0 flex-1 flex-col">
          <LogsTab headerTabs={tabsNode} />
        </div>
      ) : (
        <div className="flex min-h-0 flex-1 flex-col">
          <ActivityLogsTab headerTabs={tabsNode} />
        </div>
      )}
    </div>
  )
}
