import { Cable, Plus, Trash2 } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { useI18n } from "@/i18n"
import { EmptyState } from "@/shared/components/empty-state"
import { IO_ROLE_ICON, useIORoleLabel } from "./attach-io-sheet"

type AttachedIOPoint = { id: string; name: string; code?: string; role?: string; unit?: string }

interface DeviceAttachedIOCardProps {
  displayedIO: AttachedIOPoint[]
  isEdit: boolean
  cmdId: string
  fbId: string
  onAttachClick: () => void
  onDetachClick: (pointId: string) => void
}

export function DeviceAttachedIOCard({
  displayedIO,
  isEdit,
  cmdId,
  fbId,
  onAttachClick,
  onDetachClick,
}: DeviceAttachedIOCardProps) {
  const { t } = useI18n()
  const getRoleLabel = useIORoleLabel()

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <Card size="sm" className="flex max-h-full min-h-0 flex-col">
        <CardHeader className="shrink-0">
          <CardTitle>{t.operations.manage.attachedIO}</CardTitle>
          <CardAction>
            <Button
              type="button"
              size="sm"
              variant="outline"
              onClick={onAttachClick}
            >
              <Plus data-icon="inline-start" />
              <span>{t.operations.manage.attachIO}</span>
            </Button>
          </CardAction>
        </CardHeader>

        <CardContent className="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto py-1">
          {displayedIO.length === 0 ? (
            <EmptyState
              icon={Cable}
              title={t.operations.manage.attachedIO}
              description={t.operations.manage.attachIO}
            />
          ) : (
            <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-2.5 pt-2">
              {displayedIO.map((p) => {
                const isPrimaryCmd = isEdit && cmdId === p.id
                const isPrimaryFb = isEdit && fbId === p.id
                const RoleIcon = (p.role && IO_ROLE_ICON[p.role]) || Cable
                const meta = [p.code, getRoleLabel(p.role), p.unit].filter(Boolean)
                return (
                  <div
                    key={p.id}
                    className="group/io relative flex items-center justify-between gap-3 rounded-lg border border-border/60 bg-muted/40 p-3 transition-colors hover:border-primary/45 hover:bg-muted/65"
                  >
                    {(isPrimaryCmd || isPrimaryFb) && (
                      <div className="absolute -top-2 right-3 flex items-center gap-1">
                        {isPrimaryCmd && (
                          <Badge
                            variant="secondary"
                            className="bg-background px-1.5 py-0 text-[10px] text-emerald-700 shadow-xs ring-1 ring-border dark:text-emerald-300"
                          >
                            {t.operations.manage.controlBadge}
                          </Badge>
                        )}
                        {isPrimaryFb && (
                          <Badge
                            variant="outline"
                            className="bg-background px-1.5 py-0 text-[10px] shadow-xs"
                          >
                            {t.operations.manage.stateBadge}
                          </Badge>
                        )}
                      </div>
                    )}

                    <div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                      <RoleIcon className="size-4" />
                    </div>

                    <div className="min-w-0 flex-1 space-y-0.5">
                      <p className="truncate text-sm font-medium">{p.name}</p>
                      <p className="truncate text-xs text-muted-foreground">
                        {meta.join(" · ")}
                      </p>
                    </div>

                    <Button
                      type="button"
                      size="icon-sm"
                      variant="destructive"
                      className="shrink-0"
                      aria-label={t.common.delete}
                      onClick={() => onDetachClick(p.id)}
                    >
                      <Trash2 />
                    </Button>
                  </div>
                )
              })}
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
