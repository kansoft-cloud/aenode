import * as React from "react"
import { Cable, Search } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Checkbox } from "@/components/ui/checkbox"
import { InputGroup, InputGroupAddon, InputGroupInput } from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { EmptyState } from "@/shared/components/empty-state"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { ListRowsSkeleton } from "@/shared/components/skeletons"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { IO_ROLE_ICON, useIORoleLabel } from "@/shared/lib/io-role"
import { listAvailableIOPoints } from "../operations-api"
import type { AvailableIOPoint } from "../types"

export { IO_ROLE_ICON, useIORoleLabel }

interface AttachIOSheetProps {
  open: boolean
  onClose: () => void
  deviceId?: string
  excludedIds: string[]
  onConfirm: (points: AvailableIOPoint[]) => Promise<void> | void
}

export function AttachIOSheet({
  open,
  onClose,
  deviceId,
  excludedIds,
  onConfirm,
}: AttachIOSheetProps) {
  const { t } = useI18n()
  const getRoleLabel = useIORoleLabel()
  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)
  const [draftMap, setDraftMap] = React.useState<Record<string, AvailableIOPoint>>({})
  const [submitting, setSubmitting] = React.useState(false)

  const {
    items: availableIO,
    loading,
    loadingMore,
    hasMore,
    loadMore,
  } = useCursorList(
    (cursor, signal) => listAvailableIOPoints(deviceId, debouncedSearch, cursor, undefined, signal),
    [deviceId, debouncedSearch],
    open
  )

  const [prevOpen, setPrevOpen] = React.useState(open)
  if (open !== prevOpen) {
    setPrevOpen(open)
    if (open) {
      setSearch("")
      setDraftMap({})
    }
  }

  const filtered = excludedIds.length > 0
    ? availableIO.filter((pt) => !excludedIds.includes(pt.id))
    : availableIO
  const draftCount = Object.keys(draftMap).length

  const handleConfirm = async () => {
    const picked = Object.values(draftMap)
    if (picked.length === 0) return
    setSubmitting(true)
    try {
      await onConfirm(picked)
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={t.operations.manage.attachIO}
      size="md"
    >
      <div className="flex flex-col gap-3">
        <InputGroup>
          <InputGroupAddon align="inline-start">
            <Search />
          </InputGroupAddon>
          <InputGroupInput
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder={t.operations.manage.searchIOPlaceholder}
          />
        </InputGroup>

        {loading ? (
          <ListRowsSkeleton count={5} compact />
        ) : filtered.length === 0 ? (
          <EmptyState
            icon={debouncedSearch.trim() ? Search : Cable}
            title={
              debouncedSearch.trim()
                ? t.common.noSearchResults
                : t.operations.manage.noAvailableIO
            }
          />
        ) : (
          <div className="flex h-72 flex-col gap-1 overflow-y-auto rounded-xl border p-1.5">
            {filtered.map((pt) => {
              const checked = Boolean(draftMap[pt.id])
              const RoleIcon = (pt.role && IO_ROLE_ICON[pt.role]) || Cable
              const meta = [pt.code, pt.controller?.name, getRoleLabel(pt.role)].filter(Boolean)
              return (
                <label
                  key={pt.id}
                  className="flex cursor-pointer items-center gap-2.5 rounded-lg px-2.5 py-2 transition-colors hover:bg-muted/65"
                >
                  <Checkbox
                    checked={checked}
                    onCheckedChange={(next) => {
                      setDraftMap((prev) => {
                        if (next) return { ...prev, [pt.id]: pt }
                        const copy = { ...prev }
                        delete copy[pt.id]
                        return copy
                      })
                    }}
                  />
                  <div className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/20 text-primary dark:bg-emerald-500/18 dark:text-emerald-400">
                    <RoleIcon className="size-4" />
                  </div>
                  <div className="min-w-0 flex-1">
                    <p className="truncate text-sm font-medium">{pt.name}</p>
                    <p className="truncate text-xs text-muted-foreground">
                      {meta.join(" · ")}
                    </p>
                  </div>
                </label>
              )
            })}
            <InfiniteScrollSentinel
              hasMore={hasMore}
              loadingMore={loadingMore}
              variant="compact"
              onLoadMore={() => void loadMore()}
            />
          </div>
        )}

        <div className="flex justify-end">
          <Button
            type="button"
            size="sm"
            disabled={submitting || draftCount === 0}
            onClick={() => void handleConfirm()}
          >
            {submitting && <Spinner data-icon="inline-start" />}
            <span>
              {t.operations.manage.attachIO}
              {draftCount > 0 ? ` (${draftCount})` : ""}
            </span>
          </Button>
        </div>
      </div>
    </ResponsiveSheet>
  )
}
