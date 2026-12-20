import * as React from "react"
import { Check, Cloud, CloudOff, Copy, Link2, Unlink } from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { Input } from "@/components/ui/input"
import { Separator } from "@/components/ui/separator"
import { Spinner } from "@/components/ui/spinner"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { copyText } from "@/shared/lib/clipboard"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { FormFieldsSkeleton } from "@/shared/components/skeletons"
import { StatusBadge, type StatusTone } from "@/shared/components/status-badge"
import { getCloudConfig, saveCloudConfig, unlinkCloudConfig } from "../settings-api"
import type { CloudConfig } from "../types"

function getCloudTone(status: string): StatusTone {
  if (status === "connected") return "success"
  if (status === "unauthorized") return "danger"
  if (status === "configured") return "warning"
  return "neutral"
}

export function CloudPanel() {
  const { t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, "system", "manage")
  const [cloud, setCloud] = React.useState<CloudConfig | null>(null)
  const [loading, setLoading] = React.useState(true)
  const [nodeToken, setNodeToken] = React.useState("")
  const [saving, setSaving] = React.useState(false)
  const [unlinkOpen, setUnlinkOpen] = React.useState(false)
  const [unlinking, setUnlinking] = React.useState(false)
  const [copied, setCopied] = React.useState(false)

  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  React.useEffect(() => {
    let active = true
    void getCloudConfig()
      .then((c) => {
        if (!active) return
        setCloud(c)
      })
      .catch((err) => {
        if (active) toast.error(tErrorRef.current(err))
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const handleSaveCloud = async (e: React.FormEvent) => {
    e.preventDefault()
    setSaving(true)
    try {
      const next = await saveCloudConfig({
        cloud_url: (cloud?.cloud_url || "").trim(),
        node_token: nodeToken.trim(),
      })
      setCloud(next)
      setNodeToken("")
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSaving(false)
    }
  }

  const handleUnlink = async () => {
    setUnlinking(true)
    try {
      await unlinkCloudConfig()
      const next = await getCloudConfig()
      setCloud(next)
      setUnlinkOpen(false)
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setUnlinking(false)
    }
  }

  const handleCopyPublicUrl = async () => {
    if (!cloud?.public_url) return
    const ok = await copyText(cloud.public_url)
    if (!ok) return
    setCopied(true)
    toast.success(t.system.logs.copied)
    window.setTimeout(() => setCopied(false), 1500)
  }

  const cloudStatusLabel =
    cloud?.status === "connected"
      ? t.system.cloud.connected
      : cloud?.status === "unauthorized"
        ? t.system.cloud.unauthorized
        : cloud?.status === "configured"
          ? t.system.cloud.configured
          : t.system.cloud.unconfigured

  return (
    <div className="flex flex-col gap-5">
      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-2">
          <div className="flex items-center gap-2.5">
            <div
              className={`flex size-8 shrink-0 items-center justify-center rounded-lg ${
                cloud?.is_connected
                  ? "bg-emerald-600/15 text-emerald-700 dark:bg-emerald-500/15 dark:text-emerald-400"
                  : "bg-muted text-muted-foreground"
              }`}
            >
              {cloud?.is_connected ? (
                <Cloud className="size-4" />
              ) : (
                <CloudOff className="size-4" />
              )}
            </div>
            <h3 className="text-sm font-medium">{t.system.cloud.title}</h3>
          </div>
          <p className="text-sm text-muted-foreground">
            {t.settings.descriptions.cloud}
          </p>
          {cloud && (
            <div>
              <StatusBadge
                tone={getCloudTone(cloud.status)}
                label={cloudStatusLabel}
                pulse={cloud.is_connected}
              />
            </div>
          )}
        </div>

        <div className="min-w-0 max-w-lg">
          {loading ? (
            <FormFieldsSkeleton rows={2} />
          ) : (
            <div className="rounded-lg border bg-muted/30 p-3">
              <div className="flex items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                  <Link2 className="size-3.5" />
                  <span>{t.system.cloud.publicUrl}</span>
                </span>
                {cloud?.public_url && (
                  <Button
                    type="button"
                    size="icon-xs"
                    variant="ghost"
                    aria-label={t.system.logs.copy}
                    onClick={() => void handleCopyPublicUrl()}
                  >
                    {copied ? (
                      <Check className="text-emerald-700 dark:text-emerald-400" />
                    ) : (
                      <Copy className="text-muted-foreground" />
                    )}
                  </Button>
                )}
              </div>
              <p className="mt-1.5 font-mono text-xs break-all text-foreground">
                {cloud?.public_url || "-"}
              </p>
            </div>
          )}
        </div>
      </section>

      <Separator />

      <section className="grid gap-4 @xl:grid-cols-[minmax(200px,280px)_1fr] @xl:gap-8">
        <div className="space-y-1">
          <h3 className="text-sm font-medium">{t.system.cloud.save}</h3>
          <p className="text-sm break-all text-muted-foreground">
            {cloud?.is_configured
              ? cloud.cloud_url
              : t.system.cloud.unconfigured}
          </p>
        </div>

        <div className="min-w-0 max-w-lg">
          {loading ? (
            <FormFieldsSkeleton rows={1} />
          ) : (
            <form onSubmit={(e) => void handleSaveCloud(e)}>
              <FieldGroup>
                <Field>
                  <FieldLabel htmlFor="node-token">
                    {t.system.cloud.nodeToken}
                  </FieldLabel>
                  <Input
                    id="node-token"
                    type="password"
                    value={nodeToken}
                    onChange={(e) => setNodeToken(e.target.value)}
                    disabled={!canManage}
                    placeholder={
                      cloud?.token_prefix
                        ? `${cloud.token_prefix}••••••••`
                        : "nt_..."
                    }
                  />
                </Field>

                {canManage && (
                  <div className="flex flex-wrap items-center justify-end gap-2">
                    {cloud?.is_configured && (
                      <Button
                        type="button"
                        variant="destructive"
                        onClick={() => setUnlinkOpen(true)}
                      >
                        <Unlink data-icon="inline-start" />
                        <span>{t.system.cloud.unlink}</span>
                      </Button>
                    )}
                    <Button type="submit" disabled={saving}>
                      {saving && <Spinner data-icon="inline-start" />}
                      <span>{t.system.cloud.save}</span>
                    </Button>
                  </div>
                )}
              </FieldGroup>
            </form>
          )}
        </div>
      </section>

      <ConfirmSheet
        open={unlinkOpen}
        onClose={() => setUnlinkOpen(false)}
        onConfirm={() => void handleUnlink()}
        title={t.system.cloud.unlink}
        description={t.system.cloud.unlinkConfirm}
        loading={unlinking}
      />
    </div>
  )
}
