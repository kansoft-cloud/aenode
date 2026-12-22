import * as React from "react"
import { ArrowLeft, Play, Square, Trash2 } from "lucide-react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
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
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormFieldLabel } from "@/shared/components/form-field"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { isAbortError } from "@/shared/lib/api-client"
import {
  createAutomation,
  deleteAutomation,
  getAutomation,
  getServerTime,
  listAllIOPoints,
  listAvailableScenes,
  searchAutomationDevices,
  stopAutomation,
  triggerAutomation,
  updateAutomation,
} from "./automations-api"
import { WorkflowTimeline } from "./components/workflow-timeline"
import { WorkflowTriggerSection } from "./components/workflow-trigger-section"
import { useAutomationLiveStates } from "./hooks/use-automation-live-states"
import type {
  AutomationDeviceOption,
  AutomationLiveState,
  AutomationTriggerItem,
  ConcurrencyMode,
  FlowStepItem,
  SceneItem,
  ServerTimeInfo,
  SimpleIOPoint,
} from "./types"

function serializeAutomationForm(data: {
  name: string
  is_enabled: boolean
  mode: ConcurrencyMode
  cooldown_sec: number
  triggers: AutomationTriggerItem[]
  steps: FlowStepItem[]
}): string {
  return JSON.stringify(data)
}

function isScheduleIncomplete(t: AutomationTriggerItem): boolean {
  const spec =
    t.schedule ??
    (t.value && typeof t.value === "object"
      ? (t.value as AutomationTriggerItem["schedule"])
      : undefined)
  if (!spec?.mode) return true
  if (spec.mode === "cron") return !spec.time
  if (spec.mode === "interval") return !spec.interval_sec || spec.interval_sec <= 0
  if (spec.mode === "once") return !spec.at
  return true
}

function hasIncompleteSteps(steps: FlowStepItem[], triggerIds: Set<string>): boolean {
  for (const s of steps) {
    if (!s.type) return true
    if (
      (s.type === "device_control" ||
        s.type === "iopoint_write" ||
        s.type === "run_scene" ||
        s.type === "stop_scene") &&
      !s.target_id
    ) {
      return true
    }
    if (s.type === "if") {
      if (!s.branches || s.branches.length === 0) return true
      for (const br of s.branches) {
        if (!br.conditions || br.conditions.length === 0) return true
        for (const c of br.conditions) {
          if (!c.type || ((c.type === "device" || c.type === "io_point") && !c.target_id)) {
            return true
          }
          if (c.type === "trigger" && (!c.target_id || !triggerIds.has(c.target_id))) {
            return true
          }
        }
        if (hasIncompleteSteps(br.steps, triggerIds)) return true
      }
      if (s.else_steps && hasIncompleteSteps(s.else_steps, triggerIds)) return true
    }
    if (s.type === "wait_for_condition") {
      if (!s.conditions || s.conditions.length === 0) return true
      for (const c of s.conditions) {
        if (!c.type || ((c.type === "device" || c.type === "io_point") && !c.target_id)) {
          return true
        }
      }
    }
  }
  return false
}

