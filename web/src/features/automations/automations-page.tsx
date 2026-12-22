import * as React from "react"
import { Plus } from "lucide-react"
import { useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useAuth } from "@/features/auth/auth-context"
import { useIsMobile } from "@/hooks/use-mobile"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { AutomationsTab } from "./components/automations-tab"
import { ScenesTab } from "./components/scenes-tab"

export function AutomationsPage() {
  const { t } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "automation", "manage")
  const navigate = useNavigate()
  const isMobile = useIsMobile()
  const [tab, setTab] = React.useState<"automations" | "scenes">("automations")

  if (!isMobile) {
    return (
      <div className="flex flex-col gap-4">
        <h1 className="text-xl font-bold tracking-tight">{t.nav.automations}</h1>
        <AutomationsTab />
      </div>
    )
  }

  return (
    <div className="flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <h1 className="truncate text-xl font-bold tracking-tight">{t.automations.title}</h1>
        {canManage && (
          <Button
            type="button"
            size="sm"
            onClick={() =>
              tab === "automations"
                ? navigate("/automations/new")
                : navigate("/scenes/new", { state: { from: "/automations" } })
            }
          >
            <Plus data-icon="inline-start" />
            <span>
              {tab === "automations" ? t.automations.workflows.add : t.automations.scenes.add}
            </span>
          </Button>
        )}
      </div>

      <Tabs
        value={tab}
        onValueChange={(v) => setTab(v as "automations" | "scenes")}
        className="gap-4"
      >
        <TabsList className="w-full sm:w-fit">
          <TabsTrigger value="automations" className="flex-1 sm:flex-initial">
            {t.automations.tabs.rules}
          </TabsTrigger>
          <TabsTrigger value="scenes" className="flex-1 sm:flex-initial">
            {t.automations.tabs.scenes}
          </TabsTrigger>
        </TabsList>

        <TabsContent value="automations">
          <AutomationsTab showAddButton={false} />
        </TabsContent>
        <TabsContent value="scenes">
          <ScenesTab showAddButton={false} />
        </TabsContent>
      </Tabs>
    </div>
  )
}
