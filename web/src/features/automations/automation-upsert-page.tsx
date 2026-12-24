import * as React from "react"
import { ArrowLeft, Trash2 } from "lucide-react"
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
import { useI18n } from "@/i18n"
import { cn } from "@/lib/utils"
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
import { AutomationRunCard } from "./components/automation-run-card"
import { WorkflowTimeline } from "./components/workflow-timeline"
import { WorkflowTriggerSection } from "./components/workflow-trigger-section"
import { useAutomationLiveStates } from "./hooks/use-automation-live-states"
import {
  findFirstAutomationError,
  type ValidationFocus,
} from "./lib/workflow-helpers"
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

export function AutomationUpsertPage() {
  const { t, tError } = useI18n()
  const navigate = useNavigate()
  const { automationId } = useParams<{ automationId: string }>()
  const isEdit = Boolean(automationId)

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [triggerOpen, setTriggerOpen] = React.useState(false)
  const [stopOpen, setStopOpen] = React.useState(false)
  const [saveAndRunOpen, setSaveAndRunOpen] = React.useState(false)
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
  const [validationFocus, setValidationFocus] = React.useState<ValidationFocus | null>(null)
  const [highlightedTargetKey, setHighlightedTargetKey] = React.useState<string | null>(null)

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

  const isDirty = !isEdit || (initialSnapshot !== null && currentSnapshot !== initialSnapshot)

  React.useEffect(() => {
    if (!validationFocus) return
    let raf1 = 0
    let raf2 = 0
    raf1 = requestAnimationFrame(() => {
      raf2 = requestAnimationFrame(() => {
        const el = document.querySelector<HTMLElement>(
          `[data-validation-id="${CSS.escape(validationFocus.targetKey)}"]`
        )
        if (el) {
          el.scrollIntoView({ behavior: "smooth", block: "center" })
          if (el instanceof HTMLInputElement) {
            el.focus({ preventScroll: true })
          }
        }
      })
    })
    const timer = window.setTimeout(() => {
      setHighlightedTargetKey((prev) =>
        prev === validationFocus.targetKey ? null : prev
      )
    }, 2500)
    return () => {
      cancelAnimationFrame(raf1)
      cancelAnimationFrame(raf2)
      window.clearTimeout(timer)
    }
  }, [validationFocus])

  const { getAutomationLive } = useAutomationLiveStates(isEdit ? automationId : undefined)
  const resolvedLive =
    isEdit && automationId ? getAutomationLive(automationId, initialLiveState) : null
  const showLive = isEdit && !isDirty && isEnabled

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!isDirty) return
    const firstError = findFirstAutomationError({ name, triggers, steps, t })
    if (firstError) {
      toast.error(firstError.message)
      setHighlightedTargetKey(firstError.targetKey)
      setValidationFocus({
        targetKey: firstError.targetKey,
        expandIfIds: firstError.expandIfIds,
        nonce: Date.now(),
      })
      return
    }
    setHighlightedTargetKey(null)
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
    <div data-page-fixed className="@container flex min-h-0 w-full flex-1 flex-col gap-4">
      <div className="flex shrink-0 flex-col gap-2 @xl:flex-row @xl:items-center @xl:justify-between">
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

        <div className="flex shrink-0 flex-wrap items-center gap-2">
          {isEdit && (
            <Button
              type="button"
              variant="destructive"
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.common.delete}</span>
            </Button>
          )}
          <Button
            type="submit"
            form="automation-upsert-form"
            disabled={loading || saving || !isDirty}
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
          noValidate
          onSubmit={(e) => void handleSave(e)}
          className="flex min-h-0 w-full min-w-0 flex-1 flex-col gap-3 overflow-y-auto p-0.5 @2xl:flex-row @2xl:gap-4 @2xl:overflow-visible @2xl:p-0"
        >
          <div className="flex shrink-0 flex-col gap-3 @2xl:h-full @2xl:min-h-0 @2xl:w-72 @2xl:flex-none">
            <Card size="sm" className="order-2 flex flex-col @2xl:order-1 @2xl:max-h-full @2xl:min-h-0">
              <CardHeader className="shrink-0">
                <CardTitle className="text-sm">{t.automations.rules.generalInfo}</CardTitle>
              </CardHeader>
              <CardContent className="@2xl:min-h-0 @2xl:flex-1 @2xl:overflow-y-auto">
                <FieldGroup>
                  <Field>
                    <FormFieldLabel required>{t.automations.workflows.name}</FormFieldLabel>
                    <Input
                      data-validation-id="automation-name"
                      value={name}
                      onChange={(e) => setName(e.target.value)}
                      className={cn(
                        highlightedTargetKey === "automation-name" &&
                          "border-destructive ring-2 ring-destructive/50"
                      )}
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

            {isEdit && (
              <AutomationRunCard
                className="order-1 @2xl:order-2"
                isEnabled={isEnabled}
                totalSteps={steps.length}
                liveState={showLive ? resolvedLive?.liveState : null}
                flashStatus={showLive ? resolvedLive?.flashStatus : null}
                onTrigger={() => {
                  if (isDirty) {
                    const firstError = findFirstAutomationError({ name, triggers, steps, t })
                    if (firstError) {
                      toast.error(firstError.message)
                      setHighlightedTargetKey(firstError.targetKey)
                      setValidationFocus({
                        targetKey: firstError.targetKey,
                        expandIfIds: firstError.expandIfIds,
                        nonce: Date.now(),
                      })
                      return
                    }
                    setHighlightedTargetKey(null)
                    setSaveAndRunOpen(true)
                    return
                  }
                  setTriggerOpen(true)
                }}
                onStop={() => setStopOpen(true)}
              />
            )}
          </div>

          <div className="flex min-w-0 flex-col @2xl:-m-0.5 @2xl:h-full @2xl:min-h-0 @2xl:flex-1 @2xl:overflow-y-auto @2xl:p-0.5 @2xl:pr-1">
            <div className="flex flex-col gap-3 pb-6">
              <WorkflowTriggerSection
                triggers={triggers}
                serverTime={serverTime}
                ioPoints={ioPoints}
                devices={conditionDevices}
                highlightedTargetKey={highlightedTargetKey}
                onChange={setTriggers}
              />

              <WorkflowTimeline
                steps={steps}
                depth={0}
                automationId={automationId}
                triggers={triggers}
                ioPoints={ioPoints}
                devices={actionDevices}
                conditionDevices={conditionDevices}
                scenes={scenes}
                activeStepId={showLive ? resolvedLive?.liveState?.active_step_id : undefined}
                remainingSec={showLive ? resolvedLive?.liveState?.remaining_sec : undefined}
                stepStates={showLive ? resolvedLive?.liveState?.step_states : undefined}
                validationFocus={validationFocus}
                highlightedTargetKey={highlightedTargetKey}
                onChange={setSteps}
              />
            </div>
          </div>
        </form>
      )}

      <ConfirmSheet
        open={saveAndRunOpen}
        onClose={() => setSaveAndRunOpen(false)}
        onConfirm={() => {
          if (!automationId) return
          setSaveAndRunOpen(false)
          setSaving(true)
          const payload = {
            name: name.trim(),
            is_enabled: isEnabled,
            mode,
            cooldown_sec: Number(cooldown) || 0,
            triggers,
            steps,
          }
          void updateAutomation(automationId, payload)
            .then(async (updated) => {
              setInitialLiveState(updated.live_state ?? null)
              setInitialSnapshot(currentSnapshot)
              await triggerAutomation(automationId)
              toast.success(
                t.automations.workflows.triggerSuccess.replace("{{name}}", name.trim())
              )
            })
            .catch((err) => toast.error(tError(err)))
            .finally(() => setSaving(false))
        }}
        variant="default"
        title={t.automations.scenes.saveAndRunTitle}
        description={t.automations.scenes.saveAndRunDesc}
        confirmLabel={t.automations.scenes.saveAndRunConfirm}
      />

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
        open={stopOpen}
        onClose={() => setStopOpen(false)}
        onConfirm={() => {
          setStopOpen(false)
          void handleStop()
        }}
        title={t.automations.workflows.stopConfirmTitle}
        description={t.automations.workflows.stopConfirmDesc.replace(
          "{{name}}",
          name.trim()
        )}
        confirmLabel={t.automations.workflows.stop}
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
