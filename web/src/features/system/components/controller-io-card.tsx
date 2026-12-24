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
  rectSortingStrategy,
  useSortable,
} from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { ArrowUpDown, Check, Cpu, Plus, Search, X } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { hasPermission } from "@/shared/lib/permissions"
import { realtimeStore } from "@/shared/lib/realtime-store"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  deleteIOPoint,
  listControllerIOPointOrder,
  listControllerIOPoints,
  simulateIOPoint,
  updateControllerIOPointOrder,
  writeIOPoint,
} from "../system-api"
import type { IOPointItem, IOPointOrderItem } from "../types"
import {
  ControllerIOPointCard,
  ControllerIOPointReorderCard,
} from "./controller-io-point-card"
import { IoPointUpsertSheet } from "./io-point-upsert-sheet"

function SortableIOPointCard({ pt }: { pt: IOPointOrderItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: pt.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <ControllerIOPointReorderCard pt={pt} isDragging={isDragging} />
    </div>
  )
}

interface ControllerIOCardProps {
  controllerId: string
  active?: boolean
  simulationMode?: boolean
  headerTabs?: React.ReactNode
}

export function ControllerIOCard({
  controllerId,
  active = true,
  simulationMode = false,
  headerTabs,
}: ControllerIOCardProps) {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const perms = user?.role?.permissions
  const canManage = hasPermission(perms, "controller", "manage")
  const canOperate =
    hasPermission(perms, "controller", "operate") ||
    hasPermission(perms, "device", "operate")
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])
  const [loading, setLoading] = React.useState(true)
  const [ioPoints, setIoPoints] = React.useState<IOPointItem[]>([])
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)
  const [loadingMore, setLoadingMore] = React.useState(false)
  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)

  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<IOPointOrderItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const [sheetOpen, setSheetOpen] = React.useState(false)
  const [editingPoint, setEditingPoint] = React.useState<IOPointItem | null>(null)
  const [writeValues, setWriteValues] = React.useState<Record<string, string>>({})
  const [writingId, setWritingId] = React.useState<string | null>(null)
  const [simulatingId, setSimulatingId] = React.useState<string | null>(null)
  const [deletePointId, setDeletePointId] = React.useState<string | null>(null)
  const [confirmAction, setConfirmAction] = React.useState<{
    pt: IOPointItem
    value: unknown
    onSent?: () => void
  } | null>(null)

  const syncPoints = React.useCallback((items: IOPointItem[]) => {
    for (const pt of items) {
      realtimeStore.syncPointFromRest(pt.id, pt.value ?? pt.last_value, pt.last_seen_at)
    }
  }, [])

  const loadIOPoints = React.useCallback(
    async (opts?: { silent?: boolean }) => {
      if (!opts?.silent) setLoading(true)
      try {
        const page = await listControllerIOPoints(controllerId, undefined, debouncedSearch)
        syncPoints(page.items)
        setIoPoints(page.items)
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      } catch (err) {
        toast.error(tErrorRef.current(err))
      } finally {
        if (!opts?.silent) setLoading(false)
      }
    },
    [controllerId, debouncedSearch, syncPoints]
  )

  const loadMore = React.useCallback(async () => {
    if (!hasMore || !nextCursor || loadingMore) return
    setLoadingMore(true)
    try {
      const page = await listControllerIOPoints(controllerId, nextCursor, debouncedSearch)
      syncPoints(page.items)
      setIoPoints((prev) => [...prev, ...page.items])
      setNextCursor(page.next_cursor)
      setHasMore(page.has_more)
    } finally {
      setLoadingMore(false)
    }
  }, [controllerId, debouncedSearch, hasMore, loadingMore, nextCursor, syncPoints])

  const handleEnterReorder = async () => {
    setLoadingReorder(true)
    try {
      const items = await listControllerIOPointOrder(controllerId)
      setReorderItems(items)
      setIsReordering(true)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setLoadingReorder(false)
    }
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveDragId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveDragId(null)
    const { active, over } = event
    if (!over || active.id === over.id) return
    setReorderItems((prev) => {
      const oldIndex = prev.findIndex((p) => p.id === active.id)
      const newIndex = prev.findIndex((p) => p.id === over.id)
      if (oldIndex < 0 || newIndex < 0) return prev
      return arrayMove(prev, oldIndex, newIndex)
    })
  }

  const handleSaveReorder = async () => {
    setSavingReorder(true)
    try {
      await updateControllerIOPointOrder(
        controllerId,
        reorderItems.map((p) => p.id)
      )
      setIsReordering(false)
      setReorderItems([])
      await loadIOPoints({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const activeDragPoint = React.useMemo(
    () => (activeDragId ? reorderItems.find((p) => p.id === activeDragId) ?? null : null),
    [activeDragId, reorderItems]
  )

  const loadKey = `${controllerId}:${debouncedSearch}`
  const [prevLoadKey, setPrevLoadKey] = React.useState(loadKey)
  if (loadKey !== prevLoadKey) {
    setPrevLoadKey(loadKey)
    setLoading(true)
  }

  useDeferredEffect((signal) => {
    void listControllerIOPoints(controllerId, undefined, debouncedSearch, undefined, signal)
      .then((page) => {
        if (signal.aborted) return
        syncPoints(page.items)
        setIoPoints(page.items)
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .catch((err) => {
        if (signal.aborted) return
        toast.error(tErrorRef.current(err))
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
  }, [controllerId, debouncedSearch, syncPoints])

  const handlePointState = React.useCallback((msg: WsMessage) => {
    if (msg.type !== "event" && msg.type !== "snapshot") return
    const p = msg.payload as {
      point_id?: string
      value?: unknown
      reported_at?: string
    } | null
    if (!p?.point_id) return
    realtimeStore.updatePoint(p.point_id, p.value, p.reported_at)
  }, [])

  useWsTopic(
    active && controllerId ? `iopoint.controller.${controllerId}` : "",
    handlePointState,
    { skipSnapshot: true }
  )

  const handleWriteIO = async (pt: IOPointItem, raw: unknown): Promise<boolean> => {
    setWritingId(pt.id)
    try {
      await writeIOPoint(pt.id, raw)
      realtimeStore.updatePoint(pt.id, raw, new Date().toISOString())
      if (pt.role === "button_control") {
        toast.success(t.system.controllers.io.pressSuccess.replace("{{name}}", pt.name))
      }
      return true
    } catch (err) {
      toast.error(tError(err))
      return false
    } finally {
      setWritingId(null)
    }
  }

  const handleSimulateIO = async (pt: IOPointItem, val: unknown): Promise<boolean> => {
    setSimulatingId(pt.id)
    try {
      await simulateIOPoint(pt.id, val)
      toast.success(t.system.controllers.io.simulateSuccess.replace("{{name}}", pt.name))
      return true
    } catch (err) {
      toast.error(tError(err))
      return false
    } finally {
      setSimulatingId(null)
    }
  }

  return (
    <>
      <Card size="sm" className="flex max-h-full min-h-0 flex-col">
        <CardHeader className="flex shrink-0 items-center justify-between gap-2">
          {headerTabs ? (
            <div className="hidden @2xl:flex">{headerTabs}</div>
          ) : (
            <CardTitle className="hidden @2xl:block">{t.system.controllers.ioTab}</CardTitle>
          )}
          <div className="flex min-w-0 flex-1 items-center justify-end gap-1.5 @2xl:flex-initial">
            {isReordering ? (
              <>
                <Button
                  type="button"
                  size="sm"
                  variant="outline"
                  disabled={savingReorder}
                  onClick={() => {
                    setIsReordering(false)
                    setReorderItems([])
                  }}
                >
                  <X data-icon="inline-start" />
                  <span>{t.common.cancel}</span>
                </Button>
                <Button
                  type="button"
                  size="sm"
                  disabled={savingReorder}
                  onClick={() => void handleSaveReorder()}
                >
                  {savingReorder ? (
                    <Spinner data-icon="inline-start" />
                  ) : (
                    <Check data-icon="inline-start" />
                  )}
                  <span>{t.common.save}</span>
                </Button>
              </>
            ) : (
              <>
                <InputGroup className="h-7 min-w-0 flex-1 @2xl:w-44 @2xl:flex-none">
                  <InputGroupAddon align="inline-start">
                    <Search />
                  </InputGroupAddon>
                  <InputGroupInput
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder={t.common.search}
                    className="text-xs"
                  />
                </InputGroup>
                {canManage && (
                  <>
                    <Button
                      type="button"
                      size="icon-sm"
                      variant="outline"
                      aria-label={t.operations.manage.reorder}
                      title={t.operations.manage.reorder}
                      disabled={loadingReorder || loading || (ioPoints.length === 0 && !debouncedSearch.trim())}
                      onClick={() => void handleEnterReorder()}
                    >
                      {loadingReorder ? <Spinner /> : <ArrowUpDown />}
                    </Button>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      onClick={() => {
                        setEditingPoint(null)
                        setSheetOpen(true)
                      }}
                    >
                      <Plus data-icon="inline-start" />
                      <span>{t.system.controllers.io.add}</span>
                    </Button>
                  </>
                )}
              </>
            )}
          </div>
        </CardHeader>

        {isReordering && (
          <div className="shrink-0 px-(--card-spacing)">
            <p className="text-xs text-muted-foreground">{t.operations.manage.reorderHint}</p>
          </div>
        )}

        <CardContent className="min-h-0 flex-1 overflow-y-auto py-1">
          {isReordering ? (
            reorderItems.length === 0 ? (
              <EmptyState icon={Cpu} title={t.system.controllers.io.empty} />
            ) : (
              <DndContext
                sensors={sensors}
                collisionDetection={closestCenter}
                onDragStart={handleDragStart}
                onDragEnd={handleDragEnd}
              >
                <SortableContext
                  items={reorderItems.map((p) => p.id)}
                  strategy={rectSortingStrategy}
                >
                  <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-2.5">
                    {reorderItems.map((pt) => (
                      <SortableIOPointCard key={pt.id} pt={pt} />
                    ))}
                  </div>
                </SortableContext>
                {typeof document !== "undefined" &&
                  createPortal(
                    <DragOverlay>
                      {activeDragPoint ? (
                        <ControllerIOPointReorderCard
                          pt={activeDragPoint}
                          className="bg-card shadow-lg"
                        />
                      ) : null}
                    </DragOverlay>,
                    document.body
                  )}
              </DndContext>
            )
          ) : loading ? (
            <CardGridSkeleton minWidth={240} count={6} compact />
          ) : ioPoints.length === 0 ? (
            debouncedSearch.trim() ? (
              <EmptyState icon={Search} title={t.common.noSearchResults} />
            ) : (
              <EmptyState icon={Cpu} title={t.system.controllers.io.empty} />
            )
          ) : (
            <>
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-2.5">
                {ioPoints.map((pt) => (
                  <ControllerIOPointCard
                    key={pt.id}
                    pt={pt}
                    writing={writingId === pt.id}
                    simulating={simulatingId === pt.id}
                    simulationMode={simulationMode && canManage}
                    canOperate={canOperate}
                    writeValue={writeValues[pt.id] ?? ""}
                    onWriteValueChange={(val) =>
                      setWriteValues((w) => ({ ...w, [pt.id]: val }))
                    }
                    onWrite={handleWriteIO}
                    onSimulate={handleSimulateIO}
                    onEdit={
                      canManage
                        ? (point) => {
                            setEditingPoint(point)
                            setSheetOpen(true)
                          }
                        : undefined
                    }
                    onDelete={canManage ? setDeletePointId : undefined}
                    onConfirmButton={(point, val, onSent) =>
                      setConfirmAction({ pt: point, value: val, onSent })
                    }
                  />
                ))}
              </div>
              <InfiniteScrollSentinel
                hasMore={hasMore}
                loadingMore={loadingMore}
                variant="card-md"
                onLoadMore={() => void loadMore()}
              />
            </>
          )}
        </CardContent>
      </Card>

      <IoPointUpsertSheet
        open={sheetOpen}
        onClose={() => {
          setSheetOpen(false)
          setEditingPoint(null)
        }}
        controllerId={controllerId}
        point={editingPoint}
        onSaved={() => void loadIOPoints({ silent: true })}
      />

      <ConfirmSheet
        open={deletePointId !== null}
        onClose={() => setDeletePointId(null)}
        title={t.common.delete}
        description={t.system.controllers.io.deleteConfirm}
        onConfirm={() => {
          if (!deletePointId) return
          const id = deletePointId
          void deleteIOPoint(id)
            .then(() => {
              realtimeStore.clearPoint(id)
              setDeletePointId(null)
              setIoPoints((prev) => prev.filter((p) => p.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
      />

      <ConfirmSheet
        open={confirmAction !== null}
        onClose={() => setConfirmAction(null)}
        title={t.system.controllers.io.confirmAction}
        description={t.system.controllers.io.pressConfirm}
        variant="default"
        onConfirm={() => {
          if (!confirmAction) return
          const { pt, value, onSent } = confirmAction
          setConfirmAction(null)
          void handleWriteIO(pt, value).then((ok) => {
            if (ok) onSent?.()
          })
        }}
      />
    </>
  )
}
