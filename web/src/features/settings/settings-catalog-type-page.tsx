import * as React from "react"
import { createPortal } from "react-dom"
import {
  DndContext,
  DragOverlay,
  MouseSensor,
  TouchSensor,
  closestCenter,
  useSensor,
  useSensors,
  type DragEndEvent,
  type DragStartEvent,
} from "@dnd-kit/core"
import {
  SortableContext,
  arrayMove,
  verticalListSortingStrategy,
} from "@dnd-kit/sortable"
import {
  ArrowUpDown,
  Check,
  Plus,
  Search,
  Tags,
  X,
} from "lucide-react"
import { toast } from "sonner"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupInput,
} from "@/components/ui/input-group"
import { Spinner } from "@/components/ui/spinner"
import { Textarea } from "@/components/ui/textarea"
import { useAuth } from "@/features/auth/auth-context"
import { useI18n } from "@/i18n"
import { hasPermission } from "@/shared/lib/permissions"
import { ConfirmSheet } from "@/shared/components/confirm-sheet"
import { EmptyState } from "@/shared/components/empty-state"
import { InfiniteScrollSentinel } from "@/shared/components/infinite-scroll-sentinel"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import { CardGridSkeleton } from "@/shared/components/skeletons"
import { useCursorList } from "@/shared/hooks/use-cursor-list"
import { useDebouncedValue } from "@/shared/hooks/use-debounced-value"
import {
  createCatalogType,
  deleteCatalogType,
  listCatalogTypes,
  updateCatalogType,
  updateCatalogTypeOrder,
} from "./settings-api"
import type { CatalogKind, CatalogTypeItem } from "./types"
import { CatalogTypeCard, SortableCatalogTypeCard } from "./components/catalog-type-card"

const PRESETS: Record<"vi" | "en", Record<CatalogKind, string[]>> = {
  vi: {
    zone: ["Tầng", "Phòng", "Sân vườn"],
    device: ["Đèn", "Quạt", "Bơm", "Cảm biến"],
    controller: ["ESP32", "Relay Board"],
  },
  en: {
    zone: ["Floor", "Room", "Garden"],
    device: ["Light", "Fan", "Pump", "Sensor"],
    controller: ["ESP32", "Relay Board"],
  },
}

interface SettingsCatalogTypePageProps {
  kind: CatalogKind
}

