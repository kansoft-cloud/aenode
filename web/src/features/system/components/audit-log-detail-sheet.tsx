import * as React from "react"
import { Check, Copy } from "lucide-react"
import { Button } from "@/components/ui/button"
import { useI18n } from "@/i18n"
import { DetailList, DetailRow } from "@/shared/components/detail-list"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { StatusBadge } from "@/shared/components/status-badge"
import { formatDateTimeFull } from "@/shared/lib/format"
import type { AuditLogItem } from "../types"

interface AuditLogDetailSheetProps {
  item: AuditLogItem | null
  onClose: () => void
  renderActorName: (item: AuditLogItem) => string
  renderStatusLabel: (status: string) => string
  renderActionLabel: (action: string) => string
  renderResourceLabel: (resourceType: string, resourceName?: string) => string
}

const KNOWN_METADATA_KEYS = ["ip_address", "user_agent", "via", "tunnel_id"] as const

function parseMetadataObject(raw: unknown): Record<string, unknown> | null {
  let val = raw
  if (typeof val === "string") {
    try {
      val = JSON.parse(val)
    } catch {
      return null
    }
  }
  if (typeof val === "object" && val !== null && !Array.isArray(val)) {
    return val as Record<string, unknown>
  }
  return null
}

function formatJsonValue(value: unknown): string {
  if (typeof value === "string") {
    try {
      return JSON.stringify(JSON.parse(value), null, 2)
    } catch {
      return value
    }
  }
  return JSON.stringify(value, null, 2)
}

function JsonBlock({ title, data }: { title: string; data: unknown }) {
  const { t } = useI18n()
  const [copied, setCopied] = React.useState(false)
  const formatted = React.useMemo(() => formatJsonValue(data), [data])

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(formatted)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1500)
    } catch {
      // Ignore clipboard errors in restricted contexts
    }
  }

  return (
    <div className="flex min-w-0 flex-col gap-1.5">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-medium text-muted-foreground">{title}</span>
        <Button
          type="button"
          variant="ghost"
          size="xs"
          className="h-6 gap-1 px-2 text-xs text-muted-foreground"
          onClick={handleCopy}
        >
          {copied ? <Check className="size-3" /> : <Copy className="size-3" />}
          <span>{copied ? t.system.logs.copied : t.system.logs.copy}</span>
        </Button>
      </div>
      <pre className="max-h-64 overflow-auto rounded-lg border bg-muted/40 p-3 font-mono text-xs leading-relaxed">
        {formatted}
      </pre>
    </div>
  )
}

export function AuditLogDetailSheet({
  item,
  onClose,
  renderActorName,
  renderStatusLabel,
  renderActionLabel,
  renderResourceLabel,
}: AuditLogDetailSheetProps) {
  const { locale, t, tErrorCode } = useI18n()

  const hasBefore = item?.before_data !== undefined && item?.before_data !== null
  const hasAfter = item?.after_data !== undefined && item?.after_data !== null
  const hasMetadata = item?.metadata !== undefined && item?.metadata !== null

  const reasonText =
    item && (item.error_code || item.reason)
      ? tErrorCode(item.error_code, item.reason)
      : ""

  const { knownMetaEntries, extraMeta } = React.useMemo(() => {
    if (!hasMetadata || !item) {
      return { knownMetaEntries: [] as Array<{ key: string; label: string; value: string }>, extraMeta: null as unknown }
    }
    const obj = parseMetadataObject(item.metadata)
    if (!obj) {
      return { knownMetaEntries: [], extraMeta: item.metadata }
    }

    const knownSet = new Set<string>(KNOWN_METADATA_KEYS)
    const entries: Array<{ key: string; label: string; value: string }> = []
    for (const key of KNOWN_METADATA_KEYS) {
      const rawVal = obj[key]
      if (rawVal === undefined || rawVal === null) continue
      const strVal = String(rawVal).trim()
      if (!strVal) continue
      const displayVal =
        key === "via" && strVal === "tunnel" ? t.system.logs.viaValues.tunnel : strVal
      entries.push({
        key,
        label: t.system.logs.metadataFields[key],
        value: displayVal,
      })
    }

    const leftover: Record<string, unknown> = {}
    for (const [k, v] of Object.entries(obj)) {
      if (!knownSet.has(k) && v !== undefined && v !== null) {
        leftover[k] = v
      }
    }

    return {
      knownMetaEntries: entries,
      extraMeta: Object.keys(leftover).length > 0 ? leftover : null,
    }
  }, [hasMetadata, item, t])

  return (
    <ResponsiveSheet
      open={item !== null}
      onClose={onClose}
      title={t.system.logs.detailTitle}
      size="lg"
    >
      {item && (
        <div className="flex flex-col gap-4 text-sm">
          <div className="flex items-center justify-between gap-2">
            <span className="text-sm text-muted-foreground tabular-nums">
              {formatDateTimeFull(item.created_at, locale)}
            </span>
            <StatusBadge
              tone={item.status === "failure" ? "danger" : "success"}
              label={renderStatusLabel(item.status)}
            />
          </div>

          <DetailList>
            <DetailRow
              label={t.system.logs.actor}
              value={renderActorName(item)}
              valueClassName="font-medium"
            />
            {item.actor_identifier && (
              <DetailRow
                label={t.system.logs.actorIdentifier}
                value={item.actor_identifier}
              />
            )}
            <DetailRow
              label={t.system.logs.action}
              value={renderActionLabel(item.action)}
            />
            <DetailRow
              label={t.system.logs.target}
              value={renderResourceLabel(item.resource_type, item.resource_name)}
            />
          </DetailList>

          {reasonText && (
            <div className="flex flex-col gap-1 rounded-lg border px-3.5 py-2.5">
              <span className="text-xs font-medium text-muted-foreground">
                {t.system.logs.reason}
              </span>
              <p className="text-sm break-words whitespace-pre-wrap">{reasonText}</p>
            </div>
          )}

          {(hasBefore || hasAfter) && (
            <div
              className={`grid grid-cols-1 gap-3 ${
                hasBefore && hasAfter ? "md:grid-cols-2" : ""
              }`}
            >
              {hasBefore && (
                <JsonBlock title={t.system.logs.beforeData} data={item.before_data} />
              )}
              {hasAfter && (
                <JsonBlock title={t.system.logs.afterData} data={item.after_data} />
              )}
            </div>
          )}

          {knownMetaEntries.length > 0 && (
            <div className="flex flex-col gap-1.5">
              <span className="text-xs font-medium text-muted-foreground">
                {t.system.logs.metadata}
              </span>
              <DetailList>
                {knownMetaEntries.map((entry) => (
                  <DetailRow
                    key={entry.key}
                    label={entry.label}
                    value={entry.value}
                    stacked={entry.key === "user_agent" ? true : undefined}
                  />
                ))}
              </DetailList>
            </div>
          )}

          {extraMeta !== null && (
            <JsonBlock title={t.system.logs.metadata} data={extraMeta} />
          )}
        </div>
      )}
    </ResponsiveSheet>
  )
}
