import * as React from "react"
import { createPortal } from "react-dom"
import {
  DndContext,
  DragOverlay,
  MouseSensor,
  TouchSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core"
import {
  SortableContext,
  arrayMove,
  useSortable,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"

function isInteractiveTarget(target: EventTarget | null): boolean {
  return (
    target instanceof Element &&
    Boolean(
      target.closest(
        'button, input, select, textarea, [role="combobox"], [data-no-drag]'
      )
    )
  )
}

class SmartMouseSensor extends MouseSensor {
  static activators = [
    {
      eventName: "onMouseDown" as const,
      handler: ({ nativeEvent }: React.MouseEvent) =>
        nativeEvent.button === 0 && !isInteractiveTarget(nativeEvent.target),
    },
  ]
}

class SmartTouchSensor extends TouchSensor {
  static activators = [
    {
      eventName: "onTouchStart" as const,
      handler: ({ nativeEvent }: React.TouchEvent) =>
        !isInteractiveTarget(nativeEvent.target),
    },
  ]
}

function SortableStepRow({
  id,
  disabled = false,
  extraClassName,
  children,
}: {
  id: string
  disabled?: boolean
  extraClassName?: string
  children: React.ReactNode
}) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id, disabled })

  const baseClass =
    "group/step grid grid-cols-[auto_1fr_auto] items-center gap-2.5 rounded-lg border border-border/60 bg-muted/40 p-3 transition-colors hover:border-primary/40 hover:bg-muted/65 @md:flex @md:flex-wrap @md:gap-3"

  return (
    <div
      ref={setNodeRef}
      style={{
        transform: CSS.Translate.toString(transform),
        transition,
      }}
      {...(disabled ? {} : attributes)}
      {...(disabled ? {} : listeners)}
      className={
        isDragging
          ? `${baseClass} pointer-events-none opacity-40 ${extraClassName ?? ""}`
          : `${baseClass} ${disabled ? "" : "cursor-grab"} ${extraClassName ?? ""}`
      }
    >
      {children}
    </div>
  )
}

interface SortableStepCardListProps<T> {
  title: string
  headerTabs?: React.ReactNode
  headerExtra?: React.ReactNode
  addLabel: string
  emptyLabel: string
  disabled?: boolean
  getRowClassName?: (idx: number) => string | undefined
  items: T[]
  onChange: React.Dispatch<React.SetStateAction<T[]>>
  onCreateItem: () => T
  renderItem: (item: T, idx: number, onRemove: () => void) => React.ReactNode
}

export function SortableStepCardList<T>({
  title,
  headerTabs,
  headerExtra,
  addLabel,
  emptyLabel,
  disabled = false,
  getRowClassName,
  items,
  onChange,
  onCreateItem,
  renderItem,
}: SortableStepCardListProps<T>) {
  const nextIdRef = React.useRef(0)
  const mintId = React.useCallback(() => {
    nextIdRef.current += 1
    return `step-${nextIdRef.current}`
  }, [])

  const listRef = React.useRef<HTMLDivElement>(null)
  const [activeIdx, setActiveIdx] = React.useState<number | null>(null)
  const [itemIds, setItemIds] = React.useState<string[]>(() =>
    items.map((_, i) => `step-init-${i}`)
  )

  React.useEffect(() => {
    setItemIds((prev) => {
      if (prev.length === items.length) return prev
      return items.map((_, i) => prev[i] ?? mintId())
    })
  }, [items, mintId])

  const sensors = useSensors(
    useSensor(SmartMouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(SmartTouchSensor, {
      activationConstraint: { delay: 200, tolerance: 8 },
    })
  )

  const scrollToBottom = () => {
    requestAnimationFrame(() => {
      listRef.current?.scrollTo({
        top: listRef.current.scrollHeight,
        behavior: "smooth",
      })
    })
  }

  const handleDragStart = (event: DragStartEvent) => {
    const idx = itemIds.indexOf(String(event.active.id))
    setActiveIdx(idx >= 0 ? idx : null)
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveIdx(null)
    if (!over || active.id === over.id) return
    const oldIndex = itemIds.indexOf(String(active.id))
    const newIndex = itemIds.indexOf(String(over.id))
    if (oldIndex < 0 || newIndex < 0) return
    setItemIds((prev) => arrayMove(prev, oldIndex, newIndex))
    onChange((prev) => arrayMove(prev, oldIndex, newIndex))
  }

  const addBtn = (
    <Button
      type="button"
      size="sm"
      variant="outline"
      disabled={disabled}
      onClick={() => {
        setItemIds((prev) => [...prev, mintId()])
        onChange((prev) => [...prev, onCreateItem()])
        scrollToBottom()
      }}
    >
      <Plus data-icon="inline-start" />
      <span>{addLabel}</span>
    </Button>
  )

  const listBody = (
    <>
      {items.length === 0 && (
        <p className="rounded-lg border border-dashed py-4 text-center text-xs text-muted-foreground">
          {emptyLabel}
        </p>
      )}

      <DndContext
        sensors={sensors}
        collisionDetection={closestCenter}
        onDragStart={handleDragStart}
        onDragEnd={handleDragEnd}
        onDragCancel={() => setActiveIdx(null)}
      >
        <SortableContext
          items={itemIds}
          strategy={verticalListSortingStrategy}
        >
          {items.map((item, idx) => {
            const itemId = itemIds[idx] ?? `step-fallback-${idx}`
            return (
              <SortableStepRow
                key={itemId}
                id={itemId}
                disabled={disabled}
                extraClassName={getRowClassName?.(idx)}
              >
                {renderItem(item, idx, () => {
                  if (disabled) return
                  setItemIds((prev) => prev.filter((_, i) => i !== idx))
                  onChange((prev) => prev.filter((_, i) => i !== idx))
                })}
              </SortableStepRow>
            )
          })}
        </SortableContext>

        {createPortal(
          <DragOverlay>
            {activeIdx !== null && items[activeIdx] ? (
              <div className="@container">
                <div className="grid cursor-grabbing grid-cols-[auto_1fr_auto] items-center gap-2.5 rounded-lg border border-border/60 bg-muted p-3 shadow-lg select-none @md:flex @md:gap-3">
                  {renderItem(items[activeIdx], activeIdx, () => {})}
                </div>
              </div>
            ) : null}
          </DragOverlay>,
          document.body
        )}
      </DndContext>
    </>
  )

  return (
    <Card size="sm" className="flex max-h-full min-h-0 flex-col">
      <CardHeader className="flex shrink-0 flex-row items-center justify-between gap-2">
        {headerTabs ? (
          <>
            <CardTitle className="@2xl:hidden">{title}</CardTitle>
            <div className="hidden @2xl:flex">{headerTabs}</div>
          </>
        ) : (
          <CardTitle>{title}</CardTitle>
        )}
        {addBtn}
      </CardHeader>

      <CardContent
        ref={listRef}
        className="@container flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto py-1"
      >
        {headerExtra}
        {listBody}
      </CardContent>
    </Card>
  )
}