export function SettingsCatalogTypePage({ kind }: SettingsCatalogTypePageProps) {
  const { locale, t, tError } = useI18n()
  const { user } = useAuth()
  const canManage = hasPermission(user?.role?.permissions, kind, "manage")
  const [search, setSearch] = React.useState("")
  const debouncedSearch = useDebouncedValue(search, 300)
  const [sheetOpen, setSheetOpen] = React.useState(false)
  const [editing, setEditing] = React.useState<CatalogTypeItem | null>(null)
  const [name, setName] = React.useState("")
  const [description, setDescription] = React.useState("")
  const [saving, setSaving] = React.useState(false)
  const [creatingPreset, setCreatingPreset] = React.useState<string | null>(null)
  const [deleteTarget, setDeleteTarget] = React.useState<CatalogTypeItem | null>(null)

  const [isReordering, setIsReordering] = React.useState(false)
  const [reorderItems, setReorderItems] = React.useState<CatalogTypeItem[]>([])
  const [savingReorder, setSavingReorder] = React.useState(false)
  const [activeDragId, setActiveDragId] = React.useState<string | null>(null)

  const sensors = useSensors(
    useSensor(MouseSensor, { activationConstraint: { distance: 6 } }),
    useSensor(TouchSensor, { activationConstraint: { delay: 180, tolerance: 6 } })
  )

  const {
    items,
    setItems,
    loading,
    loadingMore,
    hasMore,
    loadMore,
    reload: loadItems,
  } = useCursorList(
    (cursor, signal) =>
      listCatalogTypes(kind, cursor, undefined, signal, debouncedSearch),
    [kind, debouncedSearch]
  )

  const openSheet = (item?: CatalogTypeItem) => {
    setSheetOpen(true)
    if (item) {
      setEditing(item)
      setName(item.name)
      setDescription(item.description ?? "")
    } else {
      setEditing(null)
      setName("")
      setDescription("")
    }
  }

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim()) return
    setSaving(true)
    try {
      const payload = {
        name: name.trim(),
        description: description.trim() || null,
      }
      if (editing) {
        const updated = await updateCatalogType(kind, editing.id, payload)
        setItems((prev) => prev.map((it) => (it.id === updated.id ? updated : it)))
      } else {
        const created = await createCatalogType(kind, payload)
        setItems((prev) => [created, ...prev])
      }
      setSheetOpen(false)
    } finally {
      setSaving(false)
    }
  }

  const handleCreatePreset = async (presetName: string) => {
    setCreatingPreset(presetName)
    try {
      const created = await createCatalogType(kind, { name: presetName })
      setItems((prev) => [created, ...prev])
    } finally {
      setCreatingPreset(null)
    }
  }

  const handleStartReorder = () => {
    setSearch("")
    setReorderItems(items)
    setIsReordering(true)
  }

  const handleCancelReorder = () => {
    setIsReordering(false)
    setReorderItems([])
    setActiveDragId(null)
  }

  const handleSaveReorder = async () => {
    if (savingReorder) return
    setSavingReorder(true)
    try {
      await updateCatalogTypeOrder(
        kind,
        reorderItems.map((it) => it.id)
      )
      setIsReordering(false)
      setReorderItems([])
      setActiveDragId(null)
      await loadItems({ silent: true })
    } catch (err) {
      toast.error(tError(err))
    } finally {
      setSavingReorder(false)
    }
  }

  const handleDragStart = (event: DragStartEvent) => {
    setActiveDragId(String(event.active.id))
    navigator.vibrate?.(15)
  }

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event
    setActiveDragId(null)
    if (!over || active.id === over.id) return
    setReorderItems((prev) => {
      const oldIdx = prev.findIndex((it) => it.id === active.id)
      const newIdx = prev.findIndex((it) => it.id === over.id)
      if (oldIdx < 0 || newIdx < 0) return prev
      return arrayMove(prev, oldIdx, newIdx)
    })
  }

  const activeDragItem = activeDragId
    ? reorderItems.find((it) => it.id === activeDragId) ?? null
    : null

  const presetLocale = locale === "vi" ? "vi" : "en"
  const presets = PRESETS[presetLocale][kind]

  return (
    <div data-page-fixed className="flex min-h-0 flex-1 flex-col gap-4">
      <h2 className="hidden shrink-0 text-lg font-semibold tracking-tight md:block">
        {t.settings.types[kind]}
      </h2>

      <div className="flex shrink-0 flex-wrap items-center justify-between gap-2">
        {!isReordering ? (
          <InputGroup className="min-w-[200px] flex-1 sm:max-w-xs">
            <InputGroupAddon>
              <Search />
            </InputGroupAddon>
            <InputGroupInput
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder={t.common.search}
            />
          </InputGroup>
        ) : (
          <div />
        )}

        <div className="ml-auto flex items-center gap-2">
          {isReordering ? (
            <>
              <Button
                type="button"
                variant="outline"
                disabled={savingReorder}
                onClick={handleCancelReorder}
              >
                <X data-icon="inline-start" />
                <span>{t.common.cancel}</span>
              </Button>
              <Button
                type="button"
                disabled={savingReorder || reorderItems.length === 0}
                onClick={() => void handleSaveReorder()}
              >
                {savingReorder ? (
                  <Spinner data-icon="inline-start" />
                ) : (
                  <Check data-icon="inline-start" />
                )}
                <span>{t.common.save}</span>
              </Button>
            </>
          ) : canManage ? (
            <>
              {items.length > 1 && !debouncedSearch && (
                <Button
                  type="button"
                  variant="outline"
                  aria-label={t.operations.manage.reorder}
                  onClick={handleStartReorder}
                  className="max-sm:size-8 max-sm:gap-0 max-sm:px-0!"
                >
                  <ArrowUpDown data-icon="inline-start" className="max-sm:m-0" />
                  <span className="hidden sm:inline">{t.operations.manage.reorder}</span>
                </Button>
              )}
              <Button type="button" onClick={() => openSheet()}>
                <Plus data-icon="inline-start" />
                <span>{t.settings.types.add}</span>
              </Button>
            </>
          ) : null}
        </div>
      </div>

      <div className="-mx-4 -mt-1 min-h-0 flex-1 overflow-y-auto overscroll-y-contain px-4 pt-1 pb-4 md:pb-1">
      {isReordering ? (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          onDragStart={handleDragStart}
          onDragEnd={handleDragEnd}
        >
          <SortableContext
            items={reorderItems.map((it) => it.id)}
            strategy={verticalListSortingStrategy}
          >
            <div className="grid grid-cols-1 gap-2.5">
              {reorderItems.map((item) => (
                <SortableCatalogTypeCard key={item.id} item={item} />
              ))}
            </div>
          </SortableContext>
          {typeof document !== "undefined" &&
            createPortal(
              <DragOverlay>
                {activeDragItem ? (
                  <CatalogTypeCard
                    item={activeDragItem}
                    reorderMode
                    className="shadow-lg"
                  />
                ) : null}
              </DragOverlay>,
              document.body
            )}
        </DndContext>
      ) : loading ? (
        <CardGridSkeleton minWidth={240} count={4} compact />
      ) : items.length === 0 ? (
        debouncedSearch || !canManage ? (
          <EmptyState
            icon={debouncedSearch ? Search : Tags}
            title={debouncedSearch ? t.common.noSearchResults : t.settings.types.empty}
          />
        ) : (
          <div className="flex flex-col items-center gap-3 rounded-xl border border-dashed bg-card/50 px-6 py-10 text-center">
            <div className="flex size-11 items-center justify-center rounded-lg bg-muted text-muted-foreground">
              <Tags className="size-5" />
            </div>
            <p className="text-xs text-muted-foreground">
              {t.settings.types.presetsHint}
            </p>
            <div className="flex flex-wrap justify-center gap-1.5">
              {presets.map((preset) => (
                <Button
                  key={preset}
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={creatingPreset !== null}
                  onClick={() => void handleCreatePreset(preset)}
                >
                  {creatingPreset === preset ? (
                    <Spinner data-icon="inline-start" />
                  ) : (
                    <Plus data-icon="inline-start" />
                  )}
                  <span>{preset}</span>
                </Button>
              ))}
            </div>
          </div>
        )
      ) : (
        <>
          <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,240px),1fr))] gap-3">
            {items.map((item) => (
              <CatalogTypeCard
                key={item.id}
                item={item}
                onOpen={canManage ? () => openSheet(item) : undefined}
                onDelete={canManage ? () => setDeleteTarget(item) : undefined}
              />
            ))}
          </div>
          <InfiniteScrollSentinel
            hasMore={hasMore}
            loadingMore={loadingMore}
            variant="card"
            onLoadMore={() => void loadMore()}
          />
        </>
      )}
      </div>

      <ResponsiveSheet
        open={sheetOpen}
        onClose={() => setSheetOpen(false)}
        title={editing ? t.settings.types.edit : t.settings.types.add}
        size="sm"
      >
        <form onSubmit={(e) => void handleSave(e)}>
          <FieldGroup>
            <Field>
              <FormFieldLabel required>{t.settings.types.name}</FormFieldLabel>
              <Input
                value={name}
                onChange={(e) => setName(e.target.value)}
                required
              />
            </Field>
            <Field>
              <FieldLabel>{t.settings.types.description}</FieldLabel>
              <Textarea
                rows={3}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </Field>
            <div className="flex justify-end">
              <Button type="submit" disabled={saving}>
                {saving && <Spinner data-icon="inline-start" />}
                <span>{t.common.save}</span>
              </Button>
            </div>
          </FieldGroup>
        </form>
      </ResponsiveSheet>

      <ConfirmSheet
        open={deleteTarget !== null}
        onClose={() => setDeleteTarget(null)}
        onConfirm={() => {
          if (!deleteTarget) return
          const id = deleteTarget.id
          void deleteCatalogType(kind, id)
            .then(() => {
              setDeleteTarget(null)
              setItems((prev) => prev.filter((it) => it.id !== id))
            })
            .catch((err) => {
              toast.error(tError(err))
            })
        }}
        title={t.common.delete}
        description={t.settings.types.deleteConfirm}
      />
    </div>
  )
}
