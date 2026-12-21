import * as React from "react"
import { ArrowLeft, Trash2 } from "lucide-react"
import { useNavigate, useParams } from "react-router"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { Field, FieldDescription, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Spinner } from "@/components/ui/spinner"
import { Switch } from "@/components/ui/switch"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormDetailSkeleton } from "@/shared/components/skeletons"
import { isAbortError } from "@/shared/lib/api-client"
import {
  createRule,
  deleteRule,
  getRule,
  getServerTime,
  listAllIOPoints,
  listAvailableScenes,
  searchAutomationDevices,
  updateRule,
} from "./automations-api"
import { RuleActionsCard, RuleConditionsCard } from "./components/rule-step-cards"
import { useRuleLiveStates } from "./hooks/use-rule-live-states"
import type {
  ActionItem,
  AutomationDeviceOption,
  ConditionItem,
  ConditionLogic,
  RuleLiveState,
  SceneItem,
  SceneStepState,
  ServerTimeInfo,
  SimpleIOPoint,
} from "./types"

function serializeRuleForm(data: {
  name: string
  is_enabled: boolean
  cooldown_sec: number
  condition_logic: ConditionLogic
  conditions: ConditionItem[]
  actions: ActionItem[]
}): string {
  return JSON.stringify(data)
}

function isScheduleIncomplete(c: ConditionItem): boolean {
  const spec = c.schedule ?? (c.value && typeof c.value === "object" ? c.value : undefined) as
    | ConditionItem["schedule"]
    | undefined
  if (!spec?.mode) return true
  if (spec.mode === "cron") return !spec.time
  if (spec.mode === "interval") return !spec.interval_sec || spec.interval_sec <= 0
  if (spec.mode === "once") return !spec.at
  return true
}

