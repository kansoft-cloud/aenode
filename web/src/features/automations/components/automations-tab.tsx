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
import { ArrowUpDown, Check, Plus, Search, X, Zap } from "lucide-react"
import { useNavigate } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { hasPermission } from "@/shared/lib/permissions"
import {
  deleteAutomation,
  listAutomationOrder,
  listAutomations,
  stopAutomation,
  toggleAutomation,
  triggerAutomation,
  updateAutomationOrder,
} from "../automations-api"
import { useAutomationLiveStates } from "../hooks/use-automation-live-states"
import { useStartupStatus } from "../hooks/use-startup-status"
import type { AutomationItem } from "../types"
import { AutomationCard } from "./automation-card"
import { StartupCheckBanner } from "./startup-check-banner"

function SortableAutomationCard({ automation }: { automation: AutomationItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: automation.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <AutomationCard automation={automation} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function AutomationsTab() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const perms = user?.role?.permissions
  const canOperate = hasPermission(perms, "automation", "operate")
  const canManage = hasPermission(perms, "automation", "manage")
  const navigate = useNavigate()
  const [search, setSearch] = React.useState("")
  const [deleteTarget, setDeleteTarget] = React.useState<AutomationItem | null>(null)
  const [triggerTarget, setTriggerTarget] = React.useState<AutomationItem | null>(null)
  const [stopTarget, setStopTarget] = React.useState<AutomationItem | null>(null)
  const [togglingIds, setTogglingIds] = React.useState<Set<string>>(() => new Set())
  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<AutomationItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)
  const { status: startupStatus, remainingSec, waitingAutomationIds, automationErrors } =
    useStartupStatus()

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const {
    items: automations,
    setItems,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload,
  } = useCursorList((cursor, signal) => listAutomations(cursor, undefined, signal), [])

  const { getAutomationLive } = useAutomationLiveStates()

  const handleEnterReorder = async () => {
    setLoadingReorder(true)
    try {
      const items = await listAutomationOrder()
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
      const oldIndex = prev.findIndex((r) => r.id === active.id)
      const newIndex = prev.findIndex((r) => r.id === over.id)
      if (oldIndex < 0 || newIndex < 0) return prev
      return arrayMove(prev, oldIndex, newIndex)
    })
  }

  const handleSaveReorder = async () => {
    setSavingReorder(true)
    try {
      await updateAutomationOrder(reorderItems.map((r) => r.id))
      setIsReordering(false)
      setReorderItems([])
      await reload({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const activeDragItem = React.useMemo(
    () => (activeDragId ? reorderItems.find((r) => r.id === activeDragId) ?? null : null),
    [activeDragId, reorderItems]
  )

  const handleToggle = React.useCallback(
    async (item: AutomationItem, isEnabled: boolean) => {
      if (togglingIds.has(item.id)) return
      setTogglingIds((prev) => new Set(prev).add(item.id))
      setItems((prev) =>
        prev.map((r) => (r.id === item.id ? { ...r, is_enabled: isEnabled } : r))
      )
      try {
        const updated = await toggleAutomation(item.id, isEnabled)
        setItems((prev) => prev.map((r) => (r.id === item.id ? updated : r)))
      } catch (err) {
        setItems((prev) =>
          prev.map((r) =>
            r.id === item.id ? { ...r, is_enabled: item.is_enabled } : r
          )
        )
        toast.error(tError(err))
      } finally {
        setTogglingIds((prev) => {
          const next = new Set(prev)
          next.delete(item.id)
          return next
        })
      }
    },
    [setItems, tError, togglingIds]
  )

  const handleStop = React.useCallback(
    async (item: AutomationItem) => {
      try {
        await stopAutomation(item.id)
        toast.success(t.automations.workflows.stopSuccess.replace("{{name}}", item.name))
      } catch (err) {
        toast.error(tError(err))
      }
    },
    [t.automations.workflows.stopSuccess, tError]
  )

  const filteredAutomations = React.useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return automations
    return automations.filter((r) => r.name.toLowerCase().includes(q))
  }, [automations, search])

  return (
    <div className="@container flex flex-col gap-4">
      <StartupCheckBanner status={startupStatus} remainingSec={remainingSec} />

      {isReordering ? (
        <div className="flex flex-col gap-2 @lg:flex-row @lg:items-center @lg:justify-between">
          <p className="text-sm text-muted-foreground">{t.operations.manage.reorderHint}</p>
          <div className="flex items-center justify-end gap-2">
            <Button
              type="button"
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
          </div>
        </div>
      ) : (
        <div className="flex items-center justify-between gap-2">
          <InputGroup className="min-w-0 flex-1 @lg:max-w-xs">
            <InputGroupAddon align="inline-start">
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t.common.search}
            />
          </InputGroup>

          <div className="flex shrink-0 items-center gap-2">
            {canManage && (
              <Button
                type="button"
                variant="outline"
                aria-label={t.operations.manage.reorder}
                disabled={loadingReorder || loading || automations.length === 0}
                onClick={() => void handleEnterReorder()}
                className="max-@lg:size-8 max-@lg:gap-0 max-@lg:px-0!"
              >
                {loadingReorder ? (
                  <Spinner data-icon="inline-start" className="max-@lg:m-0" />
                ) : (
                  <ArrowUpDown data-icon="inline-start" className="max-@lg:m-0" />
                )}
                <span className="hidden @lg:inline">{t.operations.manage.reorder}</span>
              </Button>
            )}

            {canManage && (
              <Button type="button" onClick={() => navigate("/automations/new")}>
                <Plus data-icon="inline-start" />
                <span>{t.automations.workflows.add}</span>
              </Button>
            )}
          </div>
        </div>
      )}

      {isReordering ? (
        reorderItems.length === 0 ? (
          <EmptyState
            icon={Zap}
            title={t.automations.workflows.empty}
            description={t.automations.workflows.emptyHint}
          />
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          >
            <SortableContext
              items={reorderItems.map((r) => r.id)}
              strategy={rectSortingStrategy}
            >
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
                {reorderItems.map((r) => (
                  <SortableAutomationCard key={r.id} automation={r} />
                ))}
              </div>
            </SortableContext>
            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeDragItem ? (
                    <AutomationCard automation={activeDragItem} reorderMode className="shadow-lg" />
                  ) : null}
                </DragOverlay>,
                document.body
              )}
          </DndContext>
        )
      ) : loading ? (
        <CardGridSkeleton minWidth={280} count={6} />
      ) : automations.length === 0 ? (
        <EmptyState
          icon={Zap}
          title={t.automations.workflows.empty}
          description={t.automations.workflows.emptyHint}
          action={
            error ? (
              <Button type="button" variant="outline" size="sm" onClick={() => void reload()}>
                {t.common.retry}
              </Button>
            ) : undefined
          }
        />
      ) : filteredAutomations.length === 0 ? (
        <EmptyState icon={Search} title={t.common.noSearchResults} />
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
            {filteredAutomations.map((r) => {
              const live = r.is_enabled ? getAutomationLive(r.id, r.live_state) : undefined
              return (
                <AutomationCard
                  key={r.id}
                  automation={r}
                  toggling={togglingIds.has(r.id)}
                  startupWaiting={waitingAutomationIds.has(r.id)}
                  startupError={automationErrors[r.id]}
                  liveState={live?.liveState}
                  flashStatus={live?.flashStatus}
                  onEdit={canManage ? (item) => navigate(`/automations/${item.id}`) : undefined}
                  onToggle={
                    canOperate ? (item, isEnabled) => void handleToggle(item, isEnabled) : undefined
                  }
                  onTrigger={canOperate ? setTriggerTarget : undefined}
                  onStop={canOperate ? setStopTarget : undefined}
                  onDelete={canManage ? setDeleteTarget : undefined}
                />
              )
            })}
          </div>
          <InfiniteScrollSentinel
            hasMore={hasMore}
            loadingMore={loadingMore}
            variant="card"
            onLoadMore={() => void loadMore()}
          />
        </>
      )}

      <ConfirmSheet
        open={triggerTarget !== null}
        onClose={() => setTriggerTarget(null)}
        onConfirm={() => {
          if (!triggerTarget) return
          const target = triggerTarget
          setTriggerTarget(null)
          void triggerAutomation(target.id)
            .then(() => {
              toast.success(
                t.automations.workflows.triggerSuccess.replace("{{name}}", target.name)
              )
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        variant="default"
        title={t.automations.workflows.triggerConfirmTitle}
        description={
          triggerTarget
            ? t.automations.workflows.triggerConfirmDesc.replace("{{name}}", triggerTarget.name)
            : ""
        }
        confirmLabel={t.automations.rules.trigger}
      />

      <ConfirmSheet
        open={stopTarget !== null}
        onClose={() => setStopTarget(null)}
        onConfirm={() => {
          if (!stopTarget) return
          const target = stopTarget
          setStopTarget(null)
          void handleStop(target)
        }}
        title={t.automations.workflows.stopConfirmTitle}
        description={
          stopTarget
            ? t.automations.workflows.stopConfirmDesc.replace("{{name}}", stopTarget.name)
            : ""
        }
        confirmLabel={t.automations.workflows.stop}
      />

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const id = deleteTarget.id
          void deleteAutomation(id)
            .then(() => {
              setDeleteTarget(null)
              setItems((prev) => prev.filter((r) => r.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        title={t.common.delete}
        description={t.automations.workflows.deleteConfirm}
      />
    </div>
  )
}
