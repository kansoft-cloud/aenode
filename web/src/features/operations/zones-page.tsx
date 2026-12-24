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
import { ArrowUpDown, Layers, Plus, Search } from "lucide-react"
import { useSearchParams } from "react-router"
import { toast } from "sonner"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from "@/components/ui/breadcrumb"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { QuickTypeSelect } from "@/shared/components/quick-type-select"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { hasPermission } from "@/shared/lib/permissions"
import { ZoneCard } from "./components/zone-card"
import {
  createZone,
  createZoneType,
  deleteZone,
  getZone,
  listZoneOrder,
  listZoneParentOptions,
  listZones,
  listZoneTypes,
  updateZone,
  updateZoneOrder,
} from "./operations-api"
import type { RefItem, ZoneItem, ZoneOrderItem } from "./types"

function SortableZoneCard({ zone }: { zone: ZoneOrderItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: zone.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <ZoneCard zone={zone} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function ZonesPage() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "zone", "manage")

  const [searchParams, setSearchParams] = useSearchParams()
  const parentId = searchParams.get("parent") ?? ""
  const [trailState, setTrailState] = React.useState<{
    forParentId: string
    items: RefItem[]
  } | null>(null)

  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)

  const [reorderMode, setReorderMode] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<ZoneOrderItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)

  const [zoneSheetOpen, setZoneSheetOpen] = React.useState(false)
  const [editingZone, setEditingZone] = React.useState<ZoneItem | null>(null)
  const [zoneName, setZoneName] = React.useState("")
  const [zoneParent, setZoneParent] = React.useState("")
  const [selectedParentItem, setSelectedParentItem] = React.useState<RefItem | null>(null)
  const [zoneType, setZoneType] = React.useState("")
  const [selectedTypeItem, setSelectedTypeItem] = React.useState<RefItem | null>(null)
  const [savingZone, setSavingZone] = React.useState(false)
  const [deleteTarget, setDeleteTarget] = React.useState<ZoneItem | null>(null)

  const isFiltering = Boolean(debouncedSearch.trim())
  const activeParentParam = isFiltering ? "" : parentId || "root"

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 180, tolerance: 6 } })
  )

  const breadcrumbs = React.useMemo(() => {
    if (!parentId || !trailState) return []
    if (trailState.forParentId === parentId) return trailState.items
    const idx = trailState.items.findIndex((b) => b.id === parentId)
    return idx >= 0 ? trailState.items.slice(0, idx + 1) : []
  }, [parentId, trailState])

  // Reconstruct breadcrumb trail on F5 / deep link / browser Forward when not in local trail.
  useDeferredEffect((signal) => {
    if (!parentId || breadcrumbs.length > 0) return
    void getZone(parentId, signal)
      .then((zone) => {
        if (signal.aborted) return
        setTrailState({
          forParentId: parentId,
          items:
            zone.breadcrumbs && zone.breadcrumbs.length > 0
              ? zone.breadcrumbs
              : [{ id: zone.id, name: zone.name }],
        })
      })
      .catch(() => {
        if (signal.aborted) return
        setSearchParams({}, { replace: true })
      })
  }, [parentId, breadcrumbs.length, setSearchParams])

  const {
    items: zones,
    setItems: setZones,
    loading,
    loadingMore,
    hasMore,
    loadMore,
    reload: reloadZones,
  } = useCursorList(
    (cursor, signal) =>
      listZones(debouncedSearch, cursor, activeParentParam, undefined, signal),
    [debouncedSearch, activeParentParam]
  )

  const handleOpenZone = (zone: ZoneItem) => {
    setTrailState({
      forParentId: zone.id,
      items: [...breadcrumbs, { id: zone.id, name: zone.name }],
    })
    setSearchParams({ parent: zone.id })
  }

  const handleNavigateBreadcrumb = (targetId?: string) => {
    if (!targetId) {
      setSearchParams({})
      return
    }
    const idx = breadcrumbs.findIndex((b) => b.id === targetId)
    if (idx >= 0) {
      setTrailState({
        forParentId: targetId,
        items: breadcrumbs.slice(0, idx + 1),
      })
    }
    setSearchParams({ parent: targetId })
  }

  const openZoneSheet = (z?: ZoneItem) => {
    setZoneSheetOpen(true)
    if (z) {
      setEditingZone(z)
      setZoneName(z.name)
      setZoneParent(z.parent_id ?? "")
      setSelectedParentItem(z.parent ?? null)
      setZoneType(z.type_id ?? "")
      setSelectedTypeItem(z.type ?? null)
    } else {
      const currentParent = !isFiltering && parentId ? breadcrumbs[breadcrumbs.length - 1] ?? null : null
      setEditingZone(null)
      setZoneName("")
      setZoneParent(currentParent?.id ?? "")
      setSelectedParentItem(currentParent)
      setZoneType("")
      setSelectedTypeItem(null)
    }
  }

  const handleSaveZone = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!zoneName.trim()) return
    setSavingZone(true)
    try {
      const newParentId = zoneParent || null
      if (editingZone) {
        const updated = await updateZone(editingZone.id, {
          name: zoneName.trim(),
          parent_id: newParentId,
          type_id: zoneType || null,
        })
        if (!isFiltering && (updated.parent_id ?? null) !== (parentId || null)) {
          setZones((prev) => prev.filter((z) => z.id !== updated.id))
        } else {
          setZones((prev) => prev.map((z) => (z.id === updated.id ? updated : z)))
        }
      } else {
        const created = await createZone({
          name: zoneName.trim(),
          parent_id: newParentId ?? undefined,
          type_id: zoneType || undefined,
        })
        if (isFiltering || (created.parent_id ?? null) === (parentId || null)) {
          setZones((prev) => [created, ...prev])
        }
      }
      setZoneSheetOpen(false)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingZone(false)
    }
  }

  const enterReorderMode = async () => {
    setReorderMode(true)
    setLoadingReorder(true)
    try {
      const list = await listZoneOrder(parentId || "root")
      setReorderItems(list)
    } catch (err) {
      toast.error(tError(err))
      setReorderMode(false)
    } finally {
      setLoadingReorder(false)
    }
  }

  const cancelReorder = () => {
    setReorderMode(false)
    setReorderItems([])
    setActiveDragId(null)
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveDragId(String(event.active.id))
  }

  const handleDragEnd = (event: DragEndEvent) => {
    setActiveDragId(null)
    const { active, over } = event
    if (!over || active.id === over.id) return
    setReorderItems((prev) => {
      const oldIndex = prev.findIndex((it) => it.id === active.id)
      const newIndex = prev.findIndex((it) => it.id === over.id)
      if (oldIndex === -1 || newIndex === -1) return prev
      return arrayMove(prev, oldIndex, newIndex)
    })
  }

  const saveReorder = async () => {
    if (savingReorder) return
    setSavingReorder(true)
    try {
      await updateZoneOrder(
        reorderItems.map((it) => ({
          id: it.id,
          parent_id: it.parent_id ?? null,
        }))
      )
      setReorderMode(false)
      setReorderItems([])
      void reloadZones({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const activeDragZone = activeDragId
    ? reorderItems.find((it) => it.id === activeDragId) ?? null
    : null

  return (
    <div className="@container flex min-h-0 flex-1 flex-col gap-4 md:flex-none">
      <h1 className="shrink-0 text-xl font-bold tracking-tight">{t.nav.zones}</h1>

      <div className="-mx-4 -mt-1 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-4 md:mx-0 md:mt-0 md:overflow-visible md:px-0 md:pt-0 md:pb-0">

      <div className="flex flex-col gap-2 @lg:flex-row @lg:items-center @lg:justify-between">
        {!reorderMode ? (
          <InputGroup className="@lg:max-w-xs">
            <InputGroupAddon align="inline-start">
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t.operations.manage.searchZonesPlaceholder}
            />
          </InputGroup>
        ) : (
          <p className="text-sm text-muted-foreground">
            {t.operations.manage.reorderHint}
          </p>
        )}

        <div className="flex items-center gap-2">
          {reorderMode ? (
            <>
              <Button
                type="button"
                variant="outline"
                disabled={savingReorder}
                onClick={cancelReorder}
              >
                {t.common.cancel}
              </Button>
              <Button
                type="button"
                disabled={savingReorder || reorderItems.length === 0}
                onClick={() => void saveReorder()}
              >
                {savingReorder && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
            </>
          ) : canManage ? (
            <>
              {!isFiltering && zones.length > 0 && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={loadingReorder || loading}
                  onClick={() => void enterReorderMode()}
                >
                  {loadingReorder ? (
                    <Spinner data-icon="inline-start" />
                  ) : (
                    <ArrowUpDown data-icon="inline-start" />
                  )}
                  <span>{t.operations.manage.reorder}</span>
                </Button>
              )}
              <Button type="button" onClick={() => openZoneSheet()}>
                <Plus data-icon="inline-start" />
                <span>{t.operations.manage.addZone}</span>
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {!isFiltering && breadcrumbs.length > 0 && (
        <Breadcrumb>
          <BreadcrumbList>
            <BreadcrumbItem>
              <BreadcrumbLink asChild>
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  disabled={reorderMode}
                  className="h-auto p-0 font-normal text-inherit"
                  onClick={() => handleNavigateBreadcrumb()}
                >
                  {t.nav.zones}
                </Button>
              </BreadcrumbLink>
            </BreadcrumbItem>
            {breadcrumbs.map((crumb, idx) => {
              const isLast = idx === breadcrumbs.length - 1
              return (
                <React.Fragment key={crumb.id}>
                  <BreadcrumbSeparator />
                  <BreadcrumbItem>
                    {isLast ? (
                      <BreadcrumbPage>{crumb.name}</BreadcrumbPage>
                    ) : (
                      <BreadcrumbLink asChild>
                        <Button
                          type="button"
                          variant="link"
                          size="sm"
                          disabled={reorderMode}
                          className="h-auto p-0 font-normal text-inherit"
                          onClick={() => handleNavigateBreadcrumb(crumb.id)}
                        >
                          {crumb.name}
                        </Button>
                      </BreadcrumbLink>
                    )}
                  </BreadcrumbItem>
                </React.Fragment>
              )
            })}
          </BreadcrumbList>
        </Breadcrumb>
      )}

      {reorderMode ? (
        loadingReorder ? (
          <CardGridSkeleton minWidth={220} count={8} />
        ) : reorderItems.length === 0 ? (
          <EmptyState
            icon={Layers}
            title={t.operations.manage.emptyZones}
            description={t.operations.manage.emptyZonesHint}
          />
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          >
            <SortableContext
              items={reorderItems.map((z) => z.id)}
              strategy={rectSortingStrategy}
            >
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,220px),1fr))] gap-2.5">
                {reorderItems.map((z) => (
                  <SortableZoneCard key={z.id} zone={z} />
                ))}
              </div>
            </SortableContext>
            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeDragZone ? (
                    <ZoneCard
                      zone={activeDragZone}
                      reorderMode
                      className="shadow-lg"
                    />
                  ) : null}
                </DragOverlay>,
                document.body
              )}
          </DndContext>
        )
      ) : loading ? (
        <CardGridSkeleton minWidth={220} count={8} />
      ) : zones.length === 0 ? (
        isFiltering ? (
          <EmptyState icon={Search} title={t.common.noSearchResults} />
        ) : (
          <EmptyState
            icon={Layers}
            title={t.operations.manage.emptyZones}
            description={t.operations.manage.emptyZonesHint}
          />
        )
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,220px),1fr))] gap-2.5">
            {zones.map((z) => (
              <ZoneCard
                key={z.id}
                zone={z}
                showParent={isFiltering}
                onOpen={handleOpenZone}
                onEdit={canManage ? (zone) => openZoneSheet(zone) : undefined}
                onDelete={canManage ? setDeleteTarget : undefined}
              />
            ))}
          </div>
          <InfiniteScrollSentinel
            hasMore={hasMore}
            loadingMore={loadingMore}
            variant="card-sm"
            onLoadMore={() => void loadMore()}
          />
        </>
      )}
      </div>

      <ResponsiveSheet
        open={zoneSheetOpen}
        onClose={() => setZoneSheetOpen(false)}
        title={
          editingZone ? t.operations.manage.editZone : t.operations.manage.addZone
        }
        size="sm"
      >
        <form onSubmit={(e) => void handleSaveZone(e)}>
          <FieldGroup>
            <Field>
              <FormFieldLabel required>{t.operations.manage.zoneName}</FormFieldLabel>
              <Input
                value={zoneName}
                onChange={(e) => setZoneName(e.target.value)}
                required
              />
            </Field>
            <Field>
              <FieldLabel>{t.operations.manage.parentZone}</FieldLabel>
              <AsyncCombobox
                value={selectedParentItem}
                onChange={(item) => {
                  setSelectedParentItem(item)
                  setZoneParent(item?.id ?? "")
                }}
                fetchPage={(q, cursor, signal) =>
                  listZoneParentOptions(editingZone?.id, q, cursor, undefined, signal)
                }
                fetchDeps={[editingZone?.id ?? ""]}
                enabled={zoneSheetOpen}
                placeholder={t.operations.manage.noParent}
                emptyText={t.operations.control.zoneEmpty}
              />
            </Field>
            <Field>
              <FieldLabel>{t.operations.manage.zoneType}</FieldLabel>
              <QuickTypeSelect
                value={zoneType}
                onChange={setZoneType}
                selectedItem={selectedTypeItem}
                onSelectItem={setSelectedTypeItem}
                fetchPage={(q, cursor, signal) => listZoneTypes(q, cursor, undefined, signal)}
                enabled={zoneSheetOpen}
                defaultLabel={t.operations.manage.noType}
                onCreate={(name) => createZoneType(name)}
              />
            </Field>
            <div className="flex justify-end">
              <Button type="submit" size="sm" disabled={savingZone}>
                {savingZone && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
            </div>
          </FieldGroup>
        </form>
      </ResponsiveSheet>

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const target = deleteTarget
          void deleteZone(target.id).then(() => {
            setDeleteTarget(null)
            void reloadZones({ silent: true })
          })
        }}
        title={t.common.delete}
        description={
          (deleteTarget?.child_count ?? 0) > 0
            ? t.operations.manage.deleteZoneWithChildrenConfirm
            : t.operations.manage.deleteZoneConfirm
        }
      />
    </div>
  )
}
