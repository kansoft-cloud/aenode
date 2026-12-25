import * as React from "react"
import { ArrowLeft, MoreVertical, RotateCcw, Trash2, Unplug, Upload } from "lucide-react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { TooltipProvider } from "@/components/ui/tooltip"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import { QuickTypeSelect } from "@/shared/components/quick-type-select"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { StatusDot } from "@/shared/components/status-dot"
import { WifiSignalBars } from "@/shared/components/wifi-signal-bars"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { isAbortError } from "@/shared/lib/api-client"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsTopic, wsClient, type WsMessage } from "@/shared/lib/ws-client"
import { parseTelemetryPayload } from "./components/controller-card"
import { ControllerConfigCard } from "./components/controller-config-card"
import { ControllerDetailDialogs } from "./components/controller-detail-dialogs"
import { ControllerIOCard } from "./components/controller-io-card"
import { ControllerTelemetryPanel } from "./components/controller-telemetry-panel"
import {
  createControllerType,
  deleteController,
  disconnectController,
  getController,
  listControllerTypeOptions,
  listZoneOptions,
  resetControllerNetworkMetrics,
  updateController,
} from "./system-api"
import type {
  ControllerItem,
  ControllerNetworkMetrics,
  ControllerTelemetryState,
  RefItem,
} from "./types"

const serializeControllerForm = (data: {
  name: string; zone_id: string; type_id: string; is_enabled: boolean; simulation_mode: boolean
}) => JSON.stringify(data)

