import * as React from "react"
import { ArrowLeft, Trash2 } from "lucide-react"
import { useLocation, useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { isAbortError } from "@/shared/lib/api-client"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  createScene,
  deleteScene,
  getScene,
  listAllIOPoints,
  listAvailableScenes,
  pauseScene,
  resetScene,
  resumeScene,
  searchAutomationDevices,
  skipSceneStep,
  stopScene,
  triggerScene,
  updateScene,
} from "./automations-api"
import { RuleActionsCard } from "./components/rule-step-cards"
import { SceneRunBanner } from "./components/scene-run-banner"
import {
  applySceneStatusEvent,
  type SceneStatusEventPayload,
} from "./lib/scene-status"
import type { ActionItem, AutomationDeviceOption, SceneItem, SimpleIOPoint } from "./types"

function serializeSceneForm(data: {
  name: string
  resume_on_reboot: boolean
  resume_delay_sec: number
  actions: ActionItem[]
}): string {
  return JSON.stringify(data)
}

export function SceneUpsertPage() {
  const { t, tError } = useI18n()
  const navigate = useNavigate()
  const { sceneId } = useParams<{ sceneId: string }>()
  const location = useLocation()
  const navState = location.state as { from?: string } | null
  const backTo = navState?.from || "/scenes"
  const isEdit = Boolean(sceneId)

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [triggerOpen, setTriggerOpen] = React.useState(false)
  const [stopOpen, setStopOpen] = React.useState(false)
  const [saveAndRunOpen, setSaveAndRunOpen] = React.useState(false)
  const [skipOpen, setSkipOpen] = React.useState(false)
  const [resetting, setResetting] = React.useState(false)
  const [hideRunOverlay, setHideRunOverlay] = React.useState(false)
  const [ioPoints, setIoPoints] = React.useState<SimpleIOPoint[]>([])
  const [actionDevices, setActionDevices] = React.useState<AutomationDeviceOption[]>([])
  const [availScenes, setAvailScenes] = React.useState<SceneItem[]>([])
  const [sceneMeta, setSceneMeta] = React.useState<SceneItem | null>(null)

  const [name, setName] = React.useState("")
  const [resumeOnReboot, setResumeOnReboot] = React.useState(false)
  const [resumeDelaySec, setResumeDelaySec] = React.useState("0")
  const [actions, setActions] = React.useState<ActionItem[]>([])
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)

  const refreshSceneMeta = React.useCallback(async () => {
    if (!sceneId) return
    const found = await getScene(sceneId).catch(() => null)
    if (found) setSceneMeta(found)
  }, [sceneId])

  useWsTopic(
    "scene.status",
    React.useCallback(
      (msg: WsMessage) => {
        if (!isEdit || !sceneId || (msg.type !== "event" && msg.type !== "snapshot")) return
        const payload = msg.payload as SceneStatusEventPayload | null | undefined
        if (!payload?.scene_id || payload.scene_id !== sceneId) return
        if (payload.status === "started" || payload.status === "step") {
          setHideRunOverlay(false)
        }
        setSceneMeta((prev) => (prev ? applySceneStatusEvent(prev, payload) : prev))
      },
      [isEdit, sceneId]
    )
  )

  React.useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      try {
        const [pts, actDevs, avail, scene] = await Promise.all([
          listAllIOPoints(controller.signal).catch((err) => {
            if (isAbortError(err)) throw err
            return []
          }),
          searchAutomationDevices("action", "", undefined, undefined, controller.signal)
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          listAvailableScenes({ sceneId, signal: controller.signal })
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          isEdit && sceneId
            ? getScene(sceneId, controller.signal).catch((err) => {
                if (isAbortError(err)) throw err
                return null
              })
            : Promise.resolve(null),
        ])
        if (controller.signal.aborted) return

        if (isEdit && !scene) {
          navigate(backTo, { replace: true })
          return
        }

        setIoPoints(pts)
        setActionDevices(actDevs)
        setAvailScenes(avail)
        setSceneMeta(scene)
        setHideRunOverlay(false)

        if (scene) {
          const delayStr = String(scene.resume_delay_sec ?? 0)
          setName(scene.name)
          setResumeOnReboot(Boolean(scene.resume_on_reboot))
          setResumeDelaySec(delayStr)
          setActions(scene.actions)
          setInitialSnapshot(
            serializeSceneForm({
              name: scene.name.trim(),
              resume_on_reboot: Boolean(scene.resume_on_reboot),
              resume_delay_sec: Number(delayStr) || 0,
              actions: scene.actions,
            })
          )
        } else {
          setName("")
          setResumeOnReboot(false)
          setResumeDelaySec("0")
          setActions([])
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
  }, [backTo, isEdit, navigate, sceneId])

  const currentSnapshot = React.useMemo(
    () =>
      serializeSceneForm({
        name: name.trim(),
        resume_on_reboot: resumeOnReboot,
        resume_delay_sec: Number(resumeDelaySec) || 0,
        actions,
      }),
    [actions, name, resumeDelaySec, resumeOnReboot]
  )
  const hasIncompleteAction = actions.some(
    (a) =>
      !a.type ||
      ((a.type === "device_control" || a.type === "iopoint_write" || a.type === "run_scene") &&
        !a.target_id)
  )
  const isDirty = !isEdit || (initialSnapshot !== null && currentSnapshot !== initialSnapshot)
  const isSceneActive = Boolean(sceneMeta && (sceneMeta.is_running || sceneMeta.is_paused))
  const canSave = Boolean(name.trim()) && actions.length > 0 && !hasIncompleteAction && isDirty && !isSceneActive
  const canRun = isEdit && !isSceneActive && Boolean(name.trim()) && actions.length > 0 && !hasIncompleteAction

  const handleActionsChange: React.Dispatch<React.SetStateAction<ActionItem[]>> = React.useCallback(
    (updater) => {
      setHideRunOverlay(true)
      setActions(updater)
    },
    []
  )

  const visibleLastRun = !hideRunOverlay ? sceneMeta?.last_run : null
  const visibleStepStates =
    isSceneActive || !hideRunOverlay ? sceneMeta?.last_run?.steps : undefined

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!canSave) return
    setSaving(true)
    try {
      const payload = {
        name: name.trim(),
        actions,
        resume_on_reboot: resumeOnReboot,
        resume_delay_sec: resumeOnReboot ? Math.max(0, Number(resumeDelaySec) || 0) : 0,
      }
      if (isEdit && sceneId) {
        const updated = await updateScene(sceneId, payload)
        setSceneMeta(updated)
        setInitialSnapshot(currentSnapshot)
        setHideRunOverlay(true)
      } else {
        await createScene(payload)
        navigate(backTo)
      }
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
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
            onClick={() => navigate(backTo)}
          >
            <ArrowLeft />
          </Button>
          <h1 className="truncate text-xl font-bold tracking-tight">
            {isEdit ? t.automations.scenes.edit : t.automations.scenes.add}
          </h1>
        </div>

        <div className="flex shrink-0 flex-wrap items-center gap-2">
          {isEdit && (
            <Button
              type="button"
              variant="destructive"
              disabled={isSceneActive}
              onClick={() => setDeleteOpen(true)}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.common.delete}</span>
            </Button>
          )}
          <Button
            type="submit"
            form="scene-upsert-form"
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
          id="scene-upsert-form"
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
                    <FormFieldLabel required>{t.automations.scenes.name}</FormFieldLabel>
                    <Input
                      value={name}
                      disabled={isSceneActive}
                      onChange={(e) => setName(e.target.value)}
                      required
                    />
                  </Field>

                  <Field>
                    <div className="flex items-center justify-between gap-3">
                      <FieldLabel>{t.automations.scenes.resumeOnReboot}</FieldLabel>
                      <Switch
                        checked={resumeOnReboot}
                        disabled={isSceneActive}
                        onCheckedChange={setResumeOnReboot}
                        aria-label={t.automations.scenes.resumeOnReboot}
                      />
                    </div>
                    <FieldDescription>
                      {t.automations.scenes.resumeOnRebootHint}
                    </FieldDescription>
                  </Field>

                  {resumeOnReboot && (
                    <Field>
                      <FieldLabel>{t.automations.scenes.resumeDelaySec}</FieldLabel>
                      <Input
                        type="number"
                        min={0}
                        disabled={isSceneActive}
                        value={resumeDelaySec}
                        onChange={(e) => setResumeDelaySec(e.target.value)}
                        className="w-36"
                      />
                    </Field>
                  )}
                </FieldGroup>
              </CardContent>
            </Card>

            {isEdit && sceneMeta && sceneId && (
              <SceneRunBanner
                className="order-1 @2xl:order-2"
                scene={sceneMeta}
                lastRun={visibleLastRun}
                canRun={canRun}
                resetting={resetting}
                onTrigger={() => (isDirty ? setSaveAndRunOpen(true) : setTriggerOpen(true))}
                onReset={() => {
                  setResetting(true)
                  void resetScene(sceneId)
                    .then(() => {
                      setSceneMeta((prev) => (prev ? { ...prev, last_run: null } : prev))
                      setHideRunOverlay(false)
                    })
                    .catch((err) => toast.error(tError(err)))
                    .finally(() => setResetting(false))
                }}
                onPause={() => void pauseScene(sceneId).then(() => refreshSceneMeta())}
                onResume={() => void resumeScene(sceneId).then(() => refreshSceneMeta())}
                onSkipStep={() => setSkipOpen(true)}
                onStop={() => setStopOpen(true)}
              />
            )}
          </div>

          <div className="flex min-w-0 flex-col @2xl:-m-0.5 @2xl:h-full @2xl:min-h-0 @2xl:flex-1 @2xl:overflow-y-auto @2xl:p-0.5 @2xl:pr-1">
            <div className="flex flex-col pb-6">
              <RuleActionsCard
                actions={actions}
                ioPoints={ioPoints}
                devices={actionDevices}
                scenes={availScenes}
                sceneId={sceneId}
                disabled={isSceneActive}
                stepStates={visibleStepStates}
                remainingSec={sceneMeta?.remaining_sec}
                onChange={handleActionsChange}
              />
            </div>
          </div>
        </form>
      )}

      <ConfirmSheet
        open={saveAndRunOpen}
        onClose={() => setSaveAndRunOpen(false)}
        onConfirm={() => {
          if (!sceneId || !canSave) return
          setSaveAndRunOpen(false)
          setSaving(true)
          const payload = {
            name: name.trim(),
            actions,
            resume_on_reboot: resumeOnReboot,
            resume_delay_sec: resumeOnReboot ? Math.max(0, Number(resumeDelaySec) || 0) : 0,
          }
          void updateScene(sceneId, payload)
            .then(async (updated) => {
              setSceneMeta(updated)
              setInitialSnapshot(currentSnapshot)
              setHideRunOverlay(false)
              await triggerScene(sceneId)
              await refreshSceneMeta()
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
          if (!sceneId) return
          setTriggerOpen(false)
          setHideRunOverlay(false)
          void triggerScene(sceneId)
            .then(() => refreshSceneMeta())
            .catch((err) => toast.error(tError(err)))
        }}
        variant="default"
        title={t.automations.scenes.triggerConfirmTitle}
        description={t.automations.scenes.triggerConfirmDesc
          .replace("{{name}}", name.trim() || sceneMeta?.name || "")
          .replace("{{count}}", String(actions.length))}
        confirmLabel={t.automations.scenes.trigger}
      />

      <ConfirmSheet
        open={skipOpen}
        onClose={() => setSkipOpen(false)}
        onConfirm={() => {
          if (!sceneId) return
          setSkipOpen(false)
          void skipSceneStep(sceneId)
            .then(() => refreshSceneMeta())
            .catch((err) => toast.error(tError(err)))
        }}
        variant="default"
        title={t.automations.scenes.nextStepConfirmTitle}
        description={
          sceneMeta
            ? t.automations.scenes.nextStepConfirmDesc
                .replace("{{step}}", String(sceneMeta.current_step + 1))
                .replace("{{total}}", String(actions.length))
            : ""
        }
        confirmLabel={t.automations.scenes.nextStep}
      />

      <ConfirmSheet
        open={stopOpen}
        onClose={() => setStopOpen(false)}
        onConfirm={() => {
          if (!sceneId) return
          setStopOpen(false)
          void stopScene(sceneId)
            .then(() => refreshSceneMeta())
            .catch((err) => toast.error(tError(err)))
        }}
        title={t.automations.scenes.stopConfirmTitle}
        description={t.automations.scenes.stopConfirmDesc.replace(
          "{{name}}",
          name.trim() || sceneMeta?.name || ""
        )}
        confirmLabel={t.automations.scenes.stop}
      />

      <ConfirmSheet
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onConfirm={() => {
          if (!sceneId) return
          void deleteScene(sceneId).then(() => {
            setDeleteOpen(false)
            navigate(backTo)
          })
        }}
        title={t.common.delete}
        description={t.automations.scenes.deleteConfirm}
      />
    </div>
  )
}
