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
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { isNearScrollBottom } from "@/shared/hooks/use-cursor-list"
import {
  getIOPoint,
  listAvailableScenes,
  searchIOPoints,
} from "../automations-api"
import type { NamedRef, SceneItem, SimpleIOPoint } from "../types"

function formatPointLabel(pt: SimpleIOPoint): string {
  return pt.code ? `${pt.name} (${pt.code})` : pt.name
}

interface IOPointComboboxProps {
  value?: string
  fallbackTarget?: NamedRef
  initialItems: SimpleIOPoint[]
  accessMode?: string
  onSelect: (pt: SimpleIOPoint) => void
  onHydrate?: (pt: SimpleIOPoint) => void
}

export function IOPointCombobox({
  value,
  fallbackTarget,
  initialItems,
  accessMode,
  onSelect,
  onHydrate,
}: IOPointComboboxProps) {
  const { t } = useI18n()
  const [query, setQuery] = React.useState("")
  const debouncedQuery = useDebouncedValue(query, 300)
  const [searchResults, setSearchResults] = React.useState<
    SimpleIOPoint[] | null
  >(null)
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)
  const [loadingMore, setLoadingMore] = React.useState(false)
  const [fetchedSelected, setFetchedSelected] =
    React.useState<SimpleIOPoint | null>(null)

  const updateQuery = (next: string) => {
    setQuery(next)
    if (!next.trim()) {
      setSearchResults(null)
      setNextCursor(undefined)
      setHasMore(false)
    }
  }

  React.useEffect(() => {
    const trimmed = debouncedQuery.trim()
    if (!trimmed) return
    let cancelled = false
    void searchIOPoints(trimmed, undefined, undefined, undefined, accessMode)
      .then((page) => {
        if (cancelled) return
        setSearchResults(page.items)
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .catch(() => {
        if (cancelled) return
        setSearchResults([])
        setHasMore(false)
      })
    return () => {
      cancelled = true
    }
  }, [accessMode, debouncedQuery])

  const loadMoreSearch = React.useCallback(() => {
    const trimmed = debouncedQuery.trim()
    if (!trimmed || !hasMore || !nextCursor || loadingMore) return
    setLoadingMore(true)
    void searchIOPoints(trimmed, nextCursor, undefined, undefined, accessMode)
      .then((page) => {
        setSearchResults((prev) => [...(prev ?? []), ...page.items])
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .finally(() => setLoadingMore(false))
  }, [accessMode, debouncedQuery, hasMore, nextCursor, loadingMore])

  const filteredInitial = React.useMemo(
    () =>
      accessMode
        ? initialItems.filter((pt) => !pt.access_mode || pt.access_mode === accessMode)
        : initialItems,
    [accessMode, initialItems]
  )

  const items = debouncedQuery.trim()
    ? (searchResults ?? filteredInitial)
    : filteredInitial

  const knownSelected = React.useMemo(() => {
    if (!value) return null
    return (
      items.find((pt) => pt.id === value) ??
      initialItems.find((pt) => pt.id === value) ??
      (fetchedSelected?.id === value ? fetchedSelected : null)
    )
  }, [fetchedSelected, initialItems, items, value])

  React.useEffect(() => {
    if (!value || knownSelected) return
    let cancelled = false
    void getIOPoint(value)
      .then((pt) => {
        if (cancelled) return
        setFetchedSelected(pt)
        onHydrate?.(pt)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [knownSelected, onHydrate, value])

  const selectedItem = React.useMemo<SimpleIOPoint | null>(() => {
    if (knownSelected) return knownSelected
    if (value && fallbackTarget?.id === value) {
      return {
        id: fallbackTarget.id,
        name: fallbackTarget.name,
        code: "",
        data_type: "",
        controller_id: "",
      }
    }
    return null
  }, [fallbackTarget, knownSelected, value])

  const displayItems = React.useMemo(() => {
    if (!selectedItem || items.some((pt) => pt.id === selectedItem.id)) {
      return items
    }
    return [selectedItem, ...items]
  }, [items, selectedItem])

  return (
    <Combobox
      filter={null}
      items={displayItems}
      value={selectedItem}
      itemToStringLabel={formatPointLabel}
      isItemEqualToValue={(a, b) => a.id === b.id}
      onValueChange={(val) => {
        if (val) {
          onSelect(val)
          onHydrate?.(val)
          updateQuery("")
        }
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          updateQuery(inputVal)
        } else if (details.reason === "item-press") {
          updateQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={t.common.search}
        className="w-full min-w-0 [&_input]:truncate [&_input]:text-sm"
      />
      <ComboboxContent className="w-max max-w-[min(22rem,90vw)]">
        <ComboboxEmpty className="px-3 py-3">{t.common.noSearchResults}</ComboboxEmpty>
        <ComboboxList
          onScroll={(e) => {
            if (isNearScrollBottom(e.currentTarget)) loadMoreSearch()
          }}
        >
          {(pt: SimpleIOPoint) => (
            <ComboboxItem key={pt.id} value={pt}>
              {formatPointLabel(pt)}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxContent>
    </Combobox>
  )
}

interface SceneComboboxProps {
  value?: string
  fallbackScene?: NamedRef
  initialItems: SceneItem[]
  ruleId?: string
  sceneId?: string
  onSelect: (scene: SceneItem) => void
  "aria-label"?: string
}

export function SceneCombobox({
  value,
  fallbackScene,
  initialItems,
  ruleId,
  sceneId,
  onSelect,
  "aria-label": ariaLabel,
}: SceneComboboxProps) {
  const { t } = useI18n()
  const [query, setQuery] = React.useState("")
  const debouncedQuery = useDebouncedValue(query, 300)
  const [searchResults, setSearchResults] = React.useState<SceneItem[] | null>(
    null
  )
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)
  const [loadingMore, setLoadingMore] = React.useState(false)

  const updateQuery = (next: string) => {
    setQuery(next)
    if (!next.trim()) {
      setSearchResults(null)
      setNextCursor(undefined)
      setHasMore(false)
    }
  }

  React.useEffect(() => {
    const trimmed = debouncedQuery.trim()
    if (!trimmed) return
    let cancelled = false
    void listAvailableScenes({ ruleId, sceneId, search: trimmed })
      .then((page) => {
        if (cancelled) return
        setSearchResults(page.items)
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .catch(() => {
        if (cancelled) return
        setSearchResults([])
        setHasMore(false)
      })
    return () => {
      cancelled = true
    }
  }, [debouncedQuery, ruleId, sceneId])

  const loadMoreSearch = React.useCallback(() => {
    const trimmed = debouncedQuery.trim()
    if (!trimmed || !hasMore || !nextCursor || loadingMore) return
    setLoadingMore(true)
    void listAvailableScenes({ ruleId, sceneId, search: trimmed, cursor: nextCursor })
      .then((page) => {
        setSearchResults((prev) => [...(prev ?? []), ...page.items])
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .finally(() => setLoadingMore(false))
  }, [debouncedQuery, ruleId, sceneId, hasMore, nextCursor, loadingMore])

  const items = debouncedQuery.trim()
    ? (searchResults ?? initialItems)
    : initialItems

  const selectedItem = React.useMemo<SceneItem | null>(() => {
    if (!value) return null
    const found =
      items.find((sc) => sc.id === value) ??
      initialItems.find((sc) => sc.id === value)
    if (found) return found
    if (fallbackScene?.id === value) {
      return {
        id: fallbackScene.id,
        name: fallbackScene.name,
        actions: [],
        resume_on_reboot: false,
        resume_delay_sec: 0,
        is_running: false,
        is_paused: false,
        current_step: 0,
      }
    }
    return null
  }, [fallbackScene, initialItems, items, value])

  const displayItems = React.useMemo(() => {
    if (!selectedItem || items.some((sc) => sc.id === selectedItem.id)) {
      return items
    }
    return [selectedItem, ...items]
  }, [items, selectedItem])

  return (
    <Combobox
      filter={null}
      items={displayItems}
      value={selectedItem}
      itemToStringLabel={(sc) => sc.name}
      isItemEqualToValue={(a, b) => a.id === b.id}
      onValueChange={(val) => {
        if (val) {
          onSelect(val)
          updateQuery("")
        }
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          updateQuery(inputVal)
        } else if (details.reason === "item-press") {
          updateQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={t.automations.rules.sceneLabel}
        aria-label={ariaLabel}
        className="w-full min-w-0 [&_input]:truncate [&_input]:text-sm"
      />
      <ComboboxContent className="w-max max-w-[min(22rem,90vw)]">
        <ComboboxEmpty className="px-3 py-3">{t.common.noSearchResults}</ComboboxEmpty>
        <ComboboxList
          onScroll={(e) => {
            if (isNearScrollBottom(e.currentTarget)) loadMoreSearch()
          }}
        >
          {(sc: SceneItem) => (
            <ComboboxItem key={sc.id} value={sc}>
              {sc.name}
            </ComboboxItem>
          )}
        </ComboboxList>
      </ComboboxContent>
    </Combobox>
  )
}
