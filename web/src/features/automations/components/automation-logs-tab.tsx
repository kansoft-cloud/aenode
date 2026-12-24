import * as React from "react"
import { FileText, Filter, RefreshCw, RotateCcw, Search, Trash2 } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useI18n } from "@/i18n"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { DetailList, DetailRow } from "@/shared/components/detail-list"
import { EmptyState } from "@/shared/components/empty-state"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { ListRowsSkeleton, TableSkeleton } from "@/shared/components/skeletons"
import { StatusBadge } from "@/shared/components/status-badge"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { formatDateTimeFull, formatDateTimeShort } from "@/shared/lib/format"
import { clearAutomationLogs, listAutomationLogs } from "../automations-api"
import type { ExecutionLogItem } from "../types"

interface AutomationLogsTabProps {
  canClear?: boolean
}

function statusTone(status: string): "danger" | "success" | "neutral" {
  if (status === "error") return "danger"
  if (status === "fired") return "success"
  return "neutral"
}

export function AutomationLogsTab({ canClear = false }: AutomationLogsTabProps) {
  const { locale, t, tError, tErrorCode } = useI18n()
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  const [logs, setLogs] = React.useState<ExecutionLogItem[]>([])
  const [loading, setLoading] = React.useState(true)
  const [clearOpen, setClearOpen] = React.useState(false)
  const [cursorStack, setCursorStack] = React.useState<string[]>([])
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)

  const [searchInput, setSearchInput] = React.useState("")
  const debouncedSearch = useDebouncedValue(searchInput.trim(), 300)
  const [statusFilter, setStatusFilter] = React.useState<string>("all")
  const [filterSheetOpen, setFilterSheetOpen] = React.useState(false)
  const [selected, setSelected] = React.useState<ExecutionLogItem | null>(null)
  const [refreshTick, setRefreshTick] = React.useState(0)

  const currentCursor = cursorStack[cursorStack.length - 1]
  const activeFilterCount =
    (debouncedSearch !== "" ? 1 : 0) + (statusFilter !== "all" ? 1 : 0)

  useDeferredEffect(async (signal) => {
    try {
      const page = await listAutomationLogs(
        currentCursor,
        undefined,
        {
          search: debouncedSearch || undefined,
          status: statusFilter === "all" ? undefined : statusFilter,
        },
        signal
      )
      if (signal.aborted) return
      setLogs(page.items)
      setNextCursor(page.next_cursor)
      setHasMore(page.has_more)
    } catch (err) {
      if (!signal.aborted) toast.error(tErrorRef.current(err))
    } finally {
      if (!signal.aborted) setLoading(false)
    }
  }, [currentCursor, debouncedSearch, statusFilter, refreshTick])

  const resetFilters = () => {
    setLoading(true)
    setSearchInput("")
    setStatusFilter("all")
    setCursorStack([])
  }

  const updateSearch = (val: string) => {
    setLoading(true)
    setSearchInput(val)
    setCursorStack([])
  }

  const updateStatus = (val: string) => {
    setLoading(true)
    setStatusFilter(val)
    setCursorStack([])
  }

  const renderStatusLabel = (status: string) =>
    (t.system.logs.statuses as Record<string, string>)[status] ?? status.replaceAll("_", " ")

  const paginationControls = (
    <div className="flex items-center gap-2 text-xs text-muted-foreground">
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={cursorStack.length === 0 || loading}
        onClick={() => {
          setLoading(true)
          setCursorStack((prev) => prev.slice(0, -1))
        }}
      >
        {t.common.prev}
      </Button>
      <span className="tabular-nums">
        {t.system.logs.page.replace("{{page}}", String(cursorStack.length + 1))}
      </span>
      <Button
        type="button"
        variant="outline"
        size="sm"
        disabled={!hasMore || !nextCursor || loading}
        onClick={() => {
          if (!nextCursor) return
          setLoading(true)
          setCursorStack((prev) => [...prev, nextCursor])
        }}
      >
        {t.common.next}
      </Button>
    </div>
  )

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      {/* Toolbar */}
      <div className="flex shrink-0 flex-wrap items-center justify-between gap-2">
        {/* Desktop filters */}
        <div className="hidden flex-wrap items-center gap-2 md:flex">
          <div className="relative w-64">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-3.5 -translate-y-1/2 text-muted-foreground" />
            <Input
              value={searchInput}
              onChange={(e) => updateSearch(e.target.value)}
              placeholder={t.system.logs.searchRulePlaceholder}
              className="h-8 pl-8 text-sm"
            />
          </div>

          <Select value={statusFilter} onValueChange={updateStatus}>
            <SelectTrigger className="w-44">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectGroup>
                <SelectItem value="all">{t.system.logs.allStatuses}</SelectItem>
                <SelectItem value="fired">{t.system.logs.statuses.fired}</SelectItem>
                <SelectItem value="skipped">{t.system.logs.statuses.skipped}</SelectItem>
                <SelectItem value="error">{t.system.logs.statuses.error}</SelectItem>
              </SelectGroup>
            </SelectContent>
          </Select>

          {activeFilterCount > 0 && (
            <Button type="button" variant="ghost" size="default" onClick={resetFilters}>
              <RotateCcw data-icon="inline-start" />
              <span>{t.system.logs.resetFilters}</span>
            </Button>
          )}
        </div>

        {/* Mobile filter trigger */}
        <div className="flex items-center gap-2 md:hidden">
          <Button
            type="button"
            variant="outline"
            size="default"
            onClick={() => setFilterSheetOpen(true)}
          >
            <Filter data-icon="inline-start" />
            <span>{t.system.logs.filters}</span>
            {activeFilterCount > 0 && (
              <Badge variant="secondary" className="ml-1 h-4 px-1.5 text-[10px] tabular-nums">
                {activeFilterCount}
              </Badge>
            )}
          </Button>
          {activeFilterCount > 0 && (
            <Button type="button" variant="ghost" size="default" onClick={resetFilters}>
              <RotateCcw data-icon="inline-start" />
              <span>{t.system.logs.resetFilters}</span>
            </Button>
          )}
        </div>

        <div className="flex items-center gap-2">
          <Button
            type="button"
            variant="outline"
            size="default"
            disabled={loading}
            onClick={() => {
              setLoading(true)
              setRefreshTick((n) => n + 1)
            }}
          >
            {loading ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <RefreshCw data-icon="inline-start" />
            )}
            <span>{t.system.logs.refresh}</span>
          </Button>

          {canClear && logs.length > 0 && (
            <Button
              type="button"
              variant="destructive"
              size="default"
              onClick={() => setClearOpen(true)}
            >
              <Trash2 data-icon="inline-start" />
              <span>{t.automations.logs.clear}</span>
            </Button>
          )}
        </div>
      </div>

      {/* Content */}
      {loading ? (
        <>
          <div className="md:hidden">
            <ListRowsSkeleton count={6} />
          </div>
          <div className="hidden md:block">
            <TableSkeleton rows={8} cols={5} />
          </div>
        </>
      ) : logs.length === 0 ? (
        <EmptyState icon={FileText} title={t.automations.logs.empty} />
      ) : (
        <>
          {/* Mobile List */}
          <div className="flex flex-col gap-2.5 md:hidden">
            {logs.map((log) => (
              <Card
                key={log.id}
                size="sm"
                className="cursor-pointer transition-colors active:bg-muted/50"
                onClick={() => setSelected(log)}
              >
                <CardContent className="flex flex-col gap-1.5">
                  <div className="flex items-start justify-between gap-2">
                    <span className="min-w-0 truncate text-sm font-medium">{log.automation_name}</span>
                    <StatusBadge
                      tone={statusTone(log.status)}
                      label={renderStatusLabel(log.status)}
                    />
                  </div>
                  <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                    <span className="min-w-0 truncate">
                      {log.reason
                        ? tErrorCode(log.reason, log.reason)
                        : `${log.duration_ms} ms`}
                    </span>
                    <span className="shrink-0 tabular-nums">
                      {formatDateTimeShort(log.triggered_at, locale)}
                    </span>
                  </div>
                </CardContent>
              </Card>
            ))}

            <div className="flex items-center justify-center pt-1">
              {paginationControls}
            </div>
          </div>

          {/* Desktop Table: scroll only TableBody, fixed footer pagination */}
          <Card className="hidden min-h-0 flex-1 flex-col overflow-hidden p-0 md:flex">
            <div className="min-h-0 flex-1 [&_[data-slot=table-container]]:h-full [&_[data-slot=table-container]]:overflow-y-auto">
              <Table>
                <TableHeader className="sticky top-0 z-10 bg-card shadow-[inset_0_-1px_0_var(--border)]">
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="w-40 pl-4">{t.system.logs.time}</TableHead>
                    <TableHead>{t.system.logs.rule}</TableHead>
                    <TableHead>{t.system.logs.details}</TableHead>
                    <TableHead className="w-28 text-right">{t.system.logs.duration}</TableHead>
                    <TableHead className="w-36 pr-4 text-right">{t.system.logs.status}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {logs.map((log) => (
                    <TableRow
                      key={log.id}
                      className="cursor-pointer"
                      onClick={() => setSelected(log)}
                    >
                      <TableCell className="pl-4 text-xs text-muted-foreground tabular-nums">
                        {formatDateTimeShort(log.triggered_at, locale)}
                      </TableCell>
                      <TableCell className="font-medium">{log.automation_name}</TableCell>
                      <TableCell className="max-w-md truncate text-muted-foreground">
                        {log.reason ? tErrorCode(log.reason, log.reason) : "—"}
                      </TableCell>
                      <TableCell className="text-right text-xs text-muted-foreground tabular-nums">
                        {log.duration_ms} ms
                      </TableCell>
                      <TableCell className="pr-4 text-right">
                        <StatusBadge
                          tone={statusTone(log.status)}
                          label={renderStatusLabel(log.status)}
                        />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
            <div className="flex shrink-0 items-center justify-between border-t bg-card px-4 py-2.5 text-xs text-muted-foreground">
              <span className="tabular-nums">
                {t.system.logs.showingCount.replace("{{count}}", String(logs.length))}
              </span>
              {paginationControls}
            </div>
          </Card>
        </>
      )}

      {/* Mobile Filter Drawer */}
      <ResponsiveSheet
        open={filterSheetOpen}
        onClose={() => setFilterSheetOpen(false)}
        title={t.system.logs.filters}
        size="sm"
        footer={
          <div className="flex w-full items-center justify-between gap-2">
            <Button type="button" variant="ghost" onClick={resetFilters}>
              {t.system.logs.resetFilters}
            </Button>
            <Button type="button" onClick={() => setFilterSheetOpen(false)}>
              {t.system.logs.applyFilters}
            </Button>
          </div>
        }
      >
        <FieldGroup>
          <Field>
            <FieldLabel>{t.system.logs.rule}</FieldLabel>
            <Input
              value={searchInput}
              onChange={(e) => updateSearch(e.target.value)}
              placeholder={t.system.logs.searchRulePlaceholder}
            />
          </Field>

          <Field>
            <FieldLabel>{t.system.logs.status}</FieldLabel>
            <Select value={statusFilter} onValueChange={updateStatus}>
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectGroup>
                  <SelectItem value="all">{t.system.logs.allStatuses}</SelectItem>
                  <SelectItem value="fired">{t.system.logs.statuses.fired}</SelectItem>
                  <SelectItem value="skipped">{t.system.logs.statuses.skipped}</SelectItem>
                  <SelectItem value="error">{t.system.logs.statuses.error}</SelectItem>
                </SelectGroup>
              </SelectContent>
            </Select>
          </Field>
        </FieldGroup>
      </ResponsiveSheet>

      {/* Detail Sheet */}
      <ResponsiveSheet
        open={selected !== null}
        onClose={() => setSelected(null)}
        title={t.system.logs.detailTitle}
        size="sm"
      >
        {selected && (
          <div className="flex flex-col gap-4 text-sm">
            <div className="flex items-center justify-between gap-2">
              <span className="text-sm text-muted-foreground tabular-nums">
                {formatDateTimeFull(selected.triggered_at, locale)}
              </span>
              <StatusBadge
                tone={statusTone(selected.status)}
                label={renderStatusLabel(selected.status)}
              />
            </div>

            <DetailList>
              <DetailRow
                label={t.system.logs.rule}
                value={selected.automation_name}
                valueClassName="font-medium"
              />
              <DetailRow
                label={t.system.logs.duration}
                value={`${selected.duration_ms} ms`}
                valueClassName="tabular-nums"
              />
            </DetailList>

            {selected.reason && (
              <div className="flex flex-col gap-1 rounded-lg border px-3.5 py-2.5">
                <span className="text-xs font-medium text-muted-foreground">
                  {t.system.logs.reason}
                </span>
                <p className="text-sm break-words whitespace-pre-wrap">
                  {tErrorCode(selected.reason, selected.reason)}
                </p>
              </div>
            )}
          </div>
        )}
      </ResponsiveSheet>

      <ConfirmSheet
        open={clearOpen}
        onClose={() => setClearOpen(false)}
        onConfirm={() => {
          void clearAutomationLogs().then(() => {
            setClearOpen(false)
            setCursorStack([])
            setLogs([])
            setHasMore(false)
            setNextCursor(undefined)
            setRefreshTick((n) => n + 1)
          })
        }}
        title={t.automations.logs.clear}
        description={t.automations.logs.clearConfirm}
      />
    </div>
  )
}
