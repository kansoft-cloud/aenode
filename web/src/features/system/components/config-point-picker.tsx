import * as React from "react"
import { Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import type { ChannelPointBinding } from "../lib/controller-config-schema"
import {
  listControllerIOPointOptions,
  type ControllerIOPointOption,
} from "../system-api"

const NONE_VAL = "__none__"
const AUTO_VAL = "__auto__"

interface ConfigPointPickerProps {
  controllerId: string
  pointsVersion?: number
  binding: ChannelPointBinding
  defaultAutoName?: string
  onChange: (next: ChannelPointBinding) => void
  onRequestCreatePoint: () => void
}

export function ConfigPointPicker({
  controllerId,
  pointsVersion = 0,
  binding,
  defaultAutoName = "",
  onChange,
  onRequestCreatePoint,
}: ConfigPointPickerProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config

  const noneOption = React.useMemo<ControllerIOPointOption>(
    () => ({ id: NONE_VAL, name: cfgT.pointUnassigned, code: "" }),
    [cfgT.pointUnassigned]
  )
  const autoOption = React.useMemo<ControllerIOPointOption>(
    () => ({ id: AUTO_VAL, name: cfgT.pointAutoCreate, code: "" }),
    [cfgT.pointAutoCreate]
  )
  const pinnedOptions = React.useMemo(
    () => [noneOption, autoOption],
    [noneOption, autoOption]
  )

  const selectedOption = React.useMemo<ControllerIOPointOption>(() => {
    if (binding.point_id) {
      return {
        id: binding.point_id,
        name: binding.point_name || binding.point_code || cfgT.pointLinked,
        code: binding.point_code || "",
      }
    }
    return binding.auto_create_point ? autoOption : noneOption
  }, [
    autoOption,
    binding.auto_create_point,
    binding.point_code,
    binding.point_id,
    binding.point_name,
    cfgT.pointLinked,
    noneOption,
  ])

  const isAuto = !binding.point_id && Boolean(binding.auto_create_point)

  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1.5 sm:flex-row sm:items-center">
      <div className="flex min-w-0 flex-1 items-center gap-1.5">
        <div className="min-w-0 flex-1">
          <AsyncCombobox<ControllerIOPointOption>
            value={selectedOption}
            pinnedOptions={pinnedOptions}
            showClear={false}
            allowEmptyClear={false}
            fetchDeps={[controllerId, pointsVersion]}
            fetchPage={(search, cursor, signal) =>
              listControllerIOPointOptions(controllerId, search, cursor, undefined, signal)
            }
            placeholder={cfgT.pointUnassigned}
            contentClassName="max-w-[min(22rem,90vw)]"
            onChange={(picked) => {
              if (!picked || picked.id === NONE_VAL) {
                onChange({
                  point_id: undefined,
                  point_code: undefined,
                  point_name: undefined,
                  auto_create_point: false,
                })
                return
              }
              if (picked.id === AUTO_VAL) {
                onChange({
                  point_id: undefined,
                  point_code: undefined,
                  point_name: binding.point_name?.trim() || undefined,
                  auto_create_point: true,
                })
                return
              }
              onChange({
                point_id: picked.id,
                point_code: picked.code,
                point_name: picked.name,
                auto_create_point: false,
              })
            }}
          />
        </div>

        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger asChild>
              <Button
                type="button"
                size="icon"
                variant="outline"
                aria-label={cfgT.createPointDetail}
                onClick={onRequestCreatePoint}
              >
                <Plus />
              </Button>
            </TooltipTrigger>
            <TooltipContent>{cfgT.createPointDetail}</TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>

      {isAuto && (
        <Input
          value={binding.point_name ?? ""}
          onChange={(e) =>
            onChange({
              ...binding,
              auto_create_point: true,
              point_name: e.target.value || undefined,
            })
          }
          placeholder={defaultAutoName || cfgT.pointNamePlaceholder}
          className="h-8 min-w-0 sm:max-w-44"
        />
      )}
    </div>
  )
}
