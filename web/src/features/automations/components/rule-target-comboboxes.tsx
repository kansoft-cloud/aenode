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
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
import { isNearScrollBottom, useCursorList } from "@/shared/hooks/use-cursor-list"
import {
  getIOPoint,
  listAvailableScenes,
  searchIOPoints,
} from "../automations-api"
import type { NamedRef, SceneItem, SimpleIOPoint } from "../types"

function useDialogScrollRef() {
  return React.useCallback((node: HTMLDivElement | null) => {
    if (!node) return
    const stop = (e: Event) => e.stopPropagation()
    node.addEventListener("wheel", stop, { passive: true })
    node.addEventListener("touchmove", stop, { passive: true })
    return () => {
      node.removeEventListener("wheel", stop)
      node.removeEventListener("touchmove", stop)
    }
  }, [])
}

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
  const [hasOpened, setHasOpened] = React.useState(false)
  const debouncedQuery = useDebouncedValue(query, 300)
  const [fetchedSelected, setFetchedSelected] =
    React.useState<SimpleIOPoint | null>(null)
  const scrollListRef = useDialogScrollRef()

  const { items: fetchedItems, loading, hasMore, loadingMore, loadMore } =
    useCursorList(
      (cursor, signal) =>
        searchIOPoints(debouncedQuery.trim(), cursor, undefined, signal, accessMode),
      [accessMode, debouncedQuery],
      hasOpened
    )

  const filteredInitial = React.useMemo(
    () =>
      accessMode
        ? initialItems.filter((pt) => !pt.access_mode || pt.access_mode === accessMode)
        : initialItems,
    [accessMode, initialItems]
  )

  const items = hasOpened && (!loading || fetchedItems.length > 0)
    ? fetchedItems
    : debouncedQuery.trim()
      ? fetchedItems
      : filteredInitial

  const knownSelected = React.useMemo(() => {
    if (!value) return null
    return (
      items.find((pt) => pt.id === value) ??
      initialItems.find((pt) => pt.id === value) ??
      (fetchedSelected?.id === value ? fetchedSelected : null)
    )
  }, [fetchedSelected, initialItems, items, value])

  useDeferredEffect((signal) => {
    if (!value || knownSelected) return
    void getIOPoint(value, signal)
      .then((pt) => {
        if (signal.aborted) return
        setFetchedSelected(pt)
        onHydrate?.(pt)
      })
      .catch(() => {})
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
      onOpenChange={(open) => {
        if (open) setHasOpened(true)
      }}
      onValueChange={(val) => {
        if (val) {
          onSelect(val)
          onHydrate?.(val)
          setQuery("")
        }
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          setQuery(inputVal)
        } else if (details.reason === "item-press") {
          setQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={t.common.search}
        className="w-full min-w-0 [&_input]:truncate [&_input]:text-sm"
      />
      <ComboboxContent className="pointer-events-auto w-max max-w-[min(22rem,90vw)]">
        {loading && displayItems.length === 0 ? (
          <div className="flex items-center justify-center py-3">
            <Spinner />
          </div>
        ) : (
          <ComboboxEmpty className="px-3 py-3">{t.common.noSearchResults}</ComboboxEmpty>
        )}
        <ComboboxList
          ref={scrollListRef}
          onScroll={(e) => {
            if (hasMore && !loadingMore && isNearScrollBottom(e.currentTarget)) {
              void loadMore()
            }
          }}
        >
          {(pt: SimpleIOPoint) => (
            <ComboboxItem key={pt.id} value={pt}>
              {formatPointLabel(pt)}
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
  const [hasOpened, setHasOpened] = React.useState(false)
  const debouncedQuery = useDebouncedValue(query, 300)
  const scrollListRef = useDialogScrollRef()

  const { items: fetchedItems, loading, hasMore, loadingMore, loadMore } =
    useCursorList(
      (cursor, signal) =>
        listAvailableScenes({
          automationId: ruleId,
          sceneId,
          search: debouncedQuery.trim(),
          cursor,
          signal,
        }),
      [debouncedQuery, ruleId, sceneId],
      hasOpened
    )

  const items = hasOpened && (!loading || fetchedItems.length > 0)
    ? fetchedItems
    : debouncedQuery.trim()
      ? fetchedItems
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
      onOpenChange={(open) => {
        if (open) setHasOpened(true)
      }}
      onValueChange={(val) => {
        if (val) {
          onSelect(val)
          setQuery("")
        }
      }}
      onInputValueChange={(inputVal, details) => {
        if (details.reason === "input-change") {
          setQuery(inputVal)
        } else if (details.reason === "item-press") {
          setQuery("")
        }
      }}
    >
      <ComboboxInput
        placeholder={t.automations.rules.sceneLabel}
        aria-label={ariaLabel}
        className="w-full min-w-0 [&_input]:truncate [&_input]:text-sm"
      />
      <ComboboxContent className="pointer-events-auto w-max max-w-[min(22rem,90vw)]">
        {loading && displayItems.length === 0 ? (
          <div className="flex items-center justify-center py-3">
            <Spinner />
          </div>
        ) : (
          <ComboboxEmpty className="px-3 py-3">{t.common.noSearchResults}</ComboboxEmpty>
        )}
        <ComboboxList
          ref={scrollListRef}
          onScroll={(e) => {
            if (hasMore && !loadingMore && isNearScrollBottom(e.currentTarget)) {
              void loadMore()
            }
          }}
        >
          {(sc: SceneItem) => (
            <ComboboxItem key={sc.id} value={sc}>
              {sc.name}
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
