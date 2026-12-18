import * as React from "react"
import { Search, SlidersHorizontal } from "lucide-react"
import { toast } from "sonner"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { TooltipProvider } from "@/components/ui/tooltip"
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
    hasMore: hasMoreZones,
    loadingMore: loadingMoreZones,
    loadMore: loadMoreZones,
  } = useCursorList(
    (cursor) => listDeviceZoneOptions(debouncedZoneQuery, cursor),
    [debouncedZoneQuery]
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

  useWsTopic("controller.status", (msg) => {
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
  })

  const bindDeviceCardRef = useVisibleWsTopics(
    "iopoint.state.",
    handlePointMessage,
    !loading,
    false
  )

  React.useEffect(() => {
    if (!detailDevice) return
    const pts = [
      detailDevice.primary_control,
      detailDevice.primary_state,
      ...detailDevice.other_points,
    ].filter((p): p is PointRef => Boolean(p))
    const uniqueIds = Array.from(new Set(pts.map((p) => p.id)))
    const unsubs = uniqueIds.map((id) =>
      wsClient.subscribe(`iopoint.state.${id}`, handlePointMessage, { skipSnapshot: false })
    )
    return () => {
      for (const unsub of unsubs) unsub()
    }
  }, [detailDevice, handlePointMessage])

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
    <TooltipProvider delayDuration={150}>
      <div className="@container flex flex-col gap-4">
        <div className="flex flex-col gap-2 @lg:flex-row @lg:items-center">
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
            </ComboboxContent>
          </Combobox>
        </div>

        {loading ? (
          <CardGridSkeleton minWidth={240} count={8} />
        ) : devices.length === 0 ? (
          <EmptyState
            icon={SlidersHorizontal}
            title={t.operations.control.empty}
            description={t.operations.control.emptyHint}
          />
        ) : (
          <>
            <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-3">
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
    </TooltipProvider>
  )
}
