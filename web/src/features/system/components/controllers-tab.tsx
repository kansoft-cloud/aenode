import * as React from "react"
import {
  MouseSensor,
  TouchSensor,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core"
import { arrayMove } from "@dnd-kit/sortable"
import { ArrowUpDown, Check, Cpu, Network, Plus, Radio, Search, X } from "lucide-react"
import { useNavigate } from "react-router"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { useVisibleWsTopics } from "@/shared/hooks/use-visible-ws-topics"
import { hasPermission } from "@/shared/lib/permissions"
import { realtimeStore } from "@/shared/lib/realtime-store"
import { useWsStatus, useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  createController,
  getNextControllerCode,
  listControllerOrder,
  listControllers,
  listPairings,
  updateController,
  updateControllerOrder,
} from "../system-api"
import type {
  ControllerOrderItem,
  PairingRequestItem,
  RefItem,
} from "../types"
import { ControllerCard, parseTelemetryPayload } from "./controller-card"
import { ControllerFormSheet, ControllerReorderGrid } from "./controller-form-sheet"
import { LanPairingDialog } from "./lan-pairing-dialog"

interface ControllersTabProps {
  onPendingPairingsChange?: (count: number) => void
}

export function ControllersTab({ onPendingPairingsChange }: ControllersTabProps) {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const wsStatus = useWsStatus()
  const prevWsStatusRef = React.useRef(wsStatus)
  const canManage = hasPermission(user?.role?.permissions, "controller", "manage")
  const navigate = useNavigate()
  const [pairings, setPairings] = React.useState<PairingRequestItem[]>([])
  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)

  const [lanDialogOpen, setLanDialogOpen] = React.useState(false)
  const [trackedPairing, setTrackedPairing] = React.useState<PairingRequestItem | null>(null)
  const [togglingId, setTogglingId] = React.useState<string | null>(null)
  const [createOpen, setCreateOpen] = React.useState(false)
  const [formName, setFormName] = React.useState("")
  const [formCode, setFormCode] = React.useState("")
  const [formZone, setFormZone] = React.useState("")
  const [formType, setFormType] = React.useState("")
  const [formZoneItem, setFormZoneItem] = React.useState<RefItem | null>(null)
  const [formTypeItem, setFormTypeItem] = React.useState<RefItem | null>(null)
  const [submitting, setSubmitting] = React.useState(false)

  const [nowMs, setNowMs] = React.useState(() => Date.now())

  const [isReordering, setIsReordering] = React.useState(false)
  const [loadingReorder, setLoadingReorder] = React.useState(false)
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<ControllerOrderItem[]>([])
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 8 } })
  )

  const {
    items: controllers,
    setItems: setControllers,
    loading,
    loadingMore,
    hasMore,
    error,
    loadMore,
    reload: reloadControllers,
  } = useCursorList(
    (cursor, signal) => listControllers(debouncedSearch, cursor, undefined, signal),
    [debouncedSearch]
  )

  const handleTelemetryMessage = React.useCallback((msg: WsMessage) => {
    if (msg.type !== "event" && msg.type !== "snapshot") return
    const parsed = parseTelemetryPayload(msg.payload)
    if (!parsed) return
    realtimeStore.updateTelemetry(parsed.controllerId, parsed.state)
  }, [])

  const bindCardRef = useVisibleWsTopics(
    "controller.telemetry.",
    handleTelemetryMessage,
    !isReordering,
    false
  )

  useWsTopic("controller.status", (msg) => {
    if (msg.type !== "event" && msg.type !== "snapshot") return
    const p = msg.payload as {
      controller_id?: string
      is_online?: boolean
      last_seen_at?: string
    } | null
    if (!p?.controller_id || typeof p.is_online !== "boolean") return

    setControllers((prev) =>
      prev.map((c) =>
        c.id === p.controller_id
          ? {
              ...c,
              is_online: p.is_online!,
              last_seen_at: p.last_seen_at ?? c.last_seen_at,
            }
          : c
      )
    )

    if (!p.is_online) {
      realtimeStore.clearTelemetry(p.controller_id)
    }
  })

  useWsTopic("controller.pairing", (msg) => {
    if (msg.type !== "event") return
    const payload = msg.payload as {
      action?: string
      pairing?: PairingRequestItem
    } | null
    const pairing = payload?.pairing
    if (!pairing?.id) return

    setTrackedPairing((prev) => (prev && prev.id === pairing.id ? pairing : prev))

    if (payload?.action === "activated") {
      void reloadControllers({ silent: true })
    }

    setPairings((prev) => {
      let next: PairingRequestItem[]
      if (payload?.action === "created" && pairing.status === "pending") {
        next = [
          pairing,
          ...prev.filter((p) => p.id !== pairing.id && p.device_id !== pairing.device_id),
        ]
      } else {
        next = prev.filter((p) => p.id !== pairing.id)
      }
      onPendingPairingsChange?.(next.length)
      return next
    })
  })

  const hasOnlineVisible = React.useMemo(
    () => !isReordering && controllers.some((c) => c.is_online),
    [isReordering, controllers]
  )

  React.useEffect(() => {
    if (!hasOnlineVisible) return
    const kick = setTimeout(() => setNowMs(Date.now()), 0)
    const timer = setInterval(() => setNowMs(Date.now()), 1000)
    return () => {
      clearTimeout(kick)
      clearInterval(timer)
    }
  }, [hasOnlineVisible])

  const handleEnterReorder = async () => {
    if (loadingReorder || isReordering) return
    setLoadingReorder(true)
    try {
      const items = await listControllerOrder()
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
      await updateControllerOrder(reorderItems.map((c) => c.id))
      setIsReordering(false)
      setReorderItems([])
      setActiveDragId(null)
      await reloadControllers({ silent: true })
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
      const oldIdx = prev.findIndex((c) => c.id === active.id)
      const newIdx = prev.findIndex((c) => c.id === over.id)
      if (oldIdx < 0 || newIdx < 0) return prev
      return arrayMove(prev, oldIdx, newIdx)
    })
  }

  const activeDragController = activeDragId
    ? reorderItems.find((c) => c.id === activeDragId) ?? null
    : null

  const loadMeta = React.useCallback(async () => {
    const pairRes = await listPairings()
      .then((r) => r.items)
      .catch(() => [] as PairingRequestItem[])
    const pending = pairRes.filter((p) => p.status === "pending")
    setPairings(pending)
    onPendingPairingsChange?.(pending.length)
  }, [onPendingPairingsChange])

  const loadAll = React.useCallback(async () => {
    await Promise.all([reloadControllers({ silent: true }), loadMeta()])
  }, [reloadControllers, loadMeta])

  React.useEffect(() => {
    let cancelled = false
    void listPairings()
      .then((r) => r.items)
      .catch(() => [] as PairingRequestItem[])
      .then((pairRes) => {
        if (cancelled) return
        const pending = pairRes.filter((p) => p.status === "pending")
        setPairings(pending)
        onPendingPairingsChange?.(pending.length)
      })
    return () => {
      cancelled = true
    }
  }, [onPendingPairingsChange])

  React.useEffect(() => {
    const prev = prevWsStatusRef.current
    prevWsStatusRef.current = wsStatus
    if (wsStatus === "connected" && prev !== "connected") {
      void loadAll()
    }
  }, [wsStatus, loadAll])

  const openCreate = async () => {
    setCreateOpen(true)
    setFormName("")
    setFormZone("")
    setFormType("")
    setFormZoneItem(null)
    setFormTypeItem(null)
    try {
      const next = await getNextControllerCode()
      setFormCode(next.code)
    } catch {
      setFormCode("")
    }
  }

  const handleCreateSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!formName.trim()) return
    setSubmitting(true)
    try {
      await createController({
        name: formName.trim(),
        code: formCode.trim() || undefined,
        zone_id: formZone || undefined,
        type_id: formType || undefined,
        protocol: "mqtt",
        is_enabled: true,
      })
      setCreateOpen(false)
      void loadAll()
    } finally {
      setSubmitting(false)
    }
  }

  const handleToggleEnabled = async (ctrl: { id: string }, enabled: boolean) => {
    setTogglingId(ctrl.id)
    setControllers((prev) =>
      prev.map((c) => (c.id === ctrl.id ? { ...c, is_enabled: enabled } : c))
    )
    try {
      await updateController(ctrl.id, { is_enabled: enabled })
    } catch (err) {
      setControllers((prev) =>
        prev.map((c) => (c.id === ctrl.id ? { ...c, is_enabled: !enabled } : c))
      )
      toast.error(tError(err))
    } finally {
      setTogglingId((cur) => (cur === ctrl.id ? null : cur))
    }
  }

  return (
    <div className="@container flex flex-col gap-4">
      {pairings.length > 0 && (
        <Alert className="border-amber-500/30 bg-amber-500/5">
          <Radio className="size-4 text-amber-500" />
          <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
            <span>
              {t.system.pairing.lanBanner.replace("{{count}}", String(pairings.length))}
            </span>
            <Button type="button" size="sm" onClick={() => setLanDialogOpen(true)}>
              {t.system.pairing.lanOpenDialog}
            </Button>
          </AlertDescription>
        </Alert>
      )}

      <div className="flex flex-wrap items-center justify-between gap-2">
        {isReordering ? (
          <p className="text-sm text-muted-foreground">{t.operations.manage.reorderHint}</p>
        ) : (
          <InputGroup className="min-w-[160px] flex-1 sm:max-w-xs">
            <InputGroupAddon align="inline-start">
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t.system.controllers.searchPlaceholder}
            />
          </InputGroup>
        )}
        <div className="flex shrink-0 items-center gap-2">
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
                aria-label={t.operations.manage.reorder}
                disabled={loadingReorder || loading || controllers.length === 0}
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
              <Button
                type="button"
                variant="outline"
                aria-label={t.system.pairing.lanConnect}
                onClick={() => setLanDialogOpen(true)}
                className={pairings.length > 0 ? "max-@md:px-2" : "max-@md:size-8 max-@md:px-0"}
              >
                <Network data-icon="inline-start" className="max-@md:m-0" />
                <span className="hidden @md:inline">{t.system.pairing.lanConnectShort}</span>
                {pairings.length > 0 && (
                  <Badge variant="secondary" className="ml-1">
                    {pairings.length}
                  </Badge>
                )}
              </Button>
              <Button type="button" onClick={() => void openCreate()}>
                <Plus data-icon="inline-start" />
                <span>{t.system.controllers.add}</span>
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {isReordering ? (
        reorderItems.length === 0 ? (
          <EmptyState
            icon={Cpu}
            title={t.system.controllers.empty}
            description={t.system.controllers.emptyHint}
          />
        ) : (
          <ControllerReorderGrid
            sensors={sensors}
            reorderItems={reorderItems}
            activeDragController={activeDragController}
            onDragStart={handleDragStart}
            onDragEnd={handleDragEnd}
          />
        )
      ) : loading ? (
        <CardGridSkeleton minWidth={280} count={6} />
      ) : controllers.length === 0 ? (
        <EmptyState
          icon={Cpu}
          title={t.system.controllers.empty}
          description={t.system.controllers.emptyHint}
          action={
            error ? (
              <Button type="button" variant="outline" size="sm" onClick={() => void reloadControllers()}>
                {t.common.retry}
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
            {controllers.map((c) => (
              <div key={c.id} ref={bindCardRef(c.id)}>
                <ControllerCard
                  controller={c}
                  nowMs={nowMs}
                  toggling={togglingId === c.id}
                  onToggle={canManage ? handleToggleEnabled : undefined}
                  onSelect={(item) => navigate(`/controllers/${item.id}`)}
                />
              </div>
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

      <LanPairingDialog
        open={lanDialogOpen}
        onOpenChange={setLanDialogOpen}
        pairings={pairings}
        trackedPairing={trackedPairing}
        onStartTracking={(item) => setTrackedPairing(item)}
        onClearTracking={() => setTrackedPairing(null)}
        onConnected={() => void loadAll()}
      />

      <ControllerFormSheet
        open={createOpen}
        isPairing={false}
        onClose={() => setCreateOpen(false)}
        onSubmit={(e) => void handleCreateSubmit(e)}
        formName={formName}
        setFormName={setFormName}
        formCode={formCode}
        setFormCode={setFormCode}
        formZoneItem={formZoneItem}
        setFormZoneItem={setFormZoneItem}
        setFormZone={setFormZone}
        formType={formType}
        setFormType={setFormType}
        formTypeItem={formTypeItem}
        setFormTypeItem={setFormTypeItem}
        submitting={submitting}
      />
    </div>
  )
}
