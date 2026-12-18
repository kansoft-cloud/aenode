import * as React from "react"
import { useSortable } from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { GripVertical, Trash2 } from "lucide-react"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardAction,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { CatalogTypeItem } from "../types"

interface CatalogTypeCardProps {
  item: CatalogTypeItem
  reorderMode?: boolean
  isDragging?: boolean
  className?: string
  onOpen?: () => void
  onDelete?: () => void
}

export function CatalogTypeCard({
  item,
  reorderMode = false,
  isDragging = false,
  className = "",
  onOpen,
  onDelete,
}: CatalogTypeCardProps) {
  return (
    <Card
      size="sm"
      onClick={reorderMode ? undefined : onOpen}
      className={`justify-between transition-colors ${
        reorderMode
          ? "cursor-grab select-none active:cursor-grabbing"
          : "cursor-pointer hover:bg-muted/30"
      } ${isDragging ? "opacity-40" : ""} ${className}`}
    >
      <CardHeader>
        <div className="flex min-w-0 items-center gap-2">
          {reorderMode && (
            <GripVertical className="size-4 shrink-0 text-muted-foreground" />
          )}
          <CardTitle className="truncate">{item.name}</CardTitle>
        </div>
        {item.description && (
          <CardDescription className="line-clamp-2 whitespace-pre-line">
            {item.description}
          </CardDescription>
        )}
        {!reorderMode && onDelete && (
          <CardAction>
            <Button
              type="button"
              size="icon-sm"
              variant="destructive"
              onClick={(e) => {
                e.stopPropagation()
                onDelete()
              }}
            >
              <Trash2 />
            </Button>
          </CardAction>
        )}
      </CardHeader>
    </Card>
  )
}

export function SortableCatalogTypeCard({ item }: { item: CatalogTypeItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: item.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <CatalogTypeCard item={item} reorderMode isDragging={isDragging} />
    </div>
  )
}
