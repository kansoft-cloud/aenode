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
import { useNavigate } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Skeleton } from "@/components/ui/skeleton"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { isNearScrollBottom, useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { DeviceCard } from "./components/device-card"
import {
  deleteDevice,
  listDeviceOrder,
  listDevices,
  listDeviceZoneOptions,
  updateDevice,
  updateDeviceOrder,
} from "./operations-api"
import type { DeviceItem, DeviceOrderItem, ZoneItem } from "./types"

function SortableDeviceCard({ device }: { device: DeviceOrderItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: device.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <DeviceCard device={device} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function DevicesPage() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "device", "manage")
  const navigate = useNavigate()
  const [search, setSearch] = React.useState("")
  const [selectedZone, setSelectedZone] = React.useState("")
  const [zoneComboboxOpened, setZoneComboboxOpened] = React.useState(false)
  const [selectedZoneItem, setSelectedZoneItem] = React.useState<ZoneItem | null>(null)
  const [zoneQuery, setZoneQuery] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)
  const debouncedZoneQuery = useDebouncedValue(zoneQuery, 300)

  const [deleteTarget, setDeleteTarget] = React.useState<DeviceItem | null>(null)
  const [togglingIds, setTogglingIds] = React.useState<Set<string>>(() => new Set())

  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<DeviceOrderItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const {
    items: devices,
    setItems,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload: reloadDevices,
  } = useCursorList(
    (cursor, signal) => listDevices(debouncedSearch, cursor, undefined, selectedZone, signal),
    [debouncedSearch, selectedZone]
  )

  const {
    items: zones,
    loading: loadingZones,
    hasMore: hasMoreZones,
    loadingMore: loadingMoreZones,
    loadMore: loadMoreZones,
  } = useCursorList(
    (cursor, signal) =>
      listDeviceZoneOptions(debouncedZoneQuery, cursor, undefined, signal),
    [debouncedZoneQuery],
    zoneComboboxOpened
  )

  const handleToggle = React.useCallback(
    async (item: DeviceItem, isEnabled: boolean) => {
      if (togglingIds.has(item.id)) return
      setTogglingIds((prev) => new Set(prev).add(item.id))
      setItems((prev) =>
        prev.map((d) => (d.id === item.id ? { ...d, is_enabled: isEnabled } : d))
      )
      try {
        const updated = await updateDevice(item.id, { is_enabled: isEnabled })
        setItems((prev) => prev.map((d) => (d.id === item.id ? updated : d)))
      } catch (err) {
        setItems((prev) =>
          prev.map((d) =>
            d.id === item.id ? { ...d, is_enabled: item.is_enabled } : d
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

  const isFiltering = Boolean(debouncedSearch.trim() || selectedZone)

  const handleEnterReorder = async () => {
    setLoadingReorder(true)
    setSearch("")
    setSelectedZone("")
    setSelectedZoneItem(null)
    setZoneQuery("")
    try {
      const items = await listDeviceOrder()
      setReorderItems(items)
      setIsReordering(true)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setLoadingReorder(false)
    }
  }

  const handleCancelReorder = () => {
    setIsReordering(false)
    setReorderItems([])
    setActiveDragId(null)
  }

  const handleSaveReorder = async () => {
    if (savingReorder) return
    setSavingReorder(true)
    try {
      await updateDeviceOrder(reorderItems.map((d) => d.id))
      setIsReordering(false)
      setReorderItems([])
      setActiveDragId(null)
      await reloadDevices({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveDragId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveDragId(null)
    if (!over || active.id === over.id) return
    setReorderItems((prev) => {
      const oldIdx = prev.findIndex((d) => d.id === active.id)
      const newIdx = prev.findIndex((d) => d.id === over.id)
      if (oldIdx < 0 || newIdx < 0) return prev
      return arrayMove(prev, oldIdx, newIdx)
    })
  }

  const activeDragDevice = activeDragId
    ? reorderItems.find((d) => d.id === activeDragId) ?? null
    : null

  const renderActions = (compactMobile: boolean) => (
    <div className="flex items-center gap-2">
      {isReordering ? (
        <>
          <Button
            type="button"
            variant="outline"
            disabled={savingReorder}
            onClick={handleCancelReorder}
          >
            <X data-icon="inline-start" />
            <span>{t.common.cancel}</span>
          </Button>
          <Button
            type="button"
            disabled={savingReorder || reorderItems.length === 0}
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
      ) : canManage ? (
        <>
          <Button
            type="button"
            variant="outline"
            size={compactMobile ? "icon" : "default"}
            aria-label={t.operations.manage.reorder}
            disabled={loadingReorder || loading || (devices.length === 0 && !isFiltering)}
            onClick={() => void handleEnterReorder()}
          >
            {loadingReorder ? (
              <Spinner data-icon={compactMobile ? undefined : "inline-start"} />
            ) : (
              <ArrowUpDown data-icon={compactMobile ? undefined : "inline-start"} />
            )}
            {!compactMobile && <span>{t.operations.manage.reorder}</span>}
          </Button>
          <Button type="button" onClick={() => navigate("/devices/new")}>
            <Plus data-icon="inline-start" />
            <span>{t.operations.manage.addDevice}</span>
          </Button>
        </>
      ) : null}
    </div>
  )

  return (
    <div className="@container flex flex-col gap-4">
      <div className="flex items-center justify-between gap-2">
        <h1 className="text-xl font-bold tracking-tight">{t.nav.devices}</h1>
        <div className="@lg:hidden">{renderActions(true)}</div>
      </div>

      <div className="flex flex-col gap-2 @lg:flex-row @lg:items-center @lg:justify-between">
        {isReordering ? (
          <p className="text-sm text-muted-foreground">{t.operations.manage.reorderHint}</p>
        ) : (
          <div className="flex flex-1 flex-col gap-2 @lg:flex-row @lg:items-center">
            <InputGroup className="@lg:max-w-xs">
              <InputGroupAddon align="inline-start">
                <Search />
              </InputGroupAddon>
              <InputGroupInput
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                placeholder={t.operations.control.searchPlaceholder}
              />
            </InputGroup>

            <Combobox
              filter={null}
              items={zones}
              value={selectedZoneItem}
              itemToStringLabel={(z) => z.name}
              isItemEqualToValue={(a, b) => a.id === b.id}
              onOpenChange={(open) => {
                if (open) setZoneComboboxOpened(true)
              }}
              onValueChange={(val) => {
                setSelectedZone(val?.id ?? "")
                setSelectedZoneItem(val ?? null)
                if (!val) setZoneQuery("")
              }}
              onInputValueChange={(inputVal, details) => {
                if (details.reason === "input-change") {
                  setZoneQuery(inputVal)
                  if (inputVal === "") {
                    setSelectedZone("")
                    setSelectedZoneItem(null)
                  }
                } else if (details.reason === "item-press") {
                  setZoneQuery("")
                }
              }}
            >
              <ComboboxInput
                placeholder={t.operations.control.zonePlaceholder}
                showClear={Boolean(selectedZone)}
                className="w-full @lg:w-56 [&_input]:text-sm"
              />
              <ComboboxContent>
                {loadingZones ? (
                  <div className="flex flex-col gap-1 p-1">
                    {Array.from({ length: 4 }).map((_, idx) => (
                      <Skeleton key={idx} className="h-7 w-full rounded-md" />
                    ))}
                  </div>
                ) : (
                  <>
                    <ComboboxEmpty className="px-3 py-3">{t.operations.control.zoneEmpty}</ComboboxEmpty>
                    <ComboboxList
                      onScroll={(e) => {
                        if (hasMoreZones && !loadingMoreZones && isNearScrollBottom(e.currentTarget)) {
                          void loadMoreZones()
                        }
                      }}
                    >
                      {(z: ZoneItem) => (
                        <ComboboxItem key={z.id} value={z}>
                          {z.name}
                        </ComboboxItem>
                      )}
                    </ComboboxList>
                  </>
                )}
              </ComboboxContent>
            </Combobox>
          </div>
        )}

        <div className="hidden @lg:flex">{renderActions(false)}</div>
      </div>

      {isReordering ? (
        reorderItems.length === 0 ? (
          <EmptyState
            icon={Cpu}
            title={t.operations.manage.emptyDevices}
            description={t.operations.manage.emptyDevicesHint}
          />
        ) : (
          <DndContext
            sensors={sensors}
            collisionDetection={closestCenter}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          >
            <SortableContext
              items={reorderItems.map((d) => d.id)}
              strategy={rectSortingStrategy}
            >
              <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,220px),1fr))] gap-2.5">
                {reorderItems.map((d) => (
                  <SortableDeviceCard key={d.id} device={d} />
                ))}
              </div>
            </SortableContext>
            {typeof document !== "undefined" &&
              createPortal(
                <DragOverlay>
                  {activeDragDevice ? (
                    <DeviceCard
                      device={activeDragDevice}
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
      ) : devices.length === 0 ? (
        isFiltering ? (
          <EmptyState icon={Search} title={t.common.noSearchResults} />
        ) : (
          <EmptyState
            icon={Cpu}
            title={t.operations.manage.emptyDevices}
            description={t.operations.manage.emptyDevicesHint}
            action={
              error ? (
                <Button type="button" variant="outline" size="sm" onClick={() => void reloadDevices()}>
                  {t.common.retry}
                </Button>
              ) : undefined
            }
          />
        )
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,220px),1fr))] gap-2.5">
            {devices.map((d) => (
              <DeviceCard
                key={d.id}
                device={d}
                toggling={togglingIds.has(d.id)}
                onEdit={
                  canManage
                    ? (item) =>
                        navigate(`/devices/${item.id}`, { state: { device: item } })
                    : undefined
                }
                onToggle={canManage ? (item, next) => void handleToggle(item, next) : undefined}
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

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const target = deleteTarget
          void deleteDevice(target.id)
            .then(() => {
              setDeleteTarget(null)
              setItems((prev) => prev.filter((d) => d.id !== target.id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        title={t.common.delete}
        description={t.operations.manage.deleteDeviceConfirm}
      />
    </div>
  )
}
