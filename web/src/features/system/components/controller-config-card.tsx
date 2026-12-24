import * as React from "react"
import { AlertCircle, Code2, Cpu, Play, Save } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Card, CardAction, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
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
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { FormFieldsSkeleton } from "@/shared/components/skeletons"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { hasPermission } from "@/shared/lib/permissions"
import { useWsTopic, type WsMessage } from "@/shared/lib/ws-client"
import {
  bindPointToUIConfig,
  prepareAutoCreatedPoints,
} from "../lib/controller-config-points"
import {
  applyBoardProfileTemplate,
  createEmptyUIConfig,
  findBoardProfile,
  parseControllerUIConfig,
  serializeControllerUIConfig,
  type ControllerUIConfig,
} from "../lib/controller-config-schema"
import {
  applyControllerConfig,
  getControllerConfig,
  listBoardProfiles,
  saveControllerConfig,
} from "../system-api"
import type { BoardProfileTemplate } from "../types"
import { ConfigCardDialogs } from "./config-card-dialogs"
import { ConfigExtraSections } from "./config-extra-sections"
import { type PointRequestTarget } from "./config-io-sections"

interface ControllerConfigCardProps {
  controllerId: string
  active?: boolean
  isOnline?: boolean
  headerTabs?: React.ReactNode
}

function getProfileLabel(p: BoardProfileTemplate, customLabel: string): string {
  return p.is_custom || p.id === "custom" ? customLabel : p.name
}

function getApplyBadgeMeta(
  status: string | null,
  cfgT: Record<string, unknown>
): { tone: StatusTone; label: string; pulse: boolean } {
  const map = cfgT.statusLabels as Record<string, string>
  switch (status) {
    case "applied":
      return { tone: "success", label: map.applied, pulse: false }
    case "pending":
      return { tone: "info", label: map.pending, pulse: true }
    case "failed":
      return { tone: "danger", label: map.failed, pulse: false }
    default:
      return { tone: "neutral", label: map.unapplied, pulse: false }
  }
}

