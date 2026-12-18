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
  deleteRule,
  listRuleOrder,
  listRules,
  toggleRule,
  triggerRule,
  updateRuleOrder,
} from "../automations-api"
import { useRuleLiveStates } from "../hooks/use-rule-live-states"
import { useStartupStatus } from "../hooks/use-startup-status"
import type { RuleItem } from "../types"
import { RuleCard } from "./rule-card"
import { StartupCheckBanner } from "./startup-check-banner"

function SortableRuleCard({ rule }: { rule: RuleItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: rule.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <RuleCard rule={rule} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function RulesTab({ showAddButton = true }: { showAddButton?: boolean }) {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const perms = user?.role?.permissions
  const canOperate = hasPermission(perms, "automation", "operate")
  const canManage = hasPermission(perms, "automation", "manage")
  const navigate = useNavigate()
  const [search, setSearch] = React.useState("")
  const [deleteTarget, setDeleteTarget] = React.useState<RuleItem | null>(null)
  const [triggerTarget, setTriggerTarget] = React.useState<RuleItem | null>(null)
  const [togglingIds, setTogglingIds] = React.useState<Set<string>>(() => new Set())
  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<RuleItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)
  const { status: startupStatus, remainingSec, waitingRuleIds, ruleErrors } = useStartupStatus()

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const {
    items: rules,
    setItems,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload,
  } = useCursorList((cursor, signal) => listRules(cursor, undefined, signal), [])

  const initialMetByRule = React.useMemo(() => {
    const map: Record<string, boolean[] | undefined> = {}
    for (const r of rules) {
      if (r.is_enabled && r.live_state?.conditions_met) {
        map[r.id] = r.live_state.conditions_met
      }
    }
    return map
  }, [rules])
  const { getRuleLive, sceneStates } = useRuleLiveStates(undefined, initialMetByRule)

  const handleEnterReorder = async () => {
    setLoadingReorder(true)
    try {
      const items = await listRuleOrder()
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
      await updateRuleOrder(reorderItems.map((r) => r.id))
      setIsReordering(false)
      setReorderItems([])
      await reload({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const activeDragRule = React.useMemo(
    () => (activeDragId ? reorderItems.find((r) => r.id === activeDragId) ?? null : null),
    [activeDragId, reorderItems]
  )

  const handleToggle = React.useCallback(
    async (item: RuleItem, isEnabled: boolean) => {
      if (togglingIds.has(item.id)) return
      setTogglingIds((prev) => new Set(prev).add(item.id))
      setItems((prev) =>
        prev.map((r) => (r.id === item.id ? { ...r, is_enabled: isEnabled } : r))
      )
      try {
        const updated = await toggleRule(item.id, isEnabled)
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

  const filteredRules = React.useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return rules
    return rules.filter((r) => r.name.toLowerCase().includes(q))
  }, [rules, search])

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
                disabled={loadingReorder || loading || rules.length === 0}
                onClick={() => void handleEnterReorder()}
                className="max-@lg:size-8 max-@lg:px-0"
              >
                {loadingReorder ? (
                  <Spinner data-icon="inline-start" className="max-@lg:m-0" />
                ) : (
                  <ArrowUpDown data-icon="inline-start" className="max-@lg:m-0" />
                )}
                <span className="hidden @lg:inline">{t.operations.manage.reorder}</span>
              </Button>
            )}

            {showAddButton && canManage && (
              <Button type="button" onClick={() => navigate("/automations/new")}>
                <Plus data-icon="inline-start" />
                <span>{t.automations.rules.add}</span>
              </Button>
            )}
          </div>
        </div>
      )}

      {isReordering ? (
        reorderItems.length === 0 ? (
          <EmptyState
            icon={Zap}
            title={t.automations.rules.empty}
            description={t.automations.rules.emptyHint}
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
                  <SortableRuleCard key={r.id} rule={r} />
                ))}
              </div>
            </SortableContext>
            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeDragRule ? (
                    <RuleCard rule={activeDragRule} reorderMode className="shadow-lg" />
                  ) : null}
                </DragOverlay>,
                document.body
              )}
          </DndContext>
        )
      ) : loading ? (
        <CardGridSkeleton minWidth={280} count={6} />
      ) : rules.length === 0 ? (
        <EmptyState
          icon={Zap}
          title={t.automations.rules.empty}
          description={t.automations.rules.emptyHint}
          action={
            error ? (
              <Button type="button" variant="outline" size="sm" onClick={() => void reload()}>
                {t.common.retry}
              </Button>
            ) : undefined
          }
        />
      ) : filteredRules.length === 0 ? (
        <EmptyState icon={Search} title={t.common.noSearchResults} />
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
            {filteredRules.map((r) => {
              const live = r.is_enabled ? getRuleLive(r.id, r.live_state) : undefined
              return (
                <RuleCard
                  key={r.id}
                  rule={r}
                  toggling={togglingIds.has(r.id)}
                  startupWaiting={waitingRuleIds.has(r.id)}
                  startupError={ruleErrors[r.id]}
                  liveState={live?.liveState}
                  pulsingCondIndices={live?.pulsingIndices}
                  flashStatus={live?.flashStatus}
                  sceneStates={r.is_enabled ? sceneStates : undefined}
                  onEdit={canManage ? (item) => navigate(`/automations/${item.id}`) : undefined}
                  onToggle={canOperate ? (item, isEnabled) => void handleToggle(item, isEnabled) : undefined}
                  onTrigger={canOperate ? setTriggerTarget : undefined}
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
          void triggerRule(target.id)
            .then(() => {
              toast.success(
                t.automations.rules.triggerSuccess.replace("{{name}}", target.name)
              )
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        variant="default"
        title={t.automations.rules.triggerConfirmTitle}
        description={
          triggerTarget
            ? t.automations.rules.triggerConfirmDesc.replace("{{name}}", triggerTarget.name)
            : ""
        }
        confirmLabel={t.automations.rules.trigger}
      />

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const id = deleteTarget.id
          void deleteRule(id)
            .then(() => {
              setDeleteTarget(null)
              setItems((prev) => prev.filter((r) => r.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        title={t.common.delete}
        description={t.automations.rules.deleteConfirm}
      />
    </div>
  )
}
