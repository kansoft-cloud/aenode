import * as React from "react"
import { ArrowLeft, Trash2 } from "lucide-react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { QuickTypeSelect } from "@/shared/components/quick-type-select"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { isAbortError } from "@/shared/lib/api-client"
import { AttachIOSheet } from "./components/attach-io-sheet"
import { DeviceAttachedIOCard } from "./components/device-attached-io-card"
import {
  attachIOPoints,
  createDevice,
  createDeviceType,
  deleteDevice,
  detachIOPoint,
  getDevice,
  listDeviceTypes,
  listDeviceZoneOptions,
  updateDevice,
} from "./operations-api"
import type { AvailableIOPoint, DeviceItem, RefItem } from "./types"

const NONE_VALUE = "__none__"

function serializeDeviceForm(data: {
  name: string
  zone_id: string
  type_id: string
  is_enabled: boolean
  primary_command_io_point_id: string
  primary_feedback_io_point_id: string
  pending_attach_ids: string[]
}): string {
  return JSON.stringify(data)
}

export function DeviceUpsertPage() {
  const { t, tError } = useI18n()
  const navigate = useNavigate()
  const { deviceId } = useParams<{ deviceId: string }>()
  const isEdit = Boolean(deviceId)

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [detachTargetId, setDetachTargetId] = React.useState<string | null>(null)
  const [attachOpen, setAttachOpen] = React.useState(false)
  const [activeTab, setActiveTab] = React.useState<"info" | "io">("info")

  const [device, setDevice] = React.useState<DeviceItem | null>(null)
  const [selectedZoneItem, setSelectedZoneItem] = React.useState<RefItem | null>(null)
  const [selectedTypeItem, setSelectedTypeItem] = React.useState<RefItem | null>(null)

  const [name, setName] = React.useState("")
  const [isEnabled, setIsEnabled] = React.useState(true)
  const [zoneId, setZoneId] = React.useState("")
  const [typeId, setTypeId] = React.useState("")
  const [cmdId, setCmdId] = React.useState("")
  const [fbId, setFbId] = React.useState("")
  const [pendingAttachPoints, setPendingAttachPoints] = React.useState<AvailableIOPoint[]>([])
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)

  React.useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      try {
        const full =
          isEdit && deviceId
            ? await getDevice(deviceId, controller.signal).catch((err) => {
                if (isAbortError(err)) throw err
                return null
              })
            : null
        if (controller.signal.aborted) return

        if (isEdit && !full) {
          navigate("/devices", { replace: true })
          return
        }

        setDevice(full)

        if (full) {
          const z = full.zone_id ?? ""
          const tp = full.type_id ?? ""
          const c = full.primary_command_io_point_id ?? ""
          const f = full.primary_feedback_io_point_id ?? ""
          setName(full.name)
          setIsEnabled(full.is_enabled)
          setZoneId(z)
          setSelectedZoneItem(full.zone ?? null)
          setTypeId(tp)
          setSelectedTypeItem(full.type ?? null)
          setCmdId(c)
          setFbId(f)
          setPendingAttachPoints([])
          setInitialSnapshot(
            serializeDeviceForm({
              name: full.name.trim(),
              zone_id: z,
              type_id: tp,
              is_enabled: full.is_enabled,
              primary_command_io_point_id: c,
              primary_feedback_io_point_id: f,
              pending_attach_ids: [],
            })
          )
        } else {
          setName("")
          setIsEnabled(true)
          setZoneId("")
          setSelectedZoneItem(null)
          setTypeId("")
          setSelectedTypeItem(null)
          setCmdId("")
          setFbId("")
          setPendingAttachPoints([])
          setInitialSnapshot(null)
        }
      } catch (err) {
        if (isAbortError(err) || controller.signal.aborted) return
      } finally {
        if (!controller.signal.aborted) setLoading(false)
      }
    }
    void load()
    return () => {
      controller.abort()
    }
  }, [deviceId, isEdit, navigate])

  const pendingIds = React.useMemo(
    () => pendingAttachPoints.map((p) => p.id).sort(),
    [pendingAttachPoints]
  )

  const currentSnapshot = React.useMemo(
    () =>
      serializeDeviceForm({
        name: name.trim(),
        zone_id: zoneId,
        type_id: typeId,
        is_enabled: isEnabled,
        primary_command_io_point_id: cmdId,
        primary_feedback_io_point_id: fbId,
        pending_attach_ids: pendingIds,
      }),
    [cmdId, fbId, isEnabled, name, pendingIds, typeId, zoneId]
  )
  const isDirty = !isEdit || (initialSnapshot !== null && currentSnapshot !== initialSnapshot)
  const canSave = Boolean(name.trim()) && isDirty

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!canSave) return
    setSaving(true)
    try {
      if (isEdit && deviceId) {
        const updated = await updateDevice(deviceId, {
          name: name.trim(),
          is_enabled: isEnabled,
          zone_id: zoneId || null,
          clear_zone: !zoneId,
          type_id: typeId || null,
          clear_type: !typeId,
          primary_command_io_point_id: cmdId || null,
          clear_primary_command: !cmdId,
          primary_feedback_io_point_id: fbId || null,
          clear_primary_feedback: !fbId,
        })
        const full = await getDevice(updated.id)
        setDevice(full)
        setName(full.name)
        setIsEnabled(full.is_enabled)
        setZoneId(full.zone_id ?? "")
        setTypeId(full.type_id ?? "")
        setCmdId(full.primary_command_io_point_id ?? "")
        setFbId(full.primary_feedback_io_point_id ?? "")
        setInitialSnapshot(
          serializeDeviceForm({
            name: full.name.trim(),
            zone_id: full.zone_id ?? "",
            type_id: full.type_id ?? "",
            is_enabled: full.is_enabled,
            primary_command_io_point_id: full.primary_command_io_point_id ?? "",
            primary_feedback_io_point_id: full.primary_feedback_io_point_id ?? "",
            pending_attach_ids: [],
          })
        )
      } else {
        const created = await createDevice({
          name: name.trim(),
          zone_id: zoneId || undefined,
          type_id: typeId || undefined,
          is_enabled: isEnabled,
        })
        if (pendingIds.length > 0) {
          await attachIOPoints(created.id, pendingIds)
        }
        navigate("/devices")
      }
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const handleDetachIO = async (pointId: string) => {
    if (!isEdit || !deviceId) {
      setPendingAttachPoints((prev) => prev.filter((p) => p.id !== pointId))
      return
    }
    await detachIOPoint(deviceId, pointId)
    const full = await getDevice(deviceId)
    setDevice(full)
    if (cmdId === pointId) setCmdId("")
    if (fbId === pointId) setFbId("")
  }

  const handleConfirmAttach = async (picked: AvailableIOPoint[]) => {
    if (isEdit && deviceId) {
      await attachIOPoints(deviceId, picked.map((p) => p.id))
      const full = await getDevice(deviceId)
      setDevice(full)
    } else {
      setPendingAttachPoints((prev) => {
        const existing = new Set(prev.map((p) => p.id))
        return [...prev, ...picked.filter((p) => !existing.has(p.id))]
      })
    }
    setAttachOpen(false)
  }

  const attachedIO = device?.io_points ?? []
  const displayedIO = isEdit ? attachedIO : pendingAttachPoints

  return (
    <div className="@container flex h-[calc(100dvh-10.5rem)] w-full flex-col gap-4 md:h-[calc(100dvh-6.5rem)]">
      <div className="flex shrink-0 items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <Button
            type="button"
            variant="secondary"
            size="icon"
            aria-label={t.common.prev}
            onClick={() => navigate("/devices")}
          >
            <ArrowLeft />
          </Button>
          <h1 className="truncate text-xl font-bold tracking-tight">
            {isEdit ? t.operations.manage.editDevice : t.operations.manage.addDevice}
          </h1>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          {isEdit && (
            <Button
              type="button"
              size="sm"
              variant="destructive"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.common.delete}</span>
            </Button>
          )}
          <Button
            type="submit"
            form="device-upsert-form"
            disabled={loading || saving || !canSave}
          >
            {saving && <Spinner data-icon="inline-start" />}
            <span>{isEdit ? t.common.save : t.common.create}</span>
          </Button>
        </div>
      </div>

      {loading ? (
        <FormDetailSkeleton />
      ) : (
        <form
          id="device-upsert-form"
          onSubmit={(e) => void handleSave(e)}
          className="flex min-h-0 w-full min-w-0 flex-1 flex-col gap-4 @2xl:flex-row"
        >
          <Tabs
            value={activeTab}
            onValueChange={(v) => setActiveTab(v as "info" | "io")}
            className="shrink-0 @2xl:hidden"
          >
            <TabsList className="w-full">
              <TabsTrigger value="info" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                {t.operations.manage.generalInfo}
              </TabsTrigger>
              <TabsTrigger value="io" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                {t.operations.manage.ioTab}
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
                <CardTitle>{t.operations.manage.generalInfo}</CardTitle>
              </CardHeader>
              <CardContent className="min-h-0 flex-1 overflow-y-auto py-1">
                <FieldGroup>
                  <Field>
                    <FormFieldLabel required>{t.operations.manage.deviceName}</FormFieldLabel>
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
                    <FieldLabel>{t.operations.manage.zones}</FieldLabel>
                    <AsyncCombobox
                      value={selectedZoneItem}
                      onChange={(z) => {
                        setSelectedZoneItem(z)
                        setZoneId(z?.id ?? "")
                      }}
                      fetchPage={(q, cursor) => listDeviceZoneOptions(q, cursor)}
                      placeholder={t.operations.manage.noZone}
                      emptyText={t.operations.control.zoneEmpty}
                    />
                  </Field>

                  <Field>
                    <FieldLabel>{t.operations.manage.deviceType}</FieldLabel>
                    <QuickTypeSelect
                      value={typeId}
                      onChange={setTypeId}
                      selectedItem={selectedTypeItem}
                      onSelectItem={setSelectedTypeItem}
                      fetchPage={(q, cursor) => listDeviceTypes(q, cursor)}
                      defaultLabel={t.operations.manage.noType}
                      onCreate={(typeName) => createDeviceType(typeName)}
                    />
                  </Field>
                </FieldGroup>
              </CardContent>
            </Card>
          </div>

          <div
            className={
              activeTab === "io"
                ? "@container flex min-h-0 min-w-0 flex-1 flex-col gap-4 @2xl:h-full"
                : "@container hidden min-h-0 min-w-0 flex-1 flex-col gap-4 @2xl:flex @2xl:h-full"
            }
          >
            {isEdit && (
              <Card size="sm" className="shrink-0">
                <CardHeader>
                  <CardTitle>{t.operations.manage.primaryIO}</CardTitle>
                </CardHeader>
                <CardContent className="py-1">
                  <div className="grid gap-3 @md:grid-cols-2">
                    <Field>
                      <FieldLabel>{t.operations.manage.primaryControl}</FieldLabel>
                      <Select
                        value={cmdId || NONE_VALUE}
                        onValueChange={(v) => setCmdId(v === NONE_VALUE ? "" : v)}
                      >
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            <SelectItem value={NONE_VALUE}>{t.operations.manage.none}</SelectItem>
                            {attachedIO.map((p) => (
                              <SelectItem key={p.id} value={p.id}>
                                {p.name} ({p.code})
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    </Field>

                    <Field>
                      <FieldLabel>{t.operations.manage.primaryState}</FieldLabel>
                      <Select
                        value={fbId || NONE_VALUE}
                        onValueChange={(v) => setFbId(v === NONE_VALUE ? "" : v)}
                      >
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                        <SelectContent>
                          <SelectGroup>
                            <SelectItem value={NONE_VALUE}>{t.operations.manage.none}</SelectItem>
                            {attachedIO.map((p) => (
                              <SelectItem key={p.id} value={p.id}>
                                {p.name} ({p.code})
                              </SelectItem>
                            ))}
                          </SelectGroup>
                        </SelectContent>
                      </Select>
                    </Field>
                  </div>
                </CardContent>
              </Card>
            )}

            <DeviceAttachedIOCard
              displayedIO={displayedIO}
              isEdit={isEdit}
              cmdId={cmdId}
              fbId={fbId}
              onAttachClick={() => setAttachOpen(true)}
              onDetachClick={(id) => setDetachTargetId(id)}
            />
          </div>
        </form>
      )}

      <AttachIOSheet
        open={attachOpen}
        onClose={() => setAttachOpen(false)}
        deviceId={deviceId}
        excludedIds={isEdit ? [] : pendingIds}
        onConfirm={handleConfirmAttach}
      />

      <ConfirmSheet
        open={detachTargetId !== null}
        onClose={() => setDetachTargetId(null)}
        onConfirm={() => {
          if (!detachTargetId) return
          const targetId = detachTargetId
          setDetachTargetId(null)
          void handleDetachIO(targetId)
        }}
        title={t.common.delete}
        description={t.operations.manage.detachIOConfirm}
      />

      <ConfirmSheet
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onConfirm={() => {
          if (!deviceId) return
          void deleteDevice(deviceId).then(() => {
            setDeleteOpen(false)
            navigate("/devices")
          })
        }}
        title={t.common.delete}
        description={t.operations.manage.deleteDeviceConfirm}
      />
    </div>
  )
}