export function ControllerDetailPage() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "controller", "manage")
  const navigate = useNavigate()
  const { controllerId } = useParams<{ controllerId: string }>()

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [menuOpen, setMenuOpen] = React.useState(false)
  const [firmwareDialogOpen, setFirmwareDialogOpen] = React.useState(false)
  const [firmwareWaiting, setFirmwareWaiting] = React.useState(false)
  const [confirmAction, setConfirmAction] = React.useState<"disconnect" | "delete" | null>(null)
  const [confirmLoading, setConfirmLoading] = React.useState(false)
  const [activeTab, setActiveTab] = React.useState<"info" | "io" | "config">("info")
  const [openedConfigForId, setOpenedConfigForId] = React.useState<string | null>(null)

  const [controller, setController] = React.useState<ControllerItem | null>(null)
  const [selectedZoneItem, setSelectedZoneItem] = React.useState<RefItem | null>(null)
  const [selectedTypeItem, setSelectedTypeItem] = React.useState<RefItem | null>(null)
  const [telemetry, setTelemetry] = React.useState<ControllerTelemetryState | null>(null)
  const [networkMetrics, setNetworkMetrics] = React.useState<ControllerNetworkMetrics | null>(null)
  const [resettingNetwork, setResettingNetwork] = React.useState(false)

  const wasOnlineRef = React.useRef<boolean | null>(null)
  const firmwareWaitingRef = React.useRef(false)
  React.useEffect(() => {
    firmwareWaitingRef.current = firmwareWaiting
  }, [firmwareWaiting])

  const [name, setName] = React.useState("")
  const [zoneId, setZoneId] = React.useState("")
  const [typeId, setTypeId] = React.useState("")
  const [isEnabled, setIsEnabled] = React.useState(true)
  const [simulationMode, setSimulationMode] = React.useState(false)
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)

  const applyLoadedController = React.useCallback((item: ControllerItem) => {
    const z = item.zone_id ?? ""
    const tp = item.type_id ?? ""
    const sim = Boolean(item.simulation_mode)
    wasOnlineRef.current = item.is_online
    setController(item)
    setName(item.name)
    setZoneId(z)
    setTypeId(tp)
    setSelectedZoneItem(item.zone ?? (z ? { id: z, name: z } : null))
    setSelectedTypeItem(item.type ?? (tp ? { id: tp, name: tp } : null))
    setIsEnabled(item.is_enabled)
    setSimulationMode(sim)
    setInitialSnapshot(
      serializeControllerForm({
        name: item.name.trim(),
        zone_id: z,
        type_id: tp,
        is_enabled: item.is_enabled,
        simulation_mode: sim,
      })
    )
  }, [])

  const [prevControllerId, setPrevControllerId] = React.useState(controllerId)
  if (controllerId !== prevControllerId) {
    setPrevControllerId(controllerId)
    setLoading(true)
  }

  useDeferredEffect((signal) => {
    if (!controllerId) {
      navigate("/controllers", { replace: true })
      return
    }
    void getController(controllerId, signal)
      .catch((err) => {
        if (isAbortError(err)) throw err
        return null
      })
      .then((item) => {
        if (signal.aborted) return
        if (!item) {
          navigate("/controllers", { replace: true })
          return
        }
        applyLoadedController(item)
      })
      .catch((err) => {
        if (isAbortError(err) || signal.aborted) return
      })
      .finally(() => {
        if (!signal.aborted) setLoading(false)
      })
  }, [applyLoadedController, controllerId, navigate])

  React.useEffect(() => {
    if (!controllerId) return
    const handleTelemetry = (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const parsed = parseTelemetryPayload(msg.payload)
      if (!parsed || parsed.controllerId !== controllerId) return
      setTelemetry(parsed.state)
      if (parsed.state.lastSeenAt) {
        const lastSeenAt = parsed.state.lastSeenAt
        setController((prev) => (prev ? { ...prev, last_seen_at: lastSeenAt } : prev))
      }
    }
    return wsClient.subscribe(`controller.telemetry.${controllerId}`, handleTelemetry)
  }, [controllerId])

  React.useEffect(() => {
    if (!controllerId || simulationMode) return
    const handleNetwork = (msg: WsMessage) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const payload = msg.payload as ControllerNetworkMetrics | undefined
      if (!payload || payload.controller_id !== controllerId) return
      setNetworkMetrics(payload)
    }
    return wsClient.subscribe(`controller.network.${controllerId}`, handleNetwork)
  }, [controllerId, simulationMode])

  useWsTopic(
    "controller.status",
    (msg) => {
      if (msg.type !== "event" && msg.type !== "snapshot") return
      const p = msg.payload as {
        controller_id?: string
        is_online?: boolean
        is_enabled?: boolean
        simulation_mode?: boolean
        last_seen_at?: string
      } | null
      if (!p?.controller_id || p.controller_id !== controllerId || typeof p.is_online !== "boolean") {
        return
      }
      const prevOnline = wasOnlineRef.current
      wasOnlineRef.current = p.is_online
      setController((prev) =>
        prev
          ? {
              ...prev,
              is_online: p.is_online!,
              is_enabled: typeof p.is_enabled === "boolean" ? p.is_enabled : prev.is_enabled,
              simulation_mode: typeof p.simulation_mode === "boolean" ? p.simulation_mode : prev.simulation_mode,
              last_seen_at: p.last_seen_at ?? prev.last_seen_at,
            }
          : prev
      )
      if (typeof p.is_enabled === "boolean") {
        setIsEnabled(p.is_enabled)
      }
      if (typeof p.simulation_mode === "boolean") {
        setSimulationMode(p.simulation_mode)
      }
      if (!p.is_online) {
        setTelemetry(null)
      } else if (
        msg.type === "event" &&
        controllerId &&
        (prevOnline === false || firmwareWaitingRef.current)
      ) {
        setFirmwareWaiting(false)
        void getController(controllerId)
          .then((item) => {
            setController((prev) =>
              prev
                ? {
                    ...prev,
                    is_online: item.is_online,
                    is_enabled: item.is_enabled,
                    simulation_mode: item.simulation_mode,
                    last_seen_at: item.last_seen_at,
                    updated_at: item.updated_at,
                    runtime: item.runtime,
                  }
                : item
            )
          })
          .catch(() => {})
      }
    },
    { skipSnapshot: true }
  )

  const currentSnapshot = React.useMemo(
    () =>
      serializeControllerForm({
        name: name.trim(),
        zone_id: zoneId,
        type_id: typeId,
        is_enabled: isEnabled,
        simulation_mode: simulationMode,
      }),
    [isEnabled, name, simulationMode, typeId, zoneId]
  )
  const isDirty = initialSnapshot !== null && currentSnapshot !== initialSnapshot
  const canSave = Boolean(name.trim()) && isDirty

  const handleSaveInfo = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!controller || !canSave) return
    setSaving(true)
    try {
      const updated = await updateController(controller.id, {
        name: name.trim(),
        zone_id: zoneId || null,
        type_id: typeId || null,
        is_enabled: isEnabled,
        simulation_mode: simulationMode,
      })
      applyLoadedController(updated)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const handleConfirmAction = async () => {
    if (!controller || !confirmAction) return
    setConfirmLoading(true)
    try {
      if (confirmAction === "disconnect") {
        await disconnectController(controller.id)
        const refreshed = await getController(controller.id).catch(() => null)
        if (refreshed) applyLoadedController(refreshed)
      } else if (confirmAction === "delete") {
        await deleteController(controller.id)
        navigate("/controllers", { replace: true })
        return
      }
      setConfirmAction(null)
    } finally {
      setConfirmLoading(false)
    }
  }

  const online = controller?.is_online ?? false
  const cpuText = online && telemetry?.cpu != null ? `${telemetry.cpu.toFixed(2)}%` : "-"
  const ramText = online && telemetry?.ramPercent != null ? `${telemetry.ramPercent.toFixed(2)}%` : "-"

  const edge = controller?.runtime?.edge
  const desktopRightTab = activeTab === "info" ? "io" : activeTab
  const shouldMountConfig =
    Boolean(controller) &&
    (openedConfigForId === controller?.id || desktopRightTab === "config")
  const desktopRightTabs = (
    <Tabs
      value={desktopRightTab}
      onValueChange={(v) => {
        const nextTab = v as "io" | "config"
        if (nextTab === "config" && controller) {
          setOpenedConfigForId(controller.id)
        }
        setActiveTab(nextTab)
      }}
    >
      <TabsList>
        <TabsTrigger value="io">{t.system.controllers.ioTab}</TabsTrigger>
        <TabsTrigger value="config">{t.system.controllers.configTab}</TabsTrigger>
      </TabsList>
    </Tabs>
  )

  return (
    <TooltipProvider delayDuration={150}>
      <div data-page-fixed className="@container flex min-h-0 w-full flex-1 flex-col gap-4">
        <div className="flex shrink-0 items-center justify-between gap-2">
          <div className="flex min-w-0 items-center gap-2">
            <Button
              type="button"
              variant="secondary"
              size="icon"
              aria-label={t.common.prev}
              onClick={() => navigate("/controllers")}
            >
              <ArrowLeft />
            </Button>
            <h1 className="truncate text-xl font-bold tracking-tight">
              {controller?.name || t.system.controllers.detail}
            </h1>
            {controller?.simulation_mode && (
              <Badge variant="secondary" className="shrink-0">
                {t.system.controllers.simulationBadge}
              </Badge>
            )}
            {controller && (
              <div className="flex shrink-0 items-center gap-2 pl-1">
                <WifiSignalBars rssi={telemetry?.rssi} online={online} />
                <StatusDot
                  online={online}
                  label={online ? t.common.online : t.common.offline}
                />
              </div>
            )}
          </div>

          {canManage && (
            <div className="flex shrink-0 items-center gap-2">
              <Button
                type="submit"
                form="controller-detail-form"
                disabled={loading || saving || !canSave}
              >
                {saving && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
              {controller && (
                <Popover open={menuOpen} onOpenChange={setMenuOpen}>
                  <PopoverTrigger asChild>
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      aria-label="More actions"
                    >
                      <MoreVertical />
                    </Button>
                  </PopoverTrigger>
                  <PopoverContent align="end" className="w-48 p-1">
                    <div className="flex flex-col gap-0.5">
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="w-full justify-start"
                        disabled={!controller.is_online || !controller.is_enabled}
                        onClick={() => {
                          setMenuOpen(false)
                          setFirmwareDialogOpen(true)
                        }}
                      >
                        <Upload data-icon="inline-start" />
                        <span>{t.system.controllers.firmwareUpdate.button}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="w-full justify-start"
                        disabled={Boolean(controller.simulation_mode) || resettingNetwork}
                        onClick={() => {
                          setMenuOpen(false)
                          setResettingNetwork(true)
                          void resetControllerNetworkMetrics(controller.id)
                            .then((snap) => {
                              setNetworkMetrics(snap)
                              toast.success(t.system.controllers.network.resetSuccess)
                            })
                            .catch((err) => toast.error(tError(err)))
                            .finally(() => setResettingNetwork(false))
                        }}
                      >
                        <RotateCcw data-icon="inline-start" />
                        <span>{t.system.controllers.network.resetAction}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="w-full justify-start"
                        onClick={() => {
                          setMenuOpen(false)
                          setConfirmAction("disconnect")
                        }}
                      >
                        <Unplug data-icon="inline-start" />
                        <span>{t.system.controllers.disconnect}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        className="w-full justify-start text-destructive hover:bg-destructive/10 hover:text-destructive"
                        onClick={() => {
                          setMenuOpen(false)
                          setConfirmAction("delete")
                        }}
                      >
                        <Trash2 data-icon="inline-start" />
                        <span>{t.common.delete}</span>
                      </Button>
                    </div>
                  </PopoverContent>
                </Popover>
              )}
            </div>
          )}
        </div>

        {loading || !controller ? (
          <FormDetailSkeleton showRightTabs />
        ) : (
          <form
            id="controller-detail-form"
            onSubmit={(e) => void handleSaveInfo(e)}
            className="flex min-h-0 w-full min-w-0 flex-1 flex-col gap-4 pb-3 md:pb-0 @2xl:flex-row"
          >
            <Tabs
              value={activeTab}
              onValueChange={(v) => setActiveTab(v as "info" | "io" | "config")}
              className="shrink-0 @2xl:hidden"
            >
              <TabsList className="w-full">
                <TabsTrigger value="info" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                  {t.system.controllers.infoTab}
                </TabsTrigger>
                <TabsTrigger value="io" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                  {t.system.controllers.ioTab}
                </TabsTrigger>
                <TabsTrigger value="config" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                  {t.system.controllers.configTab}
                </TabsTrigger>
              </TabsList>
            </Tabs>

            <div
              className={
                activeTab === "info"
                  ? "flex min-h-0 min-w-0 flex-1 flex-col @2xl:h-full @2xl:w-80 @2xl:flex-none"
                  : "hidden min-h-0 min-w-0 flex-col @2xl:flex @2xl:h-full @2xl:w-80 @2xl:flex-none"
              }
            >
              <Card size="sm" className="flex max-h-full min-h-0 flex-col">
                <CardHeader className="shrink-0">
                  <CardTitle>{t.system.controllers.infoTab}</CardTitle>
                </CardHeader>
                <CardContent className="min-h-0 flex-1 overflow-y-auto overscroll-y-contain py-1">
                  <div className="flex flex-col gap-4">
                    <FieldGroup>
                      <Field>
                        <FormFieldLabel required>{t.system.pairing.name}</FormFieldLabel>
                        <Input
                          value={name}
                          onChange={(e) => setName(e.target.value)}
                          required
                        />
                      </Field>

                      <Field>
                        <div className="flex items-center justify-between gap-3">
                          <FieldLabel>{t.operations.manage.enabled}</FieldLabel>
                          <Switch
                            checked={isEnabled}
                            onCheckedChange={setIsEnabled}
                            aria-label={t.operations.manage.enabled}
                          />
                        </div>
                      </Field>

                      <Field>
                        <div className="flex items-center justify-between gap-3">
                          <div className="flex flex-col gap-0.5">
                            <FieldLabel>{t.system.controllers.simulationMode}</FieldLabel>
                            <p className="text-xs text-muted-foreground">
                              {t.system.controllers.simulationModeHint}
                            </p>
                          </div>
                          <Switch
                            checked={simulationMode}
                            onCheckedChange={setSimulationMode}
                            disabled={!canManage}
                            aria-label={t.system.controllers.simulationMode}
                          />
                        </div>
                      </Field>

                      <Field>
                        <FieldLabel>{t.system.pairing.zone}</FieldLabel>
                        <AsyncCombobox
                          value={selectedZoneItem}
                          onChange={(z) => {
                            setSelectedZoneItem(z)
                            setZoneId(z?.id ?? "")
                          }}
                          fetchPage={(q, cursor, signal) => listZoneOptions(q, cursor, undefined, signal)}
                          placeholder={t.system.pairing.noZone}
                          emptyText={t.operations.control.zoneEmpty}
                        />
                      </Field>

                      <Field>
                        <FieldLabel>{t.system.pairing.type}</FieldLabel>
                        <QuickTypeSelect
                          value={typeId}
                          onChange={setTypeId}
                          selectedItem={selectedTypeItem}
                          onSelectItem={setSelectedTypeItem}
                          fetchPage={(q, cursor, signal) => listControllerTypeOptions(q, cursor, undefined, signal)}
                          defaultLabel={t.system.pairing.noType}
                          onCreate={(typeName) => createControllerType(typeName)}
                        />
                      </Field>
                    </FieldGroup>

                    <Separator />

                    <ControllerTelemetryPanel
                      controller={controller}
                      edge={edge}
                      telemetry={telemetry}
                      networkMetrics={controllerId && !simulationMode && networkMetrics?.controller_id === controllerId ? networkMetrics : null}
                      online={online}
                      cpuText={cpuText}
                      ramText={ramText}
                      firmwareWaiting={firmwareWaiting}
                    />
                  </div>
                </CardContent>
              </Card>
            </div>

            <div
              className={
                activeTab !== "info"
                  ? "flex min-h-0 min-w-0 flex-1 flex-col @2xl:h-full"
                  : "hidden min-h-0 min-w-0 flex-1 flex-col @2xl:flex @2xl:h-full"
              }
            >
              <div className={desktopRightTab === "io" ? "flex min-h-0 flex-1 flex-col" : "hidden"}>
                <ControllerIOCard
                  controllerId={controller.id}
                  active={desktopRightTab === "io"}
                  simulationMode={Boolean(controller.simulation_mode && controller.is_enabled && controller.is_online)}
                  headerTabs={desktopRightTabs}
                />
              </div>

              {shouldMountConfig && (
                <div className={desktopRightTab === "config" ? "flex min-h-0 flex-1 flex-col" : "hidden"}>
                  <ControllerConfigCard
                    controllerId={controller.id}
                    active={desktopRightTab === "config"}
                    isOnline={controller.is_online && controller.is_enabled}
                    headerTabs={desktopRightTabs}
                  />
                </div>
              )}
            </div>
          </form>
        )}

        <ControllerDetailDialogs
          controller={controller}
          edge={edge}
          firmwareDialogOpen={firmwareDialogOpen}
          onFirmwareOpenChange={setFirmwareDialogOpen}
          onFirmwareDispatched={() => setFirmwareWaiting(true)}
          confirmAction={confirmAction}
          onCloseConfirm={() => setConfirmAction(null)}
          onConfirmAction={() => void handleConfirmAction()}
          confirmLoading={confirmLoading}
        />
      </div>
    </TooltipProvider>
  )
}
