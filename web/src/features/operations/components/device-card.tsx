import * as React from "react"
import { Cable, GripVertical, Trash2 } from "lucide-react"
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
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
import type { DeviceItem, DeviceOrderItem } from "../types"

interface DeviceCardProps {
  device: DeviceItem | DeviceOrderItem
  toggling?: boolean
  reorderMode?: boolean
  isDragging?: boolean
  className?: string
  onEdit?: (device: DeviceItem) => void
  onToggle?: (device: DeviceItem, isEnabled: boolean) => void
  onDelete?: (device: DeviceItem) => void
}

export function DeviceCard({
  device,
  toggling = false,
  reorderMode = false,
  isDragging = false,
  className,
  onEdit,
  onToggle,
  onDelete,
}: DeviceCardProps) {
  const { t } = useI18n()
  const stop = (e: React.SyntheticEvent) => e.stopPropagation()

  return (
    <Card
      size="sm"
      onClick={!reorderMode && onEdit ? () => onEdit(device as DeviceItem) : undefined}
      className={cn(
        "justify-between transition-colors",
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30",
        !device.is_enabled && "opacity-65",
        isDragging && "opacity-40",
        className
      )}
    >
      <CardHeader>
        <CardTitle className="truncate">{device.name}</CardTitle>
        <CardDescription className="truncate">
          {device.zone?.name ?? t.operations.manage.noZone}
          {device.type?.name ? ` · ${device.type.name}` : ""}
        </CardDescription>
        <CardAction onClick={stop}>
          {reorderMode ? (
            <GripVertical className="size-4 text-muted-foreground" />
          ) : (
            <Switch
              checked={device.is_enabled}
              disabled={toggling || !onToggle}
              aria-label={device.name}
              onCheckedChange={(checked) => onToggle?.(device as DeviceItem, checked)}
            />
          )}
        </CardAction>
      </CardHeader>

      <CardContent className="flex flex-col gap-2.5">
        <Separator />
        <div className="flex items-center justify-between gap-2" onClick={stop}>
          <Badge variant="outline" className="gap-1 font-normal tabular-nums">
            <Cable className="size-3 shrink-0 text-muted-foreground" />
            <span>{device.io_point_count} IO</span>
          </Badge>

          {!reorderMode && onDelete && (
            <Button
              type="button"
              size="icon-sm"
              variant="destructive"
              aria-label={t.common.delete}
              onClick={() => onDelete(device as DeviceItem)}
            >
              <Trash2 />
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
