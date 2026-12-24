import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { Skeleton } from "@/components/ui/skeleton"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { cn } from "@/lib/utils"

const GRID_CLASS: Record<180 | 220 | 240 | 280, string> = {
  180: "grid grid-cols-2 gap-2.5 sm:grid-cols-[repeat(auto-fill,minmax(min(100%,180px),1fr))] sm:gap-3",
  220: "grid grid-cols-[repeat(auto-fill,minmax(min(100%,220px),1fr))] gap-2.5",
  240: "grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-2.5",
  280: "grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3",
}

export function CardGridSkeleton({
  count = 6,
  minWidth = 280,
  compact = false,
  className,
}: {
  count?: number
  minWidth?: 180 | 220 | 240 | 280
  compact?: boolean
  className?: string
}) {
  if (minWidth === 180) {
    return (
      <div className={cn(GRID_CLASS[minWidth], className)}>
        {Array.from({ length: count }).map((_, i) => (
          <Card key={i} size="sm" className="min-h-[128px] justify-between">
            <div className="flex flex-1 flex-col justify-between gap-3 px-3">
              <div className="flex min-h-10 items-center justify-between gap-2">
                <Skeleton className="size-10 shrink-0 rounded-xl" />
                <Skeleton className="h-6 w-11 shrink-0 rounded-full" />
              </div>
              <div className="flex flex-col gap-1.5">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-3 w-1/2" />
              </div>
            </div>
          </Card>
        ))}
      </div>
    )
  }

  return (
    <div className={cn(GRID_CLASS[minWidth], className)}>
      {Array.from({ length: count }).map((_, i) => (
        <Card key={i} size="sm" className="justify-between">
          <CardHeader className="gap-2">
            <div className="flex items-start justify-between gap-2">
              <div className="flex min-w-0 flex-1 flex-col gap-1.5">
                <Skeleton className="h-4 w-3/4" />
                <Skeleton className="h-3 w-1/2" />
              </div>
              <Skeleton className="h-5 w-14 shrink-0 rounded-full" />
            </div>
          </CardHeader>
          {!compact && (
            <CardContent className="pt-0">
              <div className="flex items-center justify-between gap-2 border-t pt-3">
                <Skeleton className="h-4 w-16" />
                <Skeleton className="h-8 w-20 rounded-md" />
              </div>
            </CardContent>
          )}
        </Card>
      ))}
    </div>
  )
}

export function ListRowsSkeleton({
  count = 5,
  compact = false,
  className,
}: {
  count?: number
  compact?: boolean
  className?: string
}) {
  return (
    <div className={cn("flex flex-col gap-2", className)}>
      {Array.from({ length: count }).map((_, i) => (
        <div
          key={i}
          className={cn(
            "flex items-center gap-3 rounded-lg border border-border/60 bg-card/50",
            compact ? "px-2.5 py-2" : "p-3"
          )}
        >
          <Skeleton className={cn("shrink-0 rounded-lg", compact ? "size-8" : "size-9")} />
          <div className="flex min-w-0 flex-1 flex-col gap-1.5">
            <Skeleton className="h-3.5 w-2/5" />
            <Skeleton className="h-3 w-3/5" />
          </div>
          <Skeleton className="h-5 w-14 shrink-0 rounded-full" />
        </div>
      ))}
    </div>
  )
}

export function TableSkeleton({
  rows = 6,
  cols = 5,
}: {
  rows?: number
  cols?: number
}) {
  return (
    <>
      <ListRowsSkeleton count={rows} className="md:hidden" />
      <Card className="hidden overflow-hidden p-0 md:block">
        <Table>
          <TableHeader>
            <TableRow>
              {Array.from({ length: cols }).map((_, c) => (
                <TableHead key={c}>
                  <Skeleton className="h-3.5 w-20" />
                </TableHead>
              ))}
            </TableRow>
          </TableHeader>
          <TableBody>
            {Array.from({ length: rows }).map((_, r) => (
              <TableRow key={r}>
                {Array.from({ length: cols }).map((_, c) => (
                  <TableCell key={c}>
                    <Skeleton
                      className={cn(
                        "h-4",
                        c === 0 ? "w-28" : c === cols - 1 ? "ml-auto w-20" : "w-24"
                      )}
                    />
                  </TableCell>
                ))}
              </TableRow>
            ))}
          </TableBody>
        </Table>
      </Card>
    </>
  )
}

