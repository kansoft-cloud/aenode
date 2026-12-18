import * as React from "react"
import {
  Combobox,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxList,
} from "@/components/ui/combobox"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { useI18n } from "@/i18n"
import { isNearScrollBottom } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import {
  getAutomationDevice,
  searchAutomationDevices,
} from "../automations-api"
import type {
  AutomationDeviceOption,
  AutomationDevicePointOption,
  NamedRef,
} from "../types"

export function getDefaultDevicePoint(
  device: AutomationDeviceOption,
  purpose: "condition" | "action"
): AutomationDevicePointOption | undefined {
  const preferredId =
    purpose === "condition"
      ? device.primary_feedback_io_point_id || device.primary_command_io_point_id
      : device.primary_command_io_point_id
  if (preferredId) {
    const found = device.points.find((pt) => pt.id === preferredId)
    if (found) return found
  }
  return device.points[0]
}

interface DeviceTargetPickerProps {
  purpose: "condition" | "action"
  deviceId?: string
  pointId?: string
  fallbackDevice?: NamedRef
  initialDevices: AutomationDeviceOption[]
  deviceClassName?: string
  pointClassName?: string
  onHydrateDevice?: (device: AutomationDeviceOption) => void
  onSelect: (
    device: AutomationDeviceOption,
    point: AutomationDevicePointOption | undefined,
    isDefaultPrimary: boolean
  ) => void
}

export function DeviceTargetPicker({
  purpose,
  deviceId,
  pointId,
  fallbackDevice,
  initialDevices,
  deviceClassName,
  pointClassName,
  onHydrateDevice,
  onSelect,
}: DeviceTargetPickerProps) {
  const { t } = useI18n()
  const [query, setQuery] = React.useState("")
  const debouncedQuery = useDebouncedValue(query, 300)
  const [searchResults, setSearchResults] = React.useState<
    AutomationDeviceOption[] | null
  >(null)
  const [nextCursor, setNextCursor] = React.useState<string | undefined>(undefined)
  const [hasMore, setHasMore] = React.useState(false)
  const [loadingMore, setLoadingMore] = React.useState(false)
  const [fetchedSelected, setFetchedSelected] =
    React.useState<AutomationDeviceOption | null>(null)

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
    void searchAutomationDevices(purpose, trimmed)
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
  }, [debouncedQuery, purpose])

  const loadMoreSearch = React.useCallback(() => {
    const trimmed = debouncedQuery.trim()
    if (!trimmed || !hasMore || !nextCursor || loadingMore) return
    setLoadingMore(true)
    void searchAutomationDevices(purpose, trimmed, nextCursor)
      .then((page) => {
        setSearchResults((prev) => [...(prev ?? []), ...page.items])
        setNextCursor(page.next_cursor)
        setHasMore(page.has_more)
      })
      .finally(() => setLoadingMore(false))
  }, [debouncedQuery, hasMore, loadingMore, nextCursor, purpose])

  const items = debouncedQuery.trim()
    ? (searchResults ?? initialDevices)
    : initialDevices

  const knownSelected = React.useMemo(() => {
    if (!deviceId) return null
    return (
      items.find((d) => d.id === deviceId) ??
      initialDevices.find((d) => d.id === deviceId) ??
      (fetchedSelected?.id === deviceId ? fetchedSelected : null)
    )
  }, [deviceId, fetchedSelected, initialDevices, items])

  React.useEffect(() => {
    if (!deviceId || knownSelected) return
    let cancelled = false
    void getAutomationDevice(deviceId, purpose)
      .then((dev) => {
        if (cancelled) return
        setFetchedSelected(dev)
        onHydrateDevice?.(dev)
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [deviceId, knownSelected, onHydrateDevice, purpose])

  const selectedDevice = React.useMemo<AutomationDeviceOption | null>(() => {
    if (knownSelected) return knownSelected
    if (deviceId && fallbackDevice?.id === deviceId) {
      return {
        id: fallbackDevice.id,
        name: fallbackDevice.name,
        is_enabled: true,
        points: [],
      }
    }
    return null
  }, [deviceId, fallbackDevice, knownSelected])

  const displayItems = React.useMemo(() => {
    if (!selectedDevice || items.some((d) => d.id === selectedDevice.id)) {
      return items
    }
    return [selectedDevice, ...items]
  }, [items, selectedDevice])

  const defaultPoint = selectedDevice
    ? getDefaultDevicePoint(selectedDevice, purpose)
    : undefined
  const activePoint = selectedDevice
    ? (pointId
        ? selectedDevice.points.find((pt) => pt.id === pointId)
        : undefined) ?? defaultPoint
    : undefined
  const showPointSelect = Boolean(selectedDevice && selectedDevice.points.length >= 2)

  return (
    <>
      <div className={deviceClassName ?? "min-w-0 flex-1"}>
        <Combobox
          filter={null}
          items={displayItems}
          value={selectedDevice}
          itemToStringLabel={(d) => d.name}
          isItemEqualToValue={(a, b) => a.id === b.id}
          onValueChange={(dev) => {
            if (!dev) return
            const defPt = getDefaultDevicePoint(dev, purpose)
            onHydrateDevice?.(dev)
            onSelect(dev, defPt, true)
            updateQuery("")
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
            placeholder={t.automations.rules.selectDevice}
            className="w-full min-w-0 [&_input]:truncate [&_input]:text-sm"
          />
          <ComboboxContent className="w-max max-w-[min(22rem,90vw)]">
            <ComboboxEmpty className="px-3 py-3">{t.common.noSearchResults}</ComboboxEmpty>
            <ComboboxList
              onScroll={(e) => {
                if (isNearScrollBottom(e.currentTarget)) loadMoreSearch()
              }}
            >
              {(d: AutomationDeviceOption) => (
                <ComboboxItem key={d.id} value={d}>
                  {d.name}
                </ComboboxItem>
              )}
            </ComboboxList>
          </ComboboxContent>
        </Combobox>
      </div>

      {showPointSelect && selectedDevice && (
        <div className={pointClassName ?? "min-w-0 @md:w-auto @md:min-w-36 @md:max-w-full"}>
          <Select
            value={activePoint?.id ?? ""}
            onValueChange={(nextPointId) => {
              const pt = selectedDevice.points.find((p) => p.id === nextPointId)
              if (!pt) return
              const isDefault = defaultPoint ? pt.id === defaultPoint.id : false
              onSelect(selectedDevice, pt, isDefault)
            }}
          >
            <SelectTrigger className="w-full min-w-0">
              <SelectValue placeholder={t.automations.rules.selectPoint} />
            </SelectTrigger>
            <SelectContent className="max-w-[min(22rem,90vw)]">
              <SelectGroup>
                {selectedDevice.points.map((pt) => (
                  <SelectItem key={pt.id} value={pt.id}>
                    {pt.name}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>
      )}
    </>
  )
}
