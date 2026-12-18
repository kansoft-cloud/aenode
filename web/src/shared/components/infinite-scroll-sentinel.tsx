import { useInfiniteScrollTrigger } from "@/shared/hooks/use-cursor-list"
import { CardGridSkeleton, ListRowsSkeleton } from "./skeletons"

export type InfiniteScrollVariant = "card" | "card-sm" | "card-md" | "row" | "compact"

interface InfiniteScrollSentinelProps {
  hasMore: boolean
  loadingMore: boolean
  onLoadMore: () => void
  variant?: InfiniteScrollVariant
  count?: number
}

export function InfiniteScrollSentinel({
  hasMore,
  loadingMore,
  onLoadMore,
  variant = "row",
  count,
}: InfiniteScrollSentinelProps) {
  const sentinelRef = useInfiniteScrollTrigger(
    onLoadMore,
    hasMore && !loadingMore
  )

  if (!hasMore && !loadingMore) return null

  if (loadingMore) {
    return (
      <div className="pt-2">
        {variant === "card-sm" ? (
          <CardGridSkeleton minWidth={220} compact count={count ?? 3} />
        ) : variant === "card-md" ? (
          <CardGridSkeleton minWidth={240} compact count={count ?? 3} />
        ) : variant === "card" ? (
          <CardGridSkeleton minWidth={280} compact count={count ?? 3} />
        ) : (
          <ListRowsSkeleton compact={variant === "compact"} count={count ?? 2} />
        )}
      </div>
    )
  }

  return <div ref={sentinelRef} className="h-4" />
}
