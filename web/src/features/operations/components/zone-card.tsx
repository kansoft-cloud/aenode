import * as React from "react"
import { Cpu, FolderTree, GripVertical, Pencil, Trash2 } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Separator } from "@/components/ui/separator"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import type { ZoneItem, ZoneOrderItem } from "../types"

interface ZoneCardProps {
  zone: ZoneItem | ZoneOrderItem
  showParent?: boolean
  reorderMode?: boolean
  isDragging?: boolean
  className?: string
  onOpen?: (zone: ZoneItem) => void
  onEdit?: (zone: ZoneItem) => void
  onDelete?: (zone: ZoneItem) => void
}

export function ZoneCard({
  zone,
  showParent = false,
  reorderMode = false,
  isDragging = false,
  className,
  onOpen,
  onEdit,
  onDelete,
}: ZoneCardProps) {
  const { t } = useI18n()
  const stop = (e: React.SyntheticEvent) => e.stopPropagation()

  const childCount = zone.child_count ?? 0
  const hasChildren = childCount > 0
  const canOpen = !reorderMode && hasChildren && Boolean(onOpen)

  const parentName = showParent && "parent" in zone ? zone.parent?.name : undefined
  const subtitle = [parentName, zone.type?.name].filter(Boolean).join(" · ")

  return (
    <Card
      size="sm"
      onClick={canOpen ? () => onOpen?.(zone as ZoneItem) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : canOpen && "cursor-pointer hover:bg-muted/30",
        isDragging && "opacity-40",
        className
      )}
    >
      <CardHeader>
        <CardTitle className="truncate">{zone.name}</CardTitle>
        {subtitle && <CardDescription className="truncate">{subtitle}</CardDescription>}
        <CardAction onClick={stop}>
          {reorderMode ? (
            <GripVertical className="size-4 text-muted-foreground" />
          ) : hasChildren ? (
            <Badge variant="secondary" className="gap-1 font-normal tabular-nums">
              <FolderTree className="size-3 shrink-0" />
              <span>
                {childCount} {t.operations.manage.childZonesCount}
              </span>
            </Badge>
          ) : null}
        </CardAction>
      </CardHeader>

      <CardContent className="flex flex-col gap-2.5">
        <Separator />
        <div className="flex items-center justify-between gap-2">
          <Badge variant="outline" className="gap-1 font-normal tabular-nums">
            <Cpu className="size-3 shrink-0 text-muted-foreground" />
            <span>
              {zone.device_count} {t.operations.manage.devices.toLowerCase()}
            </span>
          </Badge>

          {!reorderMode && (onEdit || onDelete) && (
            <div className="flex items-center gap-1.5" onClick={stop}>
              {onEdit && (
                <Button
                  type="button"
                  size="icon-sm"
                  variant="outline"
                  aria-label={t.operations.manage.editZone}
                  onClick={() => onEdit(zone as ZoneItem)}
                >
                  <Pencil />
                </Button>
              )}
              {onDelete && (
                <Button
                  type="button"
                  size="icon-sm"
                  variant="destructive"
                  aria-label={t.common.delete}
                  onClick={() => onDelete(zone as ZoneItem)}
                >
                  <Trash2 />
                </Button>
              )}
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
