import * as React from "react"
import {
  AlertCircle,
  ArrowLeft,
  CheckCircle2,
  Radio,
} from "lucide-react"
import { toast } from "sonner"
import { Alert, AlertDescription } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Spinner } from "@/components/ui/spinner"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import { EmptyState } from "@/shared/components/empty-state"
import { QuickTypeSelect } from "@/shared/components/quick-type-select"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import {
  approvePairing,
  createControllerType,
  getNextControllerCode,
  listControllerTypeOptions,
  listControllers,
  listZoneOptions,
} from "../system-api"
import type { ControllerItem, PairingRequestItem, RefItem } from "../types"

type DialogStep = "list" | "configure" | "connecting"
type AssignMode = "create" | "existing"

interface LanPairingDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  pairings: PairingRequestItem[]
  trackedPairing: PairingRequestItem | null
  onStartTracking: (item: PairingRequestItem) => void
  onClearTracking: () => void
  onConnected: () => void
}

export function LanPairingDialog({
  open,
  onOpenChange,
  pairings,
  trackedPairing,
  onStartTracking,
  onClearTracking,
  onConnected,
}: LanPairingDialogProps) {
  const { t, tError } = useI18n()
  const [step, setStep] = React.useState<DialogStep>("list")
  const [selected, setSelected] = React.useState<PairingRequestItem | null>(null)
  const [mode, setMode] = React.useState<AssignMode>("create")

  const [formName, setFormName] = React.useState("")
  const [formCode, setFormCode] = React.useState("")
  const [formZone, setFormZone] = React.useState("")
  const [formType, setFormType] = React.useState("")
  const [formZoneItem, setFormZoneItem] = React.useState<RefItem | null>(null)
  const [formTypeItem, setFormTypeItem] = React.useState<RefItem | null>(null)
  const [existingCtrl, setExistingCtrl] = React.useState<ControllerItem | null>(null)
  const [submitting, setSubmitting] = React.useState(false)

  const resetToList = React.useCallback(() => {
    setStep("list")
    setSelected(null)
    setMode("create")
    setExistingCtrl(null)
    onClearTracking()
  }, [onClearTracking])

  const closeDialog = React.useCallback(() => {
    resetToList()
    onOpenChange(false)
  }, [onOpenChange, resetToList])

  const handleSelectDevice = async (item: PairingRequestItem) => {
    setSelected(item)
    setMode("create")
    setFormName(`ESP32-${item.device_id.slice(-4)}`)
    setFormZone("")
    setFormType("")
    setFormZoneItem(null)
    setFormTypeItem(null)
    setExistingCtrl(null)
    setStep("configure")
    try {
      const next = await getNextControllerCode()
      setFormCode(next.code)
    } catch {
      setFormCode("")
    }
  }

  const selectedExpired =
    step === "configure" &&
    selected !== null &&
    !pairings.some((p) => p.id === selected.id)

  const handleConfirm = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!selected || submitting || selectedExpired) return
    if (mode === "create" && !formName.trim()) return
    if (mode === "existing" && !existingCtrl) return

    setSubmitting(true)
    try {
      await approvePairing(
        selected.id,
        mode === "existing"
          ? { mode: "existing", controller_id: existingCtrl!.id }
          : {
              mode: "create",
              name: formName.trim(),
              code: formCode.trim() || undefined,
              zone_id: formZone || undefined,
              type_id: formType || undefined,
              is_enabled: true,
            }
      )
      onStartTracking({ ...selected, status: "approved_waiting_csr" })
      setStep("connecting")
      onConnected()
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSubmitting(false)
    }
  }

  const liveStatus = trackedPairing?.status ?? "approved_waiting_csr"
  const isFailed =
    liveStatus === "expired" || liveStatus === "cancelled" || liveStatus === "rejected"
  const isActive = liveStatus === "active"

  const statusText = React.useMemo(() => {
    if (isActive) return t.system.pairing.stepActive
    if (isFailed) return t.system.pairing.stepFailed
    if (liveStatus === "cert_issued") return t.system.pairing.stepCertIssued
    return t.system.pairing.stepWaitingCsr
  }, [isActive, isFailed, liveStatus, t])

  const sheetTitle = React.useMemo(() => {
    if (step === "configure") return t.system.pairing.approveTitle
    if (step === "connecting") {
      if (isActive) return t.system.pairing.connectingSuccessTitle
      if (isFailed) return t.system.pairing.connectingFailedTitle
      return t.system.pairing.connectingTitle
    }
    return t.system.pairing.lanConnect
  }, [isActive, isFailed, step, t])

  const footer = React.useMemo(() => {
    if (step === "configure") {
      return (
        <>
          <Button type="button" variant="outline" onClick={resetToList}>
            <ArrowLeft data-icon="inline-start" />
            <span>{t.common.back}</span>
          </Button>
          <Button
            type="submit"
            form="lan-pairing-form"
            disabled={
              submitting ||
              selectedExpired ||
              (mode === "create" && !formName.trim()) ||
              (mode === "existing" && !existingCtrl)
            }
          >
            {submitting && <Spinner data-icon="inline-start" />}
            <span>{t.system.pairing.confirmConnect}</span>
          </Button>
        </>
      )
    }

    if (step === "connecting") {
      return (
        <>
          {(isActive || isFailed) && pairings.length > 0 && (
            <Button type="button" variant="outline" onClick={resetToList}>
              {t.system.pairing.connectAnother}
            </Button>
          )}
          <Button type="button" onClick={closeDialog}>
            {t.common.close}
          </Button>
        </>
      )
    }

    return (
      <Button type="button" variant="outline" onClick={closeDialog}>
        {t.common.close}
      </Button>
    )
  }, [
    closeDialog,
    existingCtrl,
    formName,
    isActive,
    isFailed,
    mode,
    pairings.length,
    resetToList,
    selectedExpired,
    step,
    submitting,
    t,
  ])

  return (
    <ResponsiveSheet
      open={open}
      onClose={closeDialog}
      title={sheetTitle}
      description={step === "list" ? t.system.pairing.lanHint : undefined}
      size="md"
      footer={footer}
    >
      {step === "list" && (
        <div className="flex flex-col gap-3">
          {pairings.length === 0 ? (
            <EmptyState
              icon={Radio}
              title={t.system.pairing.waitingTitle}
              description={t.system.pairing.waitingDesc}
              action={<Spinner className="size-4 text-muted-foreground" />}
            />
          ) : (
            <div className="flex flex-col gap-2">
              {pairings.map((p) => (
                <div
                  key={p.id}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-card p-3"
                >
                  <div className="min-w-0">
                    <p className="truncate font-mono text-sm font-semibold">{p.device_id}</p>
                    <p className="text-xs text-muted-foreground">
                      {p.client_ip || "-"}
                      {p.firmware_version ? ` · FW ${p.firmware_version}` : ""}
                    </p>
                  </div>
                  <Button
                    type="button"
                    size="sm"
                    onClick={() => void handleSelectDevice(p)}
                  >
                    {t.system.pairing.connect}
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {step === "configure" && selected && (
        <form
          id="lan-pairing-form"
          onSubmit={(e) => void handleConfirm(e)}
          className="flex flex-col gap-4"
        >
          {selectedExpired ? (
            <Alert variant="destructive">
              <AlertCircle className="size-4" />
              <AlertDescription>{t.system.pairing.selectedExpired}</AlertDescription>
            </Alert>
          ) : (
            <Alert>
              <Radio className="size-4" />
              <AlertDescription className="flex flex-wrap items-center gap-x-2 font-mono text-xs">
                <span className="font-semibold">{selected.device_id}</span>
                <span>· {selected.client_ip || "-"}</span>
                {selected.firmware_version && <span>· FW {selected.firmware_version}</span>}
              </AlertDescription>
            </Alert>
          )}

          <Tabs value={mode} onValueChange={(v) => setMode(v as AssignMode)}>
            <TabsList className="w-full">
              <TabsTrigger value="create" className="flex-1">
                {t.system.pairing.modeCreate}
              </TabsTrigger>
              <TabsTrigger value="existing" className="flex-1">
                {t.system.pairing.modeExisting}
              </TabsTrigger>
            </TabsList>

            <TabsContent value="create" className="pt-2">
              <FieldGroup>
                <Field>
                  <FormFieldLabel required={mode === "create"}>{t.system.pairing.name}</FormFieldLabel>
                  <Input
                    value={formName}
                    onChange={(e) => setFormName(e.target.value)}
                    required={mode === "create"}
                  />
                </Field>
                <Field>
                  <FieldLabel>{t.system.pairing.code}</FieldLabel>
                  <Input
                    value={formCode}
                    onChange={(e) => setFormCode(e.target.value)}
                    className="font-mono"
                  />
                </Field>
                <Field>
                  <FieldLabel>{t.system.pairing.zone}</FieldLabel>
                  <AsyncCombobox
                    value={formZoneItem}
                    onChange={(z) => {
                      setFormZoneItem(z)
                      setFormZone(z?.id ?? "")
                    }}
                    fetchPage={(q, cursor, signal) => listZoneOptions(q, cursor, undefined, signal)}
                    placeholder={t.system.pairing.noZone}
                    emptyText={t.operations.control.zoneEmpty}
                  />
                </Field>
                <Field>
                  <FieldLabel>{t.system.pairing.type}</FieldLabel>
                  <QuickTypeSelect
                    value={formType}
                    onChange={setFormType}
                    selectedItem={formTypeItem}
                    onSelectItem={setFormTypeItem}
                    fetchPage={(q, cursor, signal) => listControllerTypeOptions(q, cursor, undefined, signal)}
                    defaultLabel={t.system.pairing.noType}
                    onCreate={(name) => createControllerType(name)}
                  />
                </Field>
              </FieldGroup>
            </TabsContent>

            <TabsContent value="existing" className="pt-2">
              <FieldGroup>
                <Field>
                  <FormFieldLabel required={mode === "existing"}>{t.system.pairing.selectExisting}</FormFieldLabel>
                  <AsyncCombobox
                    value={existingCtrl}
                    onChange={setExistingCtrl}
                    fetchPage={(q, cursor) => listControllers(q, cursor)}
                    placeholder={t.system.pairing.selectExistingPlaceholder}
                    emptyText={t.system.pairing.existingEmpty}
                  />
                </Field>
                {existingCtrl && !existingCtrl.is_enabled && (
                  <Alert>
                    <AlertCircle className="size-4" />
                    <AlertDescription>
                      {t.system.pairing.existingDisabledWarning}
                    </AlertDescription>
                  </Alert>
                )}
              </FieldGroup>
            </TabsContent>
          </Tabs>
        </form>
      )}

      {step === "connecting" && (
        <div className="flex flex-col items-center gap-3 py-6 text-center">
          {isActive ? (
            <CheckCircle2 className="size-10 text-primary" />
          ) : isFailed ? (
            <AlertCircle className="size-10 text-destructive" />
          ) : (
            <Spinner className="size-8 text-primary" />
          )}
          <div className="flex flex-col gap-1">
            <p className="font-mono text-sm font-semibold">{selected?.device_id}</p>
            <p className="text-sm text-muted-foreground">{statusText}</p>
          </div>
        </div>
      )}
    </ResponsiveSheet>
  )
}
