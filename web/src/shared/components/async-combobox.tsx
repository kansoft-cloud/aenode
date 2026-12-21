import * as React from "react"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { isNearScrollBottom, useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import type { CursorPage } from "@/shared/lib/api-client"

export interface AsyncComboboxOption {
  id: string
  name: string
}

interface AsyncComboboxProps<T extends AsyncComboboxOption> {
  value: T | null
  onChange: (value: T | null) => void
  fetchPage: (search: string, cursor?: string, signal?: AbortSignal) => Promise<CursorPage<T>>
  fetchDeps?: React.DependencyList
  enabled?: boolean
  placeholder: string
  emptyText?: string
  className?: string
  contentClassName?: string
  pinnedOptions?: T[]
  renderItem?: (item: T) => React.ReactNode
  showClear?: boolean
  allowEmptyClear?: boolean
}

export function AsyncCombobox<T extends AsyncComboboxOption>({
  value,
  onChange,
  fetchPage,
  fetchDeps = [],
  enabled = true,
  placeholder,
  emptyText,
  className,
  contentClassName,
  pinnedOptions = [],
  renderItem,
  showClear = true,
  allowEmptyClear = true,
}: AsyncComboboxProps<T>) {
  const { t } = useI18n()
  const [query, setQuery] = React.useState("")
  const [hasOpened, setHasOpened] = React.useState(false)
  const debouncedQuery = useDebouncedValue(query, 300)

  const [prevEnabled, setPrevEnabled] = React.useState(enabled)
  if (prevEnabled !== enabled) {
    setPrevEnabled(enabled)
    if (!enabled) {
      setHasOpened(false)
    }
  }

  const { items, loading, hasMore, loadingMore, loadMore } = useCursorList(
    (cursor, signal) => fetchPage(debouncedQuery, cursor, signal),
    [debouncedQuery, ...fetchDeps],
    enabled && hasOpened
  )

  const displayItems = React.useMemo(() => {
    const showPinned = !debouncedQuery.trim() && pinnedOptions.length > 0
    if (!showPinned) {
      return items
    }
    const pinnedIds = new Set(pinnedOptions.map((o) => o.id))
    return [...pinnedOptions, ...items.filter((o) => !pinnedIds.has(o.id))]
  }, [debouncedQuery, items, pinnedOptions])

  // Stop native wheel/touchmove from reaching Dialog's document-level scroll lock
  const scrollListRef = React.useCallback((node: HTMLDivElement | null) => {
    if (!node) return
    const stop = (e: Event) => e.stopPropagation()
    node.addEventListener("wheel", stop, { passive: true })
    node.addEventListener("touchmove", stop, { passive: true })
    return () => {
      node.removeEventListener("wheel", stop)
      node.removeEventListener("touchmove", stop)
    }
  }, [])

  return (
    <Combobox
      filter={null}
      items={displayItems}
      value={value}
      itemToStringLabel={(item) => item.name}
      isItemEqualToValue={(a, b) => a.id === b.id}
      onOpenChange={(open) => {
        if (open) setHasOpened(true)
      }}
      onValueChange={(val) => {
        onChange(val ?? null)
        if (!val) setQuery("")
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          setQuery(inputVal)
          if (inputVal === "" && allowEmptyClear) {
            onChange(null)
          }
        } else if (details.reason === "item-press") {
          setQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={placeholder}
        showClear={showClear && Boolean(value)}
        className={className ?? "w-full [&_input]:text-sm"}
      />
      <ComboboxContent className={contentClassName ? `pointer-events-auto ${contentClassName}` : "pointer-events-auto"}>
        {loading && displayItems.length === 0 ? (
          <div className="flex items-center justify-center py-3">
            <Spinner />
          </div>
        ) : (
          <ComboboxEmpty className="px-3 py-3">{emptyText ?? t.common.noSearchResults}</ComboboxEmpty>
        )}
        <ComboboxList
          ref={scrollListRef}
          onScroll={(e) => {
            if (hasMore && !loadingMore && isNearScrollBottom(e.currentTarget)) {
              void loadMore()
            }
          }}
        >
          {(item: T) => (
            <ComboboxItem key={item.id} value={item}>
              {renderItem ? renderItem(item) : item.name}
            </ComboboxItem>
          )}
        </ComboboxList>
        {loadingMore && (
          <div className="flex items-center justify-center py-2">
            <Spinner />
          </div>
        )}
      </ComboboxContent>
    </Combobox>
  )
}
