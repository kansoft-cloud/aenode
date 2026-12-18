import { Plus } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import { useI18n } from "@/i18n"
import type { ChannelPointBinding } from "../lib/controller-config-schema"
import type { IOPointItem } from "../types"

const NONE_VAL = "__none__"
const AUTO_VAL = "__auto__"

interface ConfigPointPickerProps {
  binding: ChannelPointBinding
  ioPoints: IOPointItem[]
  defaultAutoName?: string
  onChange: (next: ChannelPointBinding) => void
  onRequestCreatePoint: () => void
}

export function ConfigPointPicker({
  binding,
  ioPoints,
  defaultAutoName = "",
  onChange,
  onRequestCreatePoint,
}: ConfigPointPickerProps) {
  const { t } = useI18n()
  const cfgT = t.system.controllers.config

  const selectValue = binding.point_id
    ? binding.point_id
    : binding.auto_create_point
      ? AUTO_VAL
      : NONE_VAL

  const hasBoundPointInList = Boolean(
    binding.point_id && ioPoints.some((pt) => pt.id === binding.point_id)
  )

  return (
    <div className="flex min-w-0 flex-1 flex-col gap-1.5 sm:flex-row sm:items-center">
      <div className="flex min-w-0 flex-1 items-center gap-1.5">
        <Select
          value={selectValue}
          onValueChange={(val) => {
            if (val === NONE_VAL) {
              onChange({
                point_id: undefined,
                point_code: undefined,
                point_name: undefined,
                auto_create_point: false,
              })
              return
            }
            if (val === AUTO_VAL) {
              onChange({
                point_id: undefined,
                point_code: undefined,
                point_name: binding.point_name?.trim() || undefined,
                auto_create_point: true,
              })
              return
            }
            const picked = ioPoints.find((pt) => pt.id === val)
            if (picked) {
              onChange({
                point_id: picked.id,
                point_code: picked.code,
                point_name: picked.name,
                auto_create_point: false,
              })
            }
          }}
        >
          <SelectTrigger className="w-full min-w-0 flex-1">
            <SelectValue placeholder={cfgT.pointUnassigned} />
          </SelectTrigger>
          <SelectContent className="max-w-[min(22rem,90vw)]">
            <SelectGroup>
              <SelectItem value={NONE_VAL}>{cfgT.pointUnassigned}</SelectItem>
              <SelectItem value={AUTO_VAL}>{cfgT.pointAutoCreate}</SelectItem>
              {binding.point_id && !hasBoundPointInList && (
                <SelectItem value={binding.point_id}>
                  {binding.point_name || binding.point_code || cfgT.pointLinked}
                </SelectItem>
              )}
              {ioPoints.map((pt) => (
                <SelectItem key={pt.id} value={pt.id}>
                  {pt.name}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>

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

      {selectValue === AUTO_VAL && (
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