export function RuleUpsertPage() {
  const { t, tError } = useI18n()
  const navigate = useNavigate()
  const { ruleId } = useParams<{ ruleId: string }>()
  const isEdit = Boolean(ruleId)

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [deleteOpen, setDeleteOpen] = React.useState(false)
  const [ioPoints, setIoPoints] = React.useState<SimpleIOPoint[]>([])
  const [conditionDevices, setConditionDevices] = React.useState<AutomationDeviceOption[]>([])
  const [actionDevices, setActionDevices] = React.useState<AutomationDeviceOption[]>([])
  const [scenes, setScenes] = React.useState<SceneItem[]>([])

  const [name, setName] = React.useState("")
  const [isEnabled, setIsEnabled] = React.useState(true)
  const [cooldown, setCooldown] = React.useState("0")
  const [conditionLogic, setConditionLogic] = React.useState<ConditionLogic>("and")
  const [conditions, setConditions] = React.useState<ConditionItem[]>([])
  const [actions, setActions] = React.useState<ActionItem[]>([])
  const [serverTime, setServerTime] = React.useState<ServerTimeInfo | null>(null)
  const [initialSnapshot, setInitialSnapshot] = React.useState<string | null>(null)
  const [initialLiveState, setInitialLiveState] = React.useState<RuleLiveState | null>(null)
  const [activeTab, setActiveTab] = React.useState<"info" | "conditions" | "actions">("info")

  React.useEffect(() => {
    const controller = new AbortController()
    const load = async () => {
      try {
        const [pts, condDevs, actDevs, availScenes, rule, srvTime] = await Promise.all([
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
          listAvailableScenes({ ruleId, signal: controller.signal })
            .then((r) => r.items)
            .catch((err) => {
              if (isAbortError(err)) throw err
              return []
            }),
          isEdit && ruleId
            ? getRule(ruleId, controller.signal).catch((err) => {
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

        if (isEdit && !rule) {
          navigate("/automations", { replace: true })
          return
        }

        setIoPoints(pts)
        setConditionDevices(condDevs)
        setActionDevices(actDevs)
        setScenes(availScenes)
        setServerTime(srvTime)

        if (rule) {
          const cooldownStr = String(rule.cooldown_sec)
          const logic: ConditionLogic = rule.condition_logic === "or" ? "or" : "and"
          setName(rule.name)
          setIsEnabled(rule.is_enabled)
          setCooldown(cooldownStr)
          setConditionLogic(logic)
          setConditions(rule.conditions)
          setActions(rule.actions)
          setInitialLiveState(rule.live_state ?? null)
          setInitialSnapshot(
            serializeRuleForm({
              name: rule.name.trim(),
              is_enabled: rule.is_enabled,
              cooldown_sec: Number(cooldownStr) || 0,
              condition_logic: logic,
              conditions: rule.conditions,
              actions: rule.actions,
            })
          )
        } else {
          setName("")
          setIsEnabled(true)
          setCooldown("0")
          setConditionLogic("and")
          setConditions([])
          setActions([])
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
  }, [isEdit, navigate, ruleId])

  const currentSnapshot = React.useMemo(
    () =>
      serializeRuleForm({
        name: name.trim(),
        is_enabled: isEnabled,
        cooldown_sec: Number(cooldown) || 0,
        condition_logic: conditionLogic,
        conditions,
        actions,
      }),
    [actions, conditionLogic, conditions, cooldown, isEnabled, name]
  )
  const hasIncompleteStep =
    conditions.some(
      (c) =>
        !c.type ||
        ((c.type === "device" || c.type === "io_point") && !c.target_id) ||
        (c.type === "schedule" && isScheduleIncomplete(c))
    ) ||
    actions.some(
      (a) =>
        !a.type ||
        ((a.type === "device_control" || a.type === "iopoint_write" || a.type === "run_scene") &&
          !a.target_id)
    )
  const isDirty = !isEdit || (initialSnapshot !== null && currentSnapshot !== initialSnapshot)
  const canSave = Boolean(name.trim()) && conditions.length > 0 && !hasIncompleteStep && isDirty

  const initialMetMap = React.useMemo(
    () =>
      isEdit && ruleId && initialLiveState?.conditions_met
        ? { [ruleId]: initialLiveState.conditions_met }
        : undefined,
    [initialLiveState, isEdit, ruleId]
  )
  const { getRuleLive, sceneStates } = useRuleLiveStates(isEdit ? ruleId : undefined, initialMetMap)
  const resolvedLive = isEdit && ruleId ? getRuleLive(ruleId, initialLiveState) : null
  const showLive = isEdit && !isDirty && isEnabled

  const mergedActionSteps = React.useMemo(() => {
    if (!showLive) return undefined
    const base: Array<SceneStepState | undefined> = resolvedLive?.liveState?.steps
      ? [...resolvedLive.liveState.steps]
      : []
    let hasAny = base.length > 0
    actions.forEach((act, idx) => {
      if (act.type !== "run_scene" || !act.target_id) return
      const st =
        act.target_id in sceneStates
          ? sceneStates[act.target_id]
          : (resolvedLive?.liveState?.scene_states?.[act.target_id] ?? null)
      if (st === "running" || st === "paused") {
        base[idx] = { step: idx, status: st }
        hasAny = true
      }
    })
    return hasAny ? base : undefined
  }, [actions, resolvedLive, sceneStates, showLive])

  const handleConditionLogicChange = (next: ConditionLogic) => {
    if (next === "and" && conditions.filter((c) => c.type === "schedule").length > 1) {
      toast.error(t.errors.schedule_multiple_in_and)
      return
    }
    setConditionLogic(next)
  }

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!canSave) return
    setSaving(true)
    try {
      const payload = {
        name: name.trim(),
        is_enabled: isEnabled,
        cooldown_sec: Number(cooldown) || 0,
        condition_logic: conditionLogic,
        conditions,
        actions,
      }
      if (isEdit && ruleId) {
        const updated = await updateRule(ruleId, payload)
        setInitialLiveState(updated.live_state ?? null)
        setInitialSnapshot(currentSnapshot)
      } else {
        await createRule(payload)
        navigate("/automations")
      }
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const rightTab = activeTab === "info" ? "conditions" : activeTab
  const desktopRightTabs = (
    <Tabs
      value={rightTab}
      onValueChange={(v) => setActiveTab(v as "conditions" | "actions")}
    >
      <TabsList>
        <TabsTrigger value="conditions">
          {t.automations.rules.conditions} ({conditions.length})
        </TabsTrigger>
        <TabsTrigger value="actions">
          {t.automations.rules.actions} ({actions.length})
        </TabsTrigger>
      </TabsList>
    </Tabs>
  )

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
            {isEdit ? t.automations.rules.edit : t.automations.rules.add}
          </h1>
        </div>

        <div className="flex shrink-0 items-center gap-2">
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
            form="rule-upsert-form"
            disabled={loading || saving || !canSave}
          >
            {saving && <Spinner data-icon="inline-start" />}
            <span>{isEdit ? t.common.save : t.common.create}</span>
          </Button>
        </div>
      </div>

      {loading ? (
        <FormDetailSkeleton showRightTabs />
      ) : (
        <form
          id="rule-upsert-form"
          onSubmit={(e) => void handleSave(e)}
          className="flex min-h-0 w-full min-w-0 flex-1 flex-col gap-4 @2xl:flex-row"
        >
          <Tabs
            value={activeTab}
            onValueChange={(v) => setActiveTab(v as "info" | "conditions" | "actions")}
            className="shrink-0 @2xl:hidden"
          >
            <TabsList className="w-full">
              <TabsTrigger value="info" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                {t.automations.rules.generalInfo}
              </TabsTrigger>
              <TabsTrigger value="conditions" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                {t.automations.rules.conditions} ({conditions.length})
              </TabsTrigger>
              <TabsTrigger value="actions" className="min-w-0 truncate px-2 text-xs sm:px-3 sm:text-sm">
                {t.automations.rules.actions} ({actions.length})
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
                    <FormFieldLabel required>{t.automations.rules.name}</FormFieldLabel>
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
                    <FieldLabel>{t.automations.rules.cooldown}</FieldLabel>
                    <Input
                      type="number"
                      min={0}
                      value={cooldown}
                      onChange={(e) => setCooldown(e.target.value)}
                      className="w-36"
                    />
                    <FieldDescription>
                      {t.automations.rules.cooldownHint}
                    </FieldDescription>
                  </Field>
                </FieldGroup>
              </CardContent>
            </Card>
          </div>

          <div
            className={
              activeTab === "info"
                ? "hidden min-h-0 min-w-0 flex-1 flex-col @2xl:flex @2xl:h-full"
                : "flex min-h-0 min-w-0 flex-1 flex-col @2xl:h-full"
            }
          >
            <div className={rightTab === "conditions" ? "flex min-h-0 flex-1 flex-col" : "hidden"}>
              <RuleConditionsCard
                conditions={conditions}
                conditionLogic={conditionLogic}
                onConditionLogicChange={handleConditionLogicChange}
                serverTime={serverTime}
                ioPoints={ioPoints}
                devices={conditionDevices}
                headerTabs={desktopRightTabs}
                conditionsMet={showLive ? resolvedLive?.liveState?.conditions_met : undefined}
                pulsingIndices={showLive ? resolvedLive?.pulsingIndices : undefined}
                onChange={setConditions}
              />
            </div>

            <div className={rightTab === "actions" ? "flex min-h-0 flex-1 flex-col" : "hidden"}>
              <RuleActionsCard
                actions={actions}
                ioPoints={ioPoints}
                devices={actionDevices}
                scenes={scenes}
                ruleId={ruleId}
                headerTabs={desktopRightTabs}
                stepStates={mergedActionSteps}
                onChange={setActions}
              />
            </div>
          </div>
        </form>
      )}

      <ConfirmSheet
        open={deleteOpen}
        onClose={() => setDeleteOpen(false)}
        onConfirm={() => {
          if (!ruleId) return
          void deleteRule(ruleId).then(() => {
            setDeleteOpen(false)
            navigate("/automations")
          })
        }}
        title={t.common.delete}
        description={t.automations.rules.deleteConfirm}
      />
    </div>
  )
}
