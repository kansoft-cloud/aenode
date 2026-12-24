import * as React from "react"
import { createPortal } from "react-dom"
import {
  DndContext,
  DragOverlay,
  closestCenter,
  type DragEndEvent,
  type DragStartEvent,
  type SensorDescriptor,
  type SensorOptions,
} from "@dnd-kit/core"
import { SortableContext, rectSortingStrategy, useSortable } from "@dnd-kit/sortable"
import { CSS } from "@dnd-kit/utilities"
import { Button } from "@/components/ui/button"
import { Field, FieldGroup, FieldLabel } from "@/components/ui/field"
import { FormFieldLabel } from "@/shared/components/form-field"
import { Input } from "@/components/ui/input"
import { Spinner } from "@/components/ui/spinner"
import { useI18n } from "@/i18n"
import { AsyncCombobox } from "@/shared/components/async-combobox"
import { QuickTypeSelect } from "@/shared/components/quick-type-select"
import { ResponsiveSheet } from "@/shared/components/responsive-sheet"
import {
  createControllerType,
  listControllerTypeOptions,
  listZoneOptions,
} from "../system-api"
import type { ControllerOrderItem, RefItem } from "../types"
import { ControllerCard } from "./controller-card"

export function SortableControllerCard({ controller }: { controller: ControllerOrderItem }) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: controller.id })

  const style: React.CSSProperties = {
    transform: CSS.Transform.toString(transform),
    transition,
  }

  return (
    <div ref={setNodeRef} style={style} {...attributes} {...listeners}>
      <ControllerCard controller={controller} reorderMode isDragging={isDragging} />
    </div>
  )
}

export function ControllerReorderGrid({
  sensors,
  reorderItems,
  activeDragController,
  onDragStart,
  onDragEnd,
}: {
  sensors: SensorDescriptor<SensorOptions>[]
  reorderItems: ControllerOrderItem[]
  activeDragController: ControllerOrderItem | null
  onDragStart: (event: DragStartEvent) => void
  onDragEnd: (event: DragEndEvent) => void
}) {
  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragStart={onDragStart}
      onDragEnd={onDragEnd}
    >
      <SortableContext
        items={reorderItems.map((c) => c.id)}
        strategy={rectSortingStrategy}
      >
        <div className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,280px),1fr))] gap-3">
          {reorderItems.map((c) => (
            <SortableControllerCard key={c.id} controller={c} />
          ))}
        </div>
      </SortableContext>
      {typeof document !== "undefined" &&
        createPortal(
          <DragOverlay>
            {activeDragController ? (
              <ControllerCard
                controller={activeDragController}
                reorderMode
                className="shadow-lg"
              />
            ) : null}
          </DragOverlay>,
          document.body
        )}
    </DndContext>
  )
}

interface ControllerFormSheetProps {
  open: boolean
  isPairing: boolean
  onClose: () => void
  onSubmit: (e: React.FormEvent) => void
  formName: string
  setFormName: (v: string) => void
  formCode: string
  setFormCode: (v: string) => void
  formZoneItem: RefItem | null
  setFormZoneItem: (v: RefItem | null) => void
  setFormZone: (v: string) => void
  formType: string
  setFormType: (v: string) => void
  formTypeItem: RefItem | null
  setFormTypeItem: (v: RefItem | null) => void
  submitting: boolean
}

export function ControllerFormSheet({
  open,
  isPairing,
  onClose,
  onSubmit,
  formName,
  setFormName,
  formCode,
  setFormCode,
  formZoneItem,
  setFormZoneItem,
  setFormZone,
  formType,
  setFormType,
  formTypeItem,
  setFormTypeItem,
  submitting,
}: ControllerFormSheetProps) {
  const { t } = useI18n()
  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      title={isPairing ? t.system.pairing.approveTitle : t.system.controllers.add}
      size="sm"
    >
      <form onSubmit={onSubmit}>
        <FieldGroup>
          <Field>
            <FormFieldLabel required>{t.system.pairing.name}</FormFieldLabel>
            <Input
              value={formName}
              onChange={(e) => setFormName(e.target.value)}
              required
            />
          </Field>
          <Field>
            <FieldLabel>{t.system.pairing.code}</FieldLabel>
            <Input
              value={formCode}
              onChange={(e) => setFormCode(e.target.value)}
              className="font-mono"
            />
          </Field>
          <Field>
            <FieldLabel>{t.system.pairing.zone}</FieldLabel>
            <AsyncCombobox
              value={formZoneItem}
              onChange={(z) => {
                setFormZoneItem(z)
                setFormZone(z?.id ?? "")
              }}
              fetchPage={(q, cursor, signal) => listZoneOptions(q, cursor, undefined, signal)}
              placeholder={t.system.pairing.noZone}
              emptyText={t.operations.control.zoneEmpty}
            />
          </Field>
          <Field>
            <FieldLabel>{t.system.pairing.type}</FieldLabel>
            <QuickTypeSelect
              value={formType}
              onChange={setFormType}
              selectedItem={formTypeItem}
              onSelectItem={setFormTypeItem}
              fetchPage={(q, cursor, signal) => listControllerTypeOptions(q, cursor, undefined, signal)}
              defaultLabel={t.system.pairing.noType}
              onCreate={(name) => createControllerType(name)}
            />
          </Field>
          <div className="flex justify-end">
            <Button type="submit" size="sm" disabled={submitting}>
              {submitting && <Spinner data-icon="inline-start" />}
              <span>{t.common.save}</span>
            </Button>
          </div>
        </FieldGroup>
      </form>
    </ResponsiveSheet>
  )
}
