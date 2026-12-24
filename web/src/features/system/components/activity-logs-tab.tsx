import * as React from "react"
import { FileText, Filter, RefreshCw, RotateCcw } from "lucide-react"
import { toast } from "sonner"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent } from "@/components/ui/card"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@/components/ui/popover"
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
import { useIsMobile } from "@/hooks/use-mobile"
import { useI18n } from "@/i18n"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { EmptyState } from "@/shared/components/empty-state"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { ListRowsSkeleton, TableSkeleton } from "@/shared/components/skeletons"
import { StatusBadge } from "@/shared/components/status-badge"
import { formatDateTimeFull, formatDurationMs } from "@/shared/lib/format"
import { listActivityLogs } from "../system-api"
import type { ActivityLogItem } from "../types"
import { ActivityLogDetailSheet } from "./activity-log-detail-sheet"

type TimeRange = "all" | "today" | "7d" | "30d"

function computeFromDate(range: TimeRange): string | undefined {
  if (range === "all") return undefined
  const now = new Date()
  if (range === "today") {
    now.setHours(0, 0, 0, 0)
    return now.toISOString()
  }
  const days = range === "7d" ? 7 : 30
  now.setDate(now.getDate() - days)
  return now.toISOString()
}

function statusTone(status: string): "danger" | "success" | "neutral" {
  if (status === "failed" || status === "failure" || status === "error") return "danger"
  if (status === "success" || status === "fired") return "success"
  return "neutral"
}

function lookupLabel(map: Record<string, string>, raw: string): string {
  return map[raw] ?? raw.replaceAll("_", " ")
}

