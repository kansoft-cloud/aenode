import * as React from "react"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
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
  fetchPage: (search: string, cursor?: string) => Promise<CursorPage<T>>
  fetchDeps?: React.DependencyList
  enabled?: boolean
  placeholder: string
  emptyText?: string
  className?: string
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
}: AsyncComboboxProps<T>) {
  const { t } = useI18n()
  const [query, setQuery] = React.useState("")
  const debouncedQuery = useDebouncedValue(query, 300)

  const { items, hasMore, loadingMore, loadMore } = useCursorList(
    (cursor) => fetchPage(debouncedQuery, cursor),
    [debouncedQuery, ...fetchDeps],
    enabled
  )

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
      items={items}
      value={value}
      itemToStringLabel={(item) => item.name}
      isItemEqualToValue={(a, b) => a.id === b.id}
      onValueChange={(val) => {
        onChange(val ?? null)
        if (!val) setQuery("")
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          setQuery(inputVal)
          if (inputVal === "") {
            onChange(null)
          }
        } else if (details.reason === "item-press") {
          setQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={placeholder}
        showClear={Boolean(value)}
        className={className ?? "w-full [&_input]:text-sm"}
      />
      <ComboboxContent className="pointer-events-auto">
        <ComboboxEmpty className="px-3 py-3">{emptyText ?? t.common.noSearchResults}</ComboboxEmpty>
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
              {item.name}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxContent>
    </Combobox>
  )
}