export function AutomationUpsertPage() {
  const { t, tError } = useI18n()
  const navigate = useNavigate()
  const { automationId } = useParams<{ automationId: string }>()
  const isEdit = Boolean(automationId)

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [triggerOpen, setTriggerOpen] = React.useState(false)
  const [ioPoints, setIoPoints] = React.useState<SimpleIOPoint[]>([])
  const [conditionDevices, setConditionDevices] = React.useState<AutomationDeviceOption[]>([])
  const [actionDevices, setActionDevices] = React.useState<AutomationDeviceOption[]>([])
  const [scenes, setScenes] = React.useState<SceneItem[]>([])

  const [name, setName] = React.useState("")
  const [isEnabled, setIsEnabled] = React.useState(true)
  const [mode, setMode] = React.useState<ConcurrencyMode>("single")
  const [cooldown, setCooldown] = React.useState("0")
  const [triggers, setTriggers] = React.useState<AutomationTriggerItem[]>([])
  const [steps, setSteps] = React.useState<FlowStepItem[]>([])
  const [serverTime, setServerTime] = React.useState<ServerTimeInfo | null>(null)
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)
  const [initialLiveState, setInitialLiveState] = React.useState<AutomationLiveState | null>(null)
  const [activeTab, setActiveTab] = React.useState<"info" | "flow">("info")

  React.useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      try {
        const [pts, condDevs, actDevs, availScenes, auto, srvTime] = await Promise.all([
          listAllIOPoints(controller.signal).catch((err) => {
            if (isAbortError(err)) throw err
            return []
          }),
          searchAutomationDevices("condition", "", undefined, undefined, controller.signal)
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          searchAutomationDevices("action", "", undefined, undefined, controller.signal)
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          listAvailableScenes({ automationId, signal: controller.signal })
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          isEdit && automationId
            ? getAutomation(automationId, controller.signal).catch((err) => {
                if (isAbortError(err)) throw err
                return null
              })
            : Promise.resolve(null),
          getServerTime(controller.signal).catch((err) => {
            if (isAbortError(err)) throw err
            return null
          }),
        ])
        if (controller.signal.aborted) return

        if (isEdit && !auto) {
          navigate("/automations", { replace: true })
          return
        }

        setIoPoints(pts)
        setConditionDevices(condDevs)
        setActionDevices(actDevs)
        setScenes(availScenes)
        setServerTime(srvTime)

        if (auto) {
          const cooldownStr = String(auto.cooldown_sec)
          const runMode: ConcurrencyMode = auto.mode === "restart" ? "restart" : "single"
          setName(auto.name)
          setIsEnabled(auto.is_enabled)
          setMode(runMode)
          setCooldown(cooldownStr)
          setTriggers(auto.triggers)
          setSteps(auto.steps)
          setInitialLiveState(auto.live_state ?? null)
          setInitialSnapshot(
            serializeAutomationForm({
              name: auto.name.trim(),
              is_enabled: auto.is_enabled,
              mode: runMode,
              cooldown_sec: Number(cooldownStr) || 0,
              triggers: auto.triggers,
              steps: auto.steps,
            })
          )
        } else {
          setName("")
          setIsEnabled(true)
          setMode("single")
          setCooldown("0")
          setTriggers([])
          setSteps([])
          setInitialLiveState(null)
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
  }, [automationId, isEdit, navigate])

  const currentSnapshot = React.useMemo(
    () =>
      serializeAutomationForm({
        name: name.trim(),
        is_enabled: isEnabled,
        mode,
        cooldown_sec: Number(cooldown) || 0,
        triggers,
        steps,
      }),
    [cooldown, isEnabled, mode, name, steps, triggers]
  )

  const triggerIds = React.useMemo(() => new Set(triggers.map((tr) => tr.id)), [triggers])
  const hasIncompleteTrigger = triggers.some(
    (tr) =>
      !tr.type ||
      ((tr.type === "device" || tr.type === "io_point") && !tr.target_id) ||
      (tr.type === "schedule" && isScheduleIncomplete(tr))
  )
  const isDirty = !isEdit || (initialSnapshot !== null && currentSnapshot !== initialSnapshot)
  const canSave =
    Boolean(name.trim()) &&
    triggers.length > 0 &&
    !hasIncompleteTrigger &&
    !hasIncompleteSteps(steps, triggerIds) &&
    isDirty

  const { getAutomationLive } = useAutomationLiveStates(isEdit ? automationId : undefined)
  const resolvedLive =
    isEdit && automationId ? getAutomationLive(automationId, initialLiveState) : null
  const showLive = isEdit && !isDirty && isEnabled
  const isRunning = Boolean(showLive && resolvedLive?.liveState?.status === "running")

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!canSave) return
    setSaving(true)
    try {
      const payload = {
        name: name.trim(),
        is_enabled: isEnabled,
        mode,
        cooldown_sec: Number(cooldown) || 0,
        triggers,
        steps,
      }
      if (isEdit && automationId) {
        const updated = await updateAutomation(automationId, payload)
        setInitialLiveState(updated.live_state ?? null)
        setInitialSnapshot(currentSnapshot)
      } else {
        await createAutomation(payload)
        navigate("/automations")
      }
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const handleStop = async () => {
    if (!automationId) return
    try {
      await stopAutomation(automationId)
      toast.success(t.automations.workflows.stopSuccess.replace("{{name}}", name))
    } catch (err) {
      toast.error(tError(err))
    }
  }

  return (
    <div className="@container flex h-[calc(100dvh-10.5rem)] w-full flex-col gap-4 md:h-[calc(100dvh-6.5rem)]">
      <div className="flex shrink-0 items-center justify-between gap-2">
        <div className="flex min-w-0 items-center gap-2">
          <Button
            type="button"
            variant="secondary"
            size="icon"
            aria-label={t.common.prev}
            onClick={() => navigate("/automations")}
          >
            <ArrowLeft />
          </Button>
          <h1 className="truncate text-xl font-bold tracking-tight">
            {isEdit ? t.automations.workflows.edit : t.automations.workflows.add}
          </h1>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          {isEdit && isRunning && (
            <Button type="button" variant="destructive" onClick={() => void handleStop()}>
              <Square data-icon="inline-start" />
              <span>{t.automations.workflows.stop}</span>
            </Button>
          )}
          {isEdit && !isRunning && isEnabled && !isDirty && (
            <Button type="button" variant="outline" onClick={() => setTriggerOpen(true)}>
              <Play data-icon="inline-start" />
              <span>{t.automations.rules.trigger}</span>
            </Button>
          )}
          {isEdit && (
            <Button
              type="button"
              variant="destructive"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 data-icon="inline-start" />
              <span className="hidden sm:inline">{t.common.delete}</span>
            </Button>
          )}
          <Button
            type="submit"
            form="automation-upsert-form"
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
          id="automation-upsert-form"
          onSubmit={(e) => void handleSave(e)}
          className="flex min-h-0 w-full min-w-0 flex-1 flex-col gap-4 @2xl:flex-row"
        >
          <Tabs
            value={activeTab}
            onValueChange={(v) => setActiveTab(v as "info" | "flow")}
            className="shrink-0 @2xl:hidden"
          >
            <TabsList className="w-full">
              <TabsTrigger value="info" className="min-w-0 flex-1 truncate px-2 text-xs sm:text-sm">
                {t.automations.rules.generalInfo}
              </TabsTrigger>
              <TabsTrigger value="flow" className="min-w-0 flex-1 truncate px-2 text-xs sm:text-sm">
                {t.automations.workflows.steps}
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
                <CardTitle>{t.automations.rules.generalInfo}</CardTitle>
              </CardHeader>
              <CardContent className="min-h-0 flex-1 overflow-y-auto py-1">
                <FieldGroup>
                  <Field>
                    <FormFieldLabel required>{t.automations.workflows.name}</FormFieldLabel>
                    <Input
                      value={name}
                      onChange={(e) => setName(e.target.value)}
                      required
                    />
                  </Field>

                  <Field>
                    <div className="flex items-center justify-between gap-3">
                      <FieldLabel>{t.automations.rules.enabled}</FieldLabel>
                      <Switch
                        checked={isEnabled}
                        onCheckedChange={setIsEnabled}
                        aria-label={t.automations.rules.enabled}
                      />
                    </div>
                  </Field>

                  <Field>
                    <FieldLabel>{t.automations.workflows.mode}</FieldLabel>
                    <Select
                      value={mode}
                      onValueChange={(v) => setMode(v as ConcurrencyMode)}
                    >
                      <SelectTrigger className="w-full">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectGroup>
                          <SelectItem value="single">
                            {t.automations.workflows.modeSingle}
                          </SelectItem>
                          <SelectItem value="restart">
                            {t.automations.workflows.modeRestart}
                          </SelectItem>
                        </SelectGroup>
                      </SelectContent>
                    </Select>
                  </Field>

                  <Field>
                    <FieldLabel>{t.automations.rules.cooldown}</FieldLabel>
                    <Input
                      type="number"
                      min={0}
                      value={cooldown}
                      onChange={(e) => setCooldown(e.target.value)}
                      className="w-36"
                    />
                  </Field>
                </FieldGroup>
              </CardContent>
            </Card>
          </div>

          <div
            className={
              activeTab === "info"
                ? "hidden min-h-0 min-w-0 flex-1 flex-col overflow-y-auto p-0.5 pr-1 @2xl:flex @2xl:h-full"
                : "flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto p-0.5 pr-1 @2xl:h-full"
            }
          >
            <div className="flex flex-col gap-3 pb-6">
              <WorkflowTriggerSection
                triggers={triggers}
                serverTime={serverTime}
                ioPoints={ioPoints}
                devices={conditionDevices}
                onChange={setTriggers}
              />

              <WorkflowTimeline
                steps={steps}
                depth={0}
                automationId={automationId}
                triggers={triggers}
                ioPoints={ioPoints}
                devices={actionDevices}
                scenes={scenes}
                activeStepId={showLive ? resolvedLive?.liveState?.active_step_id : undefined}
                remainingSec={showLive ? resolvedLive?.liveState?.remaining_sec : undefined}
                stepStates={showLive ? resolvedLive?.liveState?.step_states : undefined}
                onChange={setSteps}
              />
            </div>
          </div>
        </form>
      )}

      <ConfirmSheet
        open={triggerOpen}
        onClose={() => setTriggerOpen(false)}
        onConfirm={() => {
          if (!automationId) return
          setTriggerOpen(false)
          void triggerAutomation(automationId)
            .then(() => {
              toast.success(
                t.automations.workflows.triggerSuccess.replace("{{name}}", name)
              )
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        variant="default"
        title={t.automations.workflows.triggerConfirmTitle}
        description={t.automations.workflows.triggerConfirmDesc.replace("{{name}}", name)}
        confirmLabel={t.automations.rules.trigger}
      />

      <ConfirmSheet
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onConfirm={() => {
          if (!automationId) return
          void deleteAutomation(automationId)
            .then(() => {
              setDeleteOpen(false)
              navigate("/automations")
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