export function ControllerConfigCard({
  controllerId,
  active = true,
  isOnline = false,
  headerTabs,
}: ControllerConfigCardProps) {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "controller", "manage")
  const cfgT = t.system.controllers.config

  const [loading, setLoading] = React.useState(true)
  const [saving, setSaving] = React.useState(false)
  const [profiles, setProfiles] = React.useState<BoardProfileTemplate[]>([])
  const [pointsVersion, setPointsVersion] = React.useState(0)
  const [uiConfig, setUiConfig] = React.useState<ControllerUIConfig>(() =>
    createEmptyUIConfig("custom")
  )
  const [applyStatus, setApplyStatus] = React.useState<string | null>(null)
  const [appliedAt, setAppliedAt] = React.useState<string | null>(null)
  const [applyError, setApplyError] = React.useState<string | null>(null)
  const [savedSnapshot, setSavedSnapshot] = React.useState<string>("")

  const [applyConfirmOpen, setApplyConfirmOpen] = React.useState(false)
  const [pendingProfile, setPendingProfile] = React.useState<BoardProfileTemplate | null>(null)
  const [jsonOpen, setJsonOpen] = React.useState(false)
  const [jsonDraft, setJsonDraft] = React.useState("")
  const [createPointTarget, setCreatePointTarget] = React.useState<PointRequestTarget | null>(null)

  useDeferredEffect((signal) => {
    void Promise.all([
      getControllerConfig(controllerId, signal).catch(() => null),
      listBoardProfiles(signal).catch(() => [] as BoardProfileTemplate[]),
    ]).then(([cfg, profs]) => {
      if (signal.aborted) return
      setProfiles(profs)
      if (cfg) {
        const parsed = parseControllerUIConfig(cfg.config_json, cfg.board_profile || "custom")
        const matched = findBoardProfile(profs, parsed.board_profile)
        const nextCfg = matched ? { ...parsed, board_profile: matched.id } : parsed
        setUiConfig(nextCfg)
        setSavedSnapshot(serializeControllerUIConfig(nextCfg))
        setApplyStatus(cfg.apply_status || "unapplied")
        setAppliedAt(cfg.applied_at || null)
        setApplyError(cfg.apply_error || null)
      } else {
        const defaultTpl = profs.find((p) => p.is_custom || p.id === "custom") ?? profs[0]
        const nextCfg = defaultTpl
          ? applyBoardProfileTemplate(defaultTpl, false)
          : createEmptyUIConfig("custom")
        setUiConfig(nextCfg)
        setSavedSnapshot(serializeControllerUIConfig(nextCfg))
        setApplyStatus("unapplied")
        setAppliedAt(null)
        setApplyError(null)
      }
      setLoading(false)
    })
  }, [controllerId])

  useWsTopic(
    active ? "controller.config" : "",
    React.useCallback(
      (msg: WsMessage) => {
        if (msg.type !== "event" && msg.type !== "snapshot") return
        const payload = msg.payload as
          | {
              controller_id?: string
              apply_status?: string
              applied_at?: string | null
              apply_error?: string | null
            }
          | undefined
        if (!payload || payload.controller_id !== controllerId) return
        if (payload.apply_status) setApplyStatus(payload.apply_status)
        if (payload.applied_at !== undefined) setAppliedAt(payload.applied_at)
        setApplyError(payload.apply_error || null)
      },
      [controllerId]
    ),
    { skipSnapshot: true }
  )

  const handleSaveConfig = async (
    applyNow: boolean,
    overrideConfig?: ControllerUIConfig
  ): Promise<boolean> => {
    setSaving(true)
    try {
      const prepared = prepareAutoCreatedPoints(overrideConfig ?? uiConfig, {
        relayPrefix: cfgT.relayPrefix,
        diPrefix: cfgT.diPrefix,
        canSignalPrefix: cfgT.signalDefaultName,
        analogInPrefix: cfgT.analogInPrefix,
        analogOutPrefix: cfgT.analogOutPrefix,
        pcntPrefix: cfgT.pcntPrefix,
        onewirePrefix: cfgT.onewirePrefix,
      })
      const serialized = serializeControllerUIConfig(prepared)
      const saved = await saveControllerConfig(controllerId, {
        board_profile: prepared.board_profile || "custom",
        config_json: serialized,
      })
      const parsed = parseControllerUIConfig(
        saved.config_json,
        saved.board_profile || prepared.board_profile || "custom"
      )
      const matched = findBoardProfile(profiles, parsed.board_profile)
      const hydrated = matched ? { ...parsed, board_profile: matched.id } : parsed
      setUiConfig(hydrated)
      setSavedSnapshot(serializeControllerUIConfig(hydrated))
      setPointsVersion((v) => v + 1)
      const target = applyNow ? await applyControllerConfig(controllerId) : saved
      setApplyStatus(target.apply_status)
      setAppliedAt(target.applied_at || null)
      setApplyError(target.apply_error || null)
      toast.success(applyNow ? cfgT.applyDispatched : cfgT.saveSuccess)
      return true
    } catch (err) {
      toast.error(tError(err))
      return false
    } finally {
      setSaving(false)
    }
  }

  const isDirty = React.useMemo(
    () => !loading && savedSnapshot !== "" && serializeControllerUIConfig(uiConfig) !== savedSnapshot,
    [loading, savedSnapshot, uiConfig]
  )

  React.useEffect(() => {
    if (!isDirty) return
    const onBeforeUnload = (e: BeforeUnloadEvent) => {
      e.preventDefault()
      e.returnValue = ""
    }
    window.addEventListener("beforeunload", onBeforeUnload)
    return () => window.removeEventListener("beforeunload", onBeforeUnload)
  }, [isDirty])

  const selectedProfile = findBoardProfile(profiles, uiConfig.board_profile)
  const isCustom = Boolean(uiConfig.is_custom || selectedProfile?.is_custom)
  const badgeMeta = getApplyBadgeMeta(applyStatus, cfgT as unknown as Record<string, unknown>)
  const statusBadge = (
    <StatusBadge tone={badgeMeta.tone} label={badgeMeta.label} pulse={badgeMeta.pulse} />
  )

  return (
    <Card size="sm" className="flex max-h-full min-h-0 flex-col">
      <CardHeader className="shrink-0 items-center">
        {headerTabs ? (
          <>
            <CardTitle className="@2xl:hidden">{t.system.controllers.configTab}</CardTitle>
            <div className="hidden @2xl:flex">{headerTabs}</div>
          </>
        ) : (
          <CardTitle>{t.system.controllers.configTab}</CardTitle>
        )}

        {canManage && (
          <CardAction className="flex items-center gap-1.5">
            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger asChild>
                  <Button
                    type="button"
                    size="icon-sm"
                    variant="outline"
                    disabled={loading}
                    aria-label={cfgT.advancedJson}
                    onClick={() => {
                      setJsonDraft(serializeControllerUIConfig(uiConfig, true))
                      setJsonOpen(true)
                    }}
                  >
                    <Code2 />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>{cfgT.advancedJson}</TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <Button
              type="button"
              size="sm"
              variant="outline"
              disabled={loading || saving}
              onClick={() => void handleSaveConfig(false)}
            >
              {saving ? <Spinner data-icon="inline-start" /> : <Save data-icon="inline-start" />}
              <span>{cfgT.save}</span>
              {isDirty && !saving && (
                <span className="size-1.5 rounded-full bg-primary" aria-hidden="true" />
              )}
            </Button>

            <Button
              type="button"
              size="sm"
              disabled={loading || saving || !isOnline || applyStatus === "pending"}
              title={!isOnline ? cfgT.offlineHint : undefined}
              onClick={() => setApplyConfirmOpen(true)}
            >
              <Play data-icon="inline-start" />
              <span>{cfgT.apply}</span>
            </Button>
          </CardAction>
        )}
      </CardHeader>

      <CardContent className="min-h-0 flex-1 overflow-y-auto py-1">
        {loading ? (
          <FormFieldsSkeleton rows={4} />
        ) : (
          <div className="@container flex flex-col gap-3">
            <TooltipProvider>
              <div className="flex flex-col gap-2.5 rounded-xl border bg-muted/30 p-3 @xl:flex-row @xl:items-center @xl:justify-between @xl:gap-3">
                <div className="flex min-w-0 flex-1 items-center gap-2">
                  <Tooltip>
                    <TooltipTrigger asChild>
                      <span
                        aria-label={cfgT.boardProfile}
                        className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-muted text-foreground"
                      >
                        <Cpu className="size-4" />
                      </span>
                    </TooltipTrigger>
                    <TooltipContent>{cfgT.boardProfile}</TooltipContent>
                  </Tooltip>
                  <Select
                    value={uiConfig.board_profile || "custom"}
                    onValueChange={(nextId) => {
                      const tpl = findBoardProfile(profiles, nextId)
                      if (tpl) {
                        setPendingProfile(tpl)
                      } else {
                        setUiConfig((prev) => ({ ...prev, board_profile: nextId }))
                      }
                    }}
                  >
                    <SelectTrigger size="sm" className="min-w-0 flex-1 bg-background @xl:max-w-60">
                      <SelectValue placeholder={cfgT.selectBoardProfile} className="truncate" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectGroup>
                        {!selectedProfile && uiConfig.board_profile && (
                          <SelectItem value={uiConfig.board_profile}>
                            {uiConfig.board_profile}
                          </SelectItem>
                        )}
                        {profiles.map((p) => (
                          <SelectItem key={p.id} value={p.id}>
                            {getProfileLabel(p, cfgT.customBoardName)}
                          </SelectItem>
                        ))}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>

                <div className="flex shrink-0 items-center justify-between gap-3 @xl:justify-end">
                  {appliedAt ? (
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <span className="inline-flex">{statusBadge}</span>
                      </TooltipTrigger>
                      <TooltipContent className="tabular-nums">
                        {new Date(appliedAt).toLocaleString()}
                      </TooltipContent>
                    </Tooltip>
                  ) : (
                    statusBadge
                  )}

                  <span className="hidden h-4 w-px bg-border @xl:block" />

                  <label className="flex cursor-pointer items-center gap-2 text-xs font-medium text-muted-foreground">
                    <Tooltip>
                      <TooltipTrigger asChild>
                        <span className="cursor-help">{cfgT.testMode}</span>
                      </TooltipTrigger>
                      <TooltipContent className="max-w-64">{cfgT.testModeHint}</TooltipContent>
                    </Tooltip>
                    <Switch
                      checked={uiConfig.test_mode}
                      onCheckedChange={(test_mode) => setUiConfig((prev) => ({ ...prev, test_mode }))}
                    />
                  </label>
                </div>
              </div>
            </TooltipProvider>

            {!isOnline && (
              <p className="-mt-1 px-1 text-xs text-muted-foreground">{cfgT.offlineHint}</p>
            )}

            {applyError && (
              <div className="-mt-1 flex items-start gap-2 rounded-lg border border-destructive/30 bg-destructive/10 px-3 py-2 text-xs text-destructive">
                <AlertCircle className="mt-0.5 size-4 shrink-0" />
                <span className="min-w-0 break-words">{applyError}</span>
              </div>
            )}

            <ConfigExtraSections
              key={uiConfig.board_profile || "custom"}
              controllerId={controllerId}
              pointsVersion={pointsVersion}
              isCustom={isCustom}
              showRs485Profile={Boolean(selectedProfile?.has_rs485)}
              showCanProfile={Boolean(selectedProfile?.has_can)}
              uiConfig={uiConfig}
              onPatchConfig={(patch) => setUiConfig((prev) => ({ ...prev, ...patch }))}
              onRequestCreatePoint={setCreatePointTarget}
            />
          </div>
        )}
      </CardContent>

      <ConfigCardDialogs
        controllerId={controllerId}
        boardProfile={uiConfig.board_profile}
        customBoardName={cfgT.customBoardName}
        applyConfirmOpen={applyConfirmOpen}
        onCloseApplyConfirm={() => setApplyConfirmOpen(false)}
        onConfirmApply={() => {
          setApplyConfirmOpen(false)
          void handleSaveConfig(true)
        }}
        pendingProfile={pendingProfile}
        onClosePendingProfile={() => setPendingProfile(null)}
        onConfirmProfile={(tpl) => {
          setPendingProfile(null)
          setUiConfig((prev) => applyBoardProfileTemplate(tpl, prev.test_mode))
        }}
        jsonOpen={jsonOpen}
        onJsonOpenChange={setJsonOpen}
        jsonDraft={jsonDraft}
        onJsonDraftChange={setJsonDraft}
        savingJson={saving}
        onSaveJson={(next) => handleSaveConfig(false, next)}
        createPointTarget={createPointTarget}
        onCloseCreatePoint={() => setCreatePointTarget(null)}
        onPointCreated={(created) => {
          if (createPointTarget) {
            setPointsVersion((v) => v + 1)
            setUiConfig((prev) => bindPointToUIConfig(prev, createPointTarget, created))
          }
        }}
      />
    </Card>
  )
}
