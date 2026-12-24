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
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { isNearScrollBottom, useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import { useDeferredEffect } from "@/shared/hooks/use-deferred-effect"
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
  const [hasOpened, setHasOpened] = React.useState(false)
  const debouncedQuery = useDebouncedValue(query, 300)
  const [fetchedSelected, setFetchedSelected] =
    React.useState<AutomationDeviceOption | null>(null)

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

  const { items: fetchedItems, loading, hasMore, loadingMore, loadMore } =
    useCursorList(
      (cursor, signal) =>
        searchAutomationDevices(purpose, debouncedQuery.trim(), cursor, undefined, signal),
      [debouncedQuery, purpose],
      hasOpened
    )

  const items = hasOpened && (!loading || fetchedItems.length > 0)
    ? fetchedItems
    : debouncedQuery.trim()
      ? fetchedItems
      : initialDevices

  const knownSelected = React.useMemo(() => {
    if (!deviceId) return null
    return (
      items.find((d) => d.id === deviceId) ??
      initialDevices.find((d) => d.id === deviceId) ??
      (fetchedSelected?.id === deviceId ? fetchedSelected : null)
    )
  }, [deviceId, fetchedSelected, initialDevices, items])

  useDeferredEffect((signal) => {
    if (!deviceId || knownSelected) return
    void getAutomationDevice(deviceId, purpose, signal)
      .then((dev) => {
        if (signal.aborted) return
        setFetchedSelected(dev)
        onHydrateDevice?.(dev)
      })
      .catch(() => {})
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
          onOpenChange={(open) => {
            if (open) setHasOpened(true)
          }}
          onValueChange={(dev) => {
            if (!dev) return
            const defPt = getDefaultDevicePoint(dev, purpose)
            onHydrateDevice?.(dev)
            onSelect(dev, defPt, true)
            setQuery("")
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
            placeholder={t.automations.rules.selectDevice}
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
              {(d: AutomationDeviceOption) => (
                <ComboboxItem key={d.id} value={d}>
                  {d.name}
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
