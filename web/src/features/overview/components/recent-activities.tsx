import { ChevronRight } from "lucide-react"
import { useNavigate } from "react-router"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { cn } from "@/lib/utils"
import { useI18n } from "@/i18n"
import { StatusBadge } from "@/shared/components/status-badge"
import { formatDateTimeFull, formatDurationMs } from "@/shared/lib/format"
import type { OverviewRecentActivity } from "../types"

interface RecentActivitiesProps {
  activities: OverviewRecentActivity[]
}

function statusTone(status: string): "danger" | "success" | "neutral" {
  if (status === "failed" || status === "failure" || status === "error") return "danger"
  if (status === "success" || status === "fired") return "success"
  return "neutral"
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
  const { locale, t, tErrorCode } = useI18n()
  const navigate = useNavigate()

  return (
    <Card className="flex h-full flex-col">
      <CardHeader className="shrink-0">
        <CardTitle>{t.overview.activities.title}</CardTitle>
        <CardAction>
          <Button
            type="button"
            variant="ghost"
            size="xs"
            onClick={() => navigate("/logs/activity")}
            className="text-muted-foreground"
          >
            <span>{t.overview.activities.viewAll}</span>
            <ChevronRight data-icon="inline-end" />
          </Button>
        </CardAction>
      </CardHeader>
      <CardContent className="flex min-h-0 flex-1 flex-col">
        {activities.length === 0 ? (
          <div className="flex flex-1 items-center justify-center py-10 text-sm text-muted-foreground">
            {t.overview.activities.empty}
          </div>
        ) : (
          <div className="md:max-h-[300px] md:overflow-y-auto md:pr-1">
            <ul className="divide-y">
              {activities.map((act) => {
                const isFailure = act.status === "failure" || act.status === "error" || act.status === "failed"
                const sourceLabel = getSourceLabel(
                  act.source_type,
                  t.overview.activities.sources
                )
                const statusLabel =
                  t.system.logs.statuses[
                    act.status as keyof typeof t.system.logs.statuses
                  ] ?? act.status
                const hasError = Boolean(act.error_code || act.error_message)
                const showSubtitle =
                  Boolean(act.subtitle) &&
                  act.subtitle.trim().toLowerCase() !==
                    act.title.trim().toLowerCase()
                const actionLabel = act.action_type
                  ? (t.system.logs.actions[
                      act.action_type as keyof typeof t.system.logs.actions
                    ] ?? act.action_type.replaceAll("_", " "))
                  : ""
                const reasonText = hasError
                  ? tErrorCode(act.error_code, act.error_message)
                  : showSubtitle
                    ? act.subtitle
                    : actionLabel
                const durationText =
                  typeof act.duration_ms === "number" && act.duration_ms >= 0
                    ? formatDurationMs(act.duration_ms, locale, true)
                    : ""
                const fullTime = formatDateTimeFull(act.created_at, locale)

                return (
                  <li
                    key={act.id}
                    className="flex flex-col gap-1 py-2.5 first:pt-0.5 last:pb-0.5"
                  >
                    <div className="flex items-center justify-between gap-2">
                      <div className="flex min-w-0 items-center gap-2">
                        <p className="truncate text-sm font-medium">{act.title}</p>
                        <Badge
                          variant="secondary"
                          className="h-4 shrink-0 px-1.5 text-[10px] font-medium"
                        >
                          {sourceLabel}
                        </Badge>
                      </div>
                      <StatusBadge
                        tone={statusTone(act.status)}
                        label={statusLabel}
                        className="shrink-0"
                      />
                    </div>

                    <div className="flex items-center justify-between gap-2 text-xs">
                      <span
                        className={cn(
                          "min-w-0 truncate",
                          isFailure && hasError
                            ? "text-destructive"
                            : "text-muted-foreground"
                        )}
                        title={reasonText || undefined}
                      >
                        {reasonText || "—"}
                      </span>
                      <div className="flex shrink-0 items-center gap-1.5 text-[11px] text-muted-foreground tabular-nums">
                        {durationText && (
                          <>
                            <span>{durationText}</span>
                            <span>·</span>
                          </>
                        )}
                        <span>{fullTime}</span>
                      </div>
                    </div>
                  </li>
                )
              })}
            </ul>
          </div>
        )}
      </CardContent>
    </Card>
  )
}
