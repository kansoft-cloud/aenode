import * as React from "react"
import { Check, Plus, X } from "lucide-react"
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
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import type { CursorPage } from "@/shared/lib/api-client"

const NONE_VALUE = "__none__"

export interface TypeOption {
  id: string
  name: string
}

interface QuickTypeSelectProps {
  value: string
  onChange: (nextId: string) => void
  items?: TypeOption[]
  selectedItem?: TypeOption | null
  onSelectItem?: (item: TypeOption | null) => void
  fetchPage?: (search: string, cursor?: string, signal?: AbortSignal) => Promise<CursorPage<TypeOption>>
  enabled?: boolean
  defaultLabel: string
  onCreate: (name: string) => Promise<TypeOption>
}

export function QuickTypeSelect({
  value,
  onChange,
  items = [],
  selectedItem = null,
  onSelectItem,
  fetchPage,
  enabled = true,
  defaultLabel,
  onCreate,
}: QuickTypeSelectProps) {
  const { t } = useI18n()
  const [adding, setAdding] = React.useState(false)
  const [draft, setDraft] = React.useState("")
  const [creating, setCreating] = React.useState(false)
  const [refreshTick, setRefreshTick] = React.useState(0)

  const handleCreate = async () => {
    const trimmed = draft.trim()
    if (!trimmed || creating) return
    setCreating(true)
    try {
      const created = await onCreate(trimmed)
      onChange(created.id)
      onSelectItem?.(created)
      setRefreshTick((n) => n + 1)
      setDraft("")
      setAdding(false)
    } finally {
      setCreating(false)
    }
  }

  if (adding) {
    return (
      <div className="flex items-center gap-1.5">
        <Input
          value={draft}
          onChange={(e) => setDraft(e.target.value)}
          placeholder={t.settings.types.name}
          autoFocus
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              e.preventDefault()
              void handleCreate()
            } else if (e.key === "Escape") {
              setAdding(false)
            }
          }}
        />
        <Button
          type="button"
          size="icon"
          disabled={creating || !draft.trim()}
          onClick={() => void handleCreate()}
          aria-label={t.common.save}
        >
          {creating ? <Spinner /> : <Check />}
        </Button>
        <Button
          type="button"
          size="icon"
          variant="ghost"
          disabled={creating}
          onClick={() => {
            setAdding(false)
            setDraft("")
          }}
          aria-label={t.common.cancel}
        >
          <X />
        </Button>
      </div>
    )
  }

  return (
    <div className="flex items-center gap-1.5">
      {fetchPage ? (
        <div className="min-w-0 flex-1">
          <AsyncCombobox
            value={selectedItem}
            onChange={(item) => {
              onSelectItem?.(item)
              onChange(item?.id ?? "")
            }}
            fetchPage={fetchPage}
            fetchDeps={[refreshTick]}
            enabled={enabled}
            placeholder={defaultLabel}
          />
        </div>
      ) : (
        <Select
          value={value || NONE_VALUE}
          onValueChange={(v) => onChange(v === NONE_VALUE ? "" : v)}
        >
          <SelectTrigger className="flex-1">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value={NONE_VALUE}>{defaultLabel}</SelectItem>
              {items.map((item) => (
                <SelectItem key={item.id} value={item.id}>
                  {item.name}
                </SelectItem>
              ))}
            </SelectGroup>
          </SelectContent>
        </Select>
      )}
      <Button
        type="button"
        size="icon"
        variant="outline"
        onClick={() => setAdding(true)}
        aria-label={t.settings.types.add}
      >
        <Plus />
      </Button>
    </div>
  )
}