export function ActivityLogsTab({ headerTabs }: { headerTabs?: React.ReactNode }) {
  const { locale, t, tError, tErrorCode } = useI18n()
  const isMobile = useIsMobile()
  const tErrorRef = React.useRef(tError)
  React.useEffect(() => {
    tErrorRef.current = tError
  }, [tError])

  const [items, setItems] = React.useState<ActivityLogItem[]>([])
  const [loading, setLoading] = React.useState(true)
  const [cursorStack, setCursorStack] = React.useState<string[]>([])
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)

  const [sourceFilter, setSourceFilter] = React.useState<string>("all")
  const [statusFilter, setStatusFilter] = React.useState<string>("all")
  const [timeRange, setTimeRange] = React.useState<TimeRange>("all")
  const [filterOpen, setFilterOpen] = React.useState(false)
  const [selected, setSelected] = React.useState<ActivityLogItem | null>(null)
  const [refreshTick, setRefreshTick] = React.useState(0)

  const currentCursor = cursorStack[cursorStack.length - 1]
  const activeFilterCount =
    (sourceFilter !== "all" ? 1 : 0) +
    (statusFilter !== "all" ? 1 : 0) +
    (timeRange !== "all" ? 1 : 0)

  useDeferredEffect(async (signal) => {
    try {
      const res = await listActivityLogs(
        currentCursor,
        undefined,
        {
          sourceType: sourceFilter === "all" ? undefined : sourceFilter,
          status: statusFilter === "all" ? undefined : statusFilter,
          fromDate: computeFromDate(timeRange),
        },
        signal
      )
      if (signal.aborted) return
      setItems(res.items)
      setNextCursor(res.next_cursor)
      setHasMore(res.has_more)
    } catch (err) {
      if (!signal.aborted) toast.error(tErrorRef.current(err))
    } finally {
      if (!signal.aborted) setLoading(false)
    }
  }, [currentCursor, sourceFilter, statusFilter, timeRange, refreshTick])

  const resetFilters = () => {
    setLoading(true)
    setSourceFilter("all")
    setStatusFilter("all")
    setTimeRange("all")
    setCursorStack([])
  }

  const updateSource = (val: string) => {
    setLoading(true)
    setSourceFilter(val)
    setCursorStack([])
  }

  const updateStatus = (val: string) => {
    setLoading(true)
    setStatusFilter(val)
    setCursorStack([])
  }

  const updateTimeRange = (val: string) => {
    setLoading(true)
    setTimeRange(val as TimeRange)
    setCursorStack([])
  }

  const renderSourceLabel = (sourceType: string) =>
    lookupLabel(t.system.logs.sources, sourceType)

  const renderStatusLabel = (status: string) =>
    lookupLabel(t.system.logs.statuses, status)

  const renderActionLabel = (actionType: string) =>
    lookupLabel(t.system.logs.actions, actionType)

  const renderTargetText = (item: ActivityLogItem) => {
    const act = renderActionLabel(item.action_type)
    return item.target_name ? `${act} · ${item.target_name}` : act
  }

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

  const filterTrigger = (
    <Button
      type="button"
      variant="outline"
      size="default"
      onClick={isMobile ? () => setFilterOpen(true) : undefined}
    >
      <Filter data-icon="inline-start" />
      <span>{t.system.logs.filters}</span>
      {activeFilterCount > 0 && (
        <Badge variant="secondary" className="ml-1 h-4 px-1.5 text-[10px] tabular-nums">
          {activeFilterCount}
        </Badge>
      )}
    </Button>
  )

  const filterFields = (
    <FieldGroup>
      <Field>
        <FieldLabel>{t.system.logs.source}</FieldLabel>
        <Select value={sourceFilter} onValueChange={updateSource}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value="all">{t.system.logs.allSources}</SelectItem>
              <SelectItem value="automation_rule">{t.system.logs.sources.automation_rule}</SelectItem>
              <SelectItem value="scene">{t.system.logs.sources.scene}</SelectItem>
              <SelectItem value="manual">{t.system.logs.sources.manual}</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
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
              <SelectItem value="success">{t.system.logs.statuses.success}</SelectItem>
              <SelectItem value="failed">{t.system.logs.statuses.failed}</SelectItem>
              <SelectItem value="skipped">{t.system.logs.statuses.skipped}</SelectItem>
              <SelectItem value="stopped">{t.system.logs.statuses.stopped}</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
      </Field>

      <Field>
        <FieldLabel>{t.system.logs.timeRange}</FieldLabel>
        <Select value={timeRange} onValueChange={updateTimeRange}>
          <SelectTrigger>
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value="all">{t.system.logs.timeRanges.all}</SelectItem>
              <SelectItem value="today">{t.system.logs.timeRanges.today}</SelectItem>
              <SelectItem value="7d">{t.system.logs.timeRanges["7d"]}</SelectItem>
              <SelectItem value="30d">{t.system.logs.timeRanges["30d"]}</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
      </Field>
    </FieldGroup>
  )

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      {/* Toolbar */}
      <div className="flex shrink-0 flex-col gap-2 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between">
        <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
          {headerTabs}
          <div className="flex items-center justify-between gap-2 sm:justify-start">
            <div className="flex items-center gap-2">
              {isMobile ? (
                filterTrigger
              ) : (
                <Popover open={filterOpen} onOpenChange={setFilterOpen}>
                  <PopoverTrigger asChild>{filterTrigger}</PopoverTrigger>
                  <PopoverContent align="start" className="w-80 p-4">
                    <div className="flex flex-col gap-4">
                      <div className="flex items-center justify-between">
                        <span className="text-sm font-semibold">{t.system.logs.filters}</span>
                        {activeFilterCount > 0 && (
                          <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={resetFilters}
                          >
                            <RotateCcw data-icon="inline-start" />
                            <span>{t.system.logs.resetFilters}</span>
                          </Button>
                        )}
                      </div>
                      {filterFields}
                    </div>
                  </PopoverContent>
                </Popover>
              )}

              {activeFilterCount > 0 && (
                <Button type="button" variant="ghost" size="default" onClick={resetFilters}>
                  <RotateCcw data-icon="inline-start" />
                  <span>{t.system.logs.resetFilters}</span>
                </Button>
              )}
            </div>

            <Button
              type="button"
              variant="outline"
              size="default"
              className="sm:hidden"
              disabled={loading}
              onClick={() => {
                setLoading(true)
                setRefreshTick((n) => n + 1)
              }}
            >
              {loading ? <Spinner data-icon="inline-start" /> : <RefreshCw data-icon="inline-start" />}
              <span>{t.system.logs.refresh}</span>
            </Button>
          </div>
        </div>

        <Button
          type="button"
          variant="outline"
          size="default"
          className="hidden sm:inline-flex"
          disabled={loading}
          onClick={() => {
            setLoading(true)
            setRefreshTick((n) => n + 1)
          }}
        >
          {loading ? <Spinner data-icon="inline-start" /> : <RefreshCw data-icon="inline-start" />}
          <span>{t.system.logs.refresh}</span>
        </Button>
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
      ) : items.length === 0 ? (
        <EmptyState icon={FileText} title={t.automations.logs.empty} />
      ) : (
        <>
          {/* Mobile List */}
          <div className="flex min-h-0 flex-1 flex-col gap-2.5 md:hidden">
            <div className="-mx-4 -mt-1 flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-1">
              {items.map((item) => (
                <Card
                  key={item.id}
                  size="sm"
                  className="shrink-0 cursor-pointer transition-colors active:bg-muted/50"
                  onClick={() => setSelected(item)}
                >
                  <CardContent className="flex flex-col gap-1.5">
                    <div className="flex items-start justify-between gap-2">
                      <span className="min-w-0 truncate text-sm font-medium">
                        {item.source_name}
                      </span>
                      <StatusBadge
                        tone={statusTone(item.status)}
                        label={renderStatusLabel(item.status)}
                      />
                    </div>
                    <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                      <span className="min-w-0 truncate">
                        {renderSourceLabel(item.source_type)} ·{" "}
                        {item.error_code || item.error_message
                          ? tErrorCode(item.error_code, item.error_message)
                          : renderTargetText(item)}
                      </span>
                      <span className="shrink-0 tabular-nums">
                        {formatDateTimeFull(item.created_at, locale)}
                      </span>
                    </div>
                  </CardContent>
                </Card>
              ))}
            </div>

            <div className="flex shrink-0 items-center justify-center pt-1 pb-2">
              {paginationControls}
            </div>
          </div>

          {/* Desktop Table: scroll only TableBody, fixed footer pagination */}
          <Card className="hidden min-h-0 flex-1 flex-col gap-0 overflow-hidden p-0 md:flex">
            <div className="min-h-0 flex-1 [&_[data-slot=table-container]]:h-full [&_[data-slot=table-container]]:overflow-y-auto">
              <Table>
                <TableHeader className="sticky top-0 z-10 bg-card text-xs font-medium shadow-[inset_0_-1px_0_var(--border)]">
                  <TableRow className="hover:bg-transparent">
                    <TableHead className="w-48 pl-4 whitespace-nowrap">{t.system.logs.time}</TableHead>
                    <TableHead>{t.system.logs.source}</TableHead>
                    <TableHead>{t.system.logs.details}</TableHead>
                    <TableHead className="w-28 text-right">{t.system.logs.duration}</TableHead>
                    <TableHead className="w-36 pr-4 text-right">{t.system.logs.status}</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {items.map((item) => (
                    <TableRow
                      key={item.id}
                      className="cursor-pointer text-sm"
                      onClick={() => setSelected(item)}
                    >
                      <TableCell className="pl-4 whitespace-nowrap text-muted-foreground tabular-nums">
                        {formatDateTimeFull(item.created_at, locale)}
                      </TableCell>
                      <TableCell>
                        <div className="flex items-center gap-2">
                          <Badge variant="outline" className="shrink-0 text-xs font-medium">
                            {renderSourceLabel(item.source_type)}
                          </Badge>
                          <span className="truncate font-medium">{item.source_name}</span>
                        </div>
                      </TableCell>
                      <TableCell className="max-w-md truncate text-muted-foreground">
                        {item.error_code || item.error_message
                          ? tErrorCode(item.error_code, item.error_message)
                          : renderTargetText(item)}
                      </TableCell>
                      <TableCell className="text-right text-muted-foreground tabular-nums">
                        {formatDurationMs(item.duration_ms, locale, true)}
                      </TableCell>
                      <TableCell className="pr-4 text-right">
                        <StatusBadge
                          tone={statusTone(item.status)}
                          label={renderStatusLabel(item.status)}
                        />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            </div>
            <div className="flex shrink-0 items-center justify-between border-t bg-card px-4 py-2.5 text-xs text-muted-foreground">
              <span className="tabular-nums">
                {t.system.logs.showingCount.replace("{{count}}", String(items.length))}
              </span>
              {paginationControls}
            </div>
          </Card>
        </>
      )}

      {/* Mobile Filter Drawer */}
      <ResponsiveSheet
        open={isMobile && filterOpen}
        onClose={() => setFilterOpen(false)}
        title={t.system.logs.filters}
        size="sm"
        footer={
          <div className="flex w-full items-center justify-between gap-2">
            <Button type="button" variant="ghost" onClick={resetFilters}>
              {t.system.logs.resetFilters}
            </Button>
            <Button type="button" onClick={() => setFilterOpen(false)}>
              {t.system.logs.applyFilters}
            </Button>
          </div>
        }
      >
        {filterFields}
      </ResponsiveSheet>

      {/* Detail Sheet */}
      <ActivityLogDetailSheet
        item={selected}
        onClose={() => setSelected(null)}
        statusTone={statusTone}
        renderStatusLabel={renderStatusLabel}
        renderSourceLabel={renderSourceLabel}
        renderTargetText={renderTargetText}
        renderActionLabel={renderActionLabel}
      />
    </div>
  )
}
