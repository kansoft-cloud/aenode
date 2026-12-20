import { CheckCircle2, ChevronRight, XCircle } from "lucide-react"
import { useNavigate } from "react-router"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { formatTimeShort } from "@/shared/lib/format"
import type { OverviewRecentActivity } from "../types"

interface RecentActivitiesProps {
  activities: OverviewRecentActivity[]
}

export function RecentActivities({ activities }: RecentActivitiesProps) {
  const { locale, t } = useI18n()
  const navigate = useNavigate()

  return (
    <Card className="h-full">
      <CardHeader>
        <CardTitle>{t.overview.activities.title}</CardTitle>
        <CardAction>
          <Button
            type="button"
            variant="ghost"
            size="xs"
            onClick={() => navigate("/logs")}
            className="text-muted-foreground"
          >
            <span>{t.overview.activities.viewAll}</span>
            <ChevronRight data-icon="inline-end" />
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent>

      {activities.length === 0 ? (
        <div className="flex flex-1 items-center justify-center py-10 text-sm text-muted-foreground">
          {t.overview.activities.empty}
        </div>
      ) : (
        <ul className="divide-y">
          {activities.map((act) => {
            const isFailure = act.status === "failure"
            return (
              <li
                key={act.id}
                className="flex items-start gap-3 py-3 first:pt-1 last:pb-1"
              >
                {isFailure ? (
                  <XCircle className="mt-0.5 size-4 shrink-0 text-destructive" />
                ) : (
                  <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
                )}
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{act.title}</p>
                  {act.subtitle && (
                    <p className="truncate text-xs text-muted-foreground">
                      {act.subtitle}
                    </p>
                  )}
                </div>
                <span className="shrink-0 text-[11px] text-muted-foreground tabular-nums">
                  {formatTimeShort(act.created_at, locale)}
                </span>
              </li>
            )
          })}
        </ul>
      )}
      </CardContent>
    </Card>
  )
}
