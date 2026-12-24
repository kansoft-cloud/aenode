import * as React from "react"
import { Check, Filter, Search, SlidersHorizontal, X } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Skeleton } from "@/components/ui/skeleton"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { isNearScrollBottom, useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { useVisibleWsTopics } from "@/shared/hooks/use-visible-ws-topics"
import { realtimeStore } from "@/shared/lib/realtime-store"
import { useWsStatus, useWsTopic, wsClient, type WsMessage } from "@/shared/lib/ws-client"
import { listDeviceZoneOptions, listOperations, writeOperationPoint } from "../operations-api"
import type { OperationDeviceItem, PointRef, ZoneItem } from "../types"
import { OperationDeviceCard } from "./operation-device-card"
import { OperationDeviceSheet } from "./operation-device-sheet"
import { useOperationValueLabels } from "./operation-point-control"

export function ControlTab() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canOperate =
    hasPermission(user?.role?.permissions, "device", "operate") ||
    hasPermission(user?.role?.permissions, "controller", "operate")
  const canManageDevice = hasPermission(user?.role?.permissions, "device", "manage")
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])
  const wsStatus = useWsStatus()
  const valueLabels = useOperationValueLabels()
  const [selectedZone, setSelectedZone] = React.useState("")
  const [zoneFilterOpen, setZoneFilterOpen] = React.useState(false)
  const [zonePopoverOpened, setZonePopoverOpened] = React.useState(false)
  const [selectedZoneItem, setSelectedZoneItem] = React.useState<ZoneItem | null>(null)
  const [zoneQuery, setZoneQuery] = React.useState("")
  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)
  const debouncedZoneQuery = useDebouncedValue(zoneQuery, 300)
  const [writingPointId, setWritingPointId] = React.useState<string | null>(null)
  const [detailDeviceId, setDetailDeviceId] = React.useState<string | null>(null)
  const [confirmAction, setConfirmAction] = React.useState<{
    pt: PointRef
    value: unknown
    onSent?: () => void
  } | null>(null)

  const {
    items: devices,
    setItems: setDevices,
    loading,
    loadingMore,
    hasMore,
    loadMore,
    reload: loadOperations,
  } = useCursorList(
    (cursor, signal) => listOperations(selectedZone, debouncedSearch, cursor, undefined, signal),
    [selectedZone, debouncedSearch]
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
    zonePopoverOpened
  )

  const detailDevice = React.useMemo(
    () => (detailDeviceId ? devices.find((d) => d.id === detailDeviceId) ?? null : null),
    [detailDeviceId, devices]
  )

  React.useEffect(() => {
    for (const dev of devices) {
      if (dev.primary_state) {
        realtimeStore.syncPointFromRest(
          dev.primary_state.id,
          dev.primary_state.value,
          dev.primary_state.reported_at
        )
      }
      if (dev.primary_control) {
        realtimeStore.syncPointFromRest(
          dev.primary_control.id,
          dev.primary_control.value,
          dev.primary_control.reported_at
        )
      }
      for (const pt of dev.other_points) {
        realtimeStore.syncPointFromRest(pt.id, pt.value, pt.reported_at)
      }
    }
  }, [devices])

  React.useEffect(() => {
    if (wsStatus === "connected") return
    const timer = window.setInterval(() => {
      if (!document.hidden) {
        void loadOperations({ silent: true })
      }
    }, 15_000)
    return () => window.clearInterval(timer)
  }, [loadOperations, wsStatus])

  const handlePointMessage = React.useCallback((msg: WsMessage) => {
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
    "controller.status",
    (msg) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const p = msg.payload as {
        controller_id?: string
        is_online?: boolean
        is_enabled?: boolean
      } | null
      if (!p?.controller_id) return
      const hasOnline = typeof p.is_online === "boolean"
      const hasEnabled = typeof p.is_enabled === "boolean"
      if (!hasOnline && !hasEnabled) return
      setDevices((prev) => {
        let changed = false
        const next = prev.map((d) => {
          if (!d.controller || d.controller.id !== p.controller_id) return d
          const nextCtrlOnline = hasOnline ? Boolean(p.is_online) : d.controller.is_online
          const nextCtrlEnabled = hasEnabled
            ? Boolean(p.is_enabled)
            : d.controller.is_enabled !== false
          const nextOnline = Boolean(d.is_enabled && nextCtrlEnabled && nextCtrlOnline)
          if (
            d.is_online === nextOnline &&
            d.controller.is_online === nextCtrlOnline &&
            d.controller.is_enabled === nextCtrlEnabled
          ) {
            return d
          }
          changed = true
          return {
            ...d,
            is_online: nextOnline,
            controller: {
              ...d.controller,
              is_online: nextCtrlOnline,
              is_enabled: nextCtrlEnabled,
            },
          }
        })
        return changed ? next : prev
      })
    },
    { skipSnapshot: true }
  )

  const bindDeviceCardRef = useVisibleWsTopics(
    "iopoint.state.",
    handlePointMessage,
    !loading,
    true
  )

  const detailPointIdsKey = React.useMemo(() => {
    if (!detailDevice) return ""
    const pts = [
      detailDevice.primary_control,
      detailDevice.primary_state,
      ...detailDevice.other_points,
    ].filter((p): p is PointRef => Boolean(p))
    return Array.from(new Set(pts.map((p) => p.id)))
      .sort()
      .join(",")
  }, [detailDevice])

  React.useEffect(() => {
    if (!detailPointIdsKey) return
    const uniqueIds = detailPointIdsKey.split(",").filter(Boolean)
    const unsubs = uniqueIds.map((id) =>
      wsClient.subscribe(`iopoint.state.${id}`, handlePointMessage, { skipSnapshot: true })
    )
    return () => {
      for (const unsub of unsubs) unsub()
    }
  }, [detailPointIdsKey, handlePointMessage])

  const handleWrite = React.useCallback(async (point: PointRef, nextValue: unknown): Promise<boolean> => {
    if (!canOperate) {
      toast.error(t.errors.insufficient_permission)
      return false
    }
    const prevPoint = realtimeStore.getPoint(point.id)
    setWritingPointId(point.id)
    realtimeStore.updatePoint(point.id, nextValue)
    try {
      await writeOperationPoint(point.id, nextValue)
      if (point.role === "button_control") {
        toast.success(t.system.controllers.io.pressSuccess.replace("{{name}}", point.name))
      }
      return true
    } catch (err) {
      if (prevPoint) {
        realtimeStore.updatePoint(point.id, prevPoint.value, prevPoint.reportedAt)
      }
      toast.error(tErrorRef.current(err))
      return false
    } finally {
      setWritingPointId(null)
    }
  }, [canOperate, t.errors.insufficient_permission, t.system.controllers.io.pressSuccess])

  return (
    <div className="@container flex flex-col gap-4">
        <div className="flex flex-wrap items-center gap-2">
          <InputGroup className="min-w-0 flex-1 sm:max-w-xs">
            <InputGroupAddon align="inline-start">
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t.operations.control.searchPlaceholder}
            />
          </InputGroup>

          <Popover
            open={zoneFilterOpen}
            onOpenChange={(open) => {
              setZoneFilterOpen(open)
              if (open) setZonePopoverOpened(true)
            }}
          >
            <PopoverTrigger asChild>
              <Button
                type="button"
                variant={selectedZone ? "secondary" : "outline"}
                size="icon"
                aria-label={t.nav.zones}
                className="relative shrink-0"
              >
                <Filter className="size-4" />
                {selectedZone && (
                  <span className="absolute -top-0.5 -right-0.5 size-2 rounded-full bg-primary" />
                )}
              </Button>
            </PopoverTrigger>
            <PopoverContent align="end" className="w-64 p-2">
              <Input
                value={zoneQuery}
                onChange={(e) => setZoneQuery(e.target.value)}
                placeholder={t.operations.control.zonePlaceholder}
                className="h-8 text-sm"
              />
              <div
                className="mt-1.5 flex max-h-60 flex-col gap-0.5 overflow-y-auto"
                onScroll={(e) => {
                  if (hasMoreZones && !loadingMoreZones && isNearScrollBottom(e.currentTarget)) {
                    void loadMoreZones()
                  }
                }}
              >
                <button
                  type="button"
                  onClick={() => {
                    setSelectedZone("")
                    setSelectedZoneItem(null)
                    setZoneQuery("")
                    setZoneFilterOpen(false)
                  }}
                  className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-muted"
                >
                  <span className={!selectedZone ? "font-medium" : undefined}>
                    {t.operations.control.zonePlaceholder}
                  </span>
                  {!selectedZone && <Check className="size-4 shrink-0 text-primary" />}
                </button>
                {loadingZones ? (
                  <div className="flex flex-col gap-1 py-1">
                    {Array.from({ length: 4 }).map((_, idx) => (
                      <Skeleton key={idx} className="h-7 w-full rounded-md" />
                    ))}
                  </div>
                ) : (
                  <>
                    {zones.map((z: ZoneItem) => (
                      <button
                        key={z.id}
                        type="button"
                        onClick={() => {
                          setSelectedZone(z.id)
                          setSelectedZoneItem(z)
                          setZoneQuery("")
                          setZoneFilterOpen(false)
                        }}
                        className="flex w-full items-center justify-between rounded-md px-2.5 py-1.5 text-left text-sm hover:bg-muted"
                      >
                        <span className={selectedZone === z.id ? "truncate font-medium" : "truncate"}>
                          {z.name}
                        </span>
                        {selectedZone === z.id && (
                          <Check className="size-4 shrink-0 text-primary" />
                        )}
                      </button>
                    ))}
                    {zones.length === 0 && zoneQuery && (
                      <p className="px-2.5 py-2 text-xs text-muted-foreground">
                        {t.operations.control.zoneEmpty}
                      </p>
                    )}
                  </>
                )}
              </div>
            </PopoverContent>
          </Popover>

          {selectedZoneItem && (
            <Button
              type="button"
              variant="outline"
              size="xs"
              onClick={() => {
                setSelectedZone("")
                setSelectedZoneItem(null)
                setZoneQuery("")
              }}
              className="max-w-full border-dashed font-normal"
            >
              <span className="max-w-44 truncate">{selectedZoneItem.name}</span>
              <X className="size-3 shrink-0 text-muted-foreground" />
            </Button>
          )}
        </div>

        {loading ? (
          <CardGridSkeleton minWidth={180} count={8} compact />
        ) : devices.length === 0 ? (
          <EmptyState
            icon={SlidersHorizontal}
            title={t.operations.control.empty}
            description={t.operations.control.emptyHint}
          />
        ) : (
          <>
            <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-[repeat(auto-fill,minmax(min(100%,180px),1fr))] sm:gap-3">
              {devices.map((dev: OperationDeviceItem) => {
                const pointIds = Array.from(
                  new Set(
                    [dev.primary_state?.id, dev.primary_control?.id].filter(
                      (id): id is string => Boolean(id)
                    )
                  )
                )
                return (
                  <OperationDeviceCard
                    key={dev.id}
                    device={dev}
                    cardRef={bindDeviceCardRef(pointIds)}
                    writingPointId={writingPointId}
                    canOperate={canOperate}
                    valueLabels={valueLabels}
                    onOpenDetail={(item) => setDetailDeviceId(item.id)}
                    onWrite={handleWrite}
                    onConfirmButton={(pt, value, onSent) =>
                      setConfirmAction({ pt, value, onSent })
                    }
                  />
                )
              })}
            </div>
            <InfiniteScrollSentinel
              hasMore={hasMore}
              loadingMore={loadingMore}
              variant="card-sm"
              onLoadMore={() => void loadMore()}
            />
          </>
        )}

        <OperationDeviceSheet
          device={detailDevice}
          writingPointId={writingPointId}
          canOperate={canOperate}
          canEditDevice={canManageDevice}
          valueLabels={valueLabels}
          onClose={() => setDetailDeviceId(null)}
          onWrite={handleWrite}
          onConfirmButton={(pt, value, onSent) =>
            setConfirmAction({ pt, value, onSent })
          }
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
            void handleWrite(pt, value).then((ok) => {
              if (ok) onSent?.()
            })
          }}
        />
      </div>
  )
}
