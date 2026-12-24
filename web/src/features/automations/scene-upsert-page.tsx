import * as React from "react"
import { ArrowLeft, MoreVertical, Trash2 } from "lucide-react"
import { useLocation, useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { isAbortError } from "@/shared/lib/api-client"
import { useWsTopic, wsClient, type WsMessage } from "@/shared/lib/ws-client"
import {
  createScene,
  deleteScene,
  getScene,
  pauseScene,
  resetScene,
  resumeScene,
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

const EMPTY_IO_POINTS: SimpleIOPoint[] = []
const EMPTY_DEVICES: AutomationDeviceOption[] = []
const EMPTY_SCENES: SceneItem[] = []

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
  const [menuOpen, setMenuOpen] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [triggerOpen, setTriggerOpen] = React.useState(false)
  const [stopOpen, setStopOpen] = React.useState(false)
  const [saveAndRunOpen, setSaveAndRunOpen] = React.useState(false)
  const [skipOpen, setSkipOpen] = React.useState(false)
  const [resetting, setResetting] = React.useState(false)
  const [hideRunOverlay, setHideRunOverlay] = React.useState(false)
  const [sceneMeta, setSceneMeta] = React.useState<SceneItem | null>(null)

  const [name, setName] = React.useState("")
  const [resumeOnReboot, setResumeOnReboot] = React.useState(false)
  const [resumeDelaySec, setResumeDelaySec] = React.useState("0")
  const [actions, setActions] = React.useState<ActionItem[]>([])
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)

  const refreshSceneMeta = React.useCallback(async () => {
    if (!sceneId || wsClient.getStatus() === "connected") return
    const found = await getScene(sceneId).catch(() => null)
    if (found) setSceneMeta(found)
  }, [sceneId])

  useWsTopic(
    isEdit ? "scene.status" : "",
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
    ),
    { skipSnapshot: true }
  )

  useDeferredEffect(async (signal) => {
    try {
      const scene =
        isEdit && sceneId
          ? await getScene(sceneId, signal).catch((err) => {
              if (isAbortError(err)) throw err
              return null
            })
          : null
      if (signal.aborted) return

      if (isEdit && !scene) {
        navigate(backTo, { replace: true })
        return
      }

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
      if (isAbortError(err) || signal.aborted) return
    } finally {
      if (!signal.aborted) setLoading(false)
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
      <div className="flex shrink-0 items-center justify-between gap-2">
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

        <div className="flex shrink-0 items-center gap-2">
          <Button
            type="submit"
            form="scene-upsert-form"
            disabled={loading || saving || !canSave}
          >
            {saving && <Spinner data-icon="inline-start" />}
            <span>{isEdit ? t.common.save : t.common.create}</span>
          </Button>
          {isEdit && (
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
              <PopoverContent align="end" className="w-44 p-1">
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  disabled={isSceneActive}
                  className="w-full justify-start text-destructive hover:bg-destructive/10 hover:text-destructive"
                  onClick={() => {
                    setMenuOpen(false)
                    setDeleteOpen(true)
                  }}
                >
                  <Trash2 data-icon="inline-start" />
                  <span>{t.common.delete}</span>
                </Button>
              </PopoverContent>
            </Popover>
          )}
        </div>
      </div>

      {loading ? (
        <FormDetailSkeleton />
      ) : (
        <form
          id="scene-upsert-form"
          onSubmit={(e) => void handleSave(e)}
          className="-mx-4 -mt-1 flex min-h-0 min-w-0 flex-1 flex-col gap-3 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-4 @2xl:mx-0 @2xl:mt-0 @2xl:w-full @2xl:flex-row @2xl:gap-4 @2xl:overflow-visible @2xl:px-0 @2xl:pt-0 @2xl:pb-0"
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
                ioPoints={EMPTY_IO_POINTS}
                devices={EMPTY_DEVICES}
                scenes={EMPTY_SCENES}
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
