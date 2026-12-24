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
import { ArrowUpDown, Check, Layers, Plus, Search, X } from "lucide-react"
import { useLocation, useNavigate } from "react-router"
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
import { useWsTopic, wsClient, type WsMessage } from "@/shared/lib/ws-client"
import {
  deleteScene,
  getScene,
  listSceneOrder,
  listScenes,
  pauseScene,
  resumeScene,
  skipSceneStep,
  stopScene,
  triggerScene,
  updateSceneOrder,
} from "../automations-api"
import { useStartupStatus } from "../hooks/use-startup-status"
import { applySceneStatusEvent, type SceneStatusEventPayload } from "../lib/scene-status"
import type { SceneItem } from "../types"
import { SceneCard } from "./scene-card"
import { StartupCheckBanner } from "./startup-check-banner"

function SortableSceneCard({ scene }: { scene: SceneItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: scene.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <SceneCard scene={scene} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function ScenesTab() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const perms = user?.role?.permissions
  const canOperate = hasPermission(perms, "automation", "operate")
  const canManage = hasPermission(perms, "automation", "manage")
  const navigate = useNavigate()
  const location = useLocation()
  const [search, setSearch] = React.useState("")
  const [deleteTarget, setDeleteTarget] = React.useState<SceneItem | null>(null)
  const [triggerTarget, setTriggerTarget] = React.useState<SceneItem | null>(null)
  const [stopTarget, setStopTarget] = React.useState<SceneItem | null>(null)
  const [skipTarget, setSkipTarget] = React.useState<SceneItem | null>(null)
  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<SceneItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)
  const { status: startupStatus, remainingSec } = useStartupStatus()

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const {
    items: scenes,
    setItems,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload: loadScenes,
  } = useCursorList((cursor, signal) => listScenes(cursor, undefined, signal), [])

  const handleEnterReorder = async () => {
    setLoadingReorder(true)
    try {
      const items = await listSceneOrder()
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
      const oldIndex = prev.findIndex((s) => s.id === active.id)
      const newIndex = prev.findIndex((s) => s.id === over.id)
      if (oldIndex < 0 || newIndex < 0) return prev
      return arrayMove(prev, oldIndex, newIndex)
    })
  }

  const handleSaveReorder = async () => {
    setSavingReorder(true)
    try {
      await updateSceneOrder(reorderItems.map((s) => s.id))
      setIsReordering(false)
      setReorderItems([])
      await loadScenes({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const activeDragScene = React.useMemo(
    () => (activeDragId ? reorderItems.find((s) => s.id === activeDragId) ?? null : null),
    [activeDragId, reorderItems]
  )

  useWsTopic(
    "scene.status",
    React.useCallback(
      (msg: WsMessage) => {
        if (msg.type !== "event" && msg.type !== "snapshot") return
        const payload = msg.payload as SceneStatusEventPayload | null | undefined
        if (!payload?.scene_id) return
        setItems((prev) => {
          let changed = false
          const next = prev.map((sc) => {
            const updated = applySceneStatusEvent(sc, payload)
            if (updated !== sc) changed = true
            return updated
          })
          return changed ? next : prev
        })
      },
      [setItems]
    ),
    { skipSnapshot: true }
  )

  const runAction = React.useCallback(
    async (sceneId: string, action: () => Promise<unknown>) => {
      try {
        await action()
        if (wsClient.getStatus() !== "connected") {
          const updated = await getScene(sceneId).catch(() => null)
          if (updated) {
            setItems((prev) => prev.map((sc) => (sc.id === sceneId ? updated : sc)))
          }
        }
      } catch (err) {
        toast.error(tError(err))
      }
    },
    [setItems, tError]
  )

  const filteredScenes = React.useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return scenes
    return scenes.filter((sc) => sc.name.toLowerCase().includes(q))
  }, [scenes, search])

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
                disabled={loadingReorder || loading || scenes.length === 0}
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
              <Button
                type="button"
                onClick={() =>
                  navigate("/scenes/new", { state: { from: location.pathname } })
                }
              >
                <Plus data-icon="inline-start" />
                <span>{t.automations.scenes.add}</span>
              </Button>
            )}
          </div>
        </div>
      )}

      {isReordering ? (
        reorderItems.length === 0 ? (
          <EmptyState
            icon={Layers}
            title={t.automations.scenes.empty}
            description={t.automations.scenes.emptyHint}
          />
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          >
            <SortableContext
              items={reorderItems.map((s) => s.id)}
              strategy={rectSortingStrategy}
            >
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
                {reorderItems.map((sc) => (
                  <SortableSceneCard key={sc.id} scene={sc} />
                ))}
              </div>
            </SortableContext>
            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeDragScene ? (
                    <SceneCard scene={activeDragScene} reorderMode className="shadow-lg" />
                  ) : null}
                </DragOverlay>,
                document.body
              )}
          </DndContext>
        )
      ) : loading ? (
        <CardGridSkeleton minWidth={280} count={6} />
      ) : scenes.length === 0 ? (
        <EmptyState
          icon={Layers}
          title={t.automations.scenes.empty}
          description={t.automations.scenes.emptyHint}
          action={
            error ? (
              <Button type="button" variant="outline" size="sm" onClick={() => void loadScenes()}>
                {t.common.retry}
              </Button>
            ) : undefined
          }
        />
      ) : filteredScenes.length === 0 ? (
        <EmptyState icon={Search} title={t.common.noSearchResults} />
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
            {filteredScenes.map((sc) => (
              <SceneCard
                key={sc.id}
                scene={sc}
                onEdit={
                  canManage
                    ? (item) =>
                        navigate(`/scenes/${item.id}`, {
                          state: { from: location.pathname },
                        })
                    : undefined
                }
                onTrigger={canOperate ? setTriggerTarget : undefined}
                onPause={canOperate ? (item) => void runAction(item.id, () => pauseScene(item.id)) : undefined}
                onResume={canOperate ? (item) => void runAction(item.id, () => resumeScene(item.id)) : undefined}
                onSkipStep={canOperate ? setSkipTarget : undefined}
                onStop={canOperate ? setStopTarget : undefined}
                onDelete={canManage ? setDeleteTarget : undefined}
              />
            ))}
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
          const id = triggerTarget.id
          setTriggerTarget(null)
          void runAction(id, () => triggerScene(id))
        }}
        variant="default"
        title={t.automations.scenes.triggerConfirmTitle}
        description={
          triggerTarget
            ? t.automations.scenes.triggerConfirmDesc
                .replace("{{name}}", triggerTarget.name)
                .replace("{{count}}", String(triggerTarget.actions.length))
            : ""
        }
        confirmLabel={t.automations.scenes.trigger}
      />

      <ConfirmSheet
        open={skipTarget !== null}
        onClose={() => setSkipTarget(null)}
        onConfirm={() => {
          if (!skipTarget) return
          const id = skipTarget.id
          setSkipTarget(null)
          void runAction(id, () => skipSceneStep(id))
        }}
        variant="default"
        title={t.automations.scenes.nextStepConfirmTitle}
        description={
          skipTarget
            ? t.automations.scenes.nextStepConfirmDesc
                .replace("{{step}}", String(skipTarget.current_step + 1))
                .replace("{{total}}", String(skipTarget.actions.length))
            : ""
        }
        confirmLabel={t.automations.scenes.nextStep}
      />

      <ConfirmSheet
        open={stopTarget !== null}
        onClose={() => setStopTarget(null)}
        onConfirm={() => {
          if (!stopTarget) return
          const id = stopTarget.id
          setStopTarget(null)
          void runAction(id, () => stopScene(id))
        }}
        title={t.automations.scenes.stopConfirmTitle}
        description={
          stopTarget
            ? t.automations.scenes.stopConfirmDesc.replace("{{name}}", stopTarget.name)
            : ""
        }
        confirmLabel={t.automations.scenes.stop}
      />

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const id = deleteTarget.id
          setDeleteTarget(null)
          void deleteScene(id)
            .then(() => {
              setItems((prev) => prev.filter((sc) => sc.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        title={t.common.delete}
        description={t.automations.scenes.deleteConfirm}
      />
    </div>
  )
}
