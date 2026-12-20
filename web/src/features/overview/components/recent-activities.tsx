import { CheckCircle2, ChevronRight, XCircle } from "lucide-react"
import { useNavigate } from "react-router"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { formatDateTimeFull, formatRelativeTime } from "@/shared/lib/format"
import type { OverviewRecentActivity } from "../types"

interface RecentActivitiesProps {
  activities: OverviewRecentActivity[]
}

function getSourceLabel(
  sourceType: string,
  sources: { rule: string; scene: string; manual: string; system: string }
): string {
  switch (sourceType) {
    case "rule":
    case "automation_rule":
      return sources.rule
    case "scene":
      return sources.scene
    case "manual":
      return sources.manual
    default:
      return sources.system
  }
}

export function RecentActivities({ activities }: RecentActivitiesProps) {
  const { locale, t } = useI18n()
  const navigate = useNavigate()

  return (
    <Card className="flex h-full flex-col">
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
      <CardContent className="flex flex-1 flex-col">
        {activities.length === 0 ? (
          <div className="flex flex-1 items-center justify-center py-10 text-sm text-muted-foreground">
            {t.overview.activities.empty}
          </div>
        ) : (
          <ul className="divide-y">
            {activities.map((act) => {
              const isFailure = act.status === "failure" || act.status === "error"
              const sourceLabel = getSourceLabel(
                act.source_type,
                t.overview.activities.sources
              )
              const showSubtitle =
                Boolean(act.subtitle) &&
                act.subtitle.trim().toLowerCase() !==
                  act.title.trim().toLowerCase()
              const relTime = formatRelativeTime(act.created_at, locale)
              const fullTime = formatDateTimeFull(act.created_at, locale)

              return (
                <li
                  key={act.id}
                  className="flex items-start gap-3 py-2.5 first:pt-0.5 last:pb-0.5"
                >
                  {isFailure ? (
                    <XCircle className="mt-0.5 size-4 shrink-0 text-destructive" />
                  ) : (
                    <CheckCircle2 className="mt-0.5 size-4 shrink-0 text-emerald-700 dark:text-emerald-400" />
                  )}
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <p className="truncate text-sm font-medium">{act.title}</p>
                      <Badge
                        variant="secondary"
                        className="h-4 shrink-0 px-1.5 text-[10px] font-medium"
                      >
                        {sourceLabel}
                      </Badge>
                    </div>
                    {showSubtitle && (
                      <p className="truncate text-xs text-muted-foreground">
                        {act.subtitle}
                      </p>
                    )}
                  </div>
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span className="shrink-0 cursor-default pt-0.5 text-[11px] text-muted-foreground tabular-nums">
                        {relTime}
                      </span>
                    </TooltipTrigger>
                    {fullTime && (
                      <TooltipContent side="left">{fullTime}</TooltipContent>
                    )}
                  </Tooltip>
                </li>
              )
            })}
          </ul>
        )}
      </CardContent>
    </Card>
  )
}