export function FormFieldsSkeleton({ rows = 3 }: { rows?: number }) {
  return (
    <div className="flex flex-col gap-4">
      {Array.from({ length: rows }).map((_, i) => (
        <div key={i} className="flex flex-col gap-2">
          <Skeleton className="h-3.5 w-28" />
          <Skeleton className={i === rows - 1 && rows >= 3 ? "h-32 w-full" : "h-9 w-full"} />
        </div>
      ))}
    </div>
  )
}

export function FormDetailSkeleton({
  showRightTabs = false,
}: {
  showRightTabs?: boolean
}) {
  return (
    <div className="flex min-h-0 w-full flex-1 flex-col gap-4 @2xl:flex-row">
      <Card size="sm" className="@2xl:w-80 @2xl:flex-none">
        <CardHeader>
          <Skeleton className="h-5 w-32" />
        </CardHeader>
        <CardContent>
          <FormFieldsSkeleton rows={4} />
        </CardContent>
      </Card>

      <Card size="sm" className="min-h-0 flex-1">
        <CardHeader>
          {showRightTabs ? (
            <>
              <Skeleton className="h-5 w-36 @2xl:hidden" />
              <div className="hidden gap-1.5 @2xl:flex">
                <Skeleton className="h-8 w-24 rounded-md" />
                <Skeleton className="h-8 w-24 rounded-md" />
              </div>
            </>
          ) : (
            <Skeleton className="h-5 w-36" />
          )}
        </CardHeader>
        <CardContent>
          <ListRowsSkeleton count={4} compact />
        </CardContent>
      </Card>
    </div>
  )
}

export function OverviewSkeleton() {
  return (
    <div className="flex flex-col gap-4 lg:gap-5">
      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 lg:gap-5">
        <Card className="lg:col-span-6 xl:col-span-5">
          <CardContent className="flex h-36 flex-col justify-between gap-3 py-4">
            <div className="flex items-center gap-4">
              <Skeleton className="size-16 shrink-0 rounded-full" />
              <div className="flex flex-1 flex-col gap-1.5">
                <Skeleton className="h-3.5 w-24" />
                <Skeleton className="h-5 w-36" />
                <Skeleton className="h-5 w-20 rounded-full" />
              </div>
            </div>
            <div className="flex items-center justify-between border-t pt-2.5">
              <Skeleton className="h-3.5 w-28" />
              <Skeleton className="h-3.5 w-16" />
            </div>
          </CardContent>
        </Card>

        <Card className="hidden lg:col-span-6 lg:block xl:col-span-7">
          <CardContent className="flex h-36 flex-col justify-between gap-3 py-4">
            <Skeleton className="h-3.5 w-36" />
            <div className="grid grid-cols-3 gap-3">
              {Array.from({ length: 3 }).map((_, i) => (
                <div key={i} className="flex items-center gap-3">
                  <Skeleton className="size-14 shrink-0 rounded-full" />
                  <div className="flex flex-1 flex-col gap-1.5">
                    <Skeleton className="h-4 w-12" />
                    <Skeleton className="h-3 w-20" />
                  </div>
                </div>
              ))}
            </div>
            <div className="flex justify-between border-t pt-2.5">
              <Skeleton className="h-3.5 w-36" />
              <Skeleton className="h-3.5 w-36" />
            </div>
          </CardContent>
        </Card>
      </div>

      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4 lg:gap-4">
        {Array.from({ length: 4 }).map((_, i) => (
          <Card key={i} size="sm">
            <CardContent className="flex h-24 flex-col justify-between py-3">
              <Skeleton className="h-3.5 w-24" />
              <Skeleton className="h-7 w-16" />
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-12 lg:gap-5">
        <Card className="lg:col-span-7">
          <CardHeader>
            <Skeleton className="h-5 w-40" />
          </CardHeader>
          <CardContent>
            <Skeleton className="h-56 w-full rounded-lg" />
          </CardContent>
        </Card>
        <Card className="lg:col-span-5">
          <CardHeader>
            <Skeleton className="h-5 w-36" />
          </CardHeader>
          <CardContent>
            <ListRowsSkeleton count={6} compact />
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
